// madridbus-gateway — Strict BFF Gateway & 3D Digital Twin Web Viewer
// for MAS-MadridBusTwin on Bindu Sovereign AI Fabric (v0.52.520).
//
// Security & Isolation Boundaries:
//   1. Never exposes Bindu credentials or direct SQL access to browsers
//      (BINDU_RFC_DASHBOARD_SQL_ISOLATION_AND_RLS.md).
//   2. Never accesses internal Bindu SQLite storage or internal runtime directories.
//   3. All Bindu reads go through POST https://127.0.0.1:8444/api/v1/messages/sql;
//      all triggers publish over TLS MQTT (127.0.0.1:1885 -> bindu/in).
//   4. Test WhatsApp dispatch is rate-limited (30s) and locked strictly to [Phone-here].
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"madridbus-tools/pkg/twinstate"
)

const gatewayCSP = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; worker-src 'self' blob:; child-src 'self' blob:; img-src 'self' data: blob: https://tile.openstreetmap.org https://tiles.openfreemap.org; connect-src 'self' https://tiles.openfreemap.org https://tile.openstreetmap.org;"

type GatewayServer struct {
	Artifacts      *twinstate.ArtifactStore
	SavedStops     *twinstate.SavedStopsStore
	Backend        BinduBackend
	BinduUser      string
	Cooldown         time.Duration
	SnapshotCacheTTL time.Duration
	PublicReadOnly   bool

	snapMu        sync.Mutex
	snapAt        time.Time
	snapVehicles  []twinstate.VehicleTwin
	snapArrivals  []twinstate.StopArrival
	snapAlerts    []twinstate.TransitAlert
	snapBatchRuns []twinstate.BatchIngestionRun
	snapWAAudits  []twinstate.WhatsAppAudit
	snapLastSync  string

	waMu       sync.Mutex
	lastWATest time.Time

	focusMu       sync.Mutex
	lastFocusPoll time.Time
	lastFocusLine string

	stopArrMu         sync.Mutex
	stopArrCache      map[string]cachedStopArrivals
	httpClient        *http.Client
	crtmArrivesURL    string
	emtArrivesBaseURL string
}

func (g *GatewayServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", g.handleHealth)
	mux.HandleFunc("/api/v1/network", g.handleNetwork)
	mux.HandleFunc("/api/v1/buildings", g.handleBuildings)
	mux.HandleFunc("/api/v1/twin/state", g.handleTwinState)
	mux.HandleFunc("/api/v1/vehicle/stats", g.handleVehicleStats)
	mux.HandleFunc("/api/v1/stops/saved", g.handleSavedStops)
	mux.HandleFunc("/api/v1/stops/arrives", g.handleStopArrives)
	mux.HandleFunc("/api/v1/traffic/corridors", g.handleTrafficCorridors)
	mux.HandleFunc("/api/v1/traffic/state", g.handleTrafficState)
	mux.HandleFunc("/api/v1/traffic/ml-metrics", g.handleTrafficMLMetrics)
	mux.HandleFunc("/api/v1/alerts/test-whatsapp", g.handleTestWhatsApp)
	mux.Handle("/static/", staticFileHandler())
	mux.HandleFunc("/favicon.ico", g.handleFavicon)
	mux.HandleFunc("/", g.handleUI)
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", gatewayCSP)
		next.ServeHTTP(w, r)
	})
}

