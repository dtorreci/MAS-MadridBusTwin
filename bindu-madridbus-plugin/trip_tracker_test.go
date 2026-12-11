package main

import (
	"math"
	"testing"
	"time"
)

func TestVehicleTripTrackerDwellAndRouteRollover(t *testing.T) {
	tr := NewVehicleTripTracker()
	base := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

	// 1. First live observation -> emits initial record
	v1 := VehicleTwinPayload{
		VehicleID:       "emt-live-27-4102",
		LineID:          "27",
		LineLabel:       "27",
		Headsign:        "PLAZA CASTILLA",
		Latitude:        40.4192,
		Longitude:       -3.6931,
		DwellState:      "MOVING",
		NextStopID:      "72",
		NextStopName:    "Cibeles",
		TelemetrySource: "LIVE_EMT_API",
	}
	pl, changed := tr.Observe(v1, base, 24)
	if !changed || pl["vehicle_id"] != "emt-live-27-4102" {
		t.Fatalf("expected initial live emit, got changed=%v pl=%v", changed, pl)
	}

	// 2. Arrive & dwell at Cibeles (72) for 30s
	v1.DwellState = "DWELLING_AT_STOP"
	v1.CurrentStopID = "72"
	v1.CurrentStopName = "Cibeles"
	if _, changed = tr.Observe(v1, base.Add(10*time.Second), 24); changed {
		t.Fatalf("entering dwell should not emit until stop completes")
	}

	// Depart Cibeles after 30s -> completes stop #1 (30s)
	v1.DwellState = "MOVING"
	pl, changed = tr.Observe(v1, base.Add(40*time.Second), 24)
	if !changed {
		t.Fatalf("expected emit on stop departure")
	}
	if pl["current_route_stops_done"] != 1 || pl["day_stops_total"] != 1 {
		t.Fatalf("unexpected stop counts: %+v", pl)
	}
	if math.Abs(pl["current_route_avg_dwell_sec"].(float64)-30.0) > 0.1 {
		t.Fatalf("expected avg dwell 30.0, got %v", pl["current_route_avg_dwell_sec"])
	}

	// 3. Dwell at Colon (65) for 50s -> route avg becomes 40s, max 50s
	v1.DwellState = "DWELLING_AT_STOP"
	v1.CurrentStopID = "65"
	v1.CurrentStopName = "Colon"
	tr.Observe(v1, base.Add(100*time.Second), 24)
	v1.DwellState = "DEPARTING"
	pl, changed = tr.Observe(v1, base.Add(150*time.Second), 24)
	if !changed {
		t.Fatalf("expected emit after second stop")
	}
	if pl["current_route_stops_done"] != 2 || math.Abs(pl["current_route_avg_dwell_sec"].(float64)-40.0) > 0.1 {
		t.Fatalf("expected 2 stops / 40s avg, got stops=%v avg=%v", pl["current_route_stops_done"], pl["current_route_avg_dwell_sec"])
	}

	// 4. Turnaround / return trip (headsign changes to EMBAJADORES) -> rolls over route
	v1.Headsign = "EMBAJADORES"
	v1.DwellState = "MOVING"
	pl, changed = tr.Observe(v1, base.Add(300*time.Second), 24)
	if !changed {
		t.Fatalf("expected emit on route rollover")
	}
	if pl["day_routes_completed"] != 1 {
		t.Fatalf("expected 1 completed past route, got %v", pl["day_routes_completed"])
	}
	if pl["current_route_stops_done"] != 0 || pl["day_stops_total"] != 2 {
		t.Fatalf("expected current_route_stops_done=0 and day_stops_total=2, got %v / %v", pl["current_route_stops_done"], pl["day_stops_total"])
	}

	// 5. Complete 1 stop of 10s on return route -> current route avg = 10s, full-day avg = (30+50+10)/3 = 30s
	v1.DwellState = "DWELLING_AT_STOP"
	v1.CurrentStopID = "85"
	v1.CurrentStopName = "Atocha"
	tr.Observe(v1, base.Add(320*time.Second), 24)
	v1.DwellState = "MOVING"
	pl, changed = tr.Observe(v1, base.Add(330*time.Second), 24)
	if !changed {
		t.Fatalf("expected emit after return route stop")
	}
	if math.Abs(pl["current_route_avg_dwell_sec"].(float64)-10.0) > 0.1 {
		t.Fatalf("expected current route avg 10.0, got %v", pl["current_route_avg_dwell_sec"])
	}
	if math.Abs(pl["day_avg_dwell_sec"].(float64)-30.0) > 0.1 || pl["day_stops_total"] != 3 {
		t.Fatalf("expected day avg 30.0 and day_stops_total=3, got avg=%v stops=%v", pl["day_avg_dwell_sec"], pl["day_stops_total"])
	}

	// 6. Persist and reload checkpoint from disk
	dir := t.TempDir()
	if err := tr.SaveIfDirty(dir); err != nil {
		t.Fatalf("SaveIfDirty: %v", err)
	}
	tr2 := NewVehicleTripTracker()
	if err := tr2.LoadFromDisk(dir, base.Add(340*time.Second)); err != nil {
		t.Fatalf("LoadFromDisk: %v", err)
	}
	if st, ok := tr2.vehicles["emt-live-27-4102"]; !ok || st.DayStopsTotal != 3 || st.DayRoutesCompleted != 1 {
		t.Fatalf("reloaded state mismatch: ok=%v st=%+v", ok, st)
	}
}
