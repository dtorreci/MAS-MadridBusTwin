package main

import (
	"testing"
	"time"
)

// TestNightOwlPostMidnightArrivalsRegression reproduces the bug where GTFS night-owl
// ("Búho") trips running after midnight with arrival_sec >= 86400 (previous service day)
// appear as active vehicles in InterpolateCatalog, yet produce zero BusStopArrival entries
// for saved hub stops (e.g., Cibeles 72).
func TestNightOwlPostMidnightArrivalsRegression(t *testing.T) {
	cat := &GTFSCatalog{
		GeneratedAt: "2026-12-10T12:00:00Z",
		Source:      "transitEMT.zip",
		Routes: []RouteInfo{
			{LineID: "501", LineLabel: "N1", RouteLongName: "Cibeles - Sanchinarro", RouteColor: "#6366F1", IsNightOwl: true},
		},
		Stops: []StopInfo{
			{StopID: "72", StopName: "Cibeles - Casa De América", Lat: 40.42031, Lon: -3.69214, Lines: []string{"N1"}},
			{StopID: "999", StopName: "Sanchinarro", Lat: 40.491, Lon: -3.661, Lines: []string{"N1"}},
		},
		Services: map[string]ServiceCalendar{
			"LA": {
				Days:      [7]bool{true, true, true, true, true, true, true},
				StartDate: "20260101",
				EndDate:   "20261231",
			},
		},
		Trips: []TripInfo{
			{
				TripID:    "LJ5010013",
				LineID:    "501",
				LineLabel: "N1",
				ServiceID: "LA",
				Headsign:  "Cibeles",
				StopTimes: []StopTimeInfo{
					{StopID: "999", ArrivalSec: 25*3600 + 50*60, DepartureSec: 25*3600 + 50*60},
					{StopID: "72", ArrivalSec: 26*3600 + 20*60, DepartureSec: 26*3600 + 20*60},
				},
			},
		},
	}
	cat.BuildIndices()

	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}

	tNight := time.Date(2026, 12, 10, 2, 0, 0, 0, loc)
	vehs, arrs := cat.InterpolateCatalog(tNight, nil, map[string]bool{"72": true})
	if len(vehs) != 1 {
		t.Fatalf("expected 1 active night-owl vehicle at 02:00, got %d", len(vehs))
	}
	if len(arrs) != 1 {
		t.Fatalf("expected 1 upcoming BusStopArrival at hub 72 in 1200s at 02:00, got %d (%+v)", len(arrs), arrs)
	}
	if arrs[0].StopID != "72" || arrs[0].EstimateArriveSec != 1200 {
		t.Fatalf("unexpected arrival payload: %+v", arrs[0])
	}
}
