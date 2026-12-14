package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	VehicleDailyStatsFileName = "vehicle_daily_stats.json"
	maxPastRoutesPerVehicle   = 16
	maxStopsPerRoute          = 120
	maxTrackedVehicles        = 1500
	routeGapRolloverDuration  = 25 * time.Minute
	minClampedDwellSec        = 5.0
	maxClampedDwellSec        = 600.0
)

// CompletedStopRecord stores one observed stop dwell on a vehicle's current route.
type CompletedStopRecord struct {
	StopID       string  `json:"stop_id"`
	StopName     string  `json:"stop_name"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
	DwellSec     float64 `json:"dwell_sec"`
	ArrivedAt    string  `json:"arrived_at"`
	DepartedAt   string  `json:"departed_at"`
	ObservedLive bool    `json:"observed_live"`
}

// CompletedRouteRecord stores the summary of a completed trip/expedition today
// for the same physical vehicle.
type CompletedRouteRecord struct {
	RouteID       string  `json:"route_id"`
	LineID        string  `json:"line_id"`
	LineLabel     string  `json:"line_label"`
	Headsign      string  `json:"headsign"`
	StartedAt     string  `json:"started_at"`
	EndedAt       string  `json:"ended_at"`
	StopsDone     int     `json:"stops_done"`
	AvgDwellSec   float64 `json:"avg_dwell_sec"`
	MaxDwellSec   float64 `json:"max_dwell_sec"`
	TotalDwellSec float64 `json:"total_dwell_sec"`
	DurationSec   int     `json:"duration_sec"`
}

// VehicleDailyState holds incremental current-route and full-day KPIs for one vehicle.
type VehicleDailyState struct {
	VehicleID       string `json:"vehicle_id"`
	ServiceDate     string `json:"service_date"`
	LineID          string `json:"line_id"`
	LineLabel       string `json:"line_label"`
	Headsign        string `json:"headsign"`
	TelemetrySource string `json:"telemetry_source"`

	CurrentRouteID            string                `json:"current_route_id"`
	RouteSeq                  int                   `json:"route_seq"`
	CurrentRouteStartedAt     string                `json:"current_route_started_at"`
	CurrentRouteStopsDone     int                   `json:"current_route_stops_done"`
	CurrentRouteStopsTotal    int                   `json:"current_route_stops_total"`
	CurrentRouteAvgDwellSec   float64               `json:"current_route_avg_dwell_sec"`
	CurrentRouteMaxDwellSec   float64               `json:"current_route_max_dwell_sec"`
	CurrentRouteTotalDwellSec float64               `json:"current_route_total_dwell_sec"`
	CurrentRouteStops         []CompletedStopRecord `json:"current_route_stops"`

	DayRoutesCompleted int                    `json:"day_routes_completed"`
	DayStopsTotal      int                    `json:"day_stops_total"`
	DayAvgDwellSec     float64                `json:"day_avg_dwell_sec"`
	DayMaxDwellSec     float64                `json:"day_max_dwell_sec"`
	DayTotalDwellSec   float64                `json:"day_total_dwell_sec"`
	PastRoutes         []CompletedRouteRecord `json:"past_routes"`

	LastDwellState string    `json:"last_dwell_state"`
	DwellStartedAt time.Time `json:"dwell_started_at,omitempty"`
	DwellStopID    string    `json:"dwell_stop_id,omitempty"`
	DwellStopName  string    `json:"dwell_stop_name,omitempty"`
	DwellLat       float64   `json:"dwell_lat,omitempty"`
	DwellLon       float64   `json:"dwell_lon,omitempty"`
	LastSeenAt     time.Time `json:"last_seen_at"`
	UpdatedAt      string    `json:"updated_at"`

	seenStopIDs map[string]bool `json:"-"`
}

// VehicleDailyStatsSnapshot is the JSON artifact persisted under artifactsDir.
type VehicleDailyStatsSnapshot struct {
	ServiceDate string                        `json:"service_date"`
	UpdatedAt   string                        `json:"updated_at"`
	Vehicles    map[string]*VehicleDailyState `json:"vehicles"`
}

// VehicleTripTracker tracks per-vehicle stop dwell times and route rollovers
// in O(1) memory with automatic Madrid midnight resets.
type VehicleTripTracker struct {
	mu          sync.Mutex
	serviceDate string
	vehicles    map[string]*VehicleDailyState
	dirty       bool
}

func NewVehicleTripTracker() *VehicleTripTracker {
	return &VehicleTripTracker{
		serviceDate: MadridNow().Format("2006-01-02"),
		vehicles:    make(map[string]*VehicleDailyState),
	}
}

func (t *VehicleTripTracker) ensureDateLocked(now time.Time) {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err == nil {
		now = now.In(loc)
	}
	day := now.Format("2006-01-02")
	if t.serviceDate != day {
		t.serviceDate = day
		t.vehicles = make(map[string]*VehicleDailyState)
		t.dirty = true
	}
}

// LoadFromDisk restores today's VehicleDailyStatsSnapshot if present and matching today's Madrid date.
func (t *VehicleTripTracker) LoadFromDisk(artifactsDir string, now time.Time) error {
	if strings.TrimSpace(artifactsDir) == "" {
		return nil
	}
	p := filepath.Join(artifactsDir, VehicleDailyStatsFileName)
	raw, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var snap VehicleDailyStatsSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return err
	}
	loc, err := time.LoadLocation("Europe/Madrid")
	if err == nil {
		now = now.In(loc)
	}
	today := now.Format("2006-01-02")
	if snap.ServiceDate != today || len(snap.Vehicles) == 0 {
		return nil
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	t.serviceDate = today
	t.vehicles = make(map[string]*VehicleDailyState, len(snap.Vehicles))
	for k, st := range snap.Vehicles {
		if st == nil {
			continue
		}
		st.seenStopIDs = make(map[string]bool, len(st.CurrentRouteStops))
		for _, cs := range st.CurrentRouteStops {
			if cs.StopID != "" {
				st.seenStopIDs[cs.StopID] = true
			}
		}
		t.vehicles[k] = st
	}
	return nil
}

// SaveIfDirty atomically writes the daily stats snapshot to artifactsDir.
func (t *VehicleTripTracker) SaveIfDirty(artifactsDir string) error {
	if strings.TrimSpace(artifactsDir) == "" {
		return nil
	}
	t.mu.Lock()
	if !t.dirty {
		t.mu.Unlock()
		return nil
	}
	snap := VehicleDailyStatsSnapshot{
		ServiceDate: t.serviceDate,
		UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
		Vehicles:    make(map[string]*VehicleDailyState, len(t.vehicles)),
	}
	for k, v := range t.vehicles {
		cp := *v
		cp.CurrentRouteStops = append([]CompletedStopRecord(nil), v.CurrentRouteStops...)
		cp.PastRoutes = append([]CompletedRouteRecord(nil), v.PastRoutes...)
		snap.Vehicles[k] = &cp
	}
	t.dirty = false
	t.mu.Unlock()

	if err := os.MkdirAll(artifactsDir, 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	dst := filepath.Join(artifactsDir, VehicleDailyStatsFileName)
	tmp := dst + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}

// Observe ingests one vehicle telemetry snapshot and returns a BusVehicleTripStats
// payload whenever a stop completes, a route rolls over, or a LIVE_EMT_API vehicle is first seen.
func (t *VehicleTripTracker) Observe(v VehicleTwinPayload, now time.Time, totalRouteStops int) (map[string]any, bool) {
	vid := strings.TrimSpace(v.VehicleID)
	if vid == "" || strings.TrimSpace(v.LineID) == "" {
		return nil, false
	}

	nowUTC := now.UTC()
	nowISO := nowUTC.Format(time.RFC3339)

	t.mu.Lock()
	defer t.mu.Unlock()

	t.ensureDateLocked(nowUTC)

	st, exists := t.vehicles[vid]
	emit := false

	if !exists {
		if len(t.vehicles) >= maxTrackedVehicles {
			t.evictOldestLocked()
		}
		st = &VehicleDailyState{
			VehicleID:              vid,
			ServiceDate:            t.serviceDate,
			LineID:                 v.LineID,
			LineLabel:              v.LineLabel,
			Headsign:               strings.TrimSpace(v.Headsign),
			TelemetrySource:        v.TelemetrySource,
			RouteSeq:               1,
			CurrentRouteID:         fmt.Sprintf("%s-%s-r1", vid, t.serviceDate),
			CurrentRouteStartedAt:  nowISO,
			CurrentRouteStopsTotal: totalRouteStops,
			LastDwellState:         v.DwellState,
			LastSeenAt:             nowUTC,
			UpdatedAt:              nowISO,
			seenStopIDs:            make(map[string]bool),
		}
		if v.DwellState == "DWELLING_AT_STOP" {
			st.DwellStartedAt = nowUTC
			st.DwellStopID = firstNonEmpty(v.CurrentStopID, v.NextStopID)
			st.DwellStopName = firstNonEmpty(v.CurrentStopName, v.NextStopName)
			st.DwellLat = v.Latitude
			st.DwellLon = v.Longitude
		}
		t.vehicles[vid] = st
		t.dirty = true
		if v.TelemetrySource == "LIVE_EMT_API" {
			emit = true
		}
		if emit {
			return stateToBinduPayload(st), true
		}
		return nil, false
	}

	// Upgrade source if live EMT telemetry arrives for a vehicle.
	if v.TelemetrySource == "LIVE_EMT_API" {
		st.TelemetrySource = "LIVE_EMT_API"
	}
	if totalRouteStops > 0 {
		st.CurrentRouteStopsTotal = totalRouteStops
	}

	// Detect route/expedition rollover:
	// 1. Line changed, OR
	// 2. Non-empty headsign changed (e.g. opposite direction / turnaround), OR
	// 3. Inactivity gap > 25m after having recorded stops.
	newHeadsign := strings.TrimSpace(v.Headsign)
	lineChanged := st.LineID != "" && v.LineID != "" && !strings.EqualFold(st.LineID, v.LineID)
	headsignChanged := st.Headsign != "" && newHeadsign != "" && !strings.EqualFold(st.Headsign, newHeadsign)
	gapRollover := !st.LastSeenAt.IsZero() && nowUTC.Sub(st.LastSeenAt) > routeGapRolloverDuration && st.CurrentRouteStopsDone > 0

	if lineChanged || headsignChanged || gapRollover {
		// Flush any open dwell before closing the route.
		if st.LastDwellState == "DWELLING_AT_STOP" && !st.DwellStartedAt.IsZero() {
			t.completeDwellLocked(st, nowUTC)
		}
		t.rolloverRouteLocked(st, v, totalRouteStops, nowUTC)
		emit = true
		t.dirty = true
	} else {
		if newHeadsign != "" {
			st.Headsign = newHeadsign
		}
		if v.LineLabel != "" {
			st.LineLabel = v.LineLabel
		}
	}

	curStopID := firstNonEmpty(v.CurrentStopID, v.NextStopID)
	curStopName := firstNonEmpty(v.CurrentStopName, v.NextStopName)

	// Detect dwell transitions.
	switch {
	case st.LastDwellState != "DWELLING_AT_STOP" && v.DwellState == "DWELLING_AT_STOP":
		st.DwellStartedAt = nowUTC
		st.DwellStopID = curStopID
		st.DwellStopName = curStopName
		st.DwellLat = v.Latitude
		st.DwellLon = v.Longitude
		t.dirty = true

	case st.LastDwellState == "DWELLING_AT_STOP" && v.DwellState != "DWELLING_AT_STOP":
		if t.completeDwellLocked(st, nowUTC) {
			emit = true
			t.dirty = true
		}

	case st.LastDwellState == "DWELLING_AT_STOP" && v.DwellState == "DWELLING_AT_STOP":
		// If the bus jumped directly to dwelling at a different stop (between 20s ticks),
		// close the previous stop dwell and start the new one.
		if curStopID != "" && st.DwellStopID != "" && curStopID != st.DwellStopID {
			if t.completeDwellLocked(st, nowUTC) {
				emit = true
				t.dirty = true
			}
			st.DwellStartedAt = nowUTC
			st.DwellStopID = curStopID
			st.DwellStopName = curStopName
			st.DwellLat = v.Latitude
			st.DwellLon = v.Longitude
		}
	}

	st.LastDwellState = v.DwellState
	st.LastSeenAt = nowUTC
	st.UpdatedAt = nowISO

	if emit {
		return stateToBinduPayload(st), true
	}
	return nil, false
}

func (t *VehicleTripTracker) completeDwellLocked(st *VehicleDailyState, nowUTC time.Time) bool {
	if st.DwellStartedAt.IsZero() {
		return false
	}
	dwellSec := nowUTC.Sub(st.DwellStartedAt).Seconds()
	if dwellSec < minClampedDwellSec {
		dwellSec = minClampedDwellSec
	}
	if dwellSec > maxClampedDwellSec {
		dwellSec = maxClampedDwellSec
	}
	dwellSec = math.Round(dwellSec*10) / 10

	stopID := st.DwellStopID
	if stopID == "" {
		stopID = fmt.Sprintf("stop-%d", st.CurrentRouteStopsDone+1)
	}
	stopName := st.DwellStopName
	if stopName == "" {
		stopName = "Stop " + stopID
	}

	// Avoid double-counting the exact same stop back-to-back on jitter.
	if st.seenStopIDs == nil {
		st.seenStopIDs = make(map[string]bool)
	}
	if len(st.CurrentRouteStops) > 0 && st.CurrentRouteStops[len(st.CurrentRouteStops)-1].StopID == stopID {
		st.DwellStartedAt = time.Time{}
		return false
	}

	rec := CompletedStopRecord{
		StopID:       stopID,
		StopName:     stopName,
		Lat:          st.DwellLat,
		Lon:          st.DwellLon,
		DwellSec:     dwellSec,
		ArrivedAt:    st.DwellStartedAt.UTC().Format(time.RFC3339),
		DepartedAt:   nowUTC.Format(time.RFC3339),
		ObservedLive: st.TelemetrySource == "LIVE_EMT_API",
	}

	st.CurrentRouteStops = append(st.CurrentRouteStops, rec)
	if len(st.CurrentRouteStops) > maxStopsPerRoute {
		st.CurrentRouteStops = st.CurrentRouteStops[len(st.CurrentRouteStops)-maxStopsPerRoute:]
	}
	st.seenStopIDs[stopID] = true

	st.CurrentRouteStopsDone++
	st.CurrentRouteTotalDwellSec = math.Round((st.CurrentRouteTotalDwellSec+dwellSec)*10) / 10
	st.CurrentRouteAvgDwellSec = math.Round((st.CurrentRouteTotalDwellSec/float64(st.CurrentRouteStopsDone))*10) / 10
	if dwellSec > st.CurrentRouteMaxDwellSec {
		st.CurrentRouteMaxDwellSec = dwellSec
	}

	st.DayStopsTotal++
	st.DayTotalDwellSec = math.Round((st.DayTotalDwellSec+dwellSec)*10) / 10
	st.DayAvgDwellSec = math.Round((st.DayTotalDwellSec/float64(st.DayStopsTotal))*10) / 10
	if dwellSec > st.DayMaxDwellSec {
		st.DayMaxDwellSec = dwellSec
	}

	st.DwellStartedAt = time.Time{}
	st.DwellStopID = ""
	st.DwellStopName = ""
	return true
}

func (t *VehicleTripTracker) rolloverRouteLocked(st *VehicleDailyState, v VehicleTwinPayload, totalRouteStops int, nowUTC time.Time) {
	nowISO := nowUTC.Format(time.RFC3339)
	if st.CurrentRouteStopsDone > 0 || st.CurrentRouteStartedAt != "" {
		durSec := 0
		if startT, err := time.Parse(time.RFC3339, st.CurrentRouteStartedAt); err == nil {
			durSec = int(math.Max(0, nowUTC.Sub(startT).Seconds()))
		}
		past := CompletedRouteRecord{
			RouteID:       st.CurrentRouteID,
			LineID:        st.LineID,
			LineLabel:     st.LineLabel,
			Headsign:      st.Headsign,
			StartedAt:     st.CurrentRouteStartedAt,
			EndedAt:       nowISO,
			StopsDone:     st.CurrentRouteStopsDone,
			AvgDwellSec:   st.CurrentRouteAvgDwellSec,
			MaxDwellSec:   st.CurrentRouteMaxDwellSec,
			TotalDwellSec: st.CurrentRouteTotalDwellSec,
			DurationSec:   durSec,
		}
		// Prepend most recent completed route first
		st.PastRoutes = append([]CompletedRouteRecord{past}, st.PastRoutes...)
		if len(st.PastRoutes) > maxPastRoutesPerVehicle {
			st.PastRoutes = st.PastRoutes[:maxPastRoutesPerVehicle]
		}
		st.DayRoutesCompleted++
	}

	st.RouteSeq++
	st.LineID = v.LineID
	st.LineLabel = v.LineLabel
	st.Headsign = strings.TrimSpace(v.Headsign)
	st.CurrentRouteID = fmt.Sprintf("%s-%s-r%d", st.VehicleID, st.ServiceDate, st.RouteSeq)
	st.CurrentRouteStartedAt = nowISO
	st.CurrentRouteStopsDone = 0
	st.CurrentRouteStopsTotal = totalRouteStops
	st.CurrentRouteAvgDwellSec = 0
	st.CurrentRouteMaxDwellSec = 0
	st.CurrentRouteTotalDwellSec = 0
	st.CurrentRouteStops = nil
	st.seenStopIDs = make(map[string]bool)
}

func (t *VehicleTripTracker) evictOldestLocked() {
	type pair struct {
		id   string
		seen time.Time
		live bool
	}
	list := make([]pair, 0, len(t.vehicles))
	for id, st := range t.vehicles {
		list = append(list, pair{id: id, seen: st.LastSeenAt, live: st.TelemetrySource == "LIVE_EMT_API"})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].live != list[j].live {
			return !list[i].live // evict non-live first
		}
		return list[i].seen.Before(list[j].seen)
	})
	drop := len(list) / 5
	if drop < 1 {
		drop = 1
	}
	for i := 0; i < drop && i < len(list); i++ {
		delete(t.vehicles, list[i].id)
	}
}

func stateToBinduPayload(st *VehicleDailyState) map[string]any {
	stopsJSON := "[]"
	if len(st.CurrentRouteStops) > 0 {
		if raw, err := json.Marshal(st.CurrentRouteStops); err == nil {
			stopsJSON = string(raw)
		}
	}
	pastJSON := "[]"
	if len(st.PastRoutes) > 0 {
		if raw, err := json.Marshal(st.PastRoutes); err == nil {
			pastJSON = string(raw)
		}
	}
	return map[string]any{
		"$producer":                     st.VehicleID,
		"$when":                         st.UpdatedAt,
		"$id":                           "tripstats:" + st.VehicleID + ":" + st.UpdatedAt,
		"vehicle_id":                    st.VehicleID,
		"service_date":                  st.ServiceDate,
		"line_id":                       st.LineID,
		"line_label":                    st.LineLabel,
		"headsign":                      st.Headsign,
		"telemetry_source":              st.TelemetrySource,
		"current_route_id":              st.CurrentRouteID,
		"current_route_started_at":      st.CurrentRouteStartedAt,
		"current_route_stops_done":      st.CurrentRouteStopsDone,
		"current_route_stops_total":     st.CurrentRouteStopsTotal,
		"current_route_avg_dwell_sec":   st.CurrentRouteAvgDwellSec,
		"current_route_max_dwell_sec":   st.CurrentRouteMaxDwellSec,
		"current_route_total_dwell_sec": st.CurrentRouteTotalDwellSec,
		"day_routes_completed":          st.DayRoutesCompleted,
		"day_stops_total":               st.DayStopsTotal,
		"day_avg_dwell_sec":             st.DayAvgDwellSec,
		"day_max_dwell_sec":             st.DayMaxDwellSec,
		"day_total_dwell_sec":           st.DayTotalDwellSec,
		"current_route_stops_json":      stopsJSON,
		"past_routes_json":              pastJSON,
		"updated_at":                    st.UpdatedAt,
	}
}

func firstNonEmpty(a, b string) string {
	if s := strings.TrimSpace(a); s != "" {
		return s
	}
	return strings.TrimSpace(b)
}
