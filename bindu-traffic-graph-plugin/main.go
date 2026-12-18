package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"bindunet/sdk"
)

const (
	DefaultGraphPath       = "/home/dtorreci/solutions/MAS-MadridBusTwin/data/artifacts/traffic/madrid_traffic_graph.json"
	DefaultPMXMLURL        = "https://informo.madrid.es/informo/tmadrid/pm.xml"
	DefaultIncidentsXMLURL = "https://datos.madrid.es/egob/catalogo/202062-0-trafico-incidencias-viapublica.xml"
	DefaultDGTIncidentsURL = "https://nap.dgt.es/datex2/v3/dgt/SituationPublication/datex2_v37.xml"
	MaxSnapshotSensors     = 250
	MaxCorridorDeltaEdges  = 200
	MaxDelayPredictions    = 50
	MinRealObsForAutoTrain = 50
	RetrainObsGrowthStep   = 100
	RetrainMinCooldown     = 10 * time.Minute
	MaxPredStaleness       = 20 * time.Minute
)

type vehicleStopMark struct {
	StopID     string
	ObservedAt time.Time
}

type cachedLinePred struct {
	Item      BusDelayPredictionItem
	UpdatedAt time.Time
}

type TrafficGraphPlugin struct {
	graphPath    string
	pmURL           string
	incidentsURL    string
	dgtIncidentsURL string
	httpClient      *http.Client

	mlModelPath       string
	obsLogger         *MLObservationLogger
	dwellCache        *DwellStatsCache
	retrainMinObs     int
	retrainGrowthStep int
	retrainCooldown   time.Duration

	tickInFlight    atomic.Bool
	retrainInFlight atomic.Bool

	mu               sync.RWMutex
	engine           *TrafficEngine
	mlModel          *DelayMLModel
	mlModelModTime   time.Time
	lastRetrainAt    time.Time
	prevCarga        map[string]float64
	prevIncident     map[string]bool
	activeAlerts     map[string]ParsedTransitAlert
	latestPredByLine map[string]cachedLinePred
	vehicleMarks     map[string]vehicleStopMark

	predMu       sync.Mutex
	predLastSent map[string]predDigest

	shutdownMu sync.Mutex
	lifeCtx    context.Context
	lifeCancel context.CancelFunc
	bgWG       sync.WaitGroup
}

func NewTrafficGraphPlugin() *TrafficGraphPlugin {
	graphPath := strings.TrimSpace(os.Getenv("MADRIDTRAFFIC_GRAPH_PATH"))
	if graphPath == "" {
		graphPath = DefaultGraphPath
	}
	pmURL := strings.TrimSpace(os.Getenv("MADRIDTRAFFIC_PM_URL"))
	if pmURL == "" {
		pmURL = DefaultPMXMLURL
	}
	incURL := strings.TrimSpace(os.Getenv("MADRIDTRAFFIC_INCIDENTS_URL"))
	if incURL == "" {
		incURL = DefaultIncidentsXMLURL
	}
	dgtIncURL := strings.TrimSpace(os.Getenv("MADRIDTRAFFIC_DGT_INCIDENTS_URL"))
	if dgtIncURL == "" {
		dgtIncURL = DefaultDGTIncidentsURL
	} else if strings.EqualFold(dgtIncURL, "none") || strings.EqualFold(dgtIncURL, "false") {
		dgtIncURL = ""
	}
	mlModelPath := strings.TrimSpace(os.Getenv("MADRIDTRAFFIC_ML_MODEL_PATH"))
	if mlModelPath == "" {
		mlModelPath = DefaultMLModelPath
	}
	mlObsPath := strings.TrimSpace(os.Getenv("MADRIDTRAFFIC_ML_OBS_PATH"))
	if mlObsPath == "" {
		mlObsPath = DefaultMLObsPath
	}
	vehicleStatsPath := strings.TrimSpace(os.Getenv("MADRIDTRAFFIC_VEHICLE_STATS_PATH"))
	if vehicleStatsPath == "" {
		vehicleStatsPath = DefaultVehicleStatsPath
	}
	lifeCtx, lifeCancel := context.WithCancel(context.Background())
	return &TrafficGraphPlugin{
		graphPath:         graphPath,
		pmURL:             pmURL,
		incidentsURL:      incURL,
		dgtIncidentsURL:   dgtIncURL,
		mlModelPath:       mlModelPath,
		obsLogger:         NewMLObservationLogger(mlObsPath),
		dwellCache:        NewDwellStatsCache(vehicleStatsPath),
		retrainMinObs:     MinRealObsForAutoTrain,
		retrainGrowthStep: RetrainObsGrowthStep,
		retrainCooldown:   RetrainMinCooldown,
		httpClient:        &http.Client{Timeout: 15 * time.Second},
		prevCarga:        make(map[string]float64),
		prevIncident:     make(map[string]bool),
		activeAlerts:     make(map[string]ParsedTransitAlert),
		latestPredByLine: make(map[string]cachedLinePred),
		vehicleMarks:     make(map[string]vehicleStopMark),
		lifeCtx:          lifeCtx,
		lifeCancel:       lifeCancel,
	}
}