func (g *GatewayServer) queryLedgerSnapshot() (
	vehicles []twinstate.VehicleTwin,
	arrivals []twinstate.StopArrival,
	alerts []twinstate.TransitAlert,
	batchRuns []twinstate.BatchIngestionRun,
	waAudits []twinstate.WhatsAppAudit,
	binduSQLOK bool,
	lastSync string,
) {
	if g.Backend == nil {
		return nil, nil, nil, nil, nil, false, ""
	}
	if g.SnapshotCacheTTL > 0 {
		g.snapMu.Lock()
		if !g.snapAt.IsZero() && time.Since(g.snapAt) < g.SnapshotCacheTTL {
			v, ar, al, br, wa, ls := g.snapVehicles, g.snapArrivals, g.snapAlerts, g.snapBatchRuns, g.snapWAAudits, g.snapLastSync
			g.snapMu.Unlock()
			return v, ar, al, br, wa, true, ls
		}
		g.snapMu.Unlock()
	}
	vRows, err := g.Backend.QuerySQL(BuildLatestVehiclesSQL())
	if err != nil {
		return nil, nil, nil, nil, nil, false, ""
	}
	binduSQLOK = true
	vehicles = decodeVehiclesRows(vRows)
	for _, v := range vehicles {
		if v.UpdatedAt != "" && v.UpdatedAt > lastSync {
			lastSync = v.UpdatedAt
		}
	}

	if aRows, err := g.Backend.QuerySQL(BuildLatestArrivalsSQL()); err == nil {
		arrivals = decodeArrivalsRows(aRows)
		for _, a := range arrivals {
			if a.UpdatedAt != "" && a.UpdatedAt > lastSync {
				lastSync = a.UpdatedAt
			}
		}
	}
	if alRows, err := g.Backend.QuerySQL(BuildLatestAlertsSQL()); err == nil {
		alerts = decodeAlertsRows(alRows)
	}
	if brRows, err := g.Backend.QuerySQL(BuildLatestBatchRunsSQL()); err == nil {
		batchRuns = decodeBatchRunsRows(brRows)
	}
	if waRows, err := g.Backend.QuerySQL(BuildLatestWhatsAppAuditsSQL()); err == nil {
		waAudits = decodeWhatsAppAuditsRows(waRows)
	}
	if g.SnapshotCacheTTL > 0 && binduSQLOK {
		g.snapMu.Lock()
		g.snapAt = time.Now()
		g.snapVehicles = vehicles
		g.snapArrivals = arrivals
		g.snapAlerts = alerts
		g.snapBatchRuns = batchRuns
		g.snapWAAudits = waAudits
		g.snapLastSync = lastSync
		g.snapMu.Unlock()
	}
	return vehicles, arrivals, alerts, batchRuns, waAudits, binduSQLOK, lastSync
}

func (g *GatewayServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	bCount, lCount, sCount := g.Artifacts.Stats()
	vehicles, arrivals, alerts, batchRuns, waAudits, sqlOK, lastSync := g.queryLedgerSnapshot()
	state := g.Artifacts.MergeTwinState(
		twinstate.MadridNow(),
		"",
		nil,
		vehicles,
		arrivals,
		alerts,
		batchRuns,
		waAudits,
		sqlOK,
		lastSync,
	)

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                true,
		"service":           "madridbus-gateway",
		"public_readonly":   g.PublicReadOnly,
		"emt_auth_status":   state.EMTAuthStatus,
		"telemetry_mode":    state.TelemetryMode,
		"ledger_backed":     state.LedgerBacked,
		"bindu_sql_ok":      state.BinduSQLOK,
		"last_ledger_sync":  state.LastLedgerSync,
		"buildings_indexed": bCount,
		"gtfs_lines":        lCount,
		"gtfs_stops":        sCount,
	})
}

func (g *GatewayServer) handleFavicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusNoContent)
}

func (g *GatewayServer) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, renderViewerHTML(g.PublicReadOnly))
}

func (g *GatewayServer) handleNetwork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	lines := strings.TrimSpace(q.Get("lines"))
	if lines == "" {
		lines = strings.TrimSpace(q.Get("line"))
	}
	includeShapes := true
	if q.Get("shapes") == "0" || strings.EqualFold(q.Get("shapes"), "false") {
		includeShapes = false
	}
	resp := g.Artifacts.Network(lines, includeShapes)
	writeJSON(w, http.StatusOK, resp)
}

func (g *GatewayServer) handleBuildings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	minLon, minLat, maxLon, maxLat := -3.715, 40.405, -3.680, 40.430
	hasAnyBBox := q.Has("minLon") || q.Has("minLat") || q.Has("maxLon") || q.Has("maxLat")
	if hasAnyBBox {
		var err error
		minLon, err = parseFiniteCoord(q.Get("minLon"), -180, 180)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid minLon"})
			return
		}
		minLat, err = parseFiniteCoord(q.Get("minLat"), -90, 90)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid minLat"})
			return
		}
		maxLon, err = parseFiniteCoord(q.Get("maxLon"), -180, 180)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid maxLon"})
			return
		}
		maxLat, err = parseFiniteCoord(q.Get("maxLat"), -90, 90)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid maxLat"})
			return
		}
	}
	if minLon > maxLon {
		minLon, maxLon = maxLon, minLon
	}
	if minLat > maxLat {
		minLat, maxLat = maxLat, minLat
	}
	limit := twinstate.MaxBuildingFeatures
	if q.Has("limit") {
		rawLim := strings.TrimSpace(q.Get("limit"))
		parsed, err := strconv.Atoi(rawLim)
		if err != nil || parsed <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid limit"})
			return
		}
		if parsed < limit {
			limit = parsed
		}
	}
	fc := g.Artifacts.QueryBuildings(minLon, minLat, maxLon, maxLat, limit)
	writeJSON(w, http.StatusOK, fc)
}

