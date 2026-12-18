package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"madridbus-tools/pkg/twinstate"
)

type mockBinduBackend struct {
	mu            sync.Mutex
	sqlErr        error
	vehicleRows   []map[string]any
	arrivalRows   []map[string]any
	alertRows     []map[string]any
	batchRows     []map[string]any
	waRows         []map[string]any
	tripStatsRows     []map[string]any
	corridorRows      []map[string]any
	delayPredRows     []map[string]any
	delayAlertRows    []map[string]any
	delayAdvisoryRows []map[string]any
	replyEnv          map[string]any
	replyErr          error
	publishedEnv      []map[string]any
	sqlFn             func(string) ([]map[string]any, error)
}

func (m *mockBinduBackend) PublishBatch(envelopes []map[string]any) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.publishedEnv = append(m.publishedEnv, envelopes...)
	return len(envelopes), nil
}

func (m *mockBinduBackend) QuerySQL(sql string) ([]map[string]any, error) {
	if m.sqlErr != nil {
		return nil, m.sqlErr
	}
	if m.sqlFn != nil {
		return m.sqlFn(sql)
	}
	switch {
	case strings.Contains(sql, "'BusVehicleTwin'"):
		return m.vehicleRows, nil
	case strings.Contains(sql, "'BusStopArrival'"):
		return m.arrivalRows, nil
	case strings.Contains(sql, "'TransitAlertEvent'"):
		return m.alertRows, nil
	case strings.Contains(sql, "'BatchIngestionRun'"):
		return m.batchRows, nil
	case strings.Contains(sql, "'SendWhatsAppResult'"):
		return m.waRows, nil
	case strings.Contains(sql, "'BusVehicleTripStats'"):
		return m.tripStatsRows, nil
	case strings.Contains(sql, "'CorridorTrafficState'"):
		return m.corridorRows, nil
	case strings.Contains(sql, "'BusDelayPrediction'"):
		return m.delayPredRows, nil
	case strings.Contains(sql, "'BusDelayAlert'"):
		return m.delayAlertRows, nil
	case strings.Contains(sql, "'BusDelayAdvisory'"):
		return m.delayAdvisoryRows, nil
	default:
		return nil, nil
	}
}

func (m *mockBinduBackend) RequestReply(_ string, envelope map[string]any, _ string, _ time.Duration) (map[string]any, error) {
	m.mu.Lock()
	m.publishedEnv = append(m.publishedEnv, envelope)
	m.mu.Unlock()
	if m.replyErr != nil {
		return nil, m.replyErr
	}
	return m.replyEnv, nil
}

func newTestGateway(t *testing.T, backend BinduBackend) *GatewayServer {
	t.Helper()
	artDir := t.TempDir()
	tilesDir := filepath.Join(artDir, "buildings_tiles")
	if err := os.MkdirAll(tilesDir, 0755); err != nil {
		t.Fatal(err)
	}
	tile := `{"type":"FeatureCollection","features":[{"type":"Feature","id":"b1","properties":{"id":"b1","height_m":22.4,"floors":7},"geometry":{"type":"Polygon","coordinates":[[[-3.694,40.418],[-3.693,40.418],[-3.693,40.419],[-3.694,40.419],[-3.694,40.418]]]}}]}`
	if err := os.WriteFile(filepath.Join(tilesDir, "-370_4041.json"), []byte(tile), 0644); err != nil {
		t.Fatal(err)
	}
	idx, _ := json.Marshal(twinstate.BuildingsIndex{
		BuildingsCount: 1,
		TilesCount:     1,
		GridStepDeg:    0.01,
		Tiles: []twinstate.BuildingTileMeta{
			{TileID: "-370_4041", File: "buildings_tiles/-370_4041.json", MinLon: -3.70, MinLat: 40.41, MaxLon: -3.69, MaxLat: 40.42, Count: 1},
		},
	})
	if err := os.WriteFile(filepath.Join(artDir, "buildings_index.json"), idx, 0644); err != nil {
		t.Fatal(err)
	}
	cat, _ := json.Marshal(twinstate.GTFSCatalog{
		GeneratedAt: "2026-12-10T12:00:00Z",
		Source:      "transitEMT.zip",
		Routes: []twinstate.RouteInfo{
			{LineID: "001", LineLabel: "1", RouteLongName: "Cristo Rey - Prosperidad", RouteColor: "0ea5e9", StopsCount: 2},
		},
		Stops: []twinstate.StopInfo{
			{StopID: "72", StopName: "Cibeles", Lat: 40.4193, Lon: -3.6931, Lines: []string{"1"}},
			{StopID: "85", StopName: "Atocha", Lat: 40.4083, Lon: -3.6915, Lines: []string{"1"}},
		},
		Shapes: map[string][][2]float64{
			"s1": {{-3.6931, 40.4193}, {-3.6915, 40.4083}},
		},
	})
	if err := os.WriteFile(filepath.Join(artDir, "gtfs_catalog.json"), cat, 0644); err != nil {
		t.Fatal(err)
	}

	stops, err := twinstate.NewSavedStopsStore(filepath.Join(t.TempDir(), "saved_stops.json"))
	if err != nil {
		t.Fatal(err)
	}

	return &GatewayServer{
		Artifacts:  twinstate.NewArtifactStore(artDir),
		SavedStops: stops,
		Backend:    backend,
		BinduUser:  "madridbus-gw",
		Cooldown:   30 * time.Second,
	}
}

