package twinstate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEmptyArtifactsStartsCleanly(t *testing.T) {
	store := NewArtifactStore(filepath.Join(t.TempDir(), "nonexistent"))
	b, l, st := store.Stats()
	if b != 0 || l != 0 || st != 0 {
		t.Fatalf("expected zero stats, got b=%d l=%d st=%d", b, l, st)
	}
	fc := store.QueryBuildings(-3.71, 40.41, -3.69, 40.42, 3500)
	if fc.Type != "FeatureCollection" || len(fc.Features) != 0 {
		t.Fatalf("expected empty FeatureCollection, got %+v", fc)
	}
	net := store.Network("", true)
	if !net.OK || net.RoutesCount != 0 || net.StopsCount != 0 {
		t.Fatalf("expected empty network, got %+v", net)
	}
	merged := store.MergeTwinState(time.Now(), "", nil, nil, nil, nil, nil, nil, false, "")
	if merged.LedgerBacked {
		t.Fatalf("expected LedgerBacked=false when no ledger rows")
	}
}

func TestBuildingsViewportClippingAndCap(t *testing.T) {
	dir := t.TempDir()
	tilesDir := filepath.Join(dir, "buildings_tiles")
	if err := os.MkdirAll(tilesDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Tile 1 inside bbox with 3600 features to test cap
	feats1 := make([]map[string]any, 0, 3600)
	for i := 0; i < 3600; i++ {
		lon := -3.699 + float64(i%60)*0.0001
		lat := 40.411 + float64(i/60)*0.0001
		feats1 = append(feats1, map[string]any{
			"type": "Feature",
			"id":   fmt.Sprintf("b-%d", i),
			"properties": map[string]any{
				"id":       fmt.Sprintf("b-%d", i),
				"height_m": 16.0,
				"floors":   5,
			},
			"geometry": map[string]any{
				"type": "Polygon",
				"coordinates": [][][2]float64{{
					{lon, lat}, {lon + 0.00005, lat}, {lon + 0.00005, lat + 0.00004}, {lon, lat + 0.00004}, {lon, lat},
				}},
			},
		})
	}
	tile1Raw, _ := json.Marshal(map[string]any{"type": "FeatureCollection", "features": feats1})
	if err := os.WriteFile(filepath.Join(tilesDir, "-370_4041.json"), tile1Raw, 0644); err != nil {
		t.Fatal(err)
	}

	// Tile 2 far away
	tile2Raw := `{"type":"FeatureCollection","features":[{"type":"Feature","id":"far","properties":{"id":"far","height_m":10,"floors":3},"geometry":{"type":"Polygon","coordinates":[[[-3.50,40.30],[-3.499,40.30],[-3.499,40.301],[-3.50,40.301],[-3.50,40.30]]]}}]}`
	if err := os.WriteFile(filepath.Join(tilesDir, "-350_4030.json"), []byte(tile2Raw), 0644); err != nil {
		t.Fatal(err)
	}

	idxRaw, _ := json.Marshal(BuildingsIndex{
		BuildingsCount: 3601,
		TilesCount:     2,
		GridStepDeg:    0.01,
		Tiles: []BuildingTileMeta{
			{TileID: "-370_4041", File: "buildings_tiles/-370_4041.json", MinLon: -3.70, MinLat: 40.41, MaxLon: -3.69, MaxLat: 40.42, Count: 3600},
			{TileID: "-350_4030", File: "buildings_tiles/-350_4030.json", MinLon: -3.50, MinLat: 40.30, MaxLon: -3.49, MaxLat: 40.31, Count: 1},
		},
	})
	if err := os.WriteFile(filepath.Join(dir, "buildings_index.json"), idxRaw, 0644); err != nil {
		t.Fatal(err)
	}

	store := NewArtifactStore(dir)
	b, _, _ := store.Stats()
	if b != 3601 {
		t.Fatalf("buildings_count = %d, want 3601", b)
	}

	fc := store.QueryBuildings(-3.70, 40.41, -3.69, 40.42, 4000)
	if len(fc.Features) != MaxBuildingFeatures {
		t.Fatalf("expected capped %d features, got %d", MaxBuildingFeatures, len(fc.Features))
	}
	for _, f := range fc.Features {
		if f.ID == "far" {
			t.Fatalf("far tile leaked into viewport")
		}
	}
}

func TestGTFSInterpolationAndDwellFSM(t *testing.T) {
	dir := t.TempDir()
	cat := GTFSCatalog{
		GeneratedAt: "2026-12-10T12:00:00Z",
		Source:      "transitEMT.zip",
		Routes: []RouteInfo{
			{LineID: "001", LineLabel: "1", RouteLongName: "Cristo Rey - Prosperidad", RouteColor: "0ea5e9", StopsCount: 2},
		},
		Stops: []StopInfo{
			{StopID: "72", StopName: "Cibeles", Lat: 40.4193, Lon: -3.6931, Lines: []string{"1"}},
			{StopID: "85", StopName: "Atocha", Lat: 40.4083, Lon: -3.6915, Lines: []string{"1"}},
		},
		Shapes: map[string][][2]float64{
			"shp-1": {{-3.6931, 40.4193}, {-3.6923, 40.4138}, {-3.6915, 40.4083}},
		},
		Trips: []TripInfo{
			{
				TripID:    "t-1",
				LineID:    "001",
				LineLabel: "1",
				Headsign:  "Atocha",
				ShapeID:   "shp-1",
				StopTimes: []StopTimeInfo{
					// Note arrival_sec == departure_sec to exercise synthetic 20s dwell!
					{StopID: "72", StopName: "Cibeles", ArrivalSec: 12 * 3600, DepartureSec: 12 * 3600},
					{StopID: "85", StopName: "Atocha", ArrivalSec: 12*3600 + 120, DepartureSec: 12*3600 + 120},
				},
			},
		},
	}
	raw, _ := json.Marshal(cat)
	if err := os.WriteFile(filepath.Join(dir, "gtfs_catalog.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}

	store := NewArtifactStore(dir)
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}

	// t = 12:00:10 -> DWELLING_AT_STOP
	tDwell := time.Date(2026, 12, 10, 12, 0, 10, 0, loc)
	vehs, arrs := store.InterpolateFleet(tDwell, "1", []string{"85"})
	if len(vehs) != 1 || vehs[0].DwellState != "DWELLING_AT_STOP" || vehs[0].SpeedKMH != 0 {
		t.Fatalf("expected DWELLING_AT_STOP, got %+v", vehs)
	}
	if len(arrs) != 1 || arrs[0].StopID != "85" || arrs[0].EstimateArriveSec != 110 {
		t.Fatalf("expected arrival at 85 in 110s, got %+v", arrs)
	}

	// t = 12:00:21 -> DEPARTING
	tDep := time.Date(2026, 12, 10, 12, 0, 21, 0, loc)
	vehs, _ = store.InterpolateFleet(tDep, "1", nil)
	if len(vehs) != 1 || vehs[0].DwellState != "DEPARTING" {
		t.Fatalf("expected DEPARTING, got %+v", vehs)
	}

	// t = 12:01:00 -> MOVING
	tMov := time.Date(2026, 12, 10, 12, 1, 0, 0, loc)
	vehs, _ = store.InterpolateFleet(tMov, "1", nil)
	if len(vehs) != 1 || vehs[0].DwellState != "MOVING" || vehs[0].SpeedKMH <= 0 {
		t.Fatalf("expected MOVING, got %+v", vehs)
	}

	// ledger_backed is false when Bindu SQL returned no twin rows, true when it returns rows
	resNoRows := store.MergeTwinState(tMov, "", nil, nil, nil, nil, nil, nil, true, "")
	if resNoRows.LedgerBacked {
		t.Fatalf("LedgerBacked must be false when SQL returned 0 twin rows")
	}
	resWithRows := store.MergeTwinState(tMov, "", nil, []VehicleTwin{{
		VehicleID:       "emt-live-1",
		LineID:          "001",
		LineLabel:       "1",
		Latitude:        40.415,
		Longitude:       -3.692,
		DwellState:      "MOVING",
		TelemetrySource: "GTFS_SCHEDULE_TWIN",
	}}, nil, nil, nil, nil, true, "2026-12-10T11:01:00Z")
	if !resWithRows.LedgerBacked {
		t.Fatalf("LedgerBacked must be true when Bindu SQL returned twin rows")
	}
}

func TestSavedStopsPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cfg", "saved_stops.json")
	st, err := NewSavedStopsStore(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("file mode = %v, want 0600", info.Mode().Perm())
	}

	list, err := st.List()
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 seeded hubs (72, 85, 188), got %+v err=%v", list, err)
	}

	list, err = st.Add(SavedStop{StopID: "123", StopName: "Sol", Lat: 40.4169, Lon: -3.7035})
	if err != nil || len(list) != 4 {
		t.Fatalf("expected 4 saved stops, got %d err=%v", len(list), err)
	}

	list, err = st.Remove("85")
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 saved stops after remove, got %d err=%v", len(list), err)
	}
}

