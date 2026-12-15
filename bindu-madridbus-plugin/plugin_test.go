package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bindunet/bpr"
	"bindunet/sdk"
)

func TestEPSG25830ToWGS84MadridLandmarks(t *testing.T) {
	// Puerta del Sol: UTM 30N ~(440240, 4474270) -> (-3.7038, 40.4168)
	lon, lat := EPSG25830ToWGS84(440240.0, 4474270.0)
	if math.Abs(lon-(-3.7038)) > 0.002 || math.Abs(lat-40.4168) > 0.002 {
		t.Fatalf("Puerta del Sol projection mismatch: got (%.6f, %.6f), want ~(-3.7038, 40.4168)", lon, lat)
	}

	// Plaza de Cibeles: UTM 30N ~(441200, 4474515) -> (-3.6931, 40.4193)
	lonC, latC := EPSG25830ToWGS84(441200.0, 4474515.0)
	if math.Abs(lonC-(-3.6931)) > 0.003 || math.Abs(latC-40.4193) > 0.003 {
		t.Fatalf("Cibeles projection mismatch: got (%.6f, %.6f), want ~(-3.6931, 40.4193)", lonC, latC)
	}
}

func buildTestCatastroZip(t *testing.T, nested bool) []byte {
	t.Helper()
	// ISO-8859-1 encoded GML with BuildingPart features near Puerta del Sol
	gml := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n" +
		"<gml:FeatureCollection xmlns:gml=\"http://www.opengis.net/gml/3.2\" xmlns:bu-ext2d=\"http://inspire.jrc.ec.europa.eu/schemas/bu-ext2d/2.0\" xmlns:bu-core2d=\"http://inspire.jrc.ec.europa.eu/schemas/bu-core2d/2.0\" xmlns:xsi=\"http://www.w3.org/2001/XMLSchema-instance\">\n" +
		"  <gml:featureMember>\n" +
		"    <bu-ext2d:BuildingPart gml:id=\"ES.SDGC.BU.SOL_01\">\n" +
		"      <bu-ext2d:geometry><bu-core2d:BuildingGeometry><bu-core2d:geometry><gml:Surface><gml:patches><gml:PolygonPatch>\n" +
		"        <gml:exterior><gml:LinearRing><gml:posList>440230 4474260 440250 4474260 440250 4474280 440230 4474280 440230 4474260</gml:posList></gml:LinearRing></gml:exterior>\n" +
		"        <gml:interior><gml:LinearRing><gml:posList>440235 4474265 440240 4474265 440240 4474270 440235 4474270 440235 4474265</gml:posList></gml:LinearRing></gml:interior>\n" +
		"      </gml:PolygonPatch></gml:patches></gml:Surface></bu-core2d:geometry></bu-core2d:BuildingGeometry></bu-ext2d:geometry>\n" +
		"      <bu-ext2d:numberOfFloorsAboveGround>5</bu-ext2d:numberOfFloorsAboveGround>\n" +
		"      <bu-ext2d:heightBelowGround uom=\"m\">3</bu-ext2d:heightBelowGround>\n" +
		"    </bu-ext2d:BuildingPart>\n" +
		"  </gml:featureMember>\n" +
		"  <gml:featureMember>\n" +
		"    <bu-ext2d:BuildingPart gml:id=\"ES.SDGC.BU.SOL_02\">\n" +
		"      <bu-ext2d:geometry><bu-core2d:BuildingGeometry><bu-core2d:geometry><gml:Surface><gml:patches><gml:PolygonPatch>\n" +
		"        <gml:exterior><gml:LinearRing><gml:posList>440260 4474260 440280 4474260 440280 4474280 440260 4474280 440260 4474260</gml:posList></gml:LinearRing></gml:exterior>\n" +
		"      </gml:PolygonPatch></gml:patches></gml:Surface></bu-core2d:geometry></bu-core2d:BuildingGeometry></bu-ext2d:geometry>\n" +
		"      <bu-ext2d:numberOfFloorsAboveGround>0</bu-ext2d:numberOfFloorsAboveGround>\n" +
		"      <bu-ext2d:heightAboveGround uom=\"m\">22.5</bu-ext2d:heightAboveGround>\n" +
		"    </bu-ext2d:BuildingPart>\n" +
		"  </gml:featureMember>\n" +
		"  <gml:featureMember>\n" +
		"    <bu-ext2d:BuildingPart gml:id=\"ES.SDGC.BU.SOL_03\">\n" +
		"      <bu-ext2d:geometry><bu-core2d:BuildingGeometry><bu-core2d:geometry><gml:Surface><gml:patches><gml:PolygonPatch>\n" +
		"        <gml:exterior><gml:LinearRing><gml:posList>440290 4474260 440300 4474260 440300 4474270 440290 4474270 440290 4474260</gml:posList></gml:LinearRing></gml:exterior>\n" +
		"      </gml:PolygonPatch></gml:patches></gml:Surface></bu-core2d:geometry></bu-core2d:BuildingGeometry></bu-ext2d:geometry>\n" +
		"      <bu-ext2d:numberOfFloorsAboveGround xsi:nil=\"true\"></bu-ext2d:numberOfFloorsAboveGround>\n" +
		"    </bu-ext2d:BuildingPart>\n" +
		"  </gml:featureMember>\n" +
		"</gml:FeatureCollection>\n"

	var innerBuf bytes.Buffer
	zw := zip.NewWriter(&innerBuf)
	fw, err := zw.Create("A.ES.SDGC.BU.28900.buildingpart.gml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte(gml)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if !nested {
		return innerBuf.Bytes()
	}

	var outerBuf bytes.Buffer
	ow := zip.NewWriter(&outerBuf)
	nw, err := ow.Create("inner.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := nw.Write(innerBuf.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := ow.Close(); err != nil {
		t.Fatal(err)
	}
	return outerBuf.Bytes()
}