func parseFiniteCoord(raw string, minVal, maxVal float64) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("non-finite coordinate")
	}
	if v < minVal || v > maxVal {
		return 0, fmt.Errorf("coordinate out of range")
	}
	return v, nil
}

func (g *GatewayServer) handleTwinState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	lines := strings.TrimSpace(q.Get("lines"))
	if lines == "" {
		lines = strings.TrimSpace(q.Get("line"))
	}
	var targetStops []string
	if rawStops := strings.TrimSpace(q.Get("stops")); rawStops != "" {
		for _, s := range strings.Split(rawStops, ",") {
			if t := strings.TrimSpace(s); t != "" {
				targetStops = append(targetStops, t)
			}
		}
	} else if g.SavedStops != nil {
		if saved, err := g.SavedStops.List(); err == nil {
			for _, st := range saved {
				targetStops = append(targetStops, st.StopID)
			}
		}
	}

	vehicles, arrivals, alerts, batchRuns, waAudits, sqlOK, lastSync := g.queryLedgerSnapshot()
	if g.PublicReadOnly {
		waAudits = nil
	}
	payload := g.Artifacts.MergeTwinState(
		twinstate.MadridNow(),
		lines,
		targetStops,
		vehicles,
		arrivals,
		alerts,
		batchRuns,
		waAudits,
		sqlOK,
		lastSync,
	)
	writeJSON(w, http.StatusOK, payload)
}

func (g *GatewayServer) handleVehicleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	vehicleID := sanitizeSQLIdentifier(q.Get("vehicle_id"))
	if vehicleID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "vehicle_id is required"})
		return
	}
	lineID := sanitizeShort(q.Get("line_id"), 24)

	var ledgerStat *twinstate.VehicleTripStats
	var liveVeh *twinstate.VehicleTwin
	ledgerBacked := false

	if g.Backend != nil {
		if sqlQ := BuildVehicleTripStatsSQL(vehicleID); sqlQ != "" {
			if rows, err := g.Backend.QuerySQL(sqlQ); err == nil {
				if st := decodeVehicleTripStatsRow(rows); st != nil {
					ledgerStat = st
					ledgerBacked = true
				}
			}
		}
		if vRows, err := g.Backend.QuerySQL(BuildLatestVehiclesSQL()); err == nil {
			for _, v := range decodeVehiclesRows(vRows) {
				if v.VehicleID == vehicleID {
					vv := v
					liveVeh = &vv
					break
				}
			}
		}
	}

	now := twinstate.MadridNow()
	if liveVeh == nil && g.Artifacts != nil {
		interpVehs, _ := g.Artifacts.InterpolateFleet(now, lineID, nil)
		for _, v := range interpVehs {
			if v.VehicleID == vehicleID {
				vv := v
				liveVeh = &vv
				break
			}
		}
	}

	res := g.Artifacts.BuildVehicleAnalytics(now, vehicleID, lineID, liveVeh, ledgerStat, ledgerBacked)

	// Rate-limited focused EMT line polling: ask bindu-madridbus-plugin to watch
	// key stops along the followed bus's line for live dwell measurement.
	if g.Backend != nil && len(res.SampledFocusStops) > 0 && res.LineID != "" {
		g.maybeTriggerFocusedLinePoll(res.LineID, res.SampledFocusStops)
	}

	writeJSON(w, http.StatusOK, res)
}