func (p *TrafficGraphPlugin) Handshake() sdk.HandshakeInfo {
	return sdk.HandshakeInfo{
		Inputs: []string{
			"TrafficPollTrigger",
			"TransitAlertEvent",
			"BusStopArrival",
		},
		Outputs: []string{
			"TrafficSensorSnapshot",
			"CorridorTrafficState",
			"BusDelayPrediction",
			"MLModelMetrics",
			"SignalFlowSummary",
		},
		Capabilities: []string{
			"timer:cron",
			"error:event",
		},
		Language: "go",
	}
}

func (p *TrafficGraphPlugin) OnStart(ctx *sdk.Context) error {
	p.bgWG.Add(1)
	go func() {
		defer p.bgWG.Done()
		if eng := p.ensureEngineLoaded(ctx); eng != nil {
			_, _ = p.OnTrigger(ctx, sdk.Trigger{})
		}
	}()
	return nil
}

func (p *TrafficGraphPlugin) Shutdown(_ *sdk.Context) error {
	p.shutdownMu.Lock()
	cancel := p.lifeCancel
	p.shutdownMu.Unlock()
	if cancel != nil {
		cancel()
	}
	done := make(chan struct{})
	go func() {
		p.bgWG.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(150 * time.Millisecond):
	}
	return nil
}

func (p *TrafficGraphPlugin) ensureEngineLoaded(ctx *sdk.Context) *TrafficEngine {
	p.mu.RLock()
	eng := p.engine
	p.mu.RUnlock()
	if eng != nil {
		return eng
	}
	loaded, err := LoadTrafficEngine(filepath.Clean(p.graphPath))
	if err != nil {
		if ctx != nil && ctx.Logger() != nil {
			ctx.Logger().Printf("[bindu-traffic-graph-plugin] graph load warning (%s): %v", p.graphPath, err)
		}
		return nil
	}
	p.mu.Lock()
	if p.engine == nil {
		p.engine = loaded
	}
	eng = p.engine
	p.mu.Unlock()
	if ctx != nil && ctx.Logger() != nil {
		ctx.Logger().Printf("[bindu-traffic-graph-plugin] loaded traffic graph (%d edges, %d sensors, %d routes, %d W entries)",
			len(eng.Artifact.Edges), len(eng.Artifact.Sensors), len(eng.Artifact.Routes), len(eng.Artifact.Weights))
	}
	return eng
}