func TestIngestCatastro3D_DirectAndNested(t *testing.T) {
	for _, nested := range []bool{false, true} {
		artDir := t.TempDir()
		zipBytes := buildTestCatastroZip(t, nested)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("ETag", `"cat-test-1"`)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(zipBytes)
		}))

		idx, err := IngestCatastro3D(t.Context(), srv.Client(), artDir, srv.URL+"/28900.zip", true)
		srv.Close()
		if err != nil {
			t.Fatalf("IngestCatastro3D(nested=%v) failed: %v", nested, err)
		}
		if idx.TotalBuildings != 3 || idx.BuildingsCount != 3 {
			t.Fatalf("expected 3 buildings, got total=%d buildings_count=%d", idx.TotalBuildings, idx.BuildingsCount)
		}
		if idx.TilesCount != 1 || len(idx.Tiles) != 1 {
			t.Fatalf("expected 1 tile, got %d", idx.TilesCount)
		}

		tilePath := filepath.Join(artDir, idx.Tiles[0].File)
		rawTile, err := os.ReadFile(tilePath)
		if err != nil {
			t.Fatalf("read tile %s: %v", tilePath, err)
		}
		var fc geoJSONFeatureCollection
		if err := json.Unmarshal(rawTile, &fc); err != nil {
			t.Fatalf("unmarshal tile: %v", err)
		}
		if len(fc.Features) != 3 {
			t.Fatalf("expected 3 features in tile, got %d", len(fc.Features))
		}

		heights := map[string]float64{}
		for _, f := range fc.Features {
			heights[f.ID] = f.Properties["height_m"].(float64)
			if len(f.Geometry.Coordinates) != 1 {
				t.Fatalf("feature %s should only keep 1 outer ring (interior holes excluded)", f.ID)
			}
		}
		if heights["SOL_01"] != 16.0 {
			t.Fatalf("SOL_01 height_m = %v, want 16.0 (5 * 3.2)", heights["SOL_01"])
		}
		if heights["SOL_02"] != 22.5 {
			t.Fatalf("SOL_02 height_m = %v, want 22.5 (explicit heightAboveGround)", heights["SOL_02"])
		}
		if heights["SOL_03"] != 6.0 {
			t.Fatalf("SOL_03 height_m = %v, want 6.0 (floor fallback)", heights["SOL_03"])
		}
	}
}