func TestGatewayEndpointsAndCSP(t *testing.T) {
	backend := &mockBinduBackend{
		vehicleRows: []map[string]any{
			{
				"updated_at":        "2026-12-10T12:00:00Z",
				"vehicle_id":        "emt-101",
				"line_id":           "001",
				"line_label":        "1",
				"latitude":          40.4193,
				"longitude":         -3.6931,
				"bearing_deg":       180.0,
				"speed_kmh":         0.0,
				"dwell_state":       "DWELLING_AT_STOP",
				"telemetry_source":  "GTFS_SCHEDULE_TWIN",
			},
		},
	}
	gw := newTestGateway(t, backend)
	h := gw.Handler()

	// 1. GET / + exact CSP
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d", rec.Code)
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "worker-src 'self' blob:") || !strings.Contains(csp, "child-src 'self' blob:") {
		t.Fatalf("CSP missing blob worker directives: %q", csp)
	}
	if !strings.Contains(csp, "script-src 'self';") || strings.Contains(csp, "unpkg.com") {
		t.Fatalf("CSP must enforce self-hosted scripts without unpkg.com or unsafe-inline: %q", csp)
	}
	if !strings.Contains(rec.Body.String(), `src="/static/app.js`) || !strings.Contains(rec.Body.String(), `integrity="sha384-`) {
		t.Fatalf("UI missing self-hosted static scripts with SRI")
	}

	// 1b. Static self-hosted assets
	for _, assetPath := range []string{"/static/app.js", "/static/app.css", "/static/maplibre-gl.js", "/static/maplibre-gl.css", "/static/deck.gl.min.js"} {
		aRec := httptest.NewRecorder()
		h.ServeHTTP(aRec, httptest.NewRequest(http.MethodGet, assetPath, nil))
		if aRec.Code != http.StatusOK || aRec.Body.Len() == 0 {
			t.Fatalf("GET %s = %d (len=%d)", assetPath, aRec.Code, aRec.Body.Len())
		}
		if assetPath == "/static/app.js" && !strings.Contains(aRec.Body.String(), "window.__MADRID_TWIN_DEBUG__") {
			t.Fatalf("/static/app.js missing debug hook")
		}
	}

	// 2. GET /healthz
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz = %d", rec.Code)
	}
	var hz map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &hz); err != nil {
		t.Fatal(err)
	}
	if hz["ledger_backed"] != true || hz["bindu_sql_ok"] != true {
		t.Fatalf("unexpected healthz: %+v", hz)
	}
	if int(hz["buildings_indexed"].(float64)) != 1 || int(hz["gtfs_lines"].(float64)) != 1 {
		t.Fatalf("unexpected counts in healthz: %+v", hz)
	}

	// 3. GET /api/v1/network
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/network?line=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/network = %d", rec.Code)
	}

	// 4. GET /api/v1/buildings
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/buildings?minLon=-3.70&minLat=40.41&maxLon=-3.69&maxLat=40.42", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/buildings = %d", rec.Code)
	}
	var fc twinstate.GeoJSONFeatureCollection
	if err := json.Unmarshal(rec.Body.Bytes(), &fc); err != nil || len(fc.Features) != 1 {
		t.Fatalf("unexpected buildings response: len=%d err=%v", len(fc.Features), err)
	}

	// 5. GET /api/v1/twin/state
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/twin/state", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/twin/state = %d", rec.Code)
	}
	var ts twinstate.TwinStateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ts); err != nil {
		t.Fatal(err)
	}
	if !ts.LedgerBacked || len(ts.Vehicles) != 1 {
		t.Fatalf("unexpected twin state: %+v", ts)
	}

	// 6. GET/POST /api/v1/stops/saved
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/stops/saved", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/stops/saved = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/stops/saved", bytes.NewBufferString(`{"action":"add","stop_id":"999","stop_name":"Sol"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"999"`) {
		t.Fatalf("POST /api/v1/stops/saved = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestLedgerBackedFalseWhenSQLFailsOrEmpty(t *testing.T) {
	// Empty SQL rows -> ledger_backed: false
	gwEmpty := newTestGateway(t, &mockBinduBackend{})
	rec := httptest.NewRecorder()
	gwEmpty.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/twin/state", nil))
	var ts twinstate.TwinStateResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &ts)
	if ts.LedgerBacked || !ts.BinduSQLOK {
		t.Fatalf("expected LedgerBacked=false BinduSQLOK=true, got %+v", ts)
	}

	// SQL error -> ledger_backed: false, bindu_sql_ok: false
	gwErr := newTestGateway(t, &mockBinduBackend{sqlErr: fmt.Errorf("conn refused")})
	rec = httptest.NewRecorder()
	gwErr.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/twin/state", nil))
	_ = json.Unmarshal(rec.Body.Bytes(), &ts)
	if ts.LedgerBacked || ts.BinduSQLOK {
		t.Fatalf("expected LedgerBacked=false BinduSQLOK=false, got %+v", ts)
	}
}

