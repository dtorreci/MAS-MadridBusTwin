package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const authorizedWhatsAppRecipient = "[Phone-here]"

func workspaceRoot(t *testing.T) string {
	t.Helper()
	if env := os.Getenv("MADRIDBUS_ROOT"); env != "" {
		return filepath.Clean(env)
	}
	wd, err := os.Getwd()
	if err == nil {
		cur := wd
		for i := 0; i < 6; i++ {
			if _, err := os.Stat(filepath.Join(cur, "solution.json")); err == nil {
				return cur
			}
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}
	return wd
}

func isWithinSubdir(root, path, relSubdir string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	target := filepath.ToSlash(strings.TrimSuffix(relSubdir, "/"))
	return rel == target || strings.HasPrefix(rel, target+"/")
}

// TestOfficialBinduInterfacesOnly scans source, script, and config files
// in MAS-MadridBusTwin for zero references/accesses to Bindu internal SQLite DBs
// or direct internal runtime plugin/config directory edits.
func TestOfficialBinduInterfacesOnly(t *testing.T) {
	root := workspaceRoot(t)

	// Constructed dynamically so this test file contains zero literal forbidden strings.
	forbidden := []struct {
		label string
		value string
	}{
		{"Bindu internal SQLite DB", "bindu_" + "messages.db"},
		{"Bindu runtime data path", "runtime/" + "data"},
		{"CLI/driver for SQLite", "sql" + "ite3"},
		{"direct internal plugins dir", "plugins." + "d"},
		{"direct ~/.bindu runtime config path", ".bindu/root/runtime/" + "config"},
	}

	allowedCodeExts := map[string]bool{
		".go": true, ".sh": true, ".json": true, ".mod": true, ".sum": true,
		".js": true, ".html": true, ".css": true, ".yaml": true, ".yml": true,
		".sql": true, ".toml": true, ".env": true, ".txt": true, ".conf": true,
	}

	var violations []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == ".git" || isWithinSubdir(root, path, "data/artifacts") || isWithinSubdir(root, path, "tools/tests") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "maplibre-gl.js" || d.Name() == "deck.gl.min.js" {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext != "" && !allowedCodeExts[ext] {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lower := strings.ToLower(string(raw))
		for _, f := range forbidden {
			if strings.Contains(lower, strings.ToLower(f.value)) {
				rel, _ := filepath.Rel(root, path)
				violations = append(violations, fmt.Sprintf("%s contains forbidden internal Bindu reference (%s)", rel, f.label))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk workspace: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("official Bindu interface violation(s) detected:\n%s", strings.Join(violations, "\n"))
	}

	deployScript := filepath.Join(root, "deploy_mas_solution.sh")
	if raw, err := os.ReadFile(deployScript); err == nil {
		s := string(raw)
		if !strings.Contains(s, "bindu-studio") {
			t.Errorf("deploy_mas_solution.sh must use official bindu-studio CLI")
		}
		if !strings.Contains(s, "merge") {
			t.Errorf("deploy_mas_solution.sh must use non-destructive merge")
		}
	}
}

// TestWhatsAppRecipientPlaceholder verifies that ANY E.164 phone number (+[0-9]{8,})
// anywhere in MAS-MadridBusTwin is absent, and that
// poc_cel_reactor_config.json uses '[Phone-here]' with epc_hex and SQL cooldown.
func TestWhatsAppRecipientPlaceholder(t *testing.T) {
	root := workspaceRoot(t)
	phoneRE := regexp.MustCompile(`\+[0-9]{8,}`)

	var violations []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == ".git" || isWithinSubdir(root, path, "data/artifacts") || isWithinSubdir(root, path, "tools/tests") {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "maplibre-gl.js" || d.Name() == "deck.gl.min.js" {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > 5*1024*1024 {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		matches := phoneRE.FindAllString(string(raw), -1)
		for _, m := range matches {
			if m != authorizedWhatsAppRecipient {
				rel, _ := filepath.Rel(root, path)
				violations = append(violations, fmt.Sprintf("%s contains unauthorized phone number %q (only %s allowed)", rel, m, authorizedWhatsAppRecipient))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk workspace for E.164 phone scan: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("phone recipient placeholder check failed:\n%s", strings.Join(violations, "\n"))
	}

	celPath := filepath.Join(root, "poc_cel_reactor_config.json")
	rawCEL, err := os.ReadFile(celPath)
	if err != nil {
		t.Fatalf("expected %s to exist for recipient check: %v", celPath, err)
	}

	var celDoc map[string]any
	if err := json.Unmarshal(rawCEL, &celDoc); err != nil {
		t.Fatalf("parse %s: %v", celPath, err)
	}

	var rawReactors []any
	if fields, ok := celDoc["fields"].(map[string]any); ok {
		rawReactors, _ = fields["reactors"].([]any)
	}
	if len(rawReactors) == 0 {
		rawReactors, _ = celDoc["reactors"].([]any)
	}
	if len(rawReactors) == 0 {
		t.Fatalf("%s has no reactors array (checked fields.reactors and reactors)", celPath)
	}

	foundWhatsAppBridge := false
	foundDelayDetector := false
	for _, item := range rawReactors {
		r, ok := item.(map[string]any)
		if !ok {
			continue
		}
		outType, _ := r["output_message_type"].(string)
		if outType == "SendWhatsAppRequest" {
			foundWhatsAppBridge = true
			mapping, _ := r["transformation_expression"].(map[string]any)
			if mapping == nil {
				mapping, _ = r["payload_mapping"].(map[string]any)
			}
			if mapping == nil {
				t.Fatalf("SendWhatsAppRequest reactor missing transformation_expression/payload_mapping")
			}
			phoneExpr, _ := mapping["phone_number"].(string)
			expectedLiteral := fmt.Sprintf("'%s'", authorizedWhatsAppRecipient)
			if strings.TrimSpace(phoneExpr) != expectedLiteral {
				t.Fatalf("WhatsApp reactor phone_number = %q, want strictly hardcoded %q", phoneExpr, expectedLiteral)
			}
			epcExpr, _ := mapping["epc_hex"].(string)
			if strings.TrimSpace(epcExpr) == "" {
				t.Fatalf("WhatsApp reactor must define deterministic epc_hex for anti-spam cooldown")
			}
		}
		if outType == "TransitAlertEvent" {
			foundDelayDetector = true
			cq, _ := r["context_query"].(string)
			if strings.TrimSpace(cq) == "" || !strings.Contains(strings.ToLower(cq), "datetime") {
				t.Fatalf("TransitAlertEvent delay detector must enforce SQL context_query cooldown, got %q", cq)
			}
		}
	}
	if !foundWhatsAppBridge {
		t.Fatalf("%s missing SendWhatsAppRequest reactor", celPath)
	}
	if !foundDelayDetector {
		t.Fatalf("%s missing TransitAlertEvent delay detector reactor with cooldown", celPath)
	}
}

// TestDemoModeDependencies verifies pure-Go stdlib dependency hygiene:
// - tools/go.mod has zero external third-party Go modules (pure Go stdlib)
// - bindu-madridbus-plugin/go.mod only references local bindunet replace
// - zero .py / .R / Playwright / npm artifacts in MAS-MadridBusTwin
func TestDemoModeDependencies(t *testing.T) {
	root := workspaceRoot(t)

	toolsModPath := filepath.Join(root, "tools", "go.mod")
	toolsMod, err := os.ReadFile(toolsModPath)
	if err != nil {
		t.Fatalf("missing %s: %v", toolsModPath, err)
	}
	if reqs := parseGoModRequires(string(toolsMod)); len(reqs) > 0 {
		t.Fatalf("dependency policy violation: tools/go.mod must have ZERO third-party requires, found %v", reqs)
	}

	pluginModPath := filepath.Join(root, "bindu-madridbus-plugin", "go.mod")
	pluginMod, err := os.ReadFile(pluginModPath)
	if err != nil {
		t.Fatalf("missing %s: %v", pluginModPath, err)
	}
	pluginText := string(pluginMod)
	for _, req := range parseGoModRequires(pluginText) {
		if req != "bindunet" {
			t.Fatalf("dependency policy violation: bindu-madridbus-plugin/go.mod has disallowed dependency %q (only local bindunet allowed)", req)
		}
	}
	if !strings.Contains(pluginText, "replace bindunet =>") {
		t.Fatalf("bindu-madridbus-plugin/go.mod must use local replace for bindunet")
	}

	bannedExts := map[string]bool{
		".py": true, ".r": true, ".rmd": true, ".ipynb": true,
	}
	bannedNames := map[string]bool{
		"package.json": true, "package-lock.json": true, "yarn.lock": true,
		"pnpm-lock.yaml": true, "requirements.txt": true, "pyproject.toml": true,
	}

	var violations []string
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" || isWithinSubdir(root, path, "data/artifacts") || isWithinSubdir(root, path, "tools/tests") {
				if d.Name() == "node_modules" {
					rel, _ := filepath.Rel(root, path)
					violations = append(violations, fmt.Sprintf("banned node_modules directory: %s", rel))
				}
				return filepath.SkipDir
			}
			return nil
		}
		nameLower := strings.ToLower(d.Name())
		extLower := strings.ToLower(filepath.Ext(d.Name()))
		rel, _ := filepath.Rel(root, path)
		if bannedExts[extLower] || bannedNames[nameLower] || strings.Contains(nameLower, "playwright") {
			violations = append(violations, fmt.Sprintf("banned demo-mode artifact: %s", rel))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk workspace for demo mode check: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("dependency policy violation(s):\n%s", strings.Join(violations, "\n"))
	}
}

func parseGoModRequires(content string) []string {
	var reqs []string
	inBlock := false
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "require (") || line == "require(" {
			inBlock = true
			continue
		}
		if inBlock && line == ")" {
			inBlock = false
			continue
		}
		if inBlock {
			fields := strings.Fields(line)
			if len(fields) >= 1 {
				reqs = append(reqs, fields[0])
			}
			continue
		}
		if strings.HasPrefix(line, "require ") {
			fields := strings.Fields(strings.TrimPrefix(line, "require "))
			if len(fields) >= 1 {
				reqs = append(reqs, fields[0])
			}
		}
	}
	return reqs
}

// TestGateway3DViewerHeadlessChrome exercises the madridbus-gateway HTTP API
// contracts and drives /usr/bin/google-chrome in headless mode via pure-Go CDP
// to verify zero console/page errors, 3D rendering, camera state machine
// transitions (FOLLOW_CRUISE <-> STOP_OVERVIEW and FREE_ORBIT yield), line
// filtering, and the Saved Stops + next arrivals panel.
func TestGateway3DViewerHeadlessChrome(t *testing.T) {
	root := workspaceRoot(t)
	baseURL := strings.TrimRight(os.Getenv("MADRIDBUS_E2E_LIVE_URL"), "/")
	requireLedger := os.Getenv("MADRIDBUS_E2E_REQUIRE_LEDGER") == "1"

	var cleanupGateway func()
	if baseURL == "" {
		baseURL, cleanupGateway = startManagedGateway(t, root)
		defer cleanupGateway()
	}

	httpClient := &http.Client{Timeout: 10 * time.Second}

	// 1. Verify /healthz contract.
	health := getJSONMap(t, httpClient, baseURL+"/healthz")
	if okVal, _ := health["ok"].(bool); !okVal {
		t.Fatalf("/healthz ok != true: %+v", health)
	}
	if tm, _ := health["telemetry_mode"].(string); strings.TrimSpace(tm) == "" {
		t.Fatalf("/healthz missing telemetry_mode: %+v", health)
	}
	for _, key := range []string{"service", "ledger_backed", "bindu_sql_ok", "buildings_indexed", "gtfs_lines", "gtfs_stops"} {
		if _, exists := health[key]; !exists {
			t.Fatalf("/healthz missing required field %q: %+v", key, health)
		}
	}
	if requireLedger {
		if lb, _ := health["ledger_backed"].(bool); !lb {
			t.Fatalf("MADRIDBUS_E2E_REQUIRE_LEDGER=1 but /healthz ledger_backed=false: %+v", health)
		}
		if bsql, _ := health["bindu_sql_ok"].(bool); !bsql {
			t.Fatalf("MADRIDBUS_E2E_REQUIRE_LEDGER=1 but /healthz bindu_sql_ok=false: %+v", health)
		}
	}

	// 2. Verify /api/v1/network contract.
	netMap := getJSONMap(t, httpClient, baseURL+"/api/v1/network")
	if len(netMap) == 0 {
		t.Fatalf("/api/v1/network returned empty JSON object")
	}

	// 3. Verify /api/v1/buildings viewport-clipped GeoJSON contract (<= 3,500 features).
	bldgURL := baseURL + "/api/v1/buildings?minLon=-3.710&minLat=40.410&maxLon=-3.685&maxLat=40.430"
	bldgGeo := getJSONMap(t, httpClient, bldgURL)
	if typ, _ := bldgGeo["type"].(string); typ != "FeatureCollection" {
		t.Fatalf("/api/v1/buildings type = %q, want FeatureCollection", typ)
	}
	features, _ := bldgGeo["features"].([]any)
	if len(features) > 3500 {
		t.Fatalf("/api/v1/buildings returned %d features, exceeds cap 3500", len(features))
	}

	// 4. Verify /api/v1/twin/state contract.
	twinState := getJSONMap(t, httpClient, baseURL+"/api/v1/twin/state?lines=1,27&stops=72,85,188")
	for _, key := range []string{"ledger_backed", "bindu_sql_ok", "last_ledger_sync", "telemetry_mode"} {
		if _, exists := twinState[key]; !exists {
			t.Fatalf("/api/v1/twin/state missing required field %q: %+v", key, twinState)
		}
	}
	if requireLedger {
		if lb, _ := twinState["ledger_backed"].(bool); !lb {
			t.Fatalf("MADRIDBUS_E2E_REQUIRE_LEDGER=1 but /api/v1/twin/state ledger_backed=false")
		}
	}

	// 5. Verify /api/v1/stops/saved contract.
	savedResp, err := httpClient.Get(baseURL + "/api/v1/stops/saved")
	if err != nil {
		t.Fatalf("GET /api/v1/stops/saved: %v", err)
	}
	savedBody, _ := io.ReadAll(savedResp.Body)
	_ = savedResp.Body.Close()
	if savedResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/stops/saved status=%d body=%s", savedResp.StatusCode, string(savedBody))
	}

	// 6. Verify GET / HTML, CSP worker-src blob:, and BFF isolation (zero Bindu creds/SQL URL leak).
	rootResp, err := httpClient.Get(baseURL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	rootHTMLBytes, _ := io.ReadAll(rootResp.Body)
	_ = rootResp.Body.Close()
	if rootResp.StatusCode != http.StatusOK {
		t.Fatalf("GET / status=%d", rootResp.StatusCode)
	}
	csp := rootResp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "worker-src") || !strings.Contains(csp, "blob:") {
		t.Fatalf("Content-Security-Policy must allow MapLibre blob: workers, got %q", csp)
	}
	rootHTML := string(rootHTMLBytes)
	if strings.Contains(rootHTML, "/api/v1/messages/sql") || strings.Contains(rootHTML, "127.0.0.1:8444") {
		t.Fatalf("BFF security violation: HTML leaks Bindu SQL endpoint directly to browser")
	}

	// 7. Drive /usr/bin/google-chrome headless via pure-Go CDP.
	sess, err := startHeadlessChrome(chromeBinaryPath(), t.TempDir())
	if err != nil {
		t.Fatalf("start headless chrome: %v", err)
	}
	defer sess.Close()

	if _, err := sess.Call("Runtime.enable", nil, 5*time.Second); err != nil {
		t.Fatalf("CDP Runtime.enable: %v", err)
	}
	if _, err := sess.Call("Page.enable", nil, 5*time.Second); err != nil {
		t.Fatalf("CDP Page.enable: %v", err)
	}
	if _, err := sess.Call("Log.enable", nil, 5*time.Second); err != nil {
		t.Fatalf("CDP Log.enable: %v", err)
	}
	if _, err := sess.Call("Page.navigate", map[string]any{"url": baseURL + "/"}, 15*time.Second); err != nil {
		t.Fatalf("CDP Page.navigate: %v", err)
	}

	// Poll for viewer readiness (canvas non-zero + debug hook initialized).
	var readyState map[string]any
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var probe map[string]any
		err := sess.Eval(`(() => {
			const c = document.querySelector('canvas');
			const r = c ? c.getBoundingClientRect() : null;
			const dbg = window.__MADRID_TWIN_DEBUG__ || null;
			const st = (dbg && typeof dbg.getState === 'function') ? dbg.getState() : {};
			return {
				ready: document.readyState,
				hasCanvas: !!c,
				canvasW: r ? Math.round(r.width) : 0,
				canvasH: r ? Math.round(r.height) : 0,
				hasDebug: !!dbg,
				vehicleCount: Number(st.vehicleCount || 0),
				buildingCount: Number(st.buildingCount || 0),
				savedStopsCount: Number(st.savedStopsCount || 0),
				cameraMode: st.cameraMode || (dbg ? dbg.cameraMode : '') || '',
				textLen: document.body ? document.body.innerText.trim().length : 0
			};
		})()`, 5*time.Second, &probe)
		if err == nil {
			if hasC, _ := probe["hasCanvas"].(bool); hasC {
				cw, _ := probe["canvasW"].(float64)
				ch, _ := probe["canvasH"].(float64)
				hasDbg, _ := probe["hasDebug"].(bool)
				vc, _ := probe["vehicleCount"].(float64)
				bc, _ := probe["buildingCount"].(float64)
				sc, _ := probe["savedStopsCount"].(float64)
				if cw > 100 && ch > 100 && hasDbg && vc > 0 && bc > 0 && sc > 0 {
					readyState = probe
					break
				}
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	if readyState == nil {
		ce, pe := sess.SnapshotConsoleAndPageErrors()
		t.Fatalf("3D viewer did not become ready with canvas + window.__MADRID_TWIN_DEBUG__; consoleErrors=%v pageErrors=%v", ce, pe)
	}

	// Give async tile/twin fetches a moment to settle and confirm 0 errors.
	time.Sleep(1500 * time.Millisecond)

	// 8. Verify camera state machine transitions (FOLLOW_CRUISE <-> STOP_OVERVIEW and FREE_ORBIT yield).
	var camReport struct {
		InitialMode    string  `json:"initialMode"`
		DwellMode      string  `json:"dwellMode"`
		DwellZoom      float64 `json:"dwellZoom"`
		ResumeMode     string  `json:"resumeMode"`
		ResumeZoom     float64 `json:"resumeZoom"`
		OrbitMode      string  `json:"orbitMode"`
		PostPollMode   string  `json:"postPollMode"`
		RefollowMode   string  `json:"refollowMode"`
		BadgeVisible   bool    `json:"badgeVisible"`
		FilterApplied  bool    `json:"filterApplied"`
		SavedStopsRows int     `json:"savedStopsRows"`
		ArrivalsCount  int     `json:"arrivalsCount"`
		VehicleCount   int     `json:"vehicleCount"`
		BuildingCount  int     `json:"buildingCount"`
		FailureReason  string  `json:"failureReason"`
	}

	err = sess.Eval(`(async () => {
		const dbg = window.__MADRID_TWIN_DEBUG__;
		const waitMs = (ms) => new Promise((r) => setTimeout(r, ms));
		const getMode = () => {
			if (typeof dbg.getState === 'function') return dbg.getState().cameraMode;
			return dbg.cameraMode || '';
		};
		const getZoom = () => {
			if (typeof dbg.getState === 'function' && dbg.getState().zoom !== undefined) return Number(dbg.getState().zoom);
			if (dbg.map && typeof dbg.map.getZoom === 'function') return Number(dbg.map.getZoom());
			return 0;
		};

		// Pause background /api/v1/twin/state polling only during deterministic dwell simulation.
		const origFetch = window.fetch.bind(window);
		let pauseTwinPoll = true;
		window.fetch = (input, init) => {
			const u = typeof input === 'string' ? input : (input && input.url ? input.url : '');
			if (pauseTwinPoll && u.includes('/api/v1/twin/state')) {
				return new Promise(() => {});
			}
			return origFetch(input, init);
		};

		try {
			// Pick a MOVING vehicle (followFirstVehicle also prefers MOVING).
			const vehicles = typeof dbg.getVehicles === 'function' ? (dbg.getVehicles() || []) : [];
			const moving = vehicles.find(v => v && v.dwell_state !== 'DWELLING_AT_STOP');
			if (moving && typeof dbg.followVehicle === 'function') {
				dbg.followVehicle(moving.vehicle_id);
			} else if (typeof dbg.followFirstVehicle === 'function') {
				dbg.followFirstVehicle();
				if (typeof dbg.simulateDwellState === 'function') dbg.simulateDwellState('MOVING');
			} else {
				const followBtn = document.querySelector('[data-action="follow-bus"], #btn-follow-bus');
				if (followBtn) followBtn.click();
			}
			await waitMs(150);
			var initialMode = getMode();

			// Drive DWELLING_AT_STOP -> STOP_OVERVIEW -> MOVING -> FOLLOW_CRUISE
			if (typeof dbg.simulateDwellState === 'function') {
				dbg.simulateDwellState('DWELLING_AT_STOP');
			} else if (typeof dbg.applyVehicleState === 'function') {
				dbg.applyVehicleState({ dwell_state: 'DWELLING_AT_STOP', speed_kmh: 0 });
			}
			await waitMs(150);
			var dwellMode = getMode();
			var dwellZoom = getZoom();

			if (typeof dbg.simulateDwellState === 'function') {
				dbg.simulateDwellState('MOVING');
			} else if (typeof dbg.applyVehicleState === 'function') {
				dbg.applyVehicleState({ dwell_state: 'MOVING', speed_kmh: 24 });
			}
			await waitMs(150);
			var resumeMode = getMode();
			var resumeZoom = getZoom();
		} finally {
			pauseTwinPoll = false;
			window.fetch = origFetch;
		}

		// Trigger Fly to Stop -> FREE_ORBIT and confirm refresh does NOT yank camera back
		const flyBtn = document.querySelector('[data-action="fly-to-stop"], .fly-to-stop-btn, button[data-stop-id]');
		if (flyBtn) {
			flyBtn.click();
		} else if (typeof dbg.flyToStop === 'function') {
			dbg.flyToStop('72');
		}
		await waitMs(200);
		const orbitMode = getMode();

		if (typeof dbg.refreshTwinState === 'function') {
			await dbg.refreshTwinState();
		}
		await waitMs(150);
		const postPollMode = getMode();

		// Re-engage Follow Bus on a MOVING vehicle
		const freshVehicles = typeof dbg.getVehicles === 'function' ? (dbg.getVehicles() || []) : [];
		const freshMoving = freshVehicles.find(v => v && v.dwell_state !== 'DWELLING_AT_STOP');
		if (freshMoving && typeof dbg.followVehicle === 'function') {
			dbg.followVehicle(freshMoving.vehicle_id);
		} else {
			const followBtn = document.querySelector('[data-action="follow-bus"], #btn-follow-bus');
			if (followBtn) followBtn.click();
			else if (typeof dbg.followFirstVehicle === 'function') dbg.followFirstVehicle();
			if (typeof dbg.simulateDwellState === 'function') dbg.simulateDwellState('MOVING');
		}
		await waitMs(150);
		const refollowMode = getMode();

		// Check HUD badge visibility
		const bodyText = document.body.innerText || '';
		const badgeVisible = /FOLLOW_CRUISE|STOP_OVERVIEW|FREE_ORBIT/.test(bodyText);

		// Verify line filter interaction
		let filterApplied = false;
		const lineInput = document.querySelector('#line-filter, [data-testid="line-filter"], input[name="lineFilter"], select#line-select');
		if (lineInput) {
			lineInput.value = '1';
			lineInput.dispatchEvent(new Event('input', { bubbles: true }));
			lineInput.dispatchEvent(new Event('change', { bubbles: true }));
			filterApplied = true;
		} else {
			const lineBtn = document.querySelector('[data-line-id], .line-chip');
			if (lineBtn) {
				lineBtn.click();
				filterApplied = true;
			}
		}

		const st = typeof dbg.getState === 'function' ? dbg.getState() : {};
		const savedStopsRows = document.querySelectorAll('[data-stop-item], .saved-stop-item, .saved-stop-card, [data-stop-id]').length;
		const arrivalsCount = document.querySelectorAll('[data-arrival-item], .arrival-row, .arrival-item').length;

		return {
			initialMode,
			dwellMode,
			dwellZoom,
			resumeMode,
			resumeZoom,
			orbitMode,
			postPollMode,
			refollowMode,
			badgeVisible,
			filterApplied,
			savedStopsRows,
			arrivalsCount,
			vehicleCount: Number(st.vehicleCount || 0),
			buildingCount: Number(st.buildingCount || 0),
			failureReason: ''
		};
	})()`, 15*time.Second, &camReport)
	if err != nil {
		t.Fatalf("evaluate 3D viewer camera/DOM checks: %v", err)
	}
	t.Logf("3D viewer report: initial=%s dwell=%s(zoom=%.2f) resume=%s(zoom=%.2f) orbit=%s postPoll=%s refollow=%s vehicles=%d buildings=%d savedStops=%d arrivals=%d",
		camReport.InitialMode, camReport.DwellMode, camReport.DwellZoom, camReport.ResumeMode, camReport.ResumeZoom,
		camReport.OrbitMode, camReport.PostPollMode, camReport.RefollowMode, camReport.VehicleCount, camReport.BuildingCount,
		camReport.SavedStopsRows, camReport.ArrivalsCount)
	if camReport.BuildingCount == 0 {
		t.Errorf("expected 3D buildings loaded in viewer (buildingCount == 0)")
	}
	if camReport.VehicleCount == 0 {
		t.Errorf("expected buses loaded in viewer (vehicleCount == 0)")
	}

	if !camReport.BadgeVisible {
		t.Errorf("expected HUD camera mode badge (FOLLOW_CRUISE/STOP_OVERVIEW/FREE_ORBIT) visible in DOM")
	}
	if camReport.InitialMode != "FOLLOW_CRUISE" {
		t.Errorf("initial camera mode = %q, want FOLLOW_CRUISE", camReport.InitialMode)
	}
	if camReport.DwellMode != "STOP_OVERVIEW" {
		t.Errorf("dwell camera mode = %q, want STOP_OVERVIEW", camReport.DwellMode)
	}
	if camReport.ResumeMode != "FOLLOW_CRUISE" {
		t.Errorf("resume camera mode = %q, want FOLLOW_CRUISE", camReport.ResumeMode)
	}
	if camReport.OrbitMode != "FREE_ORBIT" {
		t.Errorf("Fly-to-Stop camera mode = %q, want FREE_ORBIT", camReport.OrbitMode)
	}
	if camReport.PostPollMode != "FREE_ORBIT" {
		t.Errorf("camera mode after poll = %q, want FREE_ORBIT (must not yank back)", camReport.PostPollMode)
	}
	if camReport.RefollowMode != "FOLLOW_CRUISE" {
		t.Errorf("re-follow camera mode = %q, want FOLLOW_CRUISE", camReport.RefollowMode)
	}
	if !camReport.FilterApplied {
		t.Errorf("expected interactive line filter control in DOM")
	}
	if camReport.SavedStopsRows == 0 {
		t.Errorf("expected Saved Stops panel entries in DOM")
	}

	// 9. Verify zero console.error and zero uncaught page exceptions.
	consoleErrs, pageErrs := sess.SnapshotConsoleAndPageErrors()
	if len(consoleErrs) > 0 {
		t.Fatalf("browser logged %d console.error event(s):\n%s", len(consoleErrs), strings.Join(consoleErrs, "\n"))
	}
	if len(pageErrs) > 0 {
		t.Fatalf("browser threw %d uncaught page exception(s):\n%s", len(pageErrs), strings.Join(pageErrs, "\n"))
	}
}

func getJSONMap(t *testing.T, client *http.Client, targetURL string) map[string]any {
	t.Helper()
	resp, err := client.Get(targetURL)
	if err != nil {
		t.Fatalf("GET %s: %v", targetURL, err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status=%d body=%s", targetURL, resp.StatusCode, string(body))
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("GET %s invalid JSON (%v): %s", targetURL, err, string(body))
	}
	return out
}

func startManagedGateway(t *testing.T, root string) (string, func()) {
	t.Helper()
	toolsDir := filepath.Join(root, "tools")
	gwPkgDir := filepath.Join(toolsDir, "cmd", "madridbus-gateway")
	if _, err := os.Stat(gwPkgDir); err != nil {
		t.Fatalf("madridbus-gateway package missing at %s (M4 not built yet and MADRIDBUS_E2E_LIVE_URL unset): %v", gwPkgDir, err)
	}

	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "madridbus-gateway")
	buildCmd := exec.Command("go", "build", "-o", binPath, "./cmd/madridbus-gateway")
	buildCmd.Dir = toolsDir
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build ./cmd/madridbus-gateway failed: %v\n%s", err, string(out))
	}

	artifactsDir := filepath.Join(root, "data", "artifacts")
	if _, err := os.Stat(filepath.Join(artifactsDir, "gtfs_catalog.json")); err != nil {
		artifactsDir = prepareFixtureArtifacts(t, tmpDir)
	}

	// Minimal Bindu SQL stub server so managed test never depends on cluster credentials.
	binduStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/messages/sql":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"rows":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	port, err := pickFreePort()
	if err != nil {
		binduStub.Close()
		t.Fatalf("pick free port: %v", err)
	}
	listenAddr := fmt.Sprintf("127.0.0.1:%d", port)
	homeDir := filepath.Join(tmpDir, "home")
	_ = os.MkdirAll(homeDir, 0o700)

	cmd := exec.Command(binPath)
	var logBuf bytes.Buffer
	cmd.Stdout = &logBuf
	cmd.Stderr = &logBuf
	cmd.Env = append(os.Environ(),
		"HOME="+homeDir,
		"MADRIDBUS_LISTEN_ADDR="+listenAddr,
		"MADRIDBUS_ARTIFACTS_DIR="+artifactsDir,
		"MADRIDBUS_BINDU_URL="+binduStub.URL,
	)
	if err := cmd.Start(); err != nil {
		binduStub.Close()
		t.Fatalf("start madridbus-gateway: %v", err)
	}

	baseURL := "http://" + listenAddr
	client := &http.Client{Timeout: time.Second}
	ready := false
	for i := 0; i < 80; i++ {
		if resp, err := client.Get(baseURL + "/healthz"); err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				ready = true
				break
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	if !ready {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		binduStub.Close()
		t.Fatalf("madridbus-gateway did not become healthy on %s; logs:\n%s", baseURL, logBuf.String())
	}

	cleanup := func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		binduStub.Close()
	}
	return baseURL, cleanup
}

func prepareFixtureArtifacts(t *testing.T, baseDir string) string {
	t.Helper()
	artDir := filepath.Join(baseDir, "artifacts")
	tilesDir := filepath.Join(artDir, "buildings_tiles")
	if err := os.MkdirAll(tilesDir, 0o755); err != nil {
		t.Fatalf("mkdir fixture tiles: %v", err)
	}

	// Minimal fixture for Madrid Cibeles / Gran Via area so unit E2E runs cleanly
	// even prior to full Catastro/GTFS download.
	bldgIndex := `{
  "total_buildings": 2,
  "bbox": [-3.705, 40.415, -3.690, 40.425],
  "tile_step_deg": 0.01,
  "tiles": [{"gx": -370, "gy": 4041, "file": "-370_4041.json", "count": 2}]
}`
	if err := os.WriteFile(filepath.Join(artDir, "buildings_index.json"), []byte(bldgIndex), 0o644); err != nil {
		t.Fatalf("write fixture buildings_index.json: %v", err)
	}
	tileGeo := `{
  "type": "FeatureCollection",
  "features": [
    {"type": "Feature", "properties": {"id": "ES.SDGC.BU.28900.1", "height_m": 28.8, "floors": 9}, "geometry": {"type": "Polygon", "coordinates": [[[-3.6935,40.4185],[-3.6928,40.4185],[-3.6928,40.4192],[-3.6935,40.4192],[-3.6935,40.4185]]]}},
    {"type": "Feature", "properties": {"id": "ES.SDGC.BU.28900.2", "height_m": 19.2, "floors": 6}, "geometry": {"type": "Polygon", "coordinates": [[[-3.6960,40.4190],[-3.6952,40.4190],[-3.6952,40.4196],[-3.6960,40.4196],[-3.6960,40.4190]]]}}
  ]
}`
	if err := os.WriteFile(filepath.Join(tilesDir, "-370_4041.json"), []byte(tileGeo), 0o644); err != nil {
		t.Fatalf("write fixture tile: %v", err)
	}

	gtfsCatalog := `{
  "generated_at": "2026-12-10T14:00:00Z",
  "routes": [
    {"line_id": "1", "line_label": "1", "route_long_name": "Cristo Rey - Prosperidad", "route_color": "1d4ed8", "is_night_owl": false},
    {"line_id": "27", "line_label": "27", "route_long_name": "Embajadores - Plaza de Castilla", "route_color": "0f766e", "is_night_owl": false}
  ],
  "stops": [
    {"stop_id": "72", "stop_name": "Cibeles", "lat": 40.4192, "lon": -3.6931},
    {"stop_id": "85", "stop_name": "Atocha", "lat": 40.4086, "lon": -3.6922},
    {"stop_id": "188", "stop_name": "Moncloa", "lat": 40.4352, "lon": -3.7191}
  ],
  "shapes": {
    "1": [[-3.702, 40.420], [-3.6931, 40.4192], [-3.685, 40.424]],
    "27": [[-3.6922, 40.4086], [-3.6931, 40.4192], [-3.6892, 40.4669]]
  }
}`
	if err := os.WriteFile(filepath.Join(artDir, "gtfs_catalog.json"), []byte(gtfsCatalog), 0o644); err != nil {
		t.Fatalf("write fixture gtfs_catalog.json: %v", err)
	}
	return artDir
}