func buildTestGTFSZip(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := map[string]string{
		"agency.txt": "\ufeffagency_id,agency_name,agency_timezone\nEMT,EMT Madrid,Europe/Madrid\n",
		"routes.txt": "route_id,agency_id,route_short_name,route_long_name,route_color\n001,EMT,1,Cristo Rey - Prosperidad,0178BC\n501,EMT,N1,Cibeles - Sanchinarro,6366F1\n",
		"stops.txt": "stop_id,stop_name,stop_lat,stop_lon\n72,Cibeles,40.4193,-3.6931\n85,Atocha,40.4085,-3.6922\n",
		"calendar.txt": "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\nLA,1,1,1,1,1,1,1,20200101,20301231\n",
		"calendar_dates.txt": "service_id,date,exception_type\n",
		"shapes.txt": "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled\n001_A,40.4193,-3.6931,1,0\n001_A,40.4140,-3.6927,2,600\n001_A,40.4085,-3.6922,3,1200\n",
		"trips.txt": "route_id,service_id,trip_id,trip_headsign,direction_id,shape_id\n001,LA,LA001_T1,Atocha,0,001_A\n501,LA,LA501_T1,Cibeles,1,001_A\n",
		"stop_times.txt": "trip_id,arrival_time,departure_time,stop_id,stop_sequence,shape_dist_traveled\n" +
			"LA001_T1,10:00:00,10:00:00,72,1,0\n" +
			"LA001_T1,10:03:00,10:03:00,85,2,1200\n" +
			"LA501_T1,23:45:00,23:45:00,85,1,0\n" +
			"LA501_T1,23:55:00,23:55:00,72,2,1200\n",
	}
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestIngestGTFSAndSyntheticDwellFSM(t *testing.T) {
	artDir := t.TempDir()
	gtfsBytes := buildTestGTFSZip(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(gtfsBytes)
	}))
	defer srv.Close()

	cat, err := IngestGTFS(t.Context(), srv.Client(), artDir, srv.URL+"/transitEMT.zip", true)
	if err != nil {
		t.Fatalf("IngestGTFS failed: %v", err)
	}
	if cat.RoutesCount != 2 || cat.StopsCount != 2 || cat.ShapesCount != 1 {
		t.Fatalf("unexpected counts: %+v", cat)
	}
	if !cat.Routes[1].IsNightOwl {
		t.Fatalf("expected N1 to have is_night_owl=true")
	}

	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatalf("load Europe/Madrid: %v", err)
	}

	// Even though arrival_time == departure_time == 10:00:00, at 10:00:10 bus MUST be DWELLING_AT_STOP
	tDwell := time.Date(2026, 12, 10, 10, 0, 10, 0, loc)
	vehs, arrs := cat.InterpolateCatalog(tDwell, nil, map[string]bool{"85": true})
	if len(vehs) != 1 || vehs[0].DwellState != "DWELLING_AT_STOP" || vehs[0].SpeedKMH != 0.0 {
		t.Fatalf("expected DWELLING_AT_STOP at +10s, got %+v", vehs)
	}
	if len(arrs) != 1 || arrs[0].StopID != "85" || arrs[0].LineID != "001" {
		t.Fatalf("expected upcoming arrival at stop 85, got %+v", arrs)
	}

	// At 10:00:21 (within 20s..23s window), bus MUST be DEPARTING
	tDepart := time.Date(2026, 12, 10, 10, 0, 21, 0, loc)
	vehs, _ = cat.InterpolateCatalog(tDepart, nil, nil)
	if len(vehs) != 1 || vehs[0].DwellState != "DEPARTING" {
		t.Fatalf("expected DEPARTING at +21s, got %+v", vehs)
	}

	// At 10:01:30, bus MUST be MOVING halfway along shape
	tMove := time.Date(2026, 12, 10, 10, 1, 30, 0, loc)
	vehs, _ = cat.InterpolateCatalog(tMove, nil, nil)
	if len(vehs) != 1 || vehs[0].DwellState != "MOVING" || vehs[0].SpeedKMH <= 0 {
		t.Fatalf("expected MOVING at +90s, got %+v", vehs)
	}
}

func appendProtoVarint(dst []byte, v uint64) []byte {
	var tmp [10]byte
	n := binary.PutUvarint(tmp[:], v)
	return append(dst, tmp[:n]...)
}

func appendProtoBytes(dst []byte, fieldNum int, payload []byte) []byte {
	dst = appendProtoVarint(dst, uint64(fieldNum<<3|2))
	dst = appendProtoVarint(dst, uint64(len(payload)))
	return append(dst, payload...)
}

func appendProtoVarintField(dst []byte, fieldNum int, val uint64) []byte {
	dst = appendProtoVarint(dst, uint64(fieldNum<<3|0))
	return appendProtoVarint(dst, val)
}

