package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bindunet/sdk"
)

func TestParsePMXMLNormalizationAndEPSG25830(t *testing.T) {
	pmXML := "\xef\xbb\xbf" + `<pms>
  <fecha_hora>12/12/2026 12:35:00</fecha_hora>
  <pm>
    <idelem>4321</idelem>
    <intensidad>1420</intensidad>
    <ocupacion>34</ocupacion>
    <carga>72</carga>
    <nivelServicio>2</nivelServicio>
    <velocidad>31,5</velocidad>
    <error>N</error>
    <st_x>440282,10</st_x>
    <st_y>4474350,20</st_y>
  </pm>
  <pm>
    <idelem>9999</idelem>
    <error>S</error>
    <st_x>440282,10</st_x>
    <st_y>4474350,20</st_y>
  </pm>
</pms>`

	readings, err := ParsePMXML([]byte(pmXML))
	if err != nil {
		t.Fatalf("ParsePMXML: %v", err)
	}
	if len(readings) != 1 {
		t.Fatalf("expected 1 valid reading (skipping error=S), got %d", len(readings))
	}
	r := readings[0]
	if r.Idelem != "4321" || r.Carga != 72 || r.NivelServicio != 2 {
		t.Fatalf("unexpected reading fields: %+v", r)
	}
	if r.VelocidadKMH == nil || math.Abs(*r.VelocidadKMH-31.5) > 0.01 {
		t.Fatalf("expected velocidad 31.5, got %v", r.VelocidadKMH)
	}
	if math.Abs(r.Lat-40.417) > 0.02 || math.Abs(r.Lon-(-3.704)) > 0.02 {
		t.Fatalf("unexpected WGS84 coords: lat=%.6f lon=%.6f", r.Lat, r.Lon)
	}
}

func TestMatrixIDWAndBPRCalculation(t *testing.T) {
	art := TrafficGraphArtifact{
		Edges: []DirectedEdge{
			{
				EdgeID:     "e1",
				FromNode:   1,
				ToNode:     2,
				Coords:     [][2]float64{{-3.704, 40.416}, {-3.704, 40.417}},
				LengthM:    100,
				T0Sec:      10.0,
				HasBusLane: true,
			},
			{
				EdgeID:     "e2",
				FromNode:   2,
				ToNode:     3,
				Coords:     [][2]float64{{-3.704, 40.417}, {-3.704, 40.418}},
				LengthM:    100,
				T0Sec:      10.0,
				HasBusLane: false,
			},
		},
		Sensors: []SnappedSensor{
			{Idelem: "4321", EdgeID: "e2", Lat: 40.4175, Lon: -3.704},
		},
		Routes: []RouteSequence{
			{
				LineID:      "27",
				LineLabel:   "27",
				DirectionID: 0,
				EdgeIDs:     []string{"e1", "e2"},
				Stops: []RouteStopRef{
					{StopID: "S1", StopName: "Start", EdgeID: "e1", ScheduledSec: 0},
					{StopID: "S2", StopName: "End", EdgeID: "e2", ScheduledSec: 20},
				},
			},
		},
		Weights: []SparseWeight{
			{EdgeIdx: 0, SensorIdx: 0, Weight: 1.0},
			{EdgeIdx: 1, SensorIdx: 0, Weight: 1.0},
		},
	}

	eng := NewTrafficEngine(art)
	prevC := make(map[string]float64)
	prevI := make(map[string]bool)
	res := eng.EvaluateCycle([]SensorReading{{Idelem: "4321", Carga: 80}}, nil, prevC, prevI, time.Now().UTC())

	if len(res.AllEdges) != 2 {
		t.Fatalf("expected 2 edge states, got %d", len(res.AllEdges))
	}
	// e1 has bus lane (gamma=0.35), e2 does not (gamma=1.0) -> e2 delay must be larger
	if res.AllEdges[0].TEstSec >= res.AllEdges[1].TEstSec {
		t.Fatalf("expected bus lane edge e1 (%v) faster than shared edge e2 (%v)",
			res.AllEdges[0].TEstSec, res.AllEdges[1].TEstSec)
	}
	if len(res.Predictions) != 1 || res.Predictions[0].PredictedDelaySec <= 0 {
		t.Fatalf("expected positive delay prediction, got %+v", res.Predictions)
	}
	if math.Abs(res.Predictions[0].BusLaneCoveragePct-0.5) > 0.01 {
		t.Fatalf("expected 0.5 bus lane coverage, got %v", res.Predictions[0].BusLaneCoveragePct)
	}

	// Second cycle with unchanged carga -> 0 delta edges
	res2 := eng.EvaluateCycle([]SensorReading{{Idelem: "4321", Carga: 80}}, nil, prevC, prevI, time.Now().UTC())
	if len(res2.DeltaEdges) != 0 {
		t.Fatalf("expected 0 delta edges on unchanged cycle, got %d", len(res2.DeltaEdges))
	}
}