func TestWhatsAppLockAndRateLimit(t *testing.T) {
	backend := &mockBinduBackend{}
	gw := newTestGateway(t, backend)
	h := gw.Handler()

	// Reject any non-[Phone-here] phone override
	rec := httptest.NewRecorder()
	otherPhone := "+34" + "600000001"
	req := httptest.NewRequest(http.MethodPost, "/api/v1/alerts/test-whatsapp", bytes.NewBufferString(`{"phone_number":"`+otherPhone+`"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-locked phone, got %d", rec.Code)
	}

	// First valid call succeeds and publishes TransitAlertEvent (TEST_ALERT)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/alerts/test-whatsapp", bytes.NewBufferString(`{"line_id":"1","stop_id":"72"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid test-whatsapp, got %d body=%s", rec.Code, rec.Body.String())
	}
	if len(backend.publishedEnv) != 1 || backend.publishedEnv[0]["$type"] != "TransitAlertEvent" {
		t.Fatalf("unexpected published envelopes: %+v", backend.publishedEnv)
	}

	// Immediate second call hits 30s rate limit (429)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/alerts/test-whatsapp", bytes.NewBufferString(`{"line_id":"1","stop_id":"72"}`))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 rate limit, got %d", rec.Code)
	}
}

func TestBuildingsNonFiniteBBoxRejectedAndLedgerDedup(t *testing.T) {
	backend := &mockBinduBackend{
		vehicleRows: []map[string]any{
			{"updated_at": "2026-12-10T12:05:00Z", "vehicle_id": "v-1", "line_id": "1", "line_label": "1", "latitude": 40.42, "longitude": -3.69, "dwell_state": "MOVING"},
			{"updated_at": "2026-12-10T12:00:00Z", "vehicle_id": "v-1", "line_id": "1", "line_label": "1", "latitude": 40.41, "longitude": -3.69, "dwell_state": "DWELLING_AT_STOP"},
		},
		arrivalRows: []map[string]any{
			{"updated_at": "2026-12-10T12:05:00Z", "stop_id": "72", "line_id": "1", "line_label": "1", "estimate_arrive_sec": 90, "vehicle_id": "v-new"},
			{"updated_at": "2026-12-10T12:00:00Z", "stop_id": "72", "line_id": "1", "line_label": "1", "estimate_arrive_sec": 300, "vehicle_id": "v-old"},
		},
	}
	gw := newTestGateway(t, backend)
	h := gw.Handler()

	for _, bad := range []string{
		"/api/v1/buildings?minLon=NaN&minLat=40.4&maxLon=-3.6&maxLat=40.5",
		"/api/v1/buildings?minLon=-3.7&minLat=Inf&maxLon=-3.6&maxLat=40.5",
		"/api/v1/buildings?minLon=-3.7&minLat=40.4&maxLon=-3.6&maxLat=40.5&limit=NaN",
		"/api/v1/buildings?minLon=-3.7&minLat=40.4&maxLon=-3.6&maxLat=40.5&limit=-5",
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, bad, nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("GET %s = %d, want 400 Bad Request", bad, rec.Code)
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/twin/state?stops=72", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/twin/state = %d", rec.Code)
	}
	var ts twinstate.TwinStateResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ts); err != nil {
		t.Fatal(err)
	}
	if len(ts.Vehicles) != 1 || ts.Vehicles[0].DwellState != "MOVING" {
		t.Fatalf("expected 1 deduplicated newest vehicle row, got %+v", ts.Vehicles)
	}
	if len(ts.Arrivals) != 1 || ts.Arrivals[0].EstimateArriveSec != 90 || ts.Arrivals[0].VehicleID != "v-new" {
		t.Fatalf("expected 1 deduplicated newest arrival per stop_id:line_id, got %+v", ts.Arrivals)
	}
}