func (g *GatewayServer) maybeTriggerFocusedLinePoll(lineID string, stopIDs []string) {
	g.focusMu.Lock()
	minGap := 20 * time.Second
	if g.lastFocusLine != lineID {
		minGap = 10 * time.Second
	}
	if !g.lastFocusPoll.IsZero() && time.Since(g.lastFocusPoll) < minGap {
		g.focusMu.Unlock()
		return
	}
	g.lastFocusPoll = time.Now()
	g.lastFocusLine = lineID
	g.focusMu.Unlock()

	env := StampFocusPollEnvelope(g.BinduUser, lineID, stopIDs)
	go func() {
		_, _ = g.Backend.PublishBatch([]map[string]any{env})
	}()
}

func (g *GatewayServer) handleSavedStops(w http.ResponseWriter, r *http.Request) {
	if g.SavedStops == nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": "saved stops store not configured"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		stops, err := g.SavedStops.List()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "stops": stops})
	case http.MethodPost:
		if g.PublicReadOnly {
			writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "server-side saved stops writes disabled in public read-only mode"})
			return
		}
		var req struct {
			Action   string                `json:"action"` // add | remove | set
			StopID   string                `json:"stop_id"`
			StopName string                `json:"stop_name"`
			Lat      float64               `json:"lat"`
			Lon      float64               `json:"lon"`
			Stops    []twinstate.SavedStop `json:"stops"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 128<<10)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
			return
		}
		action := strings.ToLower(strings.TrimSpace(req.Action))
		if action == "" {
			if req.Stops != nil {
				action = "set"
			} else {
				action = "add"
			}
		}

		var updated []twinstate.SavedStop
		var err error
		switch action {
		case "set":
			for i := range req.Stops {
				if (req.Stops[i].Lat == 0 || req.Stops[i].Lon == 0) && g.Artifacts != nil {
					if gs, ok := g.Artifacts.GetStop(req.Stops[i].StopID); ok {
						if req.Stops[i].StopName == "" {
							req.Stops[i].StopName = gs.StopName
						}
						req.Stops[i].Lat = gs.Lat
						req.Stops[i].Lon = gs.Lon
					}
				}
			}
			updated, err = g.SavedStops.Replace(req.Stops)
		case "remove":
			if strings.TrimSpace(req.StopID) == "" {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "stop_id is required"})
				return
			}
			updated, err = g.SavedStops.Remove(req.StopID)
		case "add":
			st := twinstate.SavedStop{
				StopID:   strings.TrimSpace(req.StopID),
				StopName: strings.TrimSpace(req.StopName),
				Lat:      req.Lat,
				Lon:      req.Lon,
			}
			if st.StopID == "" {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "stop_id is required"})
				return
			}
			if (st.Lat == 0 || st.Lon == 0 || st.StopName == "") && g.Artifacts != nil {
				if gs, ok := g.Artifacts.GetStop(st.StopID); ok {
					if st.StopName == "" {
						st.StopName = gs.StopName
					}
					if st.Lat == 0 {
						st.Lat = gs.Lat
					}
					if st.Lon == 0 {
						st.Lon = gs.Lon
					}
				}
			}
			updated, err = g.SavedStops.Add(st)
		default:
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported action"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "stops": updated})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
	}
}

func (g *GatewayServer) handleTestWhatsApp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	if g.PublicReadOnly {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "WhatsApp test dispatch disabled in public read-only mode"})
		return
	}
	var req struct {
		LineID      string `json:"line_id"`
		StopID      string `json:"stop_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		PhoneNumber string `json:"phone_number"`
	}
	if r.Body != nil {
		raw, _ := io.ReadAll(io.LimitReader(r.Body, 16<<10))
		if len(bytesTrimSpace(raw)) > 0 {
			if err := json.Unmarshal(raw, &req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
				return
			}
		}
	}
	// Hard recipient lock: never allow any dynamic recipient override.
	if phone := strings.TrimSpace(req.PhoneNumber); phone != "" && phone != LockedWhatsAppRecipient {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":    false,
			"error": fmt.Sprintf("recipient locked to %s only; dynamic phone numbers are forbidden", LockedWhatsAppRecipient),
		})
		return
	}

	cooldown := g.Cooldown
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	g.waMu.Lock()
	if !g.lastWATest.IsZero() && time.Since(g.lastWATest) < cooldown {
		rem := int(cooldown.Seconds() - time.Since(g.lastWATest).Seconds())
		if rem < 1 {
			rem = 1
		}
		g.waMu.Unlock()
		writeJSON(w, http.StatusTooManyRequests, map[string]any{
			"ok":                  false,
			"error":               fmt.Sprintf("rate limited: wait %ds before next WhatsApp test alert", rem),
			"retry_after_seconds": rem,
		})
		return
	}
	g.lastWATest = time.Now()
	g.waMu.Unlock()

	if g.Backend == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "error": "Bindu MQTT backend not configured"})
		return
	}
	env := StampTestAlertEnvelope(g.BinduUser, req.LineID, req.StopID, req.Title, req.Description)
	n, err := g.Backend.PublishBatch([]map[string]any{env})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"published":        n,
		"alert_type":       "TEST_ALERT",
		"severity":         "WARNING",
		"notify_whatsapp":  true,
		"locked_recipient": LockedWhatsAppRecipient,
		"producer":         env["$producer"],
	})
}