func TestOnEventTrafficPollTrigger(t *testing.T) {
	art := TrafficGraphArtifact{
		Edges: []DirectedEdge{
			{EdgeID: "e1", FromNode: 1, ToNode: 2, Coords: [][2]float64{{-3.704, 40.416}, {-3.704, 40.417}}, LengthM: 120, T0Sec: 12.0},
		},
		Sensors: []SnappedSensor{
			{Idelem: "4321", EdgeID: "e1", Lat: 40.4165, Lon: -3.704},
		},
		Routes: []RouteSequence{
			{
				LineID: "27", LineLabel: "27", DirectionID: 0, EdgeIDs: []string{"e1"},
				Stops: []RouteStopRef{{StopID: "S1", StopName: "A"}, {StopID: "S2", StopName: "B", ScheduledSec: 12}},
			},
		},
		Weights: []SparseWeight{{EdgeIdx: 0, SensorIdx: 0, Weight: 1.0}},
	}
	tmpDir := t.TempDir()
	graphFile := filepath.Join(tmpDir, "graph.json")
	raw, _ := json.Marshal(art)
	if err := os.WriteFile(graphFile, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<pms><pm><idelem>4321</idelem><carga>90</carga><intensidad>1800</intensidad><ocupacion>60</ocupacion><nivelServicio>3</nivelServicio><st_x>440282,1</st_x><st_y>4474350,2</st_y></pm></pms>`))
	}))
	defer srv.Close()

	p := NewTrafficGraphPlugin()
	p.graphPath = graphFile
	p.mlModelPath = filepath.Join(filepath.Dir(graphFile), "delay_ml_model.json")
	p.pmURL = srv.URL
	p.incidentsURL = ""
	p.dgtIncidentsURL = ""

	msgs, err := p.OnEvent(nil, sdk.Event{MessageType: "TrafficPollTrigger"})
	if err != nil {
		t.Fatalf("OnEvent: %v", err)
	}
	if len(msgs) != 5 {
		t.Fatalf("expected 5 messages (Snapshot, CorridorTrafficState, BusDelayPrediction, MLModelMetrics, SignalFlowSummary), got %d", len(msgs))
	}
	if msgs[0].Type != "TrafficSensorSnapshot" || msgs[1].Type != "CorridorTrafficState" || msgs[2].Type != "BusDelayPrediction" || msgs[3].Type != "MLModelMetrics" || msgs[4].Type != "SignalFlowSummary" {
		t.Fatalf("unexpected message types: %s, %s, %s, %s, %s", msgs[0].Type, msgs[1].Type, msgs[2].Type, msgs[3].Type, msgs[4].Type)
	}
	_ = p.Shutdown(nil)
	_ = context.Background()
}

func TestTransitAlertFusionAndMLPrediction(t *testing.T) {
	art := TrafficGraphArtifact{
		Edges: []DirectedEdge{
			{EdgeID: "e1", FromNode: 1, ToNode: 2, Coords: [][2]float64{{-3.704, 40.416}, {-3.704, 40.417}}, LengthM: 250, T0Sec: 300.0, HasBusLane: false},
			{EdgeID: "e2", FromNode: 10, ToNode: 11, Coords: [][2]float64{{-3.705, 40.4165}, {-3.705, 40.4175}}, LengthM: 250, T0Sec: 300.0, HasBusLane: false},
		},
		Sensors: []SnappedSensor{
			{Idelem: "4321", EdgeID: "e1", Lat: 40.4165, Lon: -3.704},
			{Idelem: "4322", EdgeID: "e2", Lat: 40.4170, Lon: -3.705},
		},
		Routes: []RouteSequence{
			{
				LineID: "027", LineLabel: "27", DirectionID: 0, EdgeIDs: []string{"e1"},
				Stops: []RouteStopRef{
					{StopID: "S1", StopName: "Gran Via - Callao", Lat: 40.4165, Lon: -3.704},
					{StopID: "S2", StopName: "Plaza de Colon", Lat: 40.417, Lon: -3.704, ScheduledSec: 300},
				},
			},
		},
		Weights: []SparseWeight{
			{EdgeIdx: 0, SensorIdx: 0, Weight: 1.0},
			{EdgeIdx: 1, SensorIdx: 1, Weight: 1.0},
		},
	}

	tmpDir := t.TempDir()
	graphFile := filepath.Join(tmpDir, "graph.json")
	raw, _ := json.Marshal(art)
	if err := os.WriteFile(graphFile, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	obsFile := filepath.Join(tmpDir, "obs.jsonl")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<pms>
			<pm><idelem>4321</idelem><carga>75</carga><st_x>440282,1</st_x><st_y>4474350,2</st_y></pm>
			<pm><idelem>4322</idelem><carga>82</carga><st_x>440282,1</st_x><st_y>4474350,2</st_y></pm>
		</pms>`))
	}))
	defer srv.Close()

	p := NewTrafficGraphPlugin()
	p.graphPath = graphFile
	p.pmURL = srv.URL
	p.incidentsURL = ""
	p.dgtIncidentsURL = ""
	p.mlModelPath = filepath.Join(tmpDir, "delay_ml_model.json")
	p.obsLogger = NewMLObservationLogger(obsFile)

	// Baseline without EMT alert
	msgsBase, err := p.OnEvent(nil, sdk.Event{MessageType: "TrafficPollTrigger"})
	if err != nil {
		t.Fatalf("baseline OnEvent: %v", err)
	}
	var basePred map[string]any
	for _, m := range msgsBase {
		if m.Type == "BusDelayPrediction" {
			basePred = m.Payload
			break
		}
	}
	if basePred == nil {
		t.Fatalf("expected BusDelayPrediction in baseline OnEvent")
	}
	baseDelay := basePred["predicted_delay_sec"].(int)

	// Verify TrafficPollTrigger emitted MLModelMetrics on initial bootstrap
	var foundMetrics bool
	for _, m := range msgsBase {
		if m.Type == "MLModelMetrics" {
			foundMetrics = true
			if fc, _ := m.Payload["feature_count"].(int); fc != NumDelayFeatures {
				t.Fatalf("expected MLModelMetrics feature_count=%d, got %v", NumDelayFeatures, m.Payload["feature_count"])
			}
			if en, _ := m.Payload["dwell_feature_enabled"].(bool); !en {
				t.Fatalf("expected dwell_feature_enabled=true")
			}
		}
	}
	if !foundMetrics {
		t.Fatalf("expected MLModelMetrics message on initial bootstrap")
	}

	// Inject active Manifestacion TransitAlertEvent affecting Gran Via & Line 27
	_, err = p.OnEvent(nil, sdk.Event{
		MessageType: "TransitAlertEvent",
		Payload: map[string]any{
			"alert_id":    "emt-test-manif-27",
			"line_id":     "027",
			"alert_type":  "DEVIATION",
			"severity":    "WARNING",
			"title":       "Manifestación en Gran Vía y plaza Colón. Afectadas 12 líneas de EMT.",
			"description": "Las líneas 1, 2, 27, 44 tendrán retenciones y desvíos en Gran Vía por manifestación.",
		},
	})
	if err != nil {
		t.Fatalf("TransitAlertEvent OnEvent: %v", err)
	}

	msgsAlert, err := p.OnEvent(nil, sdk.Event{MessageType: "TrafficPollTrigger"})
	if err != nil {
		t.Fatalf("alert OnEvent: %v", err)
	}
	var alertPred map[string]any
	for _, m := range msgsAlert {
		if m.Type == "BusDelayPrediction" {
			alertPred = m.Payload
			break
		}
	}
	if alertPred == nil {
		t.Fatalf("expected BusDelayPrediction in alert OnEvent")
	}
	alertDelay := alertPred["predicted_delay_sec"].(int)
	if alertDelay <= baseDelay {
		t.Fatalf("expected ML delay with active manifestacion (%d) > baseline (%d)", alertDelay, baseDelay)
	}
	if alertPred["alert_category"] != "manifestacion" {
		t.Fatalf("expected alert_category=manifestacion, got %v", alertPred["alert_category"])
	}
	if alertPred["prediction_explanation"] == "" {
		t.Fatalf("expected non-empty prediction_explanation")
	}

	// Simulate GTFS_SCHEDULE_TWIN arrival (must be ignored for ML training)
	t0 := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	_, err = p.OnEvent(nil, sdk.Event{
		MessageType: "BusStopArrival",
		Payload: map[string]any{
			"line_id":             "027",
			"stop_id":             "S1",
			"vehicle_id":          "gtfs-trip-1",
			"telemetry_source":    "GTFS_SCHEDULE_TWIN",
			"estimate_arrive_sec": 10,
			"updated_at":          t0.Format(time.RFC3339),
		},
	})
	if err != nil {
		t.Fatalf("BusStopArrival GTFS S1: %v", err)
	}
	_, err = p.OnEvent(nil, sdk.Event{
		MessageType: "BusStopArrival",
		Payload: map[string]any{
			"line_id":             "027",
			"stop_id":             "S2",
			"vehicle_id":          "gtfs-trip-1",
			"telemetry_source":    "GTFS_SCHEDULE_TWIN",
			"estimate_arrive_sec": 10,
			"updated_at":          t0.Add(420 * time.Second).Format(time.RFC3339),
		},
	})
	if err != nil {
		t.Fatalf("BusStopArrival GTFS S2: %v", err)
	}
	if _, err := os.Stat(obsFile); err == nil {
		t.Fatalf("expected GTFS_SCHEDULE_TWIN arrivals not to be logged to ml_observations.jsonl")
	}

	// Simulate LIVE_EMT_API stop-to-stop arrival observation (S1 -> S2: sched=300s, actual=420s => obsDelay=120s)
	_, err = p.OnEvent(nil, sdk.Event{
		MessageType: "BusStopArrival",
		Payload: map[string]any{
			"line_id":             "027",
			"stop_id":             "S1",
			"vehicle_id":          "emt-live-27-100",
			"telemetry_source":    "LIVE_EMT_API",
			"estimate_arrive_sec": 15,
			"updated_at":          t0.Format(time.RFC3339),
		},
	})
	if err != nil {
		t.Fatalf("BusStopArrival S1: %v", err)
	}
	_, err = p.OnEvent(nil, sdk.Event{
		MessageType: "BusStopArrival",
		Payload: map[string]any{
			"line_id":             "027",
			"stop_id":             "S2",
			"vehicle_id":          "emt-live-27-100",
			"telemetry_source":    "LIVE_EMT_API",
			"estimate_arrive_sec": 15,
			"updated_at":          t0.Add(420 * time.Second).Format(time.RFC3339),
		},
	})
	if err != nil {
		t.Fatalf("BusStopArrival S2: %v", err)
	}
	obsRaw, err := os.ReadFile(obsFile)
	if err != nil || len(obsRaw) == 0 {
		t.Fatalf("expected ml_observations.jsonl to be written, err=%v", err)
	}
	var rec MLObservationRecord
	if err := json.Unmarshal(bytes.TrimSpace(obsRaw), &rec); err != nil {
		t.Fatalf("unmarshal observation: %v", err)
	}
	if rec.ObservedDelaySec != 120 {
		t.Fatalf("expected stop-to-stop observed_delay_sec=120, got %d", rec.ObservedDelaySec)
	}
	_ = p.Shutdown(nil)
}