func TestPublicReadOnlyModeIsolation(t *testing.T) {
	backend := &mockBinduBackend{
		waRows: []map[string]any{
			{
				"timestamp":    "2026-12-11T10:00:00Z",
				"status":       "AUDIT",
				"phone_number": LockedWhatsAppRecipient,
			},
		},
	}
	gw := newTestGateway(t, backend)
	gw.PublicReadOnly = true
	h := gw.Handler()

	// 1. Zero PII in GET /, /static/app.js, and /api/v1/twin/state
	for _, p := range []string{"/", "/static/app.js", "/api/v1/twin/state"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", p, rec.Code)
		}
		if strings.Contains(rec.Body.String(), LockedWhatsAppRecipient) {
			t.Fatalf("GET %s leaked operator phone number in public read-only mode", p)
		}
		if p == "/" && !strings.Contains(rec.Body.String(), `data-public-readonly="true"`) {
			t.Fatalf("GET / missing data-public-readonly=true")
		}
		if p == "/" && strings.Contains(rec.Body.String(), `id="testWaBtn"`) {
			t.Fatalf("GET / must omit WhatsApp test button in public read-only mode")
		}
	}

	// 2. POST /api/v1/alerts/test-whatsapp -> 403 and 0 published messages
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/alerts/test-whatsapp", strings.NewReader(`{"line_id":"1"}`)))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/v1/alerts/test-whatsapp = %d, want 403", rec.Code)
	}
	if len(backend.publishedEnv) != 0 {
		t.Fatalf("expected 0 published messages in public read-only mode, got %d", len(backend.publishedEnv))
	}

	// 3. POST /api/v1/stops/saved -> 403
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/stops/saved", strings.NewReader(`{"action":"add","stop_id":"999"}`)))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST /api/v1/stops/saved = %d, want 403", rec.Code)
	}

	// 4. GET /healthz advertises public_readonly: true
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"public_readonly":true`) {
		t.Fatalf("unexpected /healthz in public read-only mode: %d %s", rec.Code, rec.Body.String())
	}
}

func TestVehicleStatsEndpoint(t *testing.T) {
	backend := &mockBinduBackend{
		vehicleRows: []map[string]any{
			{
				"updated_at": "2026-12-11T11:00:00Z", "vehicle_id": "emt-live-1-4102",
				"line_id": "1", "line_label": "1", "headsign": "Cristo Rey",
				"latitude": 40.4193, "longitude": -3.6931, "dwell_state": "MOVING",
				"current_stop_id": "72", "telemetry_source": "LIVE_EMT_API",
			},
		},
		tripStatsRows: []map[string]any{
			{
				"updated_at":                    "2026-12-11T11:00:00Z",
				"vehicle_id":                    "emt-live-1-4102",
				"service_date":                  "2026-12-11",
				"line_id":                       "1",
				"line_label":                    "1",
				"headsign":                      "Cristo Rey",
				"telemetry_source":              "LIVE_EMT_API",
				"current_route_id":              "emt-live-1-4102-2026-12-11-r2",
				"current_route_stops_done":      3,
				"current_route_stops_total":     12,
				"current_route_avg_dwell_sec":   32.5,
				"current_route_max_dwell_sec":   48.0,
				"current_route_total_dwell_sec": 97.5,
				"day_routes_completed":          2,
				"day_stops_total":               27,
				"day_avg_dwell_sec":             26.0,
				"day_max_dwell_sec":             54.0,
				"day_total_dwell_sec":           702.0,
				"current_route_stops_json":      `[{"stop_id":"72","stop_name":"Cibeles","dwell_sec":32.5,"observed_live":true}]`,
				"past_routes_json":              `[{"route_id":"r1","line_label":"1","headsign":"Prosperidad","stops_done":12,"avg_dwell_sec":24.0,"duration_sec":2100}]`,
			},
		},
	}
	gw := newTestGateway(t, backend)
	gw.PublicReadOnly = true
	h := gw.Handler()

	// Missing vehicle_id -> 400
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/vehicle/stats", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on missing vehicle_id, got %d", rec.Code)
	}

	// Valid vehicle_id -> 200 with full route + daily KPIs
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/vehicle/stats?vehicle_id=emt-live-1-4102&line_id=1", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/vehicle/stats = %d body=%s", rec.Code, rec.Body.String())
	}
	var res twinstate.VehicleAnalyticsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if !res.OK || res.MetricsMode != "LIVE_OBSERVED" || !res.LedgerBacked {
		t.Fatalf("unexpected analytics header: %+v", res)
	}
	if res.CurrentRoute.StopsDone != 3 || res.CurrentRoute.AvgDwellSec != 32.5 {
		t.Fatalf("unexpected current route: %+v", res.CurrentRoute)
	}
	if res.DaySummary.RoutesCompleted != 2 || res.DaySummary.StopsTotal != 27 || res.DaySummary.AvgDwellSec != 26.0 {
		t.Fatalf("unexpected day summary: %+v", res.DaySummary)
	}
	if len(res.PastRoutes) != 1 {
		t.Fatalf("expected 1 past route, got %+v", res.PastRoutes)
	}
}

func TestTrafficCorridorsAndStateEndpoints(t *testing.T) {
	backend := &mockBinduBackend{
		corridorRows: []map[string]any{
			{
				"updated_at": "2026-12-12T12:35:01Z",
				"cycle_id":   "20261212-1235",
				"edges_json": `[{"edge_id":"osm_1_fwd","carga_interpolada":72.5,"nivel_servicio_est":2,"has_bus_lane":true,"incident_active":false,"t0_sec":18.0,"t_est_sec":21.2,"confidence":0.88}]`,
			},
		},
		delayPredRows: []map[string]any{
			{
				"updated_at":            "2026-12-12T12:35:01Z",
				"line_id":               "027",
				"line_label":            "27",
				"direction":             "outbound",
				"bus_id":                "EMT-4512",
				"current_edge_id":       "osm_1_fwd",
				"target_stop_id":        "STOP-2841",
				"target_stop_name":      "Cibeles",
				"scheduled_eta_sec":     420,
				"predicted_eta_sec":     695,
				"predicted_delay_sec":   275,
				"bottleneck_edges_json": `["osm_1_fwd"]`,
				"affected_by_incident":  1,
				"bus_lane_coverage_pct": 0.40,
			},
		},
		delayAlertRows: []map[string]any{
			{
				"updated_at":           "2026-12-12T12:35:01Z",
				"alert_level":          "OPERATIONAL_DELAY",
				"line_id":              "027",
				"bus_id":               "EMT-4512",
				"target_stop_id":       "STOP-2841",
				"predicted_delay_sec":  320,
				"affected_by_incident": 0,
				"summary":              "Retraso BPR estimado >= 5 min",
			},
		},
		delayAdvisoryRows: []map[string]any{
			{
				"updated_at":            "2026-12-12T12:35:05Z",
				"alert_id":              "alert-027-1",
				"line_id":               "027",
				"line_label":            "27",
				"bus_id":                "EMT-4512",
				"target_stop_id":        "STOP-2841",
				"predicted_delay_sec":   320,
				"severity":              "CRITICAL",
				"root_cause_hypothesis": "Corte parcial en Paseo de la Castellana.",
				"passenger_advisory_es": "Linea 27 con +5 min por corte en Castellana.",
				"dispatcher_action":     "Regular frecuencia en cabecera Embajadores.",
				"confidence_score":      0.88,
				"created_at":            "2026-12-12T12:35:05Z",
			},
		},
		replyEnv: map[string]any{
			"$type": "BusQueryReply",
			"fields": map[string]any{
				"case_id":            "q-test",
				"line_id":            "27",
				"answer_es":          "Linea 27 presenta +5 min en Castellana.",
				"recommended_action": "Considera alternativa Metro L1.",
			},
		},
	}
	gw := newTestGateway(t, backend)
	trafficDir := filepath.Join(gw.Artifacts.Dir(), "traffic")
	if err := os.MkdirAll(trafficDir, 0755); err != nil {
		t.Fatal(err)
	}
	geojson := `{"type":"FeatureCollection","features":[{"type":"Feature","properties":{"edge_id":"osm_1_fwd","has_bus_lane":true,"highway":"primary"},"geometry":{"type":"LineString","coordinates":[[-3.693,40.418],[-3.692,40.419]]}}]}`
	if err := os.WriteFile(filepath.Join(trafficDir, "madrid_bus_corridors.geojson"), []byte(geojson), 0644); err != nil {
		t.Fatal(err)
	}

	h := gw.Handler()

	// 1. Static corridors GeoJSON
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/traffic/corridors", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/traffic/corridors = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "osm_1_fwd") {
		t.Fatalf("expected osm_1_fwd in corridors geojson, got %s", rec.Body.String())
	}

	// 2. Live traffic & BPR delay state
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/traffic/state", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/traffic/state = %d", rec.Code)
	}
	var st struct {
		OK          bool                      `json:"ok"`
		BinduSQLOK  bool                      `json:"bindu_sql_ok"`
		CycleID     string                    `json:"cycle_id"`
		Edges       []CorridorEdgeState       `json:"edges"`
		Predictions []BusDelayPredictionState `json:"predictions"`
		Alerts      []BusDelayAlertState      `json:"alerts"`
		Advisories  []BusDelayAdvisoryState   `json:"advisories"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if !st.OK || !st.BinduSQLOK || st.CycleID != "20261212-1235" {
		t.Fatalf("unexpected traffic state header: %+v", st)
	}
	if len(st.Edges) != 1 || st.Edges[0].EdgeID != "osm_1_fwd" || st.Edges[0].CargaInterpolada != 72.5 {
		t.Fatalf("unexpected traffic edges: %+v", st.Edges)
	}
	if len(st.Predictions) != 1 || st.Predictions[0].PredictedDelaySec != 275 {
		t.Fatalf("unexpected delay predictions: %+v", st.Predictions)
	}
	if len(st.Alerts) != 1 || st.Alerts[0].AlertLevel != "OPERATIONAL_DELAY" {
		t.Fatalf("unexpected delay alerts: %+v", st.Alerts)
	}
	if len(st.Advisories) != 1 || st.Advisories[0].AlertID != "alert-027-1" {
		t.Fatalf("unexpected delay advisories: %+v", st.Advisories)
	}

	// 2b. Interactive semantic query (BFF request-reply)
	qReq := httptest.NewRequest(http.MethodPost, "/api/v1/assistant/query", bytes.NewBufferString(`{"line_id":"27","question":"Como va la linea 27?"}`))
	qRec := httptest.NewRecorder()
	h.ServeHTTP(qRec, qReq)
	if qRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/assistant/query = %d (%s)", qRec.Code, qRec.Body.String())
	}
	if !strings.Contains(qRec.Body.String(), "Castellana") {
		t.Fatalf("expected semantic answer in response, got %s", qRec.Body.String())
	}

	// 3. ML model metrics (read-only artifact fallback & public-readonly enabled)
	gw.PublicReadOnly = true
	modelJSON := `{"version":"gbdt-madrid-v1.3","feature_names":["f1"],"tree_count":35,"num_real_samples":120,"trained_at":"2026-12-12T12:00:00Z","last_metrics":{"model_version":"gbdt-madrid-v1.3","feature_count":19,"tree_count":35,"training_phase":"hybrid","real_observations_count":120,"validation_samples":24,"bpr_only_mae_sec":48.0,"bpr_only_rmse_sec":60.0,"gbdt_mae_sec":32.0,"gbdt_rmse_sec":41.0,"mae_improvement_pct":33.3,"dwell_feature_enabled":true,"trained_at_utc":"2026-12-12T12:00:00Z"}}`
	if err := os.WriteFile(filepath.Join(trafficDir, "delay_ml_model.json"), []byte(modelJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/traffic/ml-metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/traffic/ml-metrics = %d", rec.Code)
	}
	var mlResp struct {
		OK      bool                 `json:"ok"`
		Metrics *MLModelMetricsState `json:"metrics"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &mlResp); err != nil {
		t.Fatal(err)
	}
	if !mlResp.OK || mlResp.Metrics == nil || mlResp.Metrics.TrainingPhase != "hybrid" || mlResp.Metrics.GBDTMAESec != 32.0 {
		t.Fatalf("unexpected ml-metrics response: %+v", mlResp)
	}
	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, httptest.NewRequest(http.MethodPost, "/api/v1/traffic/ml-metrics", nil))
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/v1/traffic/ml-metrics = %d, want 405", recPost.Code)
	}
	gw.lastQueryAt = time.Time{}
	recQRO := httptest.NewRecorder()
	h.ServeHTTP(recQRO, httptest.NewRequest(http.MethodPost, "/api/v1/assistant/query", bytes.NewBufferString(`{"question":"Hola"}`)))
	if recQRO.Code != http.StatusOK {
		t.Fatalf("POST /api/v1/assistant/query in public-readonly = %d, want 200 (%s)", recQRO.Code, recQRO.Body.String())
	}
	roHTML := renderViewerHTML(true)
	if !strings.Contains(roHTML, `id="aiAssistantBox"`) {
		t.Fatalf("expected aiAssistantBox to remain visible in public-readonly HTML")
	}
	if strings.Contains(roHTML, `id="testWaBtn"`) {
		t.Fatalf("expected testWaBtn to remain hidden in public-readonly HTML")
	}
}

func TestAssistantToggleAndKillSwitch(t *testing.T) {
	dir := t.TempDir()
	stopsPath := filepath.Join(dir, "saved_stops.json")
	stops, err := twinstate.NewSavedStopsStore(stopsPath)
	if err != nil {
		t.Fatal(err)
	}
	gw := &GatewayServer{
		Artifacts:        twinstate.NewArtifactStore(dir),
		SavedStops:       stops,
		Backend:          &mockBinduBackend{},
		Cooldown:         30 * time.Second,
		SnapshotCacheTTL: 3 * time.Second,
	}
	h := gw.Handler()

	// Enabled by default
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/assistant/status", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ai_enabled":true`) {
		t.Fatalf("GET /api/v1/assistant/status = %d %s, want ai_enabled:true", rec.Code, rec.Body.String())
	}

	// Disable AI
	recOff := httptest.NewRecorder()
	h.ServeHTTP(recOff, httptest.NewRequest(http.MethodPost, "/api/v1/assistant/status", bytes.NewBufferString(`{"enabled":false}`)))
	if recOff.Code != http.StatusOK || !strings.Contains(recOff.Body.String(), `"ai_enabled":false`) {
		t.Fatalf("POST disable = %d %s, want ai_enabled:false", recOff.Code, recOff.Body.String())
	}

	// Query while disabled -> 503 ai_disabled
	recQ := httptest.NewRecorder()
	h.ServeHTTP(recQ, httptest.NewRequest(http.MethodPost, "/api/v1/assistant/query", bytes.NewBufferString(`{"question":"Hola"}`)))
	if recQ.Code != http.StatusServiceUnavailable || !strings.Contains(recQ.Body.String(), `"ai_disabled":true`) {
		t.Fatalf("query while disabled = %d %s, want 503 ai_disabled:true", recQ.Code, recQ.Body.String())
	}

	// Re-enable AI
	recOn := httptest.NewRecorder()
	h.ServeHTTP(recOn, httptest.NewRequest(http.MethodPost, "/api/v1/assistant/status", bytes.NewBufferString(`{"enabled":true}`)))
	if recOn.Code != http.StatusOK || !strings.Contains(recOn.Body.String(), `"ai_enabled":true`) {
		t.Fatalf("POST enable = %d %s, want ai_enabled:true", recOn.Code, recOn.Body.String())
	}

	// PublicReadOnly blocks POST toggle with 403
	gw.PublicReadOnly = true
	recRO := httptest.NewRecorder()
	h.ServeHTTP(recRO, httptest.NewRequest(http.MethodPost, "/api/v1/assistant/status", bytes.NewBufferString(`{"enabled":false}`)))
	if recRO.Code != http.StatusForbidden {
		t.Fatalf("POST toggle in public-readonly = %d, want 403", recRO.Code)
	}
}