func TestMergeTwinStatePrefersFreshScheduleInterpolation(t *testing.T) {
	dir := t.TempDir()
	raw, _ := json.Marshal(GTFSCatalog{
		Stops: []StopInfo{
			{StopID: "72", StopName: "Cibeles", Lat: 40.4193, Lon: -3.6931},
			{StopID: "85", StopName: "Atocha", Lat: 40.4083, Lon: -3.6915},
		},
		Trips: []TripInfo{{
			TripID: "t-1", LineID: "001", LineLabel: "1",
			StopTimes: []StopTimeInfo{
				{StopID: "72", ArrivalSec: 12 * 3600, DepartureSec: 12 * 3600},
				{StopID: "85", ArrivalSec: 12*3600 + 120, DepartureSec: 12*3600 + 120},
			},
		}},
	})
	if err := os.WriteFile(filepath.Join(dir, "gtfs_catalog.json"), raw, 0644); err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	stale := []VehicleTwin{
		{VehicleID: "emt-t-1", LineID: "001", Latitude: 1, TelemetrySource: "GTFS_SCHEDULE_TWIN"},
		{VehicleID: "emt-t-finished", LineID: "001", Latitude: 1, TelemetrySource: "GTFS_SCHEDULE_TWIN"},
		{VehicleID: "emt-live-1", LineID: "001", Latitude: 40.415, TelemetrySource: "LIVE_EMT_API"},
	}
	res := NewArtifactStore(dir).MergeTwinState(time.Date(2026, 12, 10, 12, 1, 0, 0, loc), "", nil, stale, nil, nil, nil, nil, true, "")
	if len(res.Vehicles) != 2 {
		t.Fatalf("expected the interpolated and the live vehicle, got %+v", res.Vehicles)
	}
	for _, v := range res.Vehicles {
		if v.Latitude == 1 {
			t.Fatalf("stale ledger schedule twin won: %+v", v)
		}
	}
}