func TestPureGoAutoRetrainOnObservationGrowth(t *testing.T) {
	tmp := t.TempDir()
	obsFile := filepath.Join(tmp, "ml_observations.jsonl")
	modelFile := filepath.Join(tmp, "delay_ml_model.json")

	// 1. Bootstrap pure-Go model with 0 observations
	m0, err := TrainAndSaveDelayMLModel(obsFile, modelFile, time.Now().UTC())
	if err != nil {
		t.Fatalf("bootstrap TrainAndSaveDelayMLModel: %v", err)
	}
	if m0.NumRealSamples != 0 || len(m0.Trees) != DefaultTrainEstimators {
		t.Fatalf("unexpected bootstrap model: real=%d trees=%d", m0.NumRealSamples, len(m0.Trees))
	}

	// 2. Configure plugin with low growth threshold for fast unit testing
	p := NewTrafficGraphPlugin()
	p.mlModelPath = modelFile
	p.obsLogger = NewMLObservationLogger(obsFile)
	p.retrainMinObs = 25
	p.retrainGrowthStep = 25
	p.retrainCooldown = 0
	p.mu.Lock()
	p.mlModel = m0
	p.engine = &TrafficEngine{
		Artifact: TrafficGraphArtifact{
			Routes: []RouteSequence{
				{
					LineID:    "027",
					LineLabel: "27",
					Stops: []RouteStopRef{
						{StopID: "S1", ScheduledSec: 0},
						{StopID: "S2", ScheduledSec: 300},
					},
				},
			},
		},
	}
	baseTS := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	p.latestPredByLine["27"] = cachedLinePred{
		UpdatedAt: baseTS,
		Item: BusDelayPredictionItem{
			LineID:          "027",
			ScheduledETASec: 300,
			BPRDelaySec:     60,
			Features: DelayMLFeatures{
				BPRDelaySec:    60,
				RouteT0Sec:     900,
				MeanCarga:      65.0,
				HasEMTAlert:    1,
				EMTAlertImpact: 0.85,
			},
		},
	}
	p.mu.Unlock()

	// 3. Emit 25 stop-to-stop BusStopArrival pairs via Bindu OnEvent to trigger observation-growth retraining
	for i := 0; i < 25; i++ {
		vehID := fmt.Sprintf("emt-live-27-%d", i)
		tStart := baseTS.Add(time.Duration(i) * 20 * time.Second)
		tEnd := tStart.Add(time.Duration(390+(i%5)*30) * time.Second)
		_, err := p.OnEvent(nil, sdk.Event{
			MessageType: "BusStopArrival",
			Payload: map[string]any{
				"line_id":             "027",
				"stop_id":             "S1",
				"vehicle_id":          vehID,
				"telemetry_source":    "LIVE_EMT_API",
				"estimate_arrive_sec": 10,
				"updated_at":          tStart.Format(time.RFC3339),
			},
		})
		if err != nil {
			t.Fatalf("BusStopArrival S1 %d: %v", i, err)
		}
		_, err = p.OnEvent(nil, sdk.Event{
			MessageType: "BusStopArrival",
			Payload: map[string]any{
				"line_id":             "027",
				"stop_id":             "S2",
				"vehicle_id":          vehID,
				"telemetry_source":    "LIVE_EMT_API",
				"estimate_arrive_sec": 10,
				"updated_at":          tEnd.Format(time.RFC3339),
			},
		})
		if err != nil {
			t.Fatalf("BusStopArrival S2 %d: %v", i, err)
		}
	}

	// Wait for background retrain goroutine to finish
	p.bgWG.Wait()

	p.mu.RLock()
	m1 := p.mlModel
	p.mu.RUnlock()
	if m1 == nil || m1.NumRealSamples < 25 {
		t.Fatalf("expected auto-retrained model with >=25 real samples, got %+v", m1)
	}
	if m1.TrainedAt == "" || len(m1.Trees) != DefaultTrainEstimators {
		t.Fatalf("unexpected retrained model metadata: %+v", m1)
	}
	_ = p.Shutdown(nil)
}