func TestBinduStatsEndpoint(t *testing.T) {
	sql := BuildBinduProcessingStatsSQL()
	if !strings.Contains(sql, `"$type" IN (`) || !strings.Contains(sql, `"$arriveTime" >= strftime(`) {
		t.Fatalf("unexpected Bindu stats SQL: %s", sql)
	}
	if strings.Contains(sql, `datetime(`) {
		t.Fatalf("Bindu stats SQL must not wrap $when/$arriveTime in datetime(): %s", sql)
	}

	dir := t.TempDir()
	stops, err := twinstate.NewSavedStopsStore(filepath.Join(dir, "saved_stops.json"))
	if err != nil {
		t.Fatal(err)
	}
	sqlCalls := 0
	backend := &mockBinduBackend{
		sqlFn: func(q string) ([]map[string]any, error) {
			if strings.Contains(q, `GROUP BY "$type"`) {
				sqlCalls++
				return []map[string]any{
					{
						"msg_type":       "BusVehicleTwin",
						"count_5m":       150,
						"count_1h":       1800,
						"avg_latency_ms": 12.5,
						"last_seen":      "2026-12-18T21:57:00Z",
					},
					{
						"msg_type":       "BusStopArrival",
						"count_5m":       50,
						"count_1h":       600,
						"avg_latency_ms": 20.5,
						"last_seen":      "2026-12-18T21:56:55Z",
					},
				}, nil
			}
			return nil, nil
		},
	}
	gw := &GatewayServer{
		Artifacts:          twinstate.NewArtifactStore(dir),
		SavedStops:         stops,
		Backend:            backend,
		BinduStatsCacheTTL: 15 * time.Second,
		PublicReadOnly:     true,
	}
	h := gw.Handler()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/bindu/stats", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/bindu/stats = %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK         bool                 `json:"ok"`
		BinduSQLOK bool                 `json:"bindu_sql_ok"`
		Stats      BinduProcessingStats `json:"stats"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.OK || !resp.BinduSQLOK {
		t.Fatalf("expected ok=true bindu_sql_ok=true, got %+v", resp)
	}
	if resp.Stats.Window5mTotal != 200 || resp.Stats.Window1hTotal != 2400 || resp.Stats.ActiveTypes5m != 2 {
		t.Fatalf("unexpected totals: %+v", resp.Stats)
	}
	if resp.Stats.RatePerMin != 40.0 {
		t.Fatalf("expected rate_per_min=40.0, got %v", resp.Stats.RatePerMin)
	}
	if resp.Stats.AvgLatencyMs != 14.5 {
		t.Fatalf("expected weighted avg_latency_ms=14.5, got %v", resp.Stats.AvgLatencyMs)
	}
	if len(resp.Stats.ByType) != 2 || resp.Stats.Cached {
		t.Fatalf("unexpected by_type or cached flag: %+v", resp.Stats)
	}

	// Second call should hit cache without another SQL query
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/v1/bindu/stats", nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("second GET /api/v1/bindu/stats = %d", rec2.Code)
	}
	var resp2 struct {
		Stats BinduProcessingStats `json:"stats"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp2); err != nil {
		t.Fatal(err)
	}
	if !resp2.Stats.Cached || sqlCalls != 1 {
		t.Fatalf("expected cached=true and sqlCalls=1, got cached=%v sqlCalls=%d", resp2.Stats.Cached, sqlCalls)
	}

	// POST is rejected
	recPost := httptest.NewRecorder()
	h.ServeHTTP(recPost, httptest.NewRequest(http.MethodPost, "/api/v1/bindu/stats", nil))
	if recPost.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /api/v1/bindu/stats = %d, want 405", recPost.Code)
	}

	roHTML := renderViewerHTML(true)
	if !strings.Contains(roHTML, `id="binduStatsCard"`) || !strings.Contains(roHTML, `id="binduThroughputBadge"`) || !strings.Contains(roHTML, `id="binduNewsTicker"`) {
		t.Fatalf("expected binduStatsCard, binduThroughputBadge, and binduNewsTicker in viewer HTML")
	}

	// Verify SignalFlowSummary rows merge seamlessly into stats without distinction
	summarySQL := BuildSignalFlowSummarySQL()
	if !strings.Contains(summarySQL, `'SignalFlowSummary'`) || strings.Contains(summarySQL, `datetime(`) {
		t.Fatalf("unexpected SignalFlowSummary SQL: %s", summarySQL)
	}
	now := time.Now().UTC()
	merged := decodeBinduProcessingStats([]map[string]any{
		{"msg_type": "BusVehicleTwin", "count_5m": 10, "count_1h": 100, "avg_latency_ms": 10.0, "last_seen": now.Format(time.RFC3339)},
	})
	mergeSignalFlowSummaryRows(&merged, []map[string]any{
		{
			"arrive_time": now.Add(-1 * time.Minute).Format(time.RFC3339),
			"counts_json": `{"RawBusTelemetry":25,"TransitPollTrigger":3}`,
		},
		{
			"arrive_time": now.Add(-20 * time.Minute).Format(time.RFC3339),
			"counts_json": `{"RawBusTelemetry":50}`,
		},
	}, now)
	if merged.Window5mTotal != 38 || merged.Window1hTotal != 178 || merged.ActiveTypes5m != 3 {
		t.Fatalf("expected merged totals 38/178/3, got %+v", merged)
	}
}