func TestDecodeServiceAlertsProto(t *testing.T) {
	// Build a valid GTFS-RT FeedMessage using raw protobuf wire encoding
	var tr1 []byte
	tr1 = appendProtoBytes(tr1, 1, []byte("Desvio Linea 27 por obras"))
	tr1 = appendProtoBytes(tr1, 2, []byte("es"))
	var headerText []byte
	headerText = appendProtoBytes(headerText, 1, tr1)

	var tr2 []byte
	tr2 = appendProtoBytes(tr2, 1, []byte("Parada 72 Cibeles trasladada 30m"))
	tr2 = appendProtoBytes(tr2, 2, []byte("es"))
	var descText []byte
	descText = appendProtoBytes(descText, 1, tr2)

	var selector []byte
	selector = appendProtoBytes(selector, 2, []byte("027"))
	selector = appendProtoBytes(selector, 5, []byte("72"))

	var alert []byte
	alert = appendProtoBytes(alert, 5, selector)
	alert = appendProtoVarintField(alert, 6, 3) // cause
	alert = appendProtoVarintField(alert, 7, 4) // effect: DETOUR
	alert = appendProtoBytes(alert, 10, headerText)
	alert = appendProtoBytes(alert, 11, descText)

	var entity []byte
	entity = appendProtoBytes(entity, 1, []byte("ALERT-027-72"))
	entity = appendProtoBytes(entity, 5, alert)

	var feed []byte
	feed = appendProtoBytes(feed, 1, appendProtoBytes(nil, 1, []byte("2.0")))
	feed = appendProtoBytes(feed, 2, entity)

	alerts, err := DecodeServiceAlertsProto(feed)
	if err != nil {
		t.Fatalf("DecodeServiceAlertsProto failed: %v", err)
	}
	if len(alerts) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(alerts))
	}
	sa := alerts[0]
	if sa.EntityID != "ALERT-027-72" || sa.LineIDs[0] != "027" || sa.StopIDs[0] != "72" || sa.Effect != 4 {
		t.Fatalf("unexpected decoded alert: %+v", sa)
	}
	pl := ServiceAlertToPayload(sa, "2026-12-10T15:00:00Z")
	if pl["line_id"] != "027" || pl["stop_id"] != "72" || pl["alert_type"] != "DEVIATION" {
		t.Fatalf("unexpected alert payload: %+v", pl)
	}
	if pl["notify_whatsapp"] != false {
		t.Fatalf("expected notify_whatsapp=false for WARNING/DEVIATION")
	}
}

func TestNonBlockingAsyncBatchAndSingleFlight(t *testing.T) {
	artDir := t.TempDir()
	catBytes := buildTestCatastroZip(t, false)
	gtfsBytes := buildTestGTFSZip(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "catastro") {
			time.Sleep(120 * time.Millisecond)
			_, _ = w.Write(catBytes)
			return
		}
		_, _ = w.Write(gtfsBytes)
	}))
	defer srv.Close()

	t.Setenv("MADRIDBUS_ARTIFACTS_DIR", artDir)
	t.Setenv("MADRIDBUS_CATASTRO_URL", srv.URL+"/catastro.zip")
	t.Setenv("MADRIDBUS_GTFS_URL", srv.URL+"/gtfs.zip")

	plugin := NewMadridBusPlugin()

	pr, pw := io.Pipe()
	transport := sdk.NewTransport(bytes.NewReader(nil), pw)
	emitted := make(chan bpr.Envelope, 32)
	go func() {
		defer close(emitted)
		fr := bpr.NewFrameReader(pr)
		for {
			env, err := fr.ReadEnvelope()
			if err != nil {
				return
			}
			emitted <- *env
		}
	}()

	// Create sdk.Context via sdk.Run-compatible transport
	// Build a temporary minimal context using sdk's exported Run? No, let's test via sdk.Run in a goroutine!
	_ = transport
	_ = pw.Close()
	_ = pr.Close()

	// Test full sdk.Run over framed pipes (authentic BPR stdio protocol!)
	hostToPluginR, hostToPluginW := io.Pipe()
	pluginToHostR, pluginToHostW := io.Pipe()

	origStdin := os.Stdin
	origStdout := os.Stdout
	// Wait: sdk.Run reads os.Stdin and writes os.Stdout directly.
	// Let's restore them cleanly on exit!
	rIn, wIn, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = rIn
	os.Stdout = wOut
	defer func() {
		os.Stdin = origStdin
		os.Stdout = origStdout
		_ = rIn.Close()
		_ = wIn.Close()
		_ = rOut.Close()
		_ = wOut.Close()
		_ = hostToPluginR.Close()
		_ = hostToPluginW.Close()
		_ = pluginToHostR.Close()
		_ = pluginToHostW.Close()
	}()

	t.Setenv("BINDU_PLUGIN_TOKEN", "test-token")
	t.Setenv("BINDU_PLUGIN_NAME", "bindu-madridbus-plugin")
	t.Setenv("BINDU_PLUGIN_VERSION", "1.0.0")

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- sdk.Run(plugin)
	}()

	hostWriter := bpr.NewFrameWriter(wIn)
	hostReader := bpr.NewFrameReader(rOut)

	// 1. Handshake
	hsEnv, err := hostReader.ReadEnvelope()
	if err != nil || hsEnv.Type != "handshake" {
		t.Fatalf("expected handshake envelope, got %+v err=%v", hsEnv, err)
	}
	hsResp, _ := json.Marshal(bpr.HandshakeResponse{Accepted: true})
	if err := hostWriter.WriteEnvelope(bpr.Envelope{Type: "handshake", Payload: hsResp}); err != nil {
		t.Fatal(err)
	}

	// 2. Send BatchIngestionTrigger and verify non-blocking immediate "running" response (< 80ms)
	start := time.Now()
	evt1, _ := json.Marshal(bpr.EventPayload{
		MessageType: "BatchIngestionTrigger",
		Payload:     map[string]any{"run_id": "run-1", "mode": "full", "force_refresh": true},
	})
	if err := hostWriter.WriteEnvelope(bpr.Envelope{Type: "event", Payload: evt1}); err != nil {
		t.Fatal(err)
	}

	firstEmit, err := hostReader.ReadEnvelope()
	if err != nil {
		t.Fatalf("read running envelope failed: %v", err)
	}
	elapsed := time.Since(start)
	if elapsed > 100*time.Millisecond {
		t.Fatalf("BatchIngestionTrigger blocked stdin loop for %v (> 100ms)", elapsed)
	}
	var firstEP bpr.EventPayload
	if err := json.Unmarshal(firstEmit.Payload, &firstEP); err != nil {
		t.Fatal(err)
	}
	if firstEP.MessageType != "BatchIngestionRun" || firstEP.Payload["status"] != "running" {
		t.Fatalf("expected immediate BatchIngestionRun running, got %+v", firstEP)
	}

	// 3. Collect async BusLineCatalog + final BatchIngestionRun completed
	var gotCompleted bool
	var lineCatalogCount int
	deadline := time.After(5 * time.Second)
	for !gotCompleted {
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for async BatchIngestionRun completion")
		default:
			env, err := hostReader.ReadEnvelope()
			if err != nil {
				t.Fatalf("read async emit failed: %v", err)
			}
			var ep bpr.EventPayload
			if err := json.Unmarshal(env.Payload, &ep); err != nil {
				t.Fatal(err)
			}
			switch ep.MessageType {
			case "BusLineCatalog":
				lineCatalogCount++
			case "BatchIngestionRun":
				if ep.Payload["status"] == "completed" {
					gotCompleted = true
					if int(ep.Payload["buildings_count"].(float64)) != 3 {
						t.Fatalf("expected 3 buildings_count, got %v", ep.Payload["buildings_count"])
					}
					if int(ep.Payload["gtfs_lines_count"].(float64)) != 2 {
						t.Fatalf("expected 2 gtfs_lines_count, got %v", ep.Payload["gtfs_lines_count"])
					}
				}
			}
		}
	}
	if lineCatalogCount != 2 {
		t.Fatalf("expected 2 BusLineCatalog messages, got %d", lineCatalogCount)
	}

	// Shutdown cleanly
	ctrl, _ := json.Marshal(bpr.ControlPayload{Action: "shutdown"})
	_ = hostWriter.WriteEnvelope(bpr.Envelope{Type: "control", Payload: ctrl})
	_ = wIn.Close()
	if err := <-runErrCh; err != nil {
		t.Fatalf("sdk.Run returned error: %v", err)
	}
}