func (p *TrafficGraphPlugin) OnTrigger(ctx *sdk.Context, _ sdk.Trigger) ([]sdk.Message, error) {
	if !p.tickInFlight.CompareAndSwap(false, true) {
		return nil, nil
	}
	p.shutdownMu.Lock()
	baseCtx := p.lifeCtx
	p.shutdownMu.Unlock()
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	tickCtx, cancel := context.WithTimeout(baseCtx, 25*time.Second)
	p.bgWG.Add(1)
	go func() {
		defer p.bgWG.Done()
		defer p.tickInFlight.Store(false)
		defer cancel()

		msgs, err := p.runTrafficCycle(tickCtx, ctx)
		if err != nil {
			if ctx != nil && ctx.Logger() != nil {
				ctx.Logger().Printf("[bindu-traffic-graph-plugin] cycle error: %v", err)
			}
			return
		}
		for i, m := range msgs {
			if tickCtx.Err() != nil {
				return
			}
			if ctx != nil {
				if err := ctx.Emit(m.Type, m.Payload); err != nil {
					if ctx.Logger() != nil {
						ctx.Logger().Printf("[bindu-traffic-graph-plugin] emit %s error: %v", m.Type, err)
					}
					return
				}
			}
			// Spread bursts across time to respect Bindu coexistence mailbox budgets (~0.5s for 50 msgs).
			if (i+1)%5 == 0 && i+1 < len(msgs) {
				t := time.NewTimer(50 * time.Millisecond)
				select {
				case <-tickCtx.Done():
					t.Stop()
					return
				case <-t.C:
				}
			}
		}
	}()
	return nil, nil
}

func (p *TrafficGraphPlugin) ensureMLModelLoaded(ctx *sdk.Context) (*DelayMLModel, *MLModelMetricsReport) {
	if strings.TrimSpace(p.mlModelPath) == "" {
		return nil, nil
	}
	trainAndStore := func(reason string) (*DelayMLModel, *MLModelMetricsReport) {
		obsPath := ""
		if p.obsLogger != nil {
			obsPath = p.obsLogger.Path()
		}
		trained, trainErr := TrainAndSaveDelayMLModel(obsPath, p.mlModelPath, time.Now().UTC())
		if trainErr != nil {
			if ctx != nil && ctx.Logger() != nil {
				ctx.Logger().Printf("[bindu-traffic-graph-plugin] ML model %s error: %v", reason, trainErr)
			}
			return nil, nil
		}
		p.mu.Lock()
		p.mlModel = trained
		p.lastRetrainAt = time.Now().UTC()
		if stNew, statErr := os.Stat(filepath.Clean(p.mlModelPath)); statErr == nil {
			p.mlModelModTime = stNew.ModTime()
		}
		p.mu.Unlock()
		if ctx != nil && ctx.Logger() != nil {
			ctx.Logger().Printf("[bindu-traffic-graph-plugin] %s pure-Go ML model %s (%d features, %d trees, val_mae=%.1fs)",
				reason, trained.ModelVersion, len(trained.FeatureNames), len(trained.Trees), trained.ValMAESec)
		}
		return trained, trained.LastMetrics
	}

	st, err := os.Stat(filepath.Clean(p.mlModelPath))
	if err != nil {
		p.mu.RLock()
		m := p.mlModel
		p.mu.RUnlock()
		if m == nil && os.IsNotExist(err) {
			return trainAndStore("bootstrapped")
		}
		return m, nil
	}
	p.mu.RLock()
	cached := p.mlModel
	modTime := p.mlModelModTime
	p.mu.RUnlock()
	if cached != nil && !st.ModTime().After(modTime) {
		return cached, nil
	}
	loaded, err := LoadDelayMLModel(p.mlModelPath)
	if err != nil {
		if ctx != nil && ctx.Logger() != nil {
			ctx.Logger().Printf("[bindu-traffic-graph-plugin] ML model schema/load warning (%s): %v — regenerating atomically", p.mlModelPath, err)
		}
		if trained, metrics := trainAndStore("migrated"); trained != nil {
			return trained, metrics
		}
		return cached, nil
	}
	p.mu.Lock()
	p.mlModel = loaded
	p.mlModelModTime = st.ModTime()
	p.mu.Unlock()
	if ctx != nil && ctx.Logger() != nil {
		ctx.Logger().Printf("[bindu-traffic-graph-plugin] loaded ML delay model %s (%d features, %d trees, %d samples)",
			loaded.ModelVersion, len(loaded.FeatureNames), len(loaded.Trees), loaded.NumSamples)
	}
	return loaded, nil
}

