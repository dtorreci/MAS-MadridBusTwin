package twinstate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBuildVehicleAnalyticsLiveAndPathSplit(t *testing.T) {
	dir := t.TempDir()

	catalog := GTFSCatalog{
		Routes: []RouteInfo{
			{LineID: "27", LineLabel: "27", RouteLongName: "Embajadores - Plaza Castilla", RouteColor: "#0ea5e9", StopsCount: 4},
		},
		Stops: []StopInfo{
			{StopID: "10", StopName: "Embajadores", Lat: 40.4050, Lon: -3.7020},
			{StopID: "72", StopName: "Cibeles", Lat: 40.4193, Lon: -3.6931},
			{StopID: "65", StopName: "Colon", Lat: 40.4255, Lon: -3.6902},
			{StopID: "99", StopName: "Plaza Castilla", Lat: 40.4660, Lon: -3.6890},
		},
		Shapes: map[string][][2]float64{
			"sh-27": {
				{-3.7020, 40.4050},
				{-3.6975, 40.4120},
				{-3.6931, 40.4193},
				{-3.6902, 40.4255},
				{-3.6890, 40.4660},
			},
		},
		Trips: []TripInfo{
			{
				TripID: "t27-1", LineID: "27", LineLabel: "27", Headsign: "PLAZA CASTILLA", ShapeID: "sh-27",
				StopTimes: []StopTimeInfo{
					{StopID: "10", StopName: "Embajadores", ArrivalSec: 36000, DepartureSec: 36000},
					{StopID: "72", StopName: "Cibeles", ArrivalSec: 36600, DepartureSec: 36600},
					{StopID: "65", StopName: "Colon", ArrivalSec: 37200, DepartureSec: 37200},
					{StopID: "99", StopName: "Plaza Castilla", ArrivalSec: 38400, DepartureSec: 38400},
				},
			},
		},
	}
	rawCat, _ := json.Marshal(catalog)
	if err := os.WriteFile(filepath.Join(dir, "gtfs_catalog.json"), rawCat, 0o644); err != nil {
		t.Fatal(err)
	}

	store := NewArtifactStore(dir)
	now := time.Date(2026, 12, 11, 10, 15, 0, 0, time.UTC)
	liveVeh := &VehicleTwin{
		VehicleID:       "emt-live-27-4102",
		LineID:          "27",
		LineLabel:       "27",
		Headsign:        "PLAZA CASTILLA",
		Latitude:        40.4193,
		Longitude:       -3.6931,
		DwellState:      "MOVING",
		CurrentStopID:   "72",
		NextStopID:      "65",
		TelemetrySource: "LIVE_EMT_API",
	}
	ledgerStat := &VehicleTripStats{
		VehicleID:                 "emt-live-27-4102",
		ServiceDate:               "2026-12-11",
		LineID:                    "27",
		LineLabel:                 "27",
		Headsign:                  "PLAZA CASTILLA",
		TelemetrySource:           "LIVE_EMT_API",
		CurrentRouteID:            "emt-live-27-4102-2026-12-11-r2",
		CurrentRouteStopsDone:     2,
		CurrentRouteStopsTotal:    4,
		CurrentRouteAvgDwellSec:   35.0,
		CurrentRouteMaxDwellSec:   45.0,
		CurrentRouteTotalDwellSec: 70.0,
		DayRoutesCompleted:        1,
		DayStopsTotal:             6,
		DayAvgDwellSec:            28.0,
		DayMaxDwellSec:            45.0,
		DayTotalDwellSec:          168.0,
		CurrentRouteStops: []CompletedStopStat{
			{StopID: "10", StopName: "Embajadores", DwellSec: 25.0, ObservedLive: true},
			{StopID: "72", StopName: "Cibeles", DwellSec: 45.0, ObservedLive: true},
		},
		PastRoutes: []PastRouteStat{
			{RouteID: "r1", LineLabel: "27", Headsign: "EMBAJADORES", StopsDone: 4, AvgDwellSec: 24.5, DurationSec: 1800},
		},
	}

	res := store.BuildVehicleAnalytics(now, "emt-live-27-4102", "27", liveVeh, ledgerStat, true)
	if !res.OK || res.MetricsMode != "LIVE_OBSERVED" {
		t.Fatalf("expected LIVE_OBSERVED analytics, got %+v", res)
	}
	if res.CurrentRoute.StopsDone != 2 || res.CurrentRoute.StopsTotal != 4 || res.CurrentRoute.ProgressPct != 50 {
		t.Fatalf("unexpected current route summary: %+v", res.CurrentRoute)
	}
	if res.DaySummary.RoutesCompleted != 1 || res.DaySummary.StopsTotal != 6 || res.DaySummary.DeltaAvgDwellSec != 7.0 {
		t.Fatalf("unexpected day summary: %+v", res.DaySummary)
	}
	if len(res.CompletedPath) < 2 || len(res.RemainingPath) < 2 {
		t.Fatalf("expected split completed (%d) and remaining (%d) shape paths", len(res.CompletedPath), len(res.RemainingPath))
	}
	if len(res.RouteStops) != 4 || res.RouteStops[1].DwellSec != 45.0 || !res.RouteStops[1].ObservedLive {
		t.Fatalf("expected stop 72 to carry observed 45s dwell, got %+v", res.RouteStops)
	}
	if len(res.SampledFocusStops) != 4 {
		t.Fatalf("expected 4 focus stops, got %v", res.SampledFocusStops)
	}
}