func (g *GatewayServer) handleTrafficCorridors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	p := filepath.Join(g.Artifacts.Dir(), "traffic", "madrid_bus_corridors.geojson")
	raw, err := os.ReadFile(p)
	if err != nil {
		w.Header().Set("Content-Type", "application/geo+json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"type":"FeatureCollection","features":[]}`))
		return
	}
	w.Header().Set("Content-Type", "application/geo+json; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (g *GatewayServer) handleTrafficState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	var (
		binduSQLOK  bool
		cycleID     string
		updatedAt   string
		edges       []CorridorEdgeState
		predictions []BusDelayPredictionState
		alerts      []BusDelayAlertState
	)
	if g.Backend != nil {
		if rows, err := g.Backend.QuerySQL(BuildLatestCorridorTrafficSQL()); err == nil {
			binduSQLOK = true
			cycleID, updatedAt, edges = decodeCorridorTrafficRows(rows)
		}
		if rows, err := g.Backend.QuerySQL(BuildLatestBusDelayPredictionsSQL()); err == nil {
			binduSQLOK = true
			predictions = decodeBusDelayPredictionRows(rows)
		}
		if rows, err := g.Backend.QuerySQL(BuildLatestBusDelayAlertsSQL()); err == nil {
			binduSQLOK = true
			alerts = decodeBusDelayAlertRows(rows)
		}
	}
	if edges == nil {
		edges = []CorridorEdgeState{}
	}
	if predictions == nil {
		predictions = []BusDelayPredictionState{}
	}
	if alerts == nil {
		alerts = []BusDelayAlertState{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"bindu_sql_ok": binduSQLOK,
		"cycle_id":     cycleID,
		"updated_at":   updatedAt,
		"edges":        edges,
		"predictions":  predictions,
		"alerts":       alerts,
	})
}

func (g *GatewayServer) handleTrafficMLMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	var (
		binduSQLOK bool
		metrics    *MLModelMetricsState
	)
	if g.Backend != nil {
		if rows, err := g.Backend.QuerySQL(BuildLatestMLModelMetricsSQL()); err == nil {
			binduSQLOK = true
			metrics = decodeMLModelMetricsRows(rows)
		}
	}
	if metrics == nil && g.Artifacts != nil {
		metrics = loadMLMetricsFallback(filepath.Join(g.Artifacts.Dir(), "traffic", "delay_ml_model.json"))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"bindu_sql_ok": binduSQLOK,
		"metrics":      metrics,
	})
}