func (p *TrafficGraphPlugin) OnEvent(ctx *sdk.Context, event sdk.Event) ([]sdk.Message, error) {
	now := time.Now().UTC()
	switch event.MessageType {
	case "TransitAlertEvent":
		if parsed, ok := ParseTransitAlertPayload(event.Payload, now); ok {
			key := parsed.AlertID
			if key == "" {
				key = parsed.LineID + "|" + parsed.Title
			}
			p.mu.Lock()
			p.activeAlerts[key] = parsed
			p.mu.Unlock()
		}
		return nil, nil
	case "BusStopArrival":
		p.recordArrivalObservation(event.Payload, now)
		p.maybeAutoRetrain(ctx, now)
		return nil, nil
	case "TrafficPollTrigger":
		// handled below
	default:
		return nil, nil
	}
	p.shutdownMu.Lock()
	baseCtx := p.lifeCtx
	p.shutdownMu.Unlock()
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	tickCtx, cancel := context.WithTimeout(baseCtx, 25*time.Second)
	defer cancel()
	msgs, err := p.runTrafficCycle(tickCtx, ctx)
	if err != nil {
		return msgs, err
	}
	counts := map[string]int{"TrafficPollTrigger": 1}
	for _, m := range msgs {
		if m.Type == "TrafficSensorSnapshot" {
			counts[m.Type]++
		}
	}
	if rawCounts, mErr := json.Marshal(counts); mErr == nil {
		nowISO := time.Now().UTC().Format(time.RFC3339)
		msgs = append(msgs, sdk.Message{
			Type: "SignalFlowSummary",
			Payload: map[string]any{
				"$producer":       "bindu-traffic-graph-plugin",
				"$group":          "madrid-traffic",
				"$when":           nowISO,
				"producer_plugin": "bindu-traffic-graph-plugin",
				"counts_json":     string(rawCounts),
				"window_sec":      300,
				"recorded_at":     nowISO,
			},
		})
	}
	return msgs, nil
}