func TestDwellTimeCacheAndLegacy17FeatureMigration(t *testing.T) {
	tmpDir := t.TempDir()
	statsPath := filepath.Join(tmpDir, "vehicle_daily_stats.json")
	statsJSON := `{
		"vehicles": {
			"bus-1": {"line_id": "027", "line_label": "27", "current_route_stops_done": 5, "current_route_avg_dwell_sec": 42.0, "day_stops_total": 20, "day_avg_dwell_sec": 35.0},
			"bus-2": {"line_id": "027", "line_label": "27", "current_route_stops_done": 3, "current_route_avg_dwell_sec": 58.0, "day_stops_total": 10, "day_avg_dwell_sec": 45.0}
		}
	}`
	if err := os.WriteFile(statsPath, []byte(statsJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	cache := NewDwellStatsCache(statsPath)
	cache.MaybeReload(time.Now().UTC())
	rAvg, dAvg, ok := cache.Lookup("27", "27")
	if !ok || math.Abs(rAvg-50.0) > 0.1 || math.Abs(dAvg-40.0) > 0.1 {
		t.Fatalf("unexpected dwell lookup for line 27: route=%.1f day=%.1f ok=%v", rAvg, dAvg, ok)
	}
	rDef, dDef, okDef := cache.Lookup("999", "999")
	if okDef || rDef != DefaultDwellSec || dDef != DefaultDwellSec {
		t.Fatalf("expected fallback %.1fs for unknown line, got %.1f/%.1f ok=%v", DefaultDwellSec, rDef, dDef, okDef)
	}

	// Write a legacy 17-feature delay_ml_model.json and verify automatic atomic migration
	legacyModelPath := filepath.Join(tmpDir, "delay_ml_model.json")
	legacyJSON := `{
		"model_version": "gbdt-madrid-v1-legacy",
		"trained_at": "2026-12-10T10:00:00Z",
		"feature_names": ["f1","f2","f3","f4","f5","f6","f7","f8","f9","f10","f11","f12","f13","f14","f15","f16","f17"],
		"base_score": 0,
		"learning_rate": 0.08,
		"residual_std_sec": 100,
		"trees": [{"nodes": [{"f": -1, "t": 0, "l": -1, "r": -1, "v": 10}]}]
	}`
	if err := os.WriteFile(legacyModelPath, []byte(legacyJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	p := NewTrafficGraphPlugin()
	p.mlModelPath = legacyModelPath
	p.obsLogger = NewMLObservationLogger(filepath.Join(tmpDir, "obs.jsonl"))
	p.dwellCache = cache
	defer func() { _ = p.Shutdown(nil) }()

	m, metrics := p.ensureMLModelLoaded(nil)
	if m == nil || len(m.FeatureNames) != NumDelayFeatures {
		t.Fatalf("expected migrated 19-feature model, got %+v", m)
	}
	if metrics == nil || metrics.FeatureCount != NumDelayFeatures || !metrics.DwellFeatureEnabled {
		t.Fatalf("expected valid MLModelMetricsReport on migration, got %+v", metrics)
	}

	// Verify hold-out evaluation with >=50 real observations
	obsPath := filepath.Join(tmpDir, "obs_real.jsonl")
	logger := NewMLObservationLogger(obsPath)
	for i := 0; i < 60; i++ {
		_ = logger.Append(MLObservationRecord{
			Timestamp: time.Now().UTC().Add(time.Duration(i) * time.Minute).Format(time.RFC3339),
			LineID:    "027",
			StopID:    "S1",
			Features: DelayMLFeatures{
				BPRDelaySec:      60 + float64(i%20),
				RouteT0Sec:       900,
				MeanCarga:        0.55,
				RouteAvgDwellSec: 35,
				DailyAvgDwellSec: 30,
			},
			BPRDelaySec:      60 + i%20,
			ObservedDelaySec: 110 + i%30,
			ResidualSec:      50 + i%15,
		})
	}
	hybridModel, err := TrainAndSaveDelayMLModel(obsPath, legacyModelPath, time.Now().UTC())
	if err != nil {
		t.Fatalf("TrainAndSaveDelayMLModel hybrid: %v", err)
	}
	if hybridModel.LastMetrics == nil || hybridModel.LastMetrics.TrainingPhase != "hybrid" {
		t.Fatalf("expected hybrid phase, got %+v", hybridModel.LastMetrics)
	}
	if hybridModel.LastMetrics.ValidationSamples != 12 {
		t.Fatalf("expected 12 temporal hold-out val samples (20%% of 60), got %d", hybridModel.LastMetrics.ValidationSamples)
	}
}

func TestBootstrapModelCargaSensitivity(t *testing.T) {
	tmpDir := t.TempDir()
	modelFile := filepath.Join(tmpDir, "delay_ml_model.json")
	m, err := TrainAndSaveDelayMLModel("", modelFile, time.Now().UTC())
	if err != nil {
		t.Fatalf("TrainAndSaveDelayMLModel: %v", err)
	}
	if !strings.HasPrefix(m.ModelVersion, "gbdt-madrid-v3-") {
		t.Fatalf("expected gbdt-madrid-v3 prefix, got %q", m.ModelVersion)
	}

	cargas := []float64{5, 20, 50, 90}
	residuals := make([]int, len(cargas))
	for i, c := range cargas {
		feats := DelayMLFeatures{
			BPRDelaySec:      1500.0 * 0.35 * math.Pow(c/100.0, 2.2),
			RouteT0Sec:       1500.0,
			MeanCarga:        c,
			P90Carga:         math.Min(100, c+12),
			MaxCarga:         math.Min(100, c+20),
			RingCarga:        c,
			DeltaCarga15m:    15.0,
			HasEMTAlert:      1,
			EMTAlertImpact:   0.72,
			EMTAlertActiveNow: 1,
			RouteAvgDwellSec: 30,
			DailyAvgDwellSec: 28,
		}
		out := PredictDelay(m, feats, AlertMatchResult{HasAlert: true, AlertActiveNow: true})
		residuals[i] = out.ResidualSec
	}
	if residuals[0] == residuals[1] && residuals[1] == residuals[2] && residuals[2] == residuals[3] {
		t.Fatalf("model residual is insensitive to carga [5,20,50,90]: %v", residuals)
	}
	if residuals[3] <= residuals[0] {
		t.Fatalf("expected higher residual at carga=90 than carga=5, got %v", residuals)
	}
}

func TestObservationLabelQualityGuards(t *testing.T) {
	// 1. Sentinel & distance validation: ETA=0 at 3000m or flagged sentinel must be rejected,
	//    while a real bus right at the stop (ETA=0, dist=0, is_sentinel=false) is accepted.
	if isValidStopArrival(0, 3000, false) {
		t.Fatalf("expected ETA=0 at 3000m to be rejected")
	}
	if isValidStopArrival(0, 0, true) {
		t.Fatalf("expected flagged sentinel (0/0, is_sentinel=true) to be rejected")
	}
	if !isValidStopArrival(0, 0, false) {
		t.Fatalf("expected real bus at stop (ETA=0, dist=0, is_sentinel=false) to be accepted")
	}
	if isValidStopArrival(-1, 100, false) {
		t.Fatalf("expected negative ETA sentinel to be rejected")
	}
	if !isValidStopArrival(0, 50, false) {
		t.Fatalf("expected dwelling bus (ETA=0, dist=50m) to be accepted")
	}
	if !isValidStopArrival(15, 0, false) {
		t.Fatalf("expected arriving bus (ETA=15, dist=0) to be accepted")
	}

	// 2. LineID vs LineLabel matching (e.g. Buho ID "501" vs label "N1").
	routes := []RouteSequence{
		{
			LineID:      "501",
			LineLabel:   "N1",
			DirectionID: 0,
			Stops: []RouteStopRef{
				{StopID: "B1", ScheduledSec: 0},
				{StopID: "B2", ScheduledSec: 240},
			},
		},
	}
	if seg, dir, ok := scheduledSegmentSec(routes, "501", "B1", "B2"); !ok || seg != 240 || dir != "outbound" {
		t.Fatalf("expected match by LineID 501, got seg=%d dir=%q ok=%v", seg, dir, ok)
	}
	if seg, dir, ok := scheduledSegmentSec(routes, "N1", "B1", "B2"); !ok || seg != 240 || dir != "outbound" {
		t.Fatalf("expected match by LineLabel N1, got seg=%d dir=%q ok=%v", seg, dir, ok)
	}

	// 3. Legacy v1 observations (obs_version == 0) must be ignored during Count & training.
	tmpDir := t.TempDir()
	obsFile := filepath.Join(tmpDir, "ml_observations.jsonl")
	modelFile := filepath.Join(tmpDir, "delay_ml_model.json")
	legacyLine := `{"timestamp":"2026-12-12T10:00:00Z","line_id":"027","stop_id":"S1","bpr_delay_sec":300,"observed_delay_sec":0,"residual_sec":-300}` + "\n"
	if err := os.WriteFile(obsFile, []byte(strings.Repeat(legacyLine, 250)), 0o644); err != nil {
		t.Fatalf("write legacy obs: %v", err)
	}
	logger := NewMLObservationLogger(obsFile)
	if cnt := logger.Count(); cnt != 0 {
		t.Fatalf("expected legacy v1 observations not to count toward v2, got %d", cnt)
	}
	m, err := TrainAndSaveDelayMLModel(obsFile, modelFile, time.Now().UTC())
	if err != nil {
		t.Fatalf("TrainAndSaveDelayMLModel: %v", err)
	}
	if m.LastMetrics.TrainingPhase != "prior_only" || m.NumRealSamples != 0 {
		t.Fatalf("expected legacy v1 observations to be discarded (prior_only, 0 real), got phase=%s real=%d", m.LastMetrics.TrainingPhase, m.NumRealSamples)
	}

	// 4. Stale prediction (> MaxPredStaleness) must not label observations.
	p := NewTrafficGraphPlugin()
	p.obsLogger = NewMLObservationLogger(filepath.Join(tmpDir, "obs_v2.jsonl"))
	t0 := time.Date(2026, 12, 12, 13, 0, 0, 0, time.UTC)
	p.mu.Lock()
	p.engine = &TrafficEngine{Artifact: TrafficGraphArtifact{Routes: routes}}
	p.latestPredByLine["501|OUTBOUND"] = cachedLinePred{
		UpdatedAt: t0.Add(-30 * time.Minute),
		Item:      BusDelayPredictionItem{LineID: "501", LineLabel: "N1", Direction: "outbound", ScheduledETASec: 240, BPRDelaySec: 40},
	}
	p.mu.Unlock()
	p.recordArrivalObservation(map[string]any{
		"line_id": "501", "stop_id": "B1", "vehicle_id": "v1",
		"telemetry_source": "LIVE_EMT_API", "estimate_arrive_sec": 10, "updated_at": t0.Format(time.RFC3339),
	}, t0)
	p.recordArrivalObservation(map[string]any{
		"line_id": "501", "stop_id": "B2", "vehicle_id": "v1",
		"telemetry_source": "LIVE_EMT_API", "estimate_arrive_sec": 10, "updated_at": t0.Add(300 * time.Second).Format(time.RFC3339),
	}, t0.Add(300*time.Second))
	if p.obsLogger.Count() != 0 {
		t.Fatalf("expected stale prediction (>20m) not to produce observation")
	}

	// 5. Segment-level delay must NOT be extrapolated 4x to full corridor; BPR & RouteT0 scale down to segment.
	p.mu.Lock()
	p.latestPredByLine["501|OUTBOUND"] = cachedLinePred{
		UpdatedAt: t0,
		Item: BusDelayPredictionItem{
			LineID: "501", LineLabel: "N1", Direction: "outbound",
			ScheduledETASec: 960, // 4x segment (240s)
			BPRDelaySec:     120, // should scale down to 30s for 240s segment
			Features:        DelayMLFeatures{BPRDelaySec: 120, RouteT0Sec: 960, MeanCarga: 55},
		},
	}
	p.mu.Unlock()
	p.recordArrivalObservation(map[string]any{
		"line_id": "501", "stop_id": "B1", "vehicle_id": "v2",
		"telemetry_source": "LIVE_EMT_API", "estimate_arrive_sec": 0, "distance_bus_m": 0,
		"updated_at": t0.Format(time.RFC3339),
	}, t0)
	p.recordArrivalObservation(map[string]any{
		"line_id": "501", "stop_id": "B2", "vehicle_id": "v2",
		"telemetry_source": "LIVE_EMT_API", "estimate_arrive_sec": 0, "distance_bus_m": 0,
		"updated_at": t0.Add(300 * time.Second).Format(time.RFC3339),
	}, t0.Add(300*time.Second))
	if p.obsLogger.Count() != 1 {
		t.Fatalf("expected 1 segment observation (with real 0/0 arrival), got %d", p.obsLogger.Count())
	}
	obsBytes, err := os.ReadFile(p.obsLogger.Path())
	if err != nil {
		t.Fatalf("read obs file: %v", err)
	}
	var rec MLObservationRecord
	if err := json.Unmarshal(bytes.TrimSpace(obsBytes), &rec); err != nil {
		t.Fatalf("unmarshal obs: %v", err)
	}
	if rec.ObservedDelaySec != 60 {
		t.Fatalf("expected unscaled segment ObservedDelaySec=60 (not 240), got %d", rec.ObservedDelaySec)
	}
	if rec.BPRDelaySec != 30 || rec.Features.BPRDelaySec != 30 || rec.Features.RouteT0Sec != 240 {
		t.Fatalf("expected segment-scaled BPR=30 and RouteT0=240, got bpr=%d feat_bpr=%.0f feat_t0=%.0f", rec.BPRDelaySec, rec.Features.BPRDelaySec, rec.Features.RouteT0Sec)
	}
}

func TestRateNormalizedSegmentToCorridorScaling(t *testing.T) {
	tmpDir := t.TempDir()
	obsPath := filepath.Join(tmpDir, "ml_observations.jsonl")
	modelPath := filepath.Join(tmpDir, "delay_ml_model.json")

	logger := NewMLObservationLogger(obsPath)
	baseTS := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

	// Legacy v2 observations (obs_version: 2) must be ignored in v3.
	for i := 0; i < 30; i++ {
		_ = logger.Append(MLObservationRecord{
			ObsVersion:  2,
			Timestamp:   baseTS.Add(time.Duration(i) * time.Second).Format(time.RFC3339),
			LineID:      "027",
			StopID:      "72",
			Features:    DelayMLFeatures{RouteT0Sec: 300, MeanCarga: 50},
			ResidualSec: -300,
		})
	}
	if cnt := logger.Count(); cnt != 0 {
		t.Fatalf("expected v2 observations to be ignored under v3, got %d", cnt)
	}

	// 220 segment observations: 300s scheduled segment with 20% delay (60s residual, 0 BPR).
	for i := 0; i < MinRealObsForPureReal+20; i++ {
		if err := logger.Append(MLObservationRecord{
			ObsVersion: CurrentObsVersion,
			Timestamp:  baseTS.Add(time.Duration(i+30) * time.Minute).Format(time.RFC3339),
			LineID:     "027",
			StopID:     "65",
			Features: DelayMLFeatures{
				BPRDelaySec:       0,
				RouteT0Sec:        300,
				MeanCarga:         45,
				P90Carga:          60,
				MaxCarga:          70,
				RingCarga:         45,
				RouteAvgDwellSec:  25,
				DailyAvgDwellSec:  25,
			},
			BPRDelaySec:      0,
			ObservedDelaySec: 60,
			ResidualSec:      60,
		}); err != nil {
			t.Fatalf("append obs %d: %v", i, err)
		}
	}

	m, err := TrainAndSaveDelayMLModel(obsPath, modelPath, time.Now().UTC())
	if err != nil {
		t.Fatalf("TrainAndSaveDelayMLModel: %v", err)
	}
	if !strings.HasPrefix(m.ModelVersion, "gbdt-madrid-v3-real-obs-") || m.LastMetrics == nil || m.LastMetrics.TrainingPhase != "pure_real" {
		t.Fatalf("expected gbdt-madrid-v3-real-obs-* (pure_real), got version=%q metrics=%+v", m.ModelVersion, m.LastMetrics)
	}

	// Predicting on a 2400s corridor with the same traffic regime should scale 20% -> ~480s.
	pred := PredictDelay(m, DelayMLFeatures{
		BPRDelaySec:      0,
		RouteT0Sec:       2400,
		MeanCarga:        45,
		P90Carga:         60,
		MaxCarga:         70,
		RingCarga:        45,
		RouteAvgDwellSec: 25,
		DailyAvgDwellSec: 25,
	}, AlertMatchResult{})
	if pred.ResidualSec < 450 || pred.ResidualSec > 510 {
		t.Fatalf("expected 20%% rate on 2400s corridor to predict ~480s residual, got %ds", pred.ResidualSec)
	}
}

func TestParseDGTDatex2Incidents(t *testing.T) {
	sample := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<d2:payload xmlns:d2="http://datex2.eu/schema/3/d2Payload" xmlns:sit="http://datex2.eu/schema/3/situation" xmlns:loc="http://datex2.eu/schema/3/locationReferencing">
  <sit:situation id="SIT-A1">
    <sit:situationRecord id="REC-A1-ALCOBENDAS">
      <sit:severity>high</sit:severity>
      <sit:cause><sit:causeType>roadMaintenance</sit:causeType></sit:cause>
      <sit:locationReference>
        <loc:supplementaryPositionalDescription><loc:roadInformation><loc:roadName>A-1</loc:roadName></loc:roadInformation></loc:supplementaryPositionalDescription>
        <loc:tpegPointLocation><loc:point><loc:pointCoordinates><loc:latitude>40.5382</loc:latitude><loc:longitude>-3.6419</loc:longitude></loc:pointCoordinates></loc:point></loc:tpegPointLocation>
      </sit:locationReference>
    </sit:situationRecord>
  </sit:situation>
  <sit:situation id="SIT-BCN">
    <sit:situationRecord id="REC-AP7-BCN">
      <sit:severity>medium</sit:severity>
      <sit:cause><sit:causeType>congestion</sit:causeType></sit:cause>
      <sit:locationReference>
        <loc:pointCoordinates><loc:latitude>41.3851</loc:latitude><loc:longitude>2.1734</loc:longitude></loc:pointCoordinates>
      </sit:locationReference>
    </sit:situationRecord>
  </sit:situation>
</d2:payload>`)

	got := ParseDGTDatex2Incidents(sample)
	if len(got) != 1 {
		t.Fatalf("expected 1 Madrid/North incident, got %d (%+v)", len(got), got)
	}
	if got[0].ID != "dgt-REC-A1-ALCOBENDAS" || got[0].Severity != "HIGH" || got[0].Title != "A-1 - roadMaintenance" {
		t.Fatalf("unexpected incident parsed: %+v", got[0])
	}
}