func loadMLMetricsFallback(modelPath string) *MLModelMetricsState {
	raw, err := os.ReadFile(modelPath)
	if err != nil {
		return nil
	}
	var doc struct {
		Version        string               `json:"version"`
		FeatureNames   []string             `json:"feature_names"`
		TreeCount      int                  `json:"tree_count"`
		NumRealSamples int                  `json:"num_real_samples"`
		TrainedAt      string               `json:"trained_at"`
		LastMetrics    *MLModelMetricsState `json:"last_metrics"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil
	}
	if doc.LastMetrics != nil && doc.LastMetrics.ModelVersion != "" {
		m := *doc.LastMetrics
		m.Source = "artifact_fallback"
		return &m
	}
	if doc.Version == "" {
		return nil
	}
	phase := "prior_only"
	if doc.NumRealSamples >= 200 {
		phase = "pure_real"
	} else if doc.NumRealSamples >= 50 {
		phase = "hybrid"
	}
	return &MLModelMetricsState{
		ModelVersion:          doc.Version,
		FeatureCount:          len(doc.FeatureNames),
		TreeCount:             doc.TreeCount,
		TrainingPhase:         phase,
		RealObservationsCount: doc.NumRealSamples,
		DwellFeatureEnabled:   len(doc.FeatureNames) >= 19,
		TrainedAtUTC:          doc.TrainedAt,
		Source:                "artifact_fallback",
	}
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	defaultListen := strings.TrimSpace(os.Getenv("MADRIDBUS_LISTEN_ADDR"))
	if defaultListen == "" {
		defaultListen = "127.0.0.1:8789"
	}
	defaultSQL := "https://127.0.0.1:8444/api/v1/messages/sql"
	if base := strings.TrimRight(strings.TrimSpace(os.Getenv("MADRIDBUS_BINDU_URL")), "/"); base != "" {
		if strings.HasSuffix(base, "/api/v1/messages/sql") {
			defaultSQL = base
		} else {
			defaultSQL = base + "/api/v1/messages/sql"
		}
	}

	defaultPublicRO := strings.EqualFold(strings.TrimSpace(os.Getenv("MADRIDBUS_PUBLIC_READONLY")), "true") ||
		strings.TrimSpace(os.Getenv("MADRIDBUS_PUBLIC_READONLY")) == "1"

	var (
		listenAddr     = flag.String("listen", defaultListen, "HTTP listen address")
		artifactsDir   = flag.String("artifacts-dir", "", "Path to MadridBusTwin artifacts (defaults to MADRIDBUS_ARTIFACTS_DIR or /home/dtorreci/solutions/MAS-MadridBusTwin/data/artifacts)")
		savedStops     = flag.String("saved-stops", "", "Path to saved_stops.json (defaults to ~/.config/madridbus-gateway/saved_stops.json)")
		binduMQTT      = flag.String("bindu-mqtt", "127.0.0.1:1885", "Bindu official mqtt_integration TLS address")
		binduSQL       = flag.String("bindu-sql", defaultSQL, "Bindu official read-only SQL API URL")
		binduCA        = flag.String("bindu-ca", "", "Path to Bindu Cluster Root CA (.crt)")
		binduInsecure  = flag.Bool("bindu-insecure", false, "Skip TLS verification on local loopback (dev only)")
		publicReadOnly = flag.Bool("public-readonly", defaultPublicRO, "Public demo mode: hide operator phone/WhatsApp test, block POST mutations, store visitor stops in browser localStorage")
	)
	flag.Parse()

	artStore := twinstate.NewArtifactStore(*artifactsDir)
	stopsStore, err := twinstate.NewSavedStopsStore(*savedStops)
	if err != nil {
		log.Fatalf("init saved stops: %v", err)
	}

	binduUser := strings.TrimSpace(os.Getenv("BINDU_AUTH_USER"))
	binduPass := strings.TrimSpace(os.Getenv("BINDU_AUTH_PASS"))
	var backend BinduBackend
	if (binduUser != "" && binduPass != "") || strings.TrimSpace(os.Getenv("MADRIDBUS_BINDU_URL")) != "" {
		b, err := NewLiveBinduBackend(*binduMQTT, *binduSQL, binduUser, binduPass, *binduCA, *binduInsecure)
		if err != nil {
			log.Fatalf("init Bindu backend: %v", err)
		}
		backend = b
	} else {
		log.Printf("WARNING: BINDU_AUTH_USER/BINDU_AUTH_PASS not set; running with Bindu SQL/MQTT unavailable (ledger_backed=false)")
		backend = &UnavailableBinduBackend{Reason: "BINDU_AUTH_USER/BINDU_AUTH_PASS not configured"}
	}

	srv := &GatewayServer{
		Artifacts:      artStore,
		SavedStops:     stopsStore,
		Backend:        backend,
		BinduUser:      binduUser,
		Cooldown:         30 * time.Second,
		SnapshotCacheTTL: 3 * time.Second,
		PublicReadOnly:   *publicReadOnly,
	}

	httpSrv := &http.Server{
		Addr:              *listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	bCount, lCount, sCount := artStore.Stats()
	log.Printf("madridbus-gateway listening on %s (artifacts=%s buildings=%d lines=%d stops=%d saved_stops=%s)",
		*listenAddr, artStore.Dir(), bCount, lCount, sCount, stopsStore.Path())
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