func (p *TrafficGraphPlugin) recordArrivalObservation(payload map[string]any, now time.Time) {
	if p.obsLogger == nil || len(payload) == 0 {
		return
	}
	src, _ := payload["telemetry_source"].(string)
	if strings.EqualFold(strings.TrimSpace(src), "GTFS_SCHEDULE_TWIN") {
		return
	}
	lineID, _ := payload["line_id"].(string)
	stopID, _ := payload["stop_id"].(string)
	vehID, _ := payload["vehicle_id"].(string)
	lineID = strings.TrimSpace(lineID)
	stopID = strings.TrimSpace(stopID)
	vehID = strings.TrimSpace(vehID)
	if lineID == "" || stopID == "" || vehID == "" {
		return
	}
	estArrive := payloadInt(payload["estimate_arrive_sec"])
	distM := payloadInt(payload["distance_bus_m"])
	isSentinel, _ := payload["is_sentinel"].(bool)
	if !isValidStopArrival(estArrive, distM, isSentinel) {
		return
	}
	obsTime := now
	if tsStr, _ := payload["updated_at"].(string); strings.TrimSpace(tsStr) != "" {
		if parsedTS, err := time.Parse(time.RFC3339, strings.TrimSpace(tsStr)); err == nil {
			obsTime = parsedTS.UTC()
		}
	}

	normLine := normalizeLineKey(lineID)
	markKey := normLine + "|" + vehID

	p.mu.Lock()
	eng := p.engine
	if p.vehicleMarks == nil {
		p.vehicleMarks = make(map[string]vehicleStopMark)
	}
	prev, hasPrev := p.vehicleMarks[markKey]
	if !hasPrev {
		p.vehicleMarks[markKey] = vehicleStopMark{StopID: stopID, ObservedAt: obsTime}
		if len(p.vehicleMarks) > 5000 {
			cutoff := obsTime.Add(-2 * time.Hour)
			for k, v := range p.vehicleMarks {
				if v.ObservedAt.Before(cutoff) {
					delete(p.vehicleMarks, k)
				}
			}
		}
		p.mu.Unlock()
		return
	}
	if prev.StopID == stopID {
		if obsTime.Sub(prev.ObservedAt) > 10*time.Minute {
			p.vehicleMarks[markKey] = vehicleStopMark{StopID: stopID, ObservedAt: obsTime}
		}
		p.mu.Unlock()
		return
	}
	// Advance the vehicle's stop mark to the current stop for subsequent segments.
	p.vehicleMarks[markKey] = vehicleStopMark{StopID: stopID, ObservedAt: obsTime}

	var matchedRoutes []RouteSequence
	if eng != nil {
		matchedRoutes = eng.Artifact.Routes
	}
	schedSegSec, matchedDir, okSched := scheduledSegmentSec(matchedRoutes, normLine, prev.StopID, stopID)
	if !okSched || schedSegSec < 60 {
		p.mu.Unlock()
		return
	}
	dirKey := strings.ToUpper(strings.TrimSpace(matchedDir))
	cachedPred, hasPred := p.latestPredByLine[normLine+"|"+dirKey]
	if !hasPred {
		cachedPred, hasPred = p.latestPredByLine[normLine]
	}
	p.mu.Unlock()

	if !hasPred || obsTime.Sub(cachedPred.UpdatedAt) > MaxPredStaleness {
		return
	}
	pred := cachedPred.Item
	actualSec := int(math.Round(obsTime.Sub(prev.ObservedAt).Seconds()))
	if actualSec < schedSegSec/3 || actualSec > schedSegSec*5 || actualSec > 7200 {
		return
	}

	segDelay := actualSec - schedSegSec
	if segDelay < -180 {
		segDelay = -180
	}
	if segDelay > 3600 {
		segDelay = 3600
	}
	segRatio := 1.0
	if pred.ScheduledETASec > schedSegSec && pred.ScheduledETASec > 0 {
		segRatio = float64(schedSegSec) / float64(pred.ScheduledETASec)
	}
	segBPRDelay := int(math.Round(float64(pred.BPRDelaySec) * segRatio))
	segFeatures := pred.Features
	segFeatures.BPRDelaySec = float64(segBPRDelay)
	segFeatures.RouteT0Sec = float64(schedSegSec)
	_ = p.obsLogger.Append(MLObservationRecord{
		ObsVersion:       CurrentObsVersion,
		Timestamp:        obsTime.Format(time.RFC3339),
		LineID:           lineID,
		StopID:           stopID,
		Features:         segFeatures,
		BPRDelaySec:      segBPRDelay,
		ObservedDelaySec: segDelay,
		ResidualSec:      segDelay - segBPRDelay,
	})
}

func isValidStopArrival(estArrive, distM int, isSentinel bool) bool {
	if isSentinel || estArrive < 0 || distM < 0 || distM > 400 {
		return false
	}
	if distM <= 150 && estArrive <= 120 {
		return true
	}
	return estArrive <= 45
}

