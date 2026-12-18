package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"bindunet/sdk"
)

const (
	DefaultArtifactsDir      = "/home/dtorreci/solutions/MAS-MadridBusTwin/data/artifacts"
	DefaultMaxLedgerVehicles = 120
	BatchIngestionTimeout    = 180 * time.Second
)

var defaultPriorityStops = []string{"72", "65", "66", "62", "85", "188"} // Castellana consecutive stops (72->65->66->62) + Atocha 85 + Moncloa 188

type MadridBusPlugin struct {
	artifactsDir      string
	maxLedgerVehicles int
	catastroURL       string
	gtfsURL           string
	alertsProtoURL    string
	emtArrivesBaseURL string
	httpClient        *http.Client
	batchHTTPClient   *http.Client

	batchRunning atomic.Bool
	tickInFlight atomic.Bool
	rotateOffset atomic.Int64

	catalogMu      sync.RWMutex
	catalog        *GTFSCatalog
	catalogOnce    sync.Once
	buildingsCount int
	tilesCount     int

	tokenCache EMTSessionCache

	tracker      *VehicleTripTracker
	focusMu      sync.Mutex
	focusedStops map[string]time.Time

	alertMu       sync.Mutex
	alertLastSent map[string]alertDigest
	cachedAlerts  []ServiceAlert

	emitMu      sync.Mutex
	vehLastSent map[string]alertDigest
	arrLastSent map[string]alertDigest

	sigMu        sync.Mutex
	sigCounts    map[string]int
	sigLastFlush time.Time

	shutdownMu sync.Mutex
	lifeCtx    context.Context
	lifeCancel context.CancelFunc
	bgWG       sync.WaitGroup
}

type alertDigest struct {
	sig    string
	sentAt time.Time
}

func NewMadridBusPlugin() *MadridBusPlugin {
	artDir := strings.TrimSpace(os.Getenv("MADRIDBUS_ARTIFACTS_DIR"))
	if artDir == "" {
		artDir = DefaultArtifactsDir
	}
	maxVeh := DefaultMaxLedgerVehicles
	if raw := strings.TrimSpace(os.Getenv("MADRIDBUS_MAX_LEDGER_VEHICLES")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			maxVeh = n
		}
	}
	catURL := strings.TrimSpace(os.Getenv("MADRIDBUS_CATASTRO_URL"))
	if catURL == "" {
		catURL = DefaultCatastroURL
	}
	gtfsURL := strings.TrimSpace(os.Getenv("MADRIDBUS_GTFS_URL"))
	if gtfsURL == "" {
		gtfsURL = DefaultGTFSURL
	}
	alertsURL := strings.TrimSpace(os.Getenv("MADRIDBUS_SERVICE_ALERTS_URL"))
	if alertsURL == "" {
		alertsURL = DefaultServiceAlertsProtoURL
	}
	arrivesURL := strings.TrimSpace(os.Getenv("MADRIDBUS_EMT_ARRIVES_BASE_URL"))
	if arrivesURL == "" {
		arrivesURL = DefaultEMTArrivesBaseURL
	}

	lifeCtx, lifeCancel := context.WithCancel(context.Background())

	return &MadridBusPlugin{
		artifactsDir:      artDir,
		maxLedgerVehicles: maxVeh,
		catastroURL:       catURL,
		gtfsURL:           gtfsURL,
		alertsProtoURL:    alertsURL,
		emtArrivesBaseURL: arrivesURL,
		httpClient:        &http.Client{Timeout: 12 * time.Second},
		batchHTTPClient:   &http.Client{Timeout: 120 * time.Second},
		tracker:           NewVehicleTripTracker(),
		focusedStops:      make(map[string]time.Time),
		alertLastSent:     make(map[string]alertDigest),
		vehLastSent:       make(map[string]alertDigest),
		arrLastSent:       make(map[string]alertDigest),
		sigCounts:         make(map[string]int),
		sigLastFlush:      time.Now().UTC(),
		lifeCtx:           lifeCtx,
		lifeCancel:        lifeCancel,
	}
}

func (p *MadridBusPlugin) lifecycleCtx() context.Context {
	p.shutdownMu.Lock()
	c := p.lifeCtx
	p.shutdownMu.Unlock()
	if c == nil {
		return context.Background()
	}
	return c
}

func (p *MadridBusPlugin) Handshake() sdk.HandshakeInfo {
	return sdk.HandshakeInfo{
		Inputs: []string{
			"BatchIngestionTrigger",
			"TransitPollTrigger",
			"EMTSessionToken",
		},
		Outputs: []string{
			"BatchIngestionRun",
			"BusLineCatalog",
			"RawBusTelemetry",
			"RawStopArrival",
			"BusVehicleTripStats",
			"TransitAlertEvent",
			"SignalFlowSummary",
		},
		Capabilities: []string{
			"timer:cron",
			"error:event",
		},
		Language: "go",
	}
}