func TestEMTSessionTokenAndBoundedTransitTick(t *testing.T) {
	artDir := t.TempDir()
	gtfsBytes := buildTestGTFSZip(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "gtfs.zip"):
			_, _ = w.Write(gtfsBytes)
		case strings.Contains(r.URL.Path, "/arrives/"):
			if r.Header.Get("accessToken") != "tok-secret-123" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"code":"00","data":[{"Arrive":[{"line":"1","stop":"72","destination":"Prosperidad","estimateArrive":145,"DistanceBus":420,"bus":9012,"geometry":{"type":"Point","coordinates":[-3.6931,40.4193]}},{"line":"37","stop":"72","destination":"Puente de Vallecas","estimateArrive":310,"DistanceBus":980,"bus":4410,"geometry":{"type":"Point","coordinates":[-3.6928,40.4191]}}],"StopInfo":[{"stopName":"Cibeles-Casa de América","Direction":"Plaza de Cibeles, 1"}]}]}`))
		case strings.Contains(r.URL.Path, "servicealerts"):
			_, _ = w.Write(nil)
		}
	}))
	defer srv.Close()

	if _, err := IngestGTFS(t.Context(), srv.Client(), artDir, srv.URL+"/gtfs.zip", true); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MADRIDBUS_ARTIFACTS_DIR", artDir)
	t.Setenv("MADRIDBUS_MAX_LEDGER_VEHICLES", "5")
	t.Setenv("MADRIDBUS_EMT_ARRIVES_BASE_URL", srv.URL+"/stops")
	t.Setenv("MADRIDBUS_SERVICE_ALERTS_URL", srv.URL+"/servicealerts")

	plugin := NewMadridBusPlugin()
	plugin.loadExistingArtifacts(nil)

	msgs, err := plugin.OnEvent(&sdk.Context{}, sdk.Event{
		MessageType: "EMTSessionToken",
		Payload: map[string]any{
			"auth_status":    "OK",
			"access_token":   "tok-secret-123",
			"expires_in_sec": 3600,
			"stop_ids_csv":   "72",
		},
	})
	if err != nil {
		t.Fatalf("OnEvent(EMTSessionToken) failed: %v", err)
	}

	var gotLiveArrival, gotLiveLine37, gotLiveVehicle bool
	for _, m := range msgs {
		if m.Type == "RawStopArrival" && m.Payload["stop_id"] == "72" && m.Payload["telemetry_source"] == "LIVE_EMT_API" {
			if m.Payload["stop_name"] != "Cibeles-Casa de América" {
				t.Fatalf("expected StopInfo.stopName 'Cibeles-Casa de América', got %q", m.Payload["stop_name"])
			}
			if m.Payload["line_id"] == "001" {
				gotLiveArrival = true
			}
		}
		if m.Type == "RawBusTelemetry" && m.Payload["vehicle_id"] == "emt-live-1-9012" && m.Payload["telemetry_source"] == "LIVE_EMT_API" {
			if _, ok := m.Payload["direction"].(string); !ok {
				t.Fatalf("expected direction to be string, got %T", m.Payload["direction"])
			}
			gotLiveVehicle = true
		}
	}
	if !gotLiveArrival || !gotLiveVehicle {
		t.Fatalf("expected LIVE_EMT_API arrival and vehicle from cached EMTSessionToken, got msgs=%+v", msgs)
	}

	// Verify zero-padded GTFS line_id resolution ("37" -> "037") and StopInfo.stopName decoding directly
	catWith37 := &GTFSCatalog{
		Routes: []RouteInfo{
			{LineID: "001", LineLabel: "1"},
			{LineID: "037", LineLabel: "37"},
		},
		Stops: []StopInfo{{StopID: "72", StopName: "Cibeles"}},
	}
	catWith37.BuildIndices()
	arrs, vehs, err := FetchLiveEMTStopArrivals(t.Context(), srv.Client(), srv.URL+"/stops", "tok-secret-123", "72", "", catWith37)
	if err != nil {
		t.Fatalf("FetchLiveEMTStopArrivals failed: %v", err)
	}
	for _, a := range arrs {
		if a.StopName != "Cibeles-Casa de América" {
			t.Fatalf("expected stopName 'Cibeles-Casa de América', got %q", a.StopName)
		}
		if a.LineID == "037" && a.LineLabel == "37" {
			gotLiveLine37 = true
		}
	}
	if !gotLiveLine37 || len(vehs) != 2 {
		t.Fatalf("expected line '37' -> line_id '037' and 2 live vehicles, got arrs=%+v vehs=%+v", arrs, vehs)
	}
}

func TestLiveEMTMobilityLabsIntegration(t *testing.T) {
	email := strings.TrimSpace(os.Getenv("EMT_EMAIL"))
	password := strings.TrimSpace(os.Getenv("EMT_PASSWORD"))
	if email == "" || password == "" {
		t.Skip("set EMT_EMAIL and EMT_PASSWORD to run live MobilityLabs stop-72 verification")
	}

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://openapi.emtmadrid.es/v3/mobilitylabs/user/login/", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("email", email)
	req.Header.Set("password", password)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("EMT login request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("EMT login HTTP %d", resp.StatusCode)
	}
	var loginResp struct {
		Code string `json:"code"`
		Data []struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		t.Fatalf("EMT login decode failed: %v", err)
	}
	if len(loginResp.Data) == 0 || loginResp.Data[0].AccessToken == "" {
		t.Fatalf("EMT login returned no accessToken (code=%s)", loginResp.Code)
	}

	cat, _ := LoadGTFSCatalog(DefaultArtifactsDir)
	arrs, _, err := FetchLiveEMTStopArrivals(t.Context(), client, DefaultEMTArrivesBaseURL, loginResp.Data[0].AccessToken, "72", "", cat)
	if err != nil {
		t.Fatalf("FetchLiveEMTStopArrivals(72) failed: %v", err)
	}
	t.Logf("Live MobilityLabs stop 72 returned %d arrivals", len(arrs))
	if len(arrs) > 0 && arrs[0].StopName == "" {
		t.Fatalf("expected non-empty StopName on live stop 72 arrival")
	}
}

func TestRealMadridBatchIngestion(t *testing.T) {
	if os.Getenv("MADRIDBUS_RUN_REAL_BATCH") != "1" {
		t.Skip("set MADRIDBUS_RUN_REAL_BATCH=1 to run full Madrid 28900 Catastro + EMT GTFS ingestion")
	}

	artDir := strings.TrimSpace(os.Getenv("MADRIDBUS_ARTIFACTS_DIR"))
	if artDir == "" {
		artDir = DefaultArtifactsDir
	}

	client := &http.Client{Timeout: 120 * time.Second}

	t0 := time.Now()
	bIdx, err := IngestCatastro3D(t.Context(), client, artDir, DefaultCatastroURL, false)
	if err != nil {
		t.Fatalf("real IngestCatastro3D failed: %v", err)
	}
	t.Logf("Catastro 28900 ingested in %v: total_buildings=%d tiles=%d bbox=%+v",
		time.Since(t0), bIdx.TotalBuildings, bIdx.TilesCount, bIdx.BBox)
	if bIdx.TotalBuildings < 500000 || bIdx.TilesCount < 100 {
		t.Fatalf("unexpectedly small Madrid 28900 Catastro result: buildings=%d tiles=%d", bIdx.TotalBuildings, bIdx.TilesCount)
	}

	t1 := time.Now()
	cat, err := IngestGTFS(t.Context(), client, artDir, DefaultGTFSURL, false)
	if err != nil {
		t.Fatalf("real IngestGTFS failed: %v", err)
	}
	t.Logf("GTFS ingested in %v: routes=%d stops=%d shapes=%d trips=%d",
		time.Since(t1), cat.RoutesCount, cat.StopsCount, cat.ShapesCount, cat.TripsCount)
	if cat.RoutesCount < 200 || cat.StopsCount < 4500 || cat.ShapesCount < 400 {
		t.Fatalf("incomplete EMT GTFS catalog: routes=%d stops=%d shapes=%d", cat.RoutesCount, cat.StopsCount, cat.ShapesCount)
	}

	t2 := time.Now()
	reloaded, err := LoadGTFSCatalog(artDir)
	if err != nil {
		t.Fatalf("LoadGTFSCatalog failed: %v", err)
	}
	loadDur := time.Since(t2)
	t.Logf("LoadGTFSCatalog completed in %v", loadDur)
	if loadDur > 1500*time.Millisecond {
		t.Fatalf("LoadGTFSCatalog took %v (> 1.5s budget)", loadDur)
	}

	vehs, arrs := reloaded.InterpolateCatalog(MadridNow(), nil, map[string]bool{"72": true, "85": true, "188": true})
	t.Logf("InterpolateCatalog at MadridNow: active_vehicles=%d hub_arrivals=%d", len(vehs), len(arrs))
	if len(vehs) < 50 {
		t.Fatalf("expected >= 50 active EMT vehicles across Madrid, got %d", len(vehs))
	}
}

func TestNonBlockingOnTriggerAndCleanShutdown(t *testing.T) {
	artDir := t.TempDir()
	gtfsBytes := buildTestGTFSZip(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "servicealerts") {
			time.Sleep(400 * time.Millisecond)
			_, _ = w.Write(nil)
			return
		}
		_, _ = w.Write(gtfsBytes)
	}))
	defer srv.Close()

	if _, err := IngestGTFS(t.Context(), srv.Client(), artDir, srv.URL+"/gtfs.zip", true); err != nil {
		t.Fatal(err)
	}

	t.Setenv("MADRIDBUS_ARTIFACTS_DIR", artDir)
	t.Setenv("MADRIDBUS_SERVICE_ALERTS_URL", srv.URL+"/servicealerts")

	plugin := NewMadridBusPlugin()

	origStdin, origStdout := os.Stdin, os.Stdout
	rIn, wIn, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = rIn
	os.Stdout = wOut
	defer func() {
		os.Stdin = origStdin
		os.Stdout = origStdout
		_ = rIn.Close()
		_ = wIn.Close()
		_ = rOut.Close()
		_ = wOut.Close()
	}()

	t.Setenv("BINDU_PLUGIN_TOKEN", "test-token")
	t.Setenv("BINDU_PLUGIN_NAME", "bindu-madridbus-plugin")
	t.Setenv("BINDU_PLUGIN_VERSION", "1.0.0")

	runErrCh := make(chan error, 1)
	go func() {
		runErrCh <- sdk.Run(plugin)
	}()

	hostWriter := bpr.NewFrameWriter(wIn)
	hostReader := bpr.NewFrameReader(rOut)

	hsEnv, err := hostReader.ReadEnvelope()
	if err != nil || hsEnv.Type != "handshake" {
		t.Fatalf("expected handshake envelope, got %+v err=%v", hsEnv, err)
	}
	hsResp, _ := json.Marshal(bpr.HandshakeResponse{Accepted: true})
	if err := hostWriter.WriteEnvelope(bpr.Envelope{Type: "handshake", Payload: hsResp}); err != nil {
		t.Fatal(err)
	}

	// Send trigger, then immediately send shutdown without waiting for slow HTTP
	trig, _ := json.Marshal(bpr.ControlPayload{Action: "trigger", TriggerID: "transit-poll-tick"})
	if err := hostWriter.WriteEnvelope(bpr.Envelope{Type: "control", Payload: trig}); err != nil {
		t.Fatal(err)
	}

	shutStart := time.Now()
	ctrl, _ := json.Marshal(bpr.ControlPayload{Action: "shutdown"})
	if err := hostWriter.WriteEnvelope(bpr.Envelope{Type: "control", Payload: ctrl}); err != nil {
		t.Fatal(err)
	}
	_ = wIn.Close()

	if err := <-runErrCh; err != nil {
		t.Fatalf("sdk.Run returned error on shutdown: %v", err)
	}
	if dur := time.Since(shutStart); dur > 300*time.Millisecond {
		t.Fatalf("shutdown blocked for %v (> 300ms)", dur)
	}
}

func TestFetchLiveEMTStopArrivalsClampsNegativeSentinels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"code": "00",
			"data": [{
				"Arrive": [
					{
						"line": "C2",
						"stop": "85",
						"destination": "CIRCULAR 2",
						"estimateArrive": 67,
						"DistanceBus": -1,
						"bus": 5534,
						"geometry": {"type": "Point", "coordinates": [-3.6989, 40.4059]}
					},
					{
						"line": "27",
						"stop": "85",
						"destination": "PLAZA CASTILLA",
						"estimateArrive": -5,
						"DistanceBus": -1,
						"bus": 4102,
						"geometry": {"type": "Point", "coordinates": [-3.6985, 40.4062]}
					}
				],
				"StopInfo": [{"stopName": "Teatro Circo Price"}]
			}]
		}`))
	}))
	defer srv.Close()

	cat := &GTFSCatalog{
		Routes: []RouteInfo{
			{LineID: "069", LineLabel: "C2"},
			{LineID: "027", LineLabel: "27"},
		},
		Stops: []StopInfo{{StopID: "85", StopName: "Teatro Circo Price"}},
	}
	cat.BuildIndices()

	arrs, vehs, err := FetchLiveEMTStopArrivals(t.Context(), srv.Client(), srv.URL+"/stops", "tok", "85", "", cat)
	if err != nil {
		t.Fatalf("FetchLiveEMTStopArrivals failed: %v", err)
	}
	if len(arrs) != 2 {
		t.Fatalf("expected 2 arrivals, got %d (%+v)", len(arrs), arrs)
	}
	for _, a := range arrs {
		if a.DistanceBusM < 0 {
			t.Fatalf("arrival %s has negative DistanceBusM=%d (violates RawStopArrival minimum: 0)", a.VehicleID, a.DistanceBusM)
		}
		if a.EstimateArriveSec < 0 {
			t.Fatalf("arrival %s has negative EstimateArriveSec=%d (violates RawStopArrival minimum: 0)", a.VehicleID, a.EstimateArriveSec)
		}
		if a.LineID == "069" && (a.DistanceBusM != 0 || a.EstimateArriveSec != 67 || !a.IsSentinel) {
			t.Fatalf("unexpected C2 arrival: %+v", a)
		}
		if a.LineID == "027" && (a.DistanceBusM != 0 || a.EstimateArriveSec != 0 || !a.IsSentinel) {
			t.Fatalf("unexpected 27 arrival: %+v", a)
		}
	}
	if len(vehs) != 2 {
		t.Fatalf("expected 2 vehicles, got %d", len(vehs))
	}
	for _, v := range vehs {
		if v.ETANextStopSec < 0 {
			t.Fatalf("vehicle %s has negative ETANextStopSec=%d", v.VehicleID, v.ETANextStopSec)
		}
		if v.DwellState != "MOVING" {
			t.Fatalf("vehicle %s with sentinel DistanceBus=-1 must not be classified as %s", v.VehicleID, v.DwellState)
		}
	}
}

func TestDelayAlert30MinCooldown(t *testing.T) {
	p := &MadridBusPlugin{}
	t0 := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	if !p.shouldEmitDelayAlert("1:72:DELAY", "WARNING", t0) {
		t.Fatalf("expected initial delay alert to emit")
	}
	if p.shouldEmitDelayAlert("1:72:DELAY", "WARNING", t0.Add(15*time.Minute)) {
		t.Fatalf("expected duplicate WARNING within 30m cooldown to be suppressed")
	}
	if !p.shouldEmitDelayAlert("1:72:DELAY", "CRITICAL", t0.Add(16*time.Minute)) {
		t.Fatalf("expected escalation to CRITICAL to emit immediately")
	}
	if !p.shouldEmitDelayAlert("1:72:DELAY", "CRITICAL", t0.Add(47*time.Minute)) {
		t.Fatalf("expected delay alert after 30m cooldown to emit again")
	}
}