func payloadInt(raw any) int {
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

func scheduledSegmentSec(routes []RouteSequence, normLine, fromStopID, toStopID string) (int, string, bool) {
	for _, r := range routes {
		idNorm := normalizeLineKey(r.LineID)
		labelNorm := normalizeLineKey(r.LineLabel)
		if idNorm != normLine && labelNorm != normLine {
			continue
		}
		idxA := -1
		for i, st := range r.Stops {
			if st.StopID == fromStopID {
				idxA = i
				break
			}
		}
		if idxA < 0 {
			continue
		}
		for j := idxA + 1; j < len(r.Stops); j++ {
			if r.Stops[j].StopID == toStopID {
				diff := r.Stops[j].ScheduledSec - r.Stops[idxA].ScheduledSec
				if diff > 0 {
					dir := "outbound"
					if r.DirectionID == 1 {
						dir = "inbound"
					}
					return diff, dir, true
				}
				return 0, "", false
			}
		}
	}
	return 0, "", false
}

func (p *TrafficGraphPlugin) maybeAutoRetrain(ctx *sdk.Context, now time.Time) {
	if p.obsLogger == nil || strings.TrimSpace(p.mlModelPath) == "" {
		return
	}
	obsCount := p.obsLogger.Count()
	if obsCount < p.retrainMinObs {
		return
	}
	p.mu.RLock()
	model := p.mlModel
	lastAt := p.lastRetrainAt
	p.mu.RUnlock()

	trainedReal := 0
	if model != nil {
		trainedReal = model.NumRealSamples
	}
	growth := obsCount - trainedReal
	graduatingFromBootstrap := obsCount >= MinRealObsForPureReal && trainedReal < MinRealObsForPureReal
	if growth < p.retrainGrowthStep && !graduatingFromBootstrap {
		return
	}
	if !lastAt.IsZero() && now.Sub(lastAt) < p.retrainCooldown {
		return
	}
	if !p.retrainInFlight.CompareAndSwap(false, true) {
		return
	}

	obsPath := p.obsLogger.Path()
	modelPath := p.mlModelPath
	p.bgWG.Add(1)
	go func() {
		defer p.bgWG.Done()
		defer p.retrainInFlight.Store(false)

		trained, err := TrainAndSaveDelayMLModel(obsPath, modelPath, time.Now().UTC())
		if err != nil {
			if ctx != nil && ctx.Logger() != nil {
				ctx.Logger().Printf("[bindu-traffic-graph-plugin] auto-retrain warning: %v", err)
			}
			return
		}
		p.mu.Lock()
		p.mlModel = trained
		p.lastRetrainAt = time.Now().UTC()
		if st, statErr := os.Stat(filepath.Clean(modelPath)); statErr == nil {
			p.mlModelModTime = st.ModTime()
		}
		p.mu.Unlock()
		if ctx != nil && ctx.Logger() != nil {
			ctx.Logger().Printf("[bindu-traffic-graph-plugin] auto-retrained pure-Go ML model %s (real_obs=%d, total_samples=%d, val_mae=%.1fs)",
				trained.ModelVersion, trained.NumRealSamples, trained.NumSamples, trained.ValMAESec)
		}
		if ctx != nil && trained.LastMetrics != nil {
			if emitErr := ctx.Emit("MLModelMetrics", buildMLModelMetricsPayload(trained.LastMetrics, time.Now().UTC())); emitErr != nil && ctx.Logger() != nil {
				ctx.Logger().Printf("[bindu-traffic-graph-plugin] emit MLModelMetrics error: %v", emitErr)
			}
		}
	}()
}

func (p *TrafficGraphPlugin) fetchBytes(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MAS-MadridBusTwin/1.2 (Bindu Sovereign AI Fabric)")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s status %d", rawURL, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 20*1024*1024))
}