func (p *MadridBusPlugin) OnStart(ctx *sdk.Context) error {
	p.bgWG.Add(1)
	go func() {
		defer p.bgWG.Done()
		p.ensureCatalogLoaded(ctx)
	}()
	return nil
}

func (p *MadridBusPlugin) Shutdown(_ *sdk.Context) error {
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

func (p *MadridBusPlugin) loadExistingArtifacts(ctx *sdk.Context) {
	if idxRaw, err := os.ReadFile(filepath.Join(p.artifactsDir, "buildings_index.json")); err == nil {
		var idx BuildingsIndex
		if json.Unmarshal(idxRaw, &idx) == nil {
			cnt := idx.TotalBuildings
			if cnt == 0 {
				cnt = idx.BuildingsCount
			}
			p.catalogMu.Lock()
			p.buildingsCount = cnt
			p.tilesCount = idx.TilesCount
			p.catalogMu.Unlock()
		}
	}
	if cat, err := LoadGTFSCatalog(p.artifactsDir); err == nil {
		p.catalogMu.Lock()
		p.catalog = cat
		p.catalogMu.Unlock()
		if ctx != nil && ctx.Logger() != nil {
			ctx.Logger().Printf("[bindu-madridbus-plugin] loaded cached GTFS catalog (%d routes, %d stops, %d trips)",
				len(cat.Routes), len(cat.Stops), len(cat.Trips))
		}
	}
	if p.tracker != nil {
		_ = p.tracker.LoadFromDisk(p.artifactsDir, time.Now())
	}
}

func (p *MadridBusPlugin) OnTrigger(ctx *sdk.Context, _ sdk.Trigger) ([]sdk.Message, error) {
	if !p.tickInFlight.CompareAndSwap(false, true) {
		return nil, nil
	}
	tickCtx, cancel := context.WithTimeout(p.lifecycleCtx(), 15*time.Second)
	p.bgWG.Add(1)
	go func() {
		defer p.bgWG.Done()
		defer p.tickInFlight.Store(false)
		defer cancel()

		msgs, err := p.runTransitTick(tickCtx, ctx, "", "", true)
		if err != nil {
			if ctx != nil && ctx.Logger() != nil {
				ctx.Logger().Printf("[bindu-madridbus-plugin] async transit tick error: %v", err)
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
						ctx.Logger().Printf("[bindu-madridbus-plugin] async emit %s error: %v", m.Type, err)
					}
					return
				}
			}
			// Spread bursts across time to respect Bindu coexistence mailbox budgets (~1.5s for 150 msgs).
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

func (p *MadridBusPlugin) OnEvent(ctx *sdk.Context, event sdk.Event) ([]sdk.Message, error) {
	switch event.MessageType {
	case "BatchIngestionTrigger":
		return p.handleBatchIngestionTrigger(ctx, event)
	case "EMTSessionToken":
		p.recordSignalFlow("EMTSessionToken", 1)
		return p.handleEMTSessionToken(ctx, event.Payload)
	case "TransitPollTrigger":
		p.recordSignalFlow("TransitPollTrigger", 1)
		lineCSV := strField(event.Payload, "line_ids_csv")
		stopCSV := strField(event.Payload, "stop_ids_csv")
		useLive := boolField(event.Payload, "use_live_api", true)
		if strings.TrimSpace(stopCSV) != "" {
			p.registerFocusedStops(stopCSV, time.Now())
		}
		return p.runTransitTick(p.lifecycleCtx(), ctx, lineCSV, stopCSV, useLive)
	default:
		return nil, nil
	}
}

func (p *MadridBusPlugin) handleBatchIngestionTrigger(ctx *sdk.Context, event sdk.Event) ([]sdk.Message, error) {
	pl := event.Payload
	runID := strings.TrimSpace(strField(pl, "run_id"))
	if runID == "" {
		runID = fmt.Sprintf("batch-%d", time.Now().UTC().UnixNano())
	}
	mode := strings.ToLower(strings.TrimSpace(strField(pl, "mode")))
	if mode == "" {
		mode = "full"
	}
	catURL := strings.TrimSpace(strField(pl, "catastro_url"))
	if catURL == "" {
		catURL = p.catastroURL
	}
	gtfsURL := strings.TrimSpace(strField(pl, "gtfs_url"))
	if gtfsURL == "" {
		gtfsURL = p.gtfsURL
	}
	forceRefresh := boolField(pl, "force_refresh", false)

	nowISO := time.Now().UTC().Format(time.RFC3339)

	if !p.batchRunning.CompareAndSwap(false, true) {
		p.catalogMu.RLock()
		bCnt, tCnt := p.buildingsCount, p.tilesCount
		var lCnt, sCnt, shCnt int
		if p.catalog != nil {
			lCnt = len(p.catalog.Routes)
			sCnt = len(p.catalog.Stops)
			shCnt = len(p.catalog.Shapes)
		}
		p.catalogMu.RUnlock()

		return []sdk.Message{{
			Type: "BatchIngestionRun",
			Payload: map[string]any{
				"run_id":               runID,
				"status":               "running",
				"buildings_count":      bCnt,
				"building_tiles_count": tCnt,
				"gtfs_lines_count":     lCnt,
				"gtfs_stops_count":     sCnt,
				"gtfs_shapes_count":    shCnt,
				"artifacts_dir":        p.artifactsDir,
				"catastro_source":      catURL,
				"gtfs_source":          gtfsURL,
				"error_detail":         "batch ingestion already in progress",
				"completed_at":         nowISO,
			},
		}}, nil
	}

	bgCtx, cancel := context.WithTimeout(p.lifecycleCtx(), BatchIngestionTimeout)
	p.bgWG.Add(1)

	go func(inMeta map[string]any) {
		defer p.bgWG.Done()
		defer p.batchRunning.Store(false)
		defer cancel()
		p.executeBatchAsync(bgCtx, ctx, inMeta, runID, mode, catURL, gtfsURL, forceRefresh)
	}(event.Meta)

	return []sdk.Message{{
		Type: "BatchIngestionRun",
		Payload: map[string]any{
			"run_id":               runID,
			"status":               "running",
			"buildings_count":      0,
			"building_tiles_count": 0,
			"gtfs_lines_count":     0,
			"gtfs_stops_count":     0,
			"gtfs_shapes_count":    0,
			"artifacts_dir":        p.artifactsDir,
			"catastro_source":      catURL,
			"gtfs_source":          gtfsURL,
			"error_detail":         "",
			"completed_at":         nowISO,
		},
	}}, nil
}

func (p *MadridBusPlugin) executeBatchAsync(
	bgCtx context.Context,
	sdkCtx *sdk.Context,
	inMeta map[string]any,
	runID, mode, catURL, gtfsURL string,
	forceRefresh bool,
) {
	start := time.Now()
	doCatastro := mode == "full" || mode == "catastro"
	doGTFS := mode == "full" || mode == "gtfs"

	var (
		bIdx    *BuildingsIndex
		cat     *GTFSCatalog
		errMsgs []string
	)

	if doCatastro {
		var err error
		bIdx, err = IngestCatastro3D(bgCtx, p.batchHTTPClient, p.artifactsDir, catURL, forceRefresh)
		if err != nil {
			errMsgs = append(errMsgs, "catastro: "+err.Error())
		} else {
			p.catalogMu.Lock()
			p.buildingsCount = bIdx.TotalBuildings
			p.tilesCount = bIdx.TilesCount
			p.catalogMu.Unlock()
		}
	}

	if doGTFS {
		var err error
		cat, err = IngestGTFS(bgCtx, p.batchHTTPClient, p.artifactsDir, gtfsURL, forceRefresh)
		if err != nil {
			errMsgs = append(errMsgs, "gtfs: "+err.Error())
		} else {
			p.catalogMu.Lock()
			p.catalog = cat
			p.catalogMu.Unlock()
		}
	}

	p.catalogMu.RLock()
	bCnt := p.buildingsCount
	tCnt := p.tilesCount
	curCat := p.catalog
	p.catalogMu.RUnlock()

	var lCnt, sCnt, shCnt int
	if curCat != nil {
		lCnt = len(curCat.Routes)
		sCnt = len(curCat.Stops)
		shCnt = len(curCat.Shapes)
	}

	status := "completed"
	if len(errMsgs) > 0 {
		if (doCatastro && bIdx == nil) && (doGTFS && cat == nil) {
			status = "failed"
		} else if !doCatastro || !doGTFS {
			status = "failed"
		} else {
			status = "partial"
		}
	}

	nowUTC := time.Now().UTC()
	nowISO := nowUTC.Format(time.RFC3339)
	execMs := float64(time.Since(start).Microseconds()) / 1000.0
	info := sdkCtx.Info()

	if cat != nil {
		lifeCtx := p.lifecycleCtx()
		for i, r := range cat.Routes {
			if lifeCtx.Err() != nil {
				break
			}
			pl := map[string]any{
				"$producer":       r.LineID,
				"line_id":         r.LineID,
				"line_label":      r.LineLabel,
				"route_long_name": r.RouteLongName,
				"route_color":     r.RouteColor,
				"stops_count":     r.StopsCount,
				"is_night_owl":    r.IsNightOwl,
				"updated_at":      nowISO,
			}
			sdk.AppendLineageMeta(pl, inMeta, info.PluginID, "bpr", info.NodeID, execMs, 0, nowUTC)
			if err := sdkCtx.Emit("BusLineCatalog", pl); err != nil {
				sdkCtx.Logger().Printf("[bindu-madridbus-plugin] emit BusLineCatalog(%s) error: %v", r.LineID, err)
				break
			}
			if (i+1)%5 == 0 && i+1 < len(cat.Routes) {
				t := time.NewTimer(25 * time.Millisecond)
				select {
				case <-lifeCtx.Done():
					t.Stop()
					return
				case <-t.C:
				}
			}
		}
	}

	finalPayload := map[string]any{
		"run_id":               runID,
		"status":               status,
		"buildings_count":      bCnt,
		"building_tiles_count": tCnt,
		"gtfs_lines_count":     lCnt,
		"gtfs_stops_count":     sCnt,
		"gtfs_shapes_count":    shCnt,
		"artifacts_dir":        p.artifactsDir,
		"catastro_source":      catURL,
		"gtfs_source":          gtfsURL,
		"error_detail":         strings.Join(errMsgs, "; "),
		"completed_at":         nowISO,
	}
	sdk.AppendLineageMeta(finalPayload, inMeta, info.PluginID, "bpr", info.NodeID, execMs, 0, nowUTC)
	if err := sdkCtx.Emit("BatchIngestionRun", finalPayload); err != nil {
		sdkCtx.Logger().Printf("[bindu-madridbus-plugin] emit final BatchIngestionRun error: %v", err)
	}
	if status == "failed" {
		_ = sdkCtx.ReportError(sdk.ErrorReport{
			Severity: "error",
			Code:     "BATCH_INGESTION_FAILED",
			Message:  strings.Join(errMsgs, "; "),
			Details:  map[string]any{"run_id": runID, "mode": mode},
		})
	}
}

func (p *MadridBusPlugin) handleEMTSessionToken(ctx *sdk.Context, pl map[string]any) ([]sdk.Message, error) {
	p.tokenCache.Update(pl)
	if _, stopsCSV, ok := p.tokenCache.ValidToken(); ok {
		return p.runTransitTick(p.lifecycleCtx(), ctx, "", stopsCSV, true)
	}
	return nil, nil
}

func (p *MadridBusPlugin) ensureCatalogLoaded(ctx *sdk.Context) *GTFSCatalog {
	p.catalogMu.RLock()
	cat := p.catalog
	p.catalogMu.RUnlock()
	if cat != nil {
		return cat
	}
	p.catalogOnce.Do(func() {
		p.loadExistingArtifacts(ctx)
	})
	p.catalogMu.RLock()
	cat = p.catalog
	p.catalogMu.RUnlock()
	return cat
}

func (p *MadridBusPlugin) runTransitTick(tickCtx context.Context, ctx *sdk.Context, lineIDsCSV, stopIDsCSV string, useLiveAPI bool) ([]sdk.Message, error) {
	if tickCtx == nil {
		tickCtx = p.lifecycleCtx()
	}
	if tickCtx.Err() != nil {
		return nil, tickCtx.Err()
	}
	// Fetch keyless GTFS-RT servicealerts/proto in parallel with catalog load/interpolation
	// so cold-start OnTrigger never stacks disk JSON decode + network RTT sequentially.
	type alertsResult struct {
		alerts []ServiceAlert
		err    error
	}
	alertsCtx, alertsCancel := context.WithTimeout(tickCtx, 6*time.Second)
	alertsCh := make(chan alertsResult, 1)
	go func() {
		defer alertsCancel()
		alerts, err := FetchAndDecodeServiceAlerts(alertsCtx, p.httpClient, p.alertsProtoURL)
		if err == nil && len(alerts) > 0 {
			p.alertMu.Lock()
			p.cachedAlerts = alerts
			p.alertMu.Unlock()
		}
		alertsCh <- alertsResult{alerts: alerts, err: err}
	}()

	cat := p.ensureCatalogLoaded(ctx)
	if tickCtx.Err() != nil {
		return nil, tickCtx.Err()
	}

	lineFilter := parseCSVSetUpper(lineIDsCSV)
	if len(lineFilter) == 0 {
		lineFilter = parseCSVSetUpper(os.Getenv("MADRIDBUS_WATCHED_LINES"))
	}

	stopTargets := make(map[string]bool)
	for _, s := range defaultPriorityStops {
		stopTargets[s] = true
	}
	for s := range parseCSVSetRaw(os.Getenv("MADRIDBUS_WATCHED_STOPS")) {
		stopTargets[s] = true
	}
	for s := range parseCSVSetRaw(stopIDsCSV) {
		stopTargets[s] = true
	}
	for _, s := range p.activeFocusedStops(time.Now(), 8) {
		stopTargets[s] = true
	}

	var out []sdk.Message
	var liveVehicles []VehicleTwinPayload
	var liveArrivals []StopArrivalPayload

	if useLiveAPI {
		if token, tokenStops, ok := p.tokenCache.ValidToken(); ok {
			for s := range parseCSVSetRaw(tokenStops) {
				stopTargets[s] = true
			}
			stopList := make([]string, 0, len(stopTargets))
			for sid := range stopTargets {
				stopList = append(stopList, sid)
			}
			// Bounded parallel fetch (max 4 concurrent EMT stop calls, 4s per-stop timeout)
			type stopFetchRes struct {
				arrs []StopArrivalPayload
				vehs []VehicleTwinPayload
			}
			resCh := make(chan stopFetchRes, len(stopList))
			sem := make(chan struct{}, 4)
			var wg sync.WaitGroup
			for _, sid := range stopList {
				if tickCtx.Err() != nil {
					break
				}
				wg.Add(1)
				go func(stopID string) {
					defer wg.Done()
					select {
					case sem <- struct{}{}:
						defer func() { <-sem }()
					case <-tickCtx.Done():
						return
					}
					sCtx, sCancel := context.WithTimeout(tickCtx, 4*time.Second)
					defer sCancel()
					arrs, vehs, err := FetchLiveEMTStopArrivals(sCtx, p.httpClient, p.emtArrivesBaseURL, token, stopID, "", cat)
					if err != nil {
						if ctx != nil && ctx.Logger() != nil {
							ctx.Logger().Printf("[bindu-madridbus-plugin] live EMT stop %s fetch failed: %v", stopID, err)
						}
						return
					}
					resCh <- stopFetchRes{arrs: arrs, vehs: vehs}
				}(sid)
			}
			wg.Wait()
			close(resCh)
			for r := range resCh {
				liveArrivals = append(liveArrivals, r.arrs...)
				liveVehicles = append(liveVehicles, r.vehs...)
			}
		}
	}

	// Schedule-twin interpolation across catalog (bounded to maxLedgerVehicles)
	var interpVehicles []VehicleTwinPayload
	var interpArrivals []StopArrivalPayload
	if cat != nil {
		interpVehicles, interpArrivals = cat.InterpolateCatalog(MadridNow(), nil, stopTargets)
	}

	// Merge live + interpolated vehicles, keeping priority/watched lines first
	// then a rotating slice of city-wide vehicles capped at maxLedgerVehicles.
	selectedVehicles := p.selectBoundedVehicles(liveVehicles, interpVehicles, lineFilter)
	nowObs := time.Now().UTC()
	statsEmitted := 0
	for _, v := range selectedVehicles {
		bearing := v.BearingDeg
		if bearing < 0 {
			bearing = 0
		} else if bearing > 360 {
			bearing = 360
		}
		speed := v.SpeedKMH
		if speed < 0 {
			speed = 0
		}
		etaNext := v.ETANextStopSec
		if etaNext < 0 {
			etaNext = 0
		}
		vehSig := fmt.Sprintf("%s|%.5f|%.5f|%.1f|%s|%s|%s|%d",
			v.LineID, v.Latitude, v.Longitude, speed, v.DwellState, v.CurrentStopID, v.NextStopID, etaNext)
		if p.shouldEmitVehicle(v.VehicleID, vehSig, nowObs) {
			out = append(out, sdk.Message{
				Type: "RawBusTelemetry",
				Payload: map[string]any{
					"$producer":         v.VehicleID,
					"$when":             v.UpdatedAt,
					"$id":               "rawbus:" + v.VehicleID + ":" + v.UpdatedAt,
					"$where":            map[string]any{"lat": v.Latitude, "lon": v.Longitude, "alt": 0.0},
					"vehicle_id":        v.VehicleID,
					"line_id":           v.LineID,
					"line_label":        v.LineLabel,
					"direction":         strconv.Itoa(v.Direction),
					"headsign":          v.Headsign,
					"latitude":          v.Latitude,
					"longitude":         v.Longitude,
					"bearing_deg":       bearing,
					"speed_kmh":         speed,
					"dwell_state":       v.DwellState,
					"current_stop_id":   v.CurrentStopID,
					"current_stop_name": v.CurrentStopName,
					"next_stop_id":      v.NextStopID,
					"next_stop_name":    v.NextStopName,
					"eta_next_stop_sec": etaNext,
					"telemetry_source":  v.TelemetrySource,
					"updated_at":        v.UpdatedAt,
				},
			})
		}
		if p.tracker != nil {
			totalStops := 0
			if cat != nil {
				if ri, ok := cat.routeByID[v.LineID]; ok {
					totalStops = ri.StopsCount
				} else if ri, ok := cat.routeByID[v.LineLabel]; ok {
					totalStops = ri.StopsCount
				}
			}
			if kpiPayload, changed := p.tracker.Observe(v, nowObs, totalStops); changed && statsEmitted < 25 {
				out = append(out, sdk.Message{
					Type:    "BusVehicleTripStats",
					Payload: kpiPayload,
				})
				statsEmitted++
			}
		}
	}
	if p.tracker != nil {
		_ = p.tracker.SaveIfDirty(p.artifactsDir)
	}

	// Merge live + interpolated stop arrivals partitioned by stop_id:line_id
	mergedArrivals := make(map[string]StopArrivalPayload, len(interpArrivals)+len(liveArrivals))
	for _, a := range interpArrivals {
		mergedArrivals[a.StopID+":"+a.LineID] = a
	}
	for _, a := range liveArrivals {
		mergedArrivals[a.StopID+":"+a.LineID] = a
	}
	for _, a := range mergedArrivals {
		estSec := a.EstimateArriveSec
		if estSec < 0 {
			estSec = 0
		}
		distM := a.DistanceBusM
		if distM < 0 {
			distM = 0
		}
		arrKey := a.StopID + ":" + a.LineID
		arrSig := fmt.Sprintf("%s|%d|%d|%s|%t", a.VehicleID, estSec, distM, a.TelemetrySource, a.IsSentinel)
		if !p.shouldEmitArrival(arrKey, arrSig, nowObs) {
			continue
		}
		out = append(out, sdk.Message{
			Type: "RawStopArrival",
			Payload: map[string]any{
				"$producer":           arrKey,
				"$when":               a.UpdatedAt,
				"$id":                 "rawarr:" + arrKey + ":" + a.UpdatedAt,
				"stop_id":             a.StopID,
				"stop_name":           a.StopName,
				"line_id":             a.LineID,
				"line_label":          a.LineLabel,
				"destination":         a.Destination,
				"estimate_arrive_sec": estSec,
				"distance_bus_m":      distM,
				"vehicle_id":          a.VehicleID,
				"telemetry_source":    a.TelemetrySource,
				"is_sentinel":         a.IsSentinel,
				"updated_at":          a.UpdatedAt,
			},
		})
		if estSec >= 2400 && strings.TrimSpace(a.LineID) != "" && strings.TrimSpace(a.StopID) != "" {
			delayKey := a.LineID + ":" + a.StopID + ":DELAY"
			severity := "WARNING"
			if estSec >= 3600 {
				severity = "CRITICAL"
			}
			if p.shouldEmitDelayAlert(delayKey, severity, nowObs) {
				lineLabel := strings.TrimSpace(a.LineLabel)
				if lineLabel == "" {
					lineLabel = a.LineID
				}
				stopLabel := strings.TrimSpace(a.StopName)
				if stopLabel == "" {
					stopLabel = "Stop " + a.StopID
				}
				createdAt := strings.TrimSpace(a.UpdatedAt)
				if createdAt == "" {
					createdAt = nowObs.Format(time.RFC3339)
				}
				out = append(out, sdk.Message{
					Type: "TransitAlertEvent",
					Payload: map[string]any{
						"$producer":       delayKey,
						"$when":           createdAt,
						"$id":             "delay:" + a.LineID + ":" + a.StopID + ":" + createdAt,
						"alert_id":        "delay-" + a.LineID + "-" + a.StopID + "-" + createdAt,
						"line_id":         a.LineID,
						"stop_id":         a.StopID,
						"severity":        severity,
						"alert_type":      "DELAY",
						"title":           fmt.Sprintf("EMT Line %s Severe Delay at Stop %s", lineLabel, a.StopID),
						"description":     fmt.Sprintf("Estimated arrival at %s is %d min (%ds) via %s.", stopLabel, estSec/60, estSec, a.TelemetrySource),
						"notify_whatsapp": false,
						"created_at":      createdAt,
					},
				})
			}
		}
	}

	// Collect parallel keyless GTFS-RT servicealerts/proto result with a bounded 1500ms wait
	// (or immediate exit on shutdown cancellation).
	var ar alertsResult
	timer := time.NewTimer(1500 * time.Millisecond)
	select {
	case <-tickCtx.Done():
		timer.Stop()
		return out, nil
	case ar = <-alertsCh:
		timer.Stop()
	case <-timer.C:
		p.alertMu.Lock()
		cached := append([]ServiceAlert(nil), p.cachedAlerts...)
		p.alertMu.Unlock()
		if len(cached) > 0 {
			ar = alertsResult{alerts: cached}
		} else {
			ar = alertsResult{err: fmt.Errorf("servicealerts fetch exceeded 1500ms tick budget (continuing in background)")}
		}
	}
	if ar.err != nil {
		if ctx != nil && ctx.Logger() != nil {
			ctx.Logger().Printf("[bindu-madridbus-plugin] servicealerts fetch failed: %v", ar.err)
		}
	} else {
		nowUTC := time.Now().UTC()
		nowISO := nowUTC.Format(time.RFC3339)
		for _, sa := range ar.alerts {
			pl := ServiceAlertToPayload(sa, nowISO)
			key := fmt.Sprintf("%v:%v:%v", pl["line_id"], pl["stop_id"], pl["alert_type"])
			sig := fmt.Sprintf("%v|%v|%v", pl["severity"], pl["title"], pl["description"])
			if !p.shouldEmitAlert(key, sig, nowUTC) {
				continue
			}
			pl["$producer"] = key
			pl["$when"] = nowISO
			pl["$id"] = "alert:" + key + ":" + nowISO
			out = append(out, sdk.Message{
				Type:    "TransitAlertEvent",
				Payload: pl,
			})
		}
	}

	for _, m := range out {
		if m.Type == "RawBusTelemetry" || m.Type == "RawStopArrival" {
			p.recordSignalFlow(m.Type, 1)
		}
	}
	if sumMsg, ok := p.flushSignalFlowIfDue(time.Now().UTC(), 60*time.Second); ok {
		out = append(out, sumMsg)
	}

	return out, nil
}

func (p *MadridBusPlugin) recordSignalFlow(msgType string, delta int) {
	if msgType == "" || delta <= 0 {
		return
	}
	p.sigMu.Lock()
	if p.sigCounts == nil {
		p.sigCounts = make(map[string]int)
	}
	p.sigCounts[msgType] += delta
	p.sigMu.Unlock()
}

func (p *MadridBusPlugin) flushSignalFlowIfDue(now time.Time, interval time.Duration) (sdk.Message, bool) {
	p.sigMu.Lock()
	defer p.sigMu.Unlock()
	if p.sigLastFlush.IsZero() {
		p.sigLastFlush = now
		return sdk.Message{}, false
	}
	elapsed := now.Sub(p.sigLastFlush)
	if elapsed < interval || len(p.sigCounts) == 0 {
		return sdk.Message{}, false
	}
	countsCopy := make(map[string]int, len(p.sigCounts))
	total := 0
	for k, v := range p.sigCounts {
		if v > 0 {
			countsCopy[k] = v
			total += v
		}
	}
	p.sigCounts = make(map[string]int)
	p.sigLastFlush = now
	if total == 0 {
		return sdk.Message{}, false
	}
	rawCounts, err := json.Marshal(countsCopy)
	if err != nil {
		return sdk.Message{}, false
	}
	nowISO := now.UTC().Format(time.RFC3339)
	return sdk.Message{
		Type: "SignalFlowSummary",
		Payload: map[string]any{
			"$producer":       "bindu-madridbus-plugin",
			"$group":          "mesh",
			"$when":           nowISO,
			"producer_plugin": "bindu-madridbus-plugin",
			"counts_json":     string(rawCounts),
			"window_sec":      int(elapsed.Seconds()),
			"recorded_at":     nowISO,
		},
	}, true
}

func (p *MadridBusPlugin) selectBoundedVehicles(
	live []VehicleTwinPayload,
	interp []VehicleTwinPayload,
	priorityLines map[string]bool,
) []VehicleTwinPayload {
	byID := make(map[string]VehicleTwinPayload, len(live)+len(interp))
	for _, v := range interp {
		byID[v.VehicleID] = v
	}
	for _, v := range live {
		byID[v.VehicleID] = v
	}

	var priority []VehicleTwinPayload
	var rest []VehicleTwinPayload
	for _, v := range byID {
		isPri := v.TelemetrySource == "LIVE_EMT_API" ||
			priorityLines[strings.ToUpper(v.LineID)] ||
			priorityLines[strings.ToUpper(v.LineLabel)]
		if isPri {
			priority = append(priority, v)
		} else {
			rest = append(rest, v)
		}
	}

	capLimit := p.maxLedgerVehicles
	if capLimit <= 0 {
		capLimit = DefaultMaxLedgerVehicles
	}

	if len(priority) >= capLimit {
		return priority[:capLimit]
	}

	rem := capLimit - len(priority)
	if len(rest) <= rem {
		return append(priority, rest...)
	}

	offset := int(p.rotateOffset.Add(int64(rem)) - int64(rem))
	if len(rest) > 0 {
		offset = offset % len(rest)
		if offset < 0 {
			offset += len(rest)
		}
	}

	out := make([]VehicleTwinPayload, 0, capLimit)
	out = append(out, priority...)
	for i := 0; i < rem; i++ {
		out = append(out, rest[(offset+i)%len(rest)])
	}
	return out
}

func shouldEmitCached(mu *sync.Mutex, cache *map[string]alertDigest, key, sig string, now time.Time, cooldown, pruneAge time.Duration, maxEntries int) bool {
	mu.Lock()
	defer mu.Unlock()
	if *cache == nil {
		*cache = make(map[string]alertDigest)
	}
	prev, ok := (*cache)[key]
	if ok && prev.sig == sig && now.Sub(prev.sentAt) < cooldown {
		return false
	}
	(*cache)[key] = alertDigest{sig: sig, sentAt: now}
	if len(*cache) > maxEntries {
		for k, v := range *cache {
			if now.Sub(v.sentAt) > pruneAge {
				delete(*cache, k)
			}
		}
	}
	return true
}

func (p *MadridBusPlugin) shouldEmitAlert(key, sig string, now time.Time) bool {
	return shouldEmitCached(&p.alertMu, &p.alertLastSent, key, sig, now, 15*time.Minute, 30*time.Minute, 2000)
}

func (p *MadridBusPlugin) shouldEmitDelayAlert(key, severity string, now time.Time) bool {
	return shouldEmitCached(&p.alertMu, &p.alertLastSent, key, severity, now, 30*time.Minute, 60*time.Minute, 2000)
}

func (p *MadridBusPlugin) shouldEmitVehicle(key, sig string, now time.Time) bool {
	return shouldEmitCached(&p.emitMu, &p.vehLastSent, key, sig, now, 60*time.Second, 5*time.Minute, 5000)
}

func (p *MadridBusPlugin) shouldEmitArrival(key, sig string, now time.Time) bool {
	return shouldEmitCached(&p.emitMu, &p.arrLastSent, key, sig, now, 60*time.Second, 5*time.Minute, 5000)
}

func (p *MadridBusPlugin) registerFocusedStops(stopIDsCSV string, now time.Time) {
	p.focusMu.Lock()
	defer p.focusMu.Unlock()
	if p.focusedStops == nil {
		p.focusedStops = make(map[string]time.Time)
	}
	expiry := now.Add(5 * time.Minute)
	for s := range parseCSVSetRaw(stopIDsCSV) {
		p.focusedStops[s] = expiry
	}
	// Prune expired entries
	for s, exp := range p.focusedStops {
		if now.After(exp) {
			delete(p.focusedStops, s)
		}
	}
}

func (p *MadridBusPlugin) activeFocusedStops(now time.Time, maxStops int) []string {
	p.focusMu.Lock()
	defer p.focusMu.Unlock()
	var active []string
	for s, exp := range p.focusedStops {
		if now.After(exp) {
			delete(p.focusedStops, s)
			continue
		}
		active = append(active, s)
		if maxStops > 0 && len(active) >= maxStops {
			break
		}
	}
	return active
}

func parseCSVSetUpper(csv string) map[string]bool {
	out := make(map[string]bool)
	for _, part := range strings.Split(csv, ",") {
		if t := strings.ToUpper(strings.TrimSpace(part)); t != "" {
			out[t] = true
		}
	}
	return out
}

func parseCSVSetRaw(csv string) map[string]bool {
	out := make(map[string]bool)
	for _, part := range strings.Split(csv, ",") {
		if t := strings.TrimSpace(part); t != "" {
			out[t] = true
		}
	}
	return out
}

func main() {
	plugin := NewMadridBusPlugin()
	if err := sdk.Run(plugin); err != nil {
		log.Fatalf("bindu-madridbus-plugin runtime failed: %v", err)
	}
}
