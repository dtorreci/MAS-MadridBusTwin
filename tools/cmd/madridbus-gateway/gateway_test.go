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
	"testing"
	"time"

	"madridbus-tools/pkg/twinstate"
)

type mockBinduBackend struct {
	sqlErr       error
	vehicleRows  []map[string]any
	arrivalRows  []map[string]any
	alertRows    []map[string]any
	batchRows    []map[string]any
	waRows       []map[string]any
	publishedEnv []map[string]any
}

func (m *mockBinduBackend) PublishBatch(envelopes []map[string]any) (int, error) {
	m.publishedEnv = append(m.publishedEnv, envelopes...)
	return len(envelopes), nil
}

func (m *mockBinduBackend) QuerySQL(sql string) ([]map[string]any, error) {
	if m.sqlErr != nil {
		return nil, m.sqlErr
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
	default:
		return nil, nil
	}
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
	if !strings.Contains(rec.Body.String(), `src="/static/app.js"`) || !strings.Contains(rec.Body.String(), `integrity="sha384-`) {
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