func (p *TrafficGraphPlugin) runTrafficCycle(ctx context.Context, sdkCtx *sdk.Context) ([]sdk.Message, error) {
	eng := p.ensureEngineLoaded(sdkCtx)
	if eng == nil {
		return nil, fmt.Errorf("traffic graph not loaded from %s", p.graphPath)
	}

	pmRaw, err := p.fetchBytes(ctx, p.pmURL)
	if err != nil {
		return nil, fmt.Errorf("fetch pm.xml: %w", err)
	}
	readings, err := ParsePMXML(pmRaw)
	if err != nil {
		return nil, err
	}

	var incidents []IncidentPoint
	if p.incidentsURL != "" {
		if incRaw, err := p.fetchBytes(ctx, p.incidentsURL); err == nil {
			incidents = ParseIncidents(incRaw)
		}
	}
	if p.dgtIncidentsURL != "" {
		if dgtRaw, err := p.fetchBytes(ctx, p.dgtIncidentsURL); err == nil {
			incidents = append(incidents, ParseDGTDatex2Incidents(dgtRaw)...)
		}
	}

	mlModel, freshMetrics := p.ensureMLModelLoaded(sdkCtx)
	now := time.Now().UTC()
	p.dwellCache.MaybeReload(now)
	p.maybeAutoRetrain(sdkCtx, now)
	p.mu.Lock()
	var activeAlerts []ParsedTransitAlert
	for k, al := range p.activeAlerts {
		if !al.ExpiresAt.IsZero() && now.After(al.ExpiresAt) {
			delete(p.activeAlerts, k)
			continue
		}
		activeAlerts = append(activeAlerts, al)
	}
	var dwellLookup DwellLookupFunc
	if p.dwellCache != nil {
		dwellLookup = p.dwellCache.Lookup
	}
	res := eng.EvaluateCycleWithAlertsMLAndDwell(readings, incidents, activeAlerts, mlModel, dwellLookup, p.prevCarga, p.prevIncident, now)
	for _, pr := range res.Predictions {
		dirKey := strings.ToUpper(strings.TrimSpace(pr.Direction))
		entry := cachedLinePred{Item: pr, UpdatedAt: now}
		for _, rawLine := range []string{pr.LineID, pr.LineLabel} {
			lk := normalizeLineKey(rawLine)
			if lk == "" {
				continue
			}
			p.latestPredByLine[lk+"|"+dirKey] = entry
			p.latestPredByLine[lk] = entry
		}
	}
	p.mu.Unlock()

	cycleID := now.Format("20060102-1504")
	var out []sdk.Message

	// 1. TrafficSensorSnapshot (sorted by highest carga, capped for compact broker payload)
	sensors := make([]SensorReading, len(res.NormalizedSensors))
	copy(sensors, res.NormalizedSensors)
	sort.Slice(sensors, func(i, j int) bool { return sensors[i].Carga > sensors[j].Carga })
	if len(sensors) > MaxSnapshotSensors {
		sensors = sensors[:MaxSnapshotSensors]
	}
	sensorsJSON, _ := json.Marshal(sensors)
	out = append(out, sdk.Message{
		Type: "TrafficSensorSnapshot",
		Payload: map[string]any{
			"$group":       "madrid-traffic",
			"$when":        now.Format(time.RFC3339),
			"$where":       map[string]any{"locagram": "/es/madrid"},
			"source":       "informo-pm-xml",
			"sensor_count": len(res.NormalizedSensors),
			"sensors":      string(sensorsJSON),
		},
	})

	// 2. CorridorTrafficState (delta edges only)
	deltas := res.DeltaEdges
	if len(deltas) > MaxCorridorDeltaEdges {
		deltas = deltas[:MaxCorridorDeltaEdges]
	}
	if len(deltas) > 0 {
		deltasJSON, _ := json.Marshal(deltas)
		out = append(out, sdk.Message{
			Type: "CorridorTrafficState",
			Payload: map[string]any{
				"$group":   "madrid-traffic",
				"$when":    now.Format(time.RFC3339),
				"$where":   map[string]any{"locagram": "/es/madrid"},
				"cycle_id": cycleID,
				"edges":    string(deltasJSON),
			},
		})
	}

	// 3. BusDelayPrediction (top delayed corridors)
	preds := res.Predictions
	if len(preds) > MaxDelayPredictions {
		preds = preds[:MaxDelayPredictions]
	}
	for _, pr := range preds {
		predKey := pr.BusID + ":" + pr.TargetStopID
		delayBucket := (pr.PredictedDelaySec + 15) / 30 * 30
		predSig := fmt.Sprintf("%d|%s|%t|%s", delayBucket, pr.AlertCategory, pr.AffectedByIncident, pr.MLModelVersion)
		if !p.shouldEmitPrediction(predKey, predSig, now) {
			continue
		}
		bnJSON, _ := json.Marshal(pr.BottleneckEdges)
		streetsJSON, _ := json.Marshal(pr.MatchedStreets)
		out = append(out, sdk.Message{
			Type: "BusDelayPrediction",
			Payload: map[string]any{
				"$group":                 "madrid-transit",
				"$producer":              pr.BusID,
				"$when":                  now.Format(time.RFC3339),
				"$where":                 map[string]any{"locagram": fmt.Sprintf("/es/madrid/line/%s", locagramLineSegment(pr.LineLabel, pr.LineID))},
				"line_id":                pr.LineID,
				"line_label":             pr.LineLabel,
				"direction":              pr.Direction,
				"bus_id":                 pr.BusID,
				"current_edge_id":        pr.CurrentEdgeID,
				"target_stop_id":         pr.TargetStopID,
				"target_stop_name":       pr.TargetStopName,
				"scheduled_eta_sec":      pr.ScheduledETASec,
				"predicted_eta_sec":      pr.PredictedETASec,
				"predicted_delay_sec":    pr.PredictedDelaySec,
				"bpr_delay_sec":          pr.BPRDelaySec,
				"predicted_delay_p90_sec": pr.PredictedDelayP90Sec,
				"ml_confidence":          pr.MLConfidence,
				"ml_model_version":       pr.MLModelVersion,
				"alert_category":         pr.AlertCategory,
				"alert_active_now":       pr.AlertActiveNow,
				"matched_streets":        string(streetsJSON),
				"prediction_explanation": pr.PredictionExplanation,
				"bottleneck_edges":       string(bnJSON),
				"affected_by_incident":   pr.AffectedByIncident,
				"bus_lane_coverage_pct":  pr.BusLaneCoveragePct,
			},
		})
	}

	if freshMetrics != nil {
		out = append(out, sdk.Message{
			Type:    "MLModelMetrics",
			Payload: buildMLModelMetricsPayload(freshMetrics, now),
		})
	}

	return out, nil
}

