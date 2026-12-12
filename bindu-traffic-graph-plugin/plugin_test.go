package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	p.pmURL = srv.URL
	p.incidentsURL = ""

	msgs, err := p.OnEvent(nil, sdk.Event{MessageType: "TrafficPollTrigger"})
	if err != nil {
		t.Fatalf("OnEvent: %v", err)
	}
	if len(msgs) != 3 {
		t.Fatalf("expected 3 messages (Snapshot, CorridorTrafficState, BusDelayPrediction), got %d", len(msgs))
	}
	if msgs[0].Type != "TrafficSensorSnapshot" || msgs[1].Type != "CorridorTrafficState" || msgs[2].Type != "BusDelayPrediction" {
		t.Fatalf("unexpected message types: %s, %s, %s", msgs[0].Type, msgs[1].Type, msgs[2].Type)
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
	p.mlModelPath = filepath.Join("..", "data", "artifacts", "traffic", "delay_ml_model.json")
	p.obsLogger = NewMLObservationLogger(obsFile)

	// Baseline without EMT alert
	msgsBase, err := p.OnEvent(nil, sdk.Event{MessageType: "TrafficPollTrigger"})
	if err != nil {
		t.Fatalf("baseline OnEvent: %v", err)
	}
	basePred := msgsBase[len(msgsBase)-1].Payload
	baseDelay := basePred["predicted_delay_sec"].(int)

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
	alertPred := msgsAlert[len(msgsAlert)-1].Payload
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

	// Simulate BusStopArrival observation logging
	_, err = p.OnEvent(nil, sdk.Event{
		MessageType: "BusStopArrival",
		Payload: map[string]any{
			"line_id":             "027",
			"stop_id":             "S2",
			"estimate_arrive_sec": 780,
		},
	})
	if err != nil {
		t.Fatalf("BusStopArrival OnEvent: %v", err)
	}
	obsRaw, err := os.ReadFile(obsFile)
	if err != nil || len(obsRaw) == 0 {
		t.Fatalf("expected ml_observations.jsonl to be written, err=%v", err)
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
	p.latestPredByLine["27"] = BusDelayPredictionItem{
		LineID:          "027",
		ScheduledETASec: 300,
		BPRDelaySec:     60,
		Features: DelayMLFeatures{
			BPRDelaySec:   60,
			RouteT0Sec:    900,
			MeanCarga:     0.65,
			HasEMTAlert:   1,
			EMTAlertImpact: 0.85,
		},
	}
	p.mu.Unlock()

	// 3. Emit 25 BusStopArrival events via Bindu OnEvent to trigger observation-growth retraining
	for i := 0; i < 25; i++ {
		_, err := p.OnEvent(nil, sdk.Event{
			MessageType: "BusStopArrival",
			Payload: map[string]any{
				"line_id":             "027",
				"stop_id":             "S2",
				"estimate_arrive_sec": 620 + (i%5)*30,
			},
		})
		if err != nil {
			t.Fatalf("BusStopArrival %d: %v", i, err)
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
