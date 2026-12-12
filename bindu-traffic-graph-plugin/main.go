package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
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
	MaxSnapshotSensors     = 250
	MaxCorridorDeltaEdges  = 500
	MaxDelayPredictions    = 80
)

type TrafficGraphPlugin struct {
	graphPath    string
	pmURL        string
	incidentsURL string
	httpClient   *http.Client

	tickInFlight atomic.Bool

	mu           sync.RWMutex
	engine       *TrafficEngine
	prevCarga    map[string]float64
	prevIncident map[string]bool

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
	lifeCtx, lifeCancel := context.WithCancel(context.Background())
	return &TrafficGraphPlugin{
		graphPath:    graphPath,
		pmURL:        pmURL,
		incidentsURL: incURL,
		httpClient:   &http.Client{Timeout: 15 * time.Second},
		prevCarga:    make(map[string]float64),
		prevIncident: make(map[string]bool),
		lifeCtx:      lifeCtx,
		lifeCancel:   lifeCancel,
	}
}

func (p *TrafficGraphPlugin) Handshake() sdk.HandshakeInfo {
	return sdk.HandshakeInfo{
		Inputs: []string{
			"TrafficPollTrigger",
		},
		Outputs: []string{
			"TrafficSensorSnapshot",
			"CorridorTrafficState",
			"BusDelayPrediction",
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
		for _, m := range msgs {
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
		}
	}()
	return nil, nil
}

func (p *TrafficGraphPlugin) OnEvent(ctx *sdk.Context, event sdk.Event) ([]sdk.Message, error) {
	if event.MessageType != "TrafficPollTrigger" {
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
	return p.runTrafficCycle(tickCtx, ctx)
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

	now := time.Now().UTC()
	p.mu.Lock()
	res := eng.EvaluateCycle(readings, incidents, p.prevCarga, p.prevIncident, now)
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
		bnJSON, _ := json.Marshal(pr.BottleneckEdges)
		out = append(out, sdk.Message{
			Type: "BusDelayPrediction",
			Payload: map[string]any{
				"$group":                "madrid-transit",
				"$producer":             pr.BusID,
				"$when":                 now.Format(time.RFC3339),
				"$where":                map[string]any{"locagram": fmt.Sprintf("/es/madrid/line/%s", pr.LineLabel)},
				"line_id":               pr.LineID,
				"line_label":            pr.LineLabel,
				"direction":             pr.Direction,
				"bus_id":                pr.BusID,
				"current_edge_id":       pr.CurrentEdgeID,
				"target_stop_id":        pr.TargetStopID,
				"target_stop_name":      pr.TargetStopName,
				"scheduled_eta_sec":     pr.ScheduledETASec,
				"predicted_eta_sec":     pr.PredictedETASec,
				"predicted_delay_sec":   pr.PredictedDelaySec,
				"bottleneck_edges":      string(bnJSON),
				"affected_by_incident":  pr.AffectedByIncident,
				"bus_lane_coverage_pct": pr.BusLaneCoveragePct,
			},
		})
	}

	return out, nil
}

func main() {
	plugin := NewTrafficGraphPlugin()
	if err := sdk.Run(plugin); err != nil {
		log.Fatalf("bindu-traffic-graph-plugin failed: %v", err)
	}
}