func buildMLModelMetricsPayload(m *MLModelMetricsReport, now time.Time) map[string]any {
	return map[string]any{
		"$group":                  "madrid-traffic",
		"$when":                   now.UTC().Format(time.RFC3339),
		"$where":                  map[string]any{"locagram": "/es/madrid"},
		"model_version":           m.ModelVersion,
		"feature_count":           m.FeatureCount,
		"tree_count":              m.TreeCount,
		"training_phase":          m.TrainingPhase,
		"real_observations_count": m.RealObservationsCount,
		"validation_samples":      m.ValidationSamples,
		"bpr_only_mae_sec":        m.BPROnlyMAESec,
		"bpr_only_rmse_sec":       m.BPROnlyRMSESec,
		"gbdt_mae_sec":            m.GBDTMAESec,
		"gbdt_rmse_sec":           m.GBDTRMSESec,
		"mae_improvement_pct":     m.MAEImprovementPct,
		"dwell_feature_enabled":   m.DwellFeatureEnabled,
		"trained_at_utc":          m.TrainedAtUTC,
	}
}

type predDigest struct {
	sig    string
	sentAt time.Time
}

func (p *TrafficGraphPlugin) shouldEmitPrediction(key, sig string, now time.Time) bool {
	p.predMu.Lock()
	defer p.predMu.Unlock()
	if p.predLastSent == nil {
		p.predLastSent = make(map[string]predDigest)
	}
	if prev, ok := p.predLastSent[key]; ok && prev.sig == sig && now.Sub(prev.sentAt) < 15*time.Minute {
		return false
	}
	p.predLastSent[key] = predDigest{sig: sig, sentAt: now}
	if len(p.predLastSent) > 2000 {
		for k, v := range p.predLastSent {
			if now.Sub(v.sentAt) > 60*time.Minute {
				delete(p.predLastSent, k)
			}
		}
	}
	return true
}

func locagramLineSegment(label, id string) string {
	raw := strings.TrimSpace(label)
	if raw == "" {
		raw = strings.TrimSpace(id)
	}
	raw = strings.ToLower(raw)
	var b strings.Builder
	b.WriteByte('l')
	prevDash := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteByte(c)
			prevDash = false
		} else if !prevDash && b.Len() > 1 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

func main() {
	plugin := NewTrafficGraphPlugin()
	if err := sdk.Run(plugin); err != nil {
		log.Fatalf("bindu-traffic-graph-plugin failed: %v", err)
	}
}
