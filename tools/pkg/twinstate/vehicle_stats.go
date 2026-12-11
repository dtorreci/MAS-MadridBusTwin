package twinstate

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const VehicleDailyStatsFileName = "vehicle_daily_stats.json"

// CompletedStopStat mirrors a completed stop dwell record from BusVehicleTripStats.
type CompletedStopStat struct {
	StopID       string  `json:"stop_id"`
	StopName     string  `json:"stop_name"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
	DwellSec     float64 `json:"dwell_sec"`
	ArrivedAt    string  `json:"arrived_at"`
	DepartedAt   string  `json:"departed_at"`
	ObservedLive bool    `json:"observed_live"`
}

// PastRouteStat mirrors a past completed route summary for the same vehicle today.
type PastRouteStat struct {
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

// VehicleTripStats holds the Bindu BusVehicleTripStats ledger/checkpoint record for one vehicle.
type VehicleTripStats struct {
	VehicleID                 string              `json:"vehicle_id"`
	ServiceDate               string              `json:"service_date"`
	LineID                    string              `json:"line_id"`
	LineLabel                 string              `json:"line_label"`
	Headsign                  string              `json:"headsign"`
	TelemetrySource           string              `json:"telemetry_source"`
	CurrentRouteID            string              `json:"current_route_id"`
	CurrentRouteStartedAt     string              `json:"current_route_started_at"`
	CurrentRouteStopsDone     int                 `json:"current_route_stops_done"`
	CurrentRouteStopsTotal    int                 `json:"current_route_stops_total"`
	CurrentRouteAvgDwellSec   float64             `json:"current_route_avg_dwell_sec"`
	CurrentRouteMaxDwellSec   float64             `json:"current_route_max_dwell_sec"`
	CurrentRouteTotalDwellSec float64             `json:"current_route_total_dwell_sec"`
	DayRoutesCompleted        int                 `json:"day_routes_completed"`
	DayStopsTotal             int                 `json:"day_stops_total"`
	DayAvgDwellSec            float64             `json:"day_avg_dwell_sec"`
	DayMaxDwellSec            float64             `json:"day_max_dwell_sec"`
	DayTotalDwellSec          float64             `json:"day_total_dwell_sec"`
	CurrentRouteStops         []CompletedStopStat `json:"current_route_stops"`
	PastRoutes                []PastRouteStat     `json:"past_routes"`
	UpdatedAt                 string              `json:"updated_at"`
}

// CurrentRouteSummary aggregates metrics for the bus's active trip.
type CurrentRouteSummary struct {
	RouteID       string  `json:"route_id"`
	StartedAt     string  `json:"started_at"`
	StopsDone     int     `json:"stops_done"`
	StopsTotal    int     `json:"stops_total"`
	AvgDwellSec   float64 `json:"avg_dwell_sec"`
	MaxDwellSec   float64 `json:"max_dwell_sec"`
	TotalDwellSec float64 `json:"total_dwell_sec"`
	ProgressPct   int     `json:"progress_pct"`
}

// DayVehicleSummary aggregates full-day metrics for the same vehicle.
type DayVehicleSummary struct {
	RoutesCompleted  int     `json:"routes_completed"`
	StopsTotal       int     `json:"stops_total"`
	AvgDwellSec      float64 `json:"avg_dwell_sec"`
	MaxDwellSec      float64 `json:"max_dwell_sec"`
	TotalDwellSec    float64 `json:"total_dwell_sec"`
	DeltaAvgDwellSec float64 `json:"delta_avg_dwell_sec"`
}

// RouteStopProgress represents one ordered stop along the vehicle's current route.
type RouteStopProgress struct {
	Seq          int     `json:"seq"`
	StopID       string  `json:"stop_id"`
	StopName     string  `json:"stop_name"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
	Status       string  `json:"status"` // done | current | upcoming
	DwellSec     float64 `json:"dwell_sec"`
	ObservedLive bool    `json:"observed_live"`
	ArrivedAt    string  `json:"arrived_at,omitempty"`
}

// VehicleAnalyticsResponse is returned by GET /api/v1/vehicle/stats.
type VehicleAnalyticsResponse struct {
	OK                bool                `json:"ok"`
	VehicleID         string              `json:"vehicle_id"`
	ServiceDate       string              `json:"service_date"`
	LineID            string              `json:"line_id"`
	LineLabel         string              `json:"line_label"`
	RouteColor        string              `json:"route_color"`
	Headsign          string              `json:"headsign"`
	TelemetrySource   string              `json:"telemetry_source"`
	MetricsMode       string              `json:"metrics_mode"` // LIVE_OBSERVED | GTFS_SCHEDULE_ESTIMATED
	LedgerBacked      bool                `json:"ledger_backed"`
	CurrentRoute      CurrentRouteSummary `json:"current_route"`
	DaySummary        DayVehicleSummary   `json:"day_summary"`
	PastRoutes        []PastRouteStat     `json:"past_routes"`
	RouteStops        []RouteStopProgress `json:"route_stops"`
	CompletedPath     [][2]float64        `json:"completed_path"`
	RemainingPath     [][2]float64        `json:"remaining_path"`
	SampledFocusStops []string            `json:"sampled_focus_stops"`
	UpdatedAt         string              `json:"updated_at"`
}

// LoadDailyVehicleStatsFromDisk reads today's plugin daily stats checkpoint from artifactsDir.
func (s *ArtifactStore) LoadDailyVehicleStatsFromDisk(vehicleID string, now time.Time) (*VehicleTripStats, bool) {
	vid := strings.TrimSpace(vehicleID)
	if vid == "" {
		return nil, false
	}
	p := filepath.Join(s.dir, VehicleDailyStatsFileName)
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	var snap struct {
		ServiceDate string                      `json:"service_date"`
		Vehicles    map[string]VehicleTripStats `json:"vehicles"`
	}
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, false
	}
	loc, err := time.LoadLocation("Europe/Madrid")
	if err == nil {
		now = now.In(loc)
	}
	if snap.ServiceDate != now.Format("2006-01-02") {
		return nil, false
	}
	st, ok := snap.Vehicles[vid]
	if !ok {
		return nil, false
	}
	return &st, true
}

// SelectKeyStopsForLine picks up to maxStops evenly-spaced stop IDs along a line's
// representative trip for focused live EMT API polling.
func (s *ArtifactStore) SelectKeyStopsForLine(lineID, lineLabel string, maxStops int) []string {
	s.maybeRefresh()
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.gtfs == nil || maxStops <= 0 {
		return nil
	}
	wantID := strings.ToUpper(strings.TrimSpace(lineID))
	wantLabel := strings.ToUpper(strings.TrimSpace(lineLabel))
	if wantID == "" && wantLabel == "" {
		return nil
	}

	var bestTrip *TripInfo
	for i := range s.gtfs.Trips {
		tr := &s.gtfs.Trips[i]
		match := (wantID != "" && (strings.EqualFold(tr.LineID, wantID) || strings.EqualFold(tr.LineLabel, wantID))) ||
			(wantLabel != "" && (strings.EqualFold(tr.LineLabel, wantLabel) || strings.EqualFold(tr.LineID, wantLabel)))
		if !match {
			continue
		}
		if bestTrip == nil || len(tr.StopTimes) > len(bestTrip.StopTimes) {
			bestTrip = tr
		}
	}
	if bestTrip == nil || len(bestTrip.StopTimes) == 0 {
		return nil
	}

	sts := bestTrip.StopTimes
	seen := make(map[string]bool)
	out := make([]string, 0, maxStops)
	if len(sts) <= maxStops {
		for _, st := range sts {
			if st.StopID != "" && !seen[st.StopID] {
				seen[st.StopID] = true
				out = append(out, st.StopID)
			}
		}
		return out
	}

	step := float64(len(sts)-1) / float64(maxStops-1)
	for i := 0; i < maxStops; i++ {
		idx := int(math.Round(float64(i) * step))
		if idx >= len(sts) {
			idx = len(sts) - 1
		}
		sid := sts[idx].StopID
		if sid != "" && !seen[sid] {
			seen[sid] = true
			out = append(out, sid)
		}
	}
	return out
}

// BuildVehicleAnalytics builds the complete route + daily analytics response for one vehicle.
func (s *ArtifactStore) BuildVehicleAnalytics(
	now time.Time,
	vehicleID, lineID string,
	liveVeh *VehicleTwin,
	ledgerStat *VehicleTripStats,
	ledgerBacked bool,
) VehicleAnalyticsResponse {
	s.maybeRefresh()
	loc, err := time.LoadLocation("Europe/Madrid")
	if err == nil {
		now = now.In(loc)
	}
	serviceDate := now.Format("2006-01-02")
	nowISO := now.UTC().Format(time.RFC3339)

	// Merge Bindu SQL stat with local daily checkpoint if SQL has no record yet.
	stat := ledgerStat
	if stat == nil {
		if diskStat, ok := s.LoadDailyVehicleStatsFromDisk(vehicleID, now); ok {
			stat = diskStat
		}
	}

	// Resolve vehicle metadata.
	effLineID := strings.TrimSpace(lineID)
	effLineLabel := effLineID
	headsign := ""
	telSource := "GTFS_SCHEDULE_TWIN"
	var vehLat, vehLon float64
	var curStopID, nextStopID, dwellState string

	if liveVeh != nil {
		if liveVeh.LineID != "" {
			effLineID = liveVeh.LineID
		}
		if liveVeh.LineLabel != "" {
			effLineLabel = liveVeh.LineLabel
		}
		headsign = liveVeh.Headsign
		if liveVeh.TelemetrySource != "" {
			telSource = liveVeh.TelemetrySource
		}
		vehLat = liveVeh.Latitude
		vehLon = liveVeh.Longitude
		curStopID = liveVeh.CurrentStopID
		nextStopID = liveVeh.NextStopID
		dwellState = liveVeh.DwellState
	}
	if stat != nil {
		if effLineID == "" {
			effLineID = stat.LineID
		}
		if effLineLabel == "" || effLineLabel == effLineID {
			if stat.LineLabel != "" {
				effLineLabel = stat.LineLabel
			}
		}
		if headsign == "" {
			headsign = stat.Headsign
		}
		if stat.TelemetrySource == "LIVE_EMT_API" {
			telSource = "LIVE_EMT_API"
		}
	}

	s.mu.RLock()
	routeColor := s.routeColorFor(effLineID, effLineLabel)
	tr := s.matchTripLocked(vehicleID, effLineID, effLineLabel, headsign, curStopID, nextStopID)

	// Map observed stop dwell times by stop_id
	obsByStop := make(map[string]CompletedStopStat)
	if stat != nil {
		for _, cs := range stat.CurrentRouteStops {
			if cs.StopID != "" {
				obsByStop[cs.StopID] = cs
			}
		}
	}

	var (
		routeStops    []RouteStopProgress
		completedPath [][2]float64
		remainingPath [][2]float64
		gtfsDoneCount int
		gtfsTotal     int
	)

	if tr != nil && len(tr.StopTimes) > 0 {
		if headsign == "" {
			headsign = tr.Headsign
		}
		if effLineID == "" {
			effLineID = tr.LineID
		}
		if effLineLabel == "" {
			effLineLabel = tr.LineLabel
		}
		gtfsTotal = len(tr.StopTimes)
		curIdx := s.locateTripStopIndexLocked(tr, curStopID, nextStopID, vehLat, vehLon, now)

		routeStops = make([]RouteStopProgress, 0, len(tr.StopTimes))
		for i, st := range tr.StopTimes {
			si := s.stopByID[st.StopID]
			stopName := st.StopName
			if stopName == "" {
				stopName = si.StopName
			}
			if stopName == "" {
				stopName = "Stop " + st.StopID
			}
			status := "upcoming"
			if i < curIdx {
				status = "done"
				gtfsDoneCount++
			} else if i == curIdx {
				if dwellState == "DWELLING_AT_STOP" {
					status = "current"
				} else {
					status = "done"
					gtfsDoneCount++
				}
			}

			dwell := 0.0
			obsLive := false
			arrAt := ""
			if cs, ok := obsByStop[st.StopID]; ok {
				dwell = cs.DwellSec
				obsLive = cs.ObservedLive
				arrAt = cs.ArrivedAt
				if status == "upcoming" {
					status = "done"
				}
			} else if status == "done" && telSource != "LIVE_EMT_API" {
				// Honest GTFS schedule reference dwell (20s synthetic window)
				dwell = 20.0
			}

			routeStops = append(routeStops, RouteStopProgress{
				Seq:          i + 1,
				StopID:       st.StopID,
				StopName:     stopName,
				Lat:          si.Lat,
				Lon:          si.Lon,
				Status:       status,
				DwellSec:     dwell,
				ObservedLive: obsLive,
				ArrivedAt:    arrAt,
			})
		}

		// Split GTFS route shape polyline at the bus's current position
		if pts := s.gtfs.Shapes[tr.ShapeID]; len(pts) >= 2 {
			splitLat, splitLon := vehLat, vehLon
			if splitLat == 0 && splitLon == 0 && curIdx >= 0 && curIdx < len(routeStops) {
				splitLat = routeStops[curIdx].Lat
				splitLon = routeStops[curIdx].Lon
			}
			if splitLat != 0 || splitLon != 0 {
				idx := nearestShapeIndex(pts, splitLat, splitLon)
				if idx < 1 {
					idx = 1
				}
				if idx >= len(pts) {
					idx = len(pts) - 1
				}
				completedPath = make([][2]float64, idx+1)
				copy(completedPath, pts[:idx+1])
				remainingPath = make([][2]float64, len(pts)-idx)
				copy(remainingPath, pts[idx:])
			} else {
				remainingPath = append([][2]float64(nil), pts...)
			}
		}
	} else if stat != nil && len(stat.CurrentRouteStops) > 0 {
		// Fallback to observed live stops even if GTFS trip wasn't matched
		for i, cs := range stat.CurrentRouteStops {
			routeStops = append(routeStops, RouteStopProgress{
				Seq:          i + 1,
				StopID:       cs.StopID,
				StopName:     cs.StopName,
				Lat:          cs.Lat,
				Lon:          cs.Lon,
				Status:       "done",
				DwellSec:     cs.DwellSec,
				ObservedLive: cs.ObservedLive,
				ArrivedAt:    cs.ArrivedAt,
			})
		}
	}
	s.mu.RUnlock()

	metricsMode := "GTFS_SCHEDULE_ESTIMATED"
	curSummary := CurrentRouteSummary{
		RouteID:    vehicleID + "-" + serviceDate,
		StartedAt:  nowISO,
		StopsDone:  gtfsDoneCount,
		StopsTotal: gtfsTotal,
	}
	daySummary := DayVehicleSummary{}
	var pastRoutes []PastRouteStat

	if stat != nil && (stat.TelemetrySource == "LIVE_EMT_API" || stat.DayStopsTotal > 0 || stat.DayRoutesCompleted > 0) {
		if stat.TelemetrySource == "LIVE_EMT_API" && stat.DayStopsTotal > 0 {
			metricsMode = "LIVE_OBSERVED"
		}
		curSummary.RouteID = stat.CurrentRouteID
		curSummary.StartedAt = stat.CurrentRouteStartedAt
		if stat.CurrentRouteStopsDone > 0 || stat.TelemetrySource == "LIVE_EMT_API" {
			// For live buses, show the greater of observed dwell stops or route progress
			if stat.CurrentRouteStopsDone > 0 {
				curSummary.StopsDone = stat.CurrentRouteStopsDone
			}
			curSummary.AvgDwellSec = stat.CurrentRouteAvgDwellSec
			curSummary.MaxDwellSec = stat.CurrentRouteMaxDwellSec
			curSummary.TotalDwellSec = stat.CurrentRouteTotalDwellSec
		}
		if curSummary.StopsTotal == 0 {
			curSummary.StopsTotal = stat.CurrentRouteStopsTotal
		}
		daySummary.RoutesCompleted = stat.DayRoutesCompleted
		daySummary.StopsTotal = stat.DayStopsTotal
		daySummary.AvgDwellSec = stat.DayAvgDwellSec
		daySummary.MaxDwellSec = stat.DayMaxDwellSec
		daySummary.TotalDwellSec = stat.DayTotalDwellSec
		if curSummary.AvgDwellSec > 0 && daySummary.AvgDwellSec > 0 {
			daySummary.DeltaAvgDwellSec = math.Round((curSummary.AvgDwellSec-daySummary.AvgDwellSec)*10) / 10
		}
		pastRoutes = append([]PastRouteStat(nil), stat.PastRoutes...)
	}

	// If no dwell observations exist yet on a GTFS schedule vehicle, show honest GTFS schedule values.
	if metricsMode != "LIVE_OBSERVED" && curSummary.AvgDwellSec == 0 && curSummary.StopsDone > 0 && telSource != "LIVE_EMT_API" {
		curSummary.AvgDwellSec = 20.0
		curSummary.MaxDwellSec = 20.0
		curSummary.TotalDwellSec = float64(curSummary.StopsDone) * 20.0
		if daySummary.StopsTotal == 0 {
			daySummary.StopsTotal = curSummary.StopsDone
			daySummary.AvgDwellSec = 20.0
			daySummary.MaxDwellSec = 20.0
			daySummary.TotalDwellSec = curSummary.TotalDwellSec
		}
	}

	if curSummary.StopsTotal > 0 {
		pct := int(math.Round(float64(curSummary.StopsDone) * 100.0 / float64(curSummary.StopsTotal)))
		if pct > 100 {
			pct = 100
		}
		if pct < 0 {
			pct = 0
		}
		curSummary.ProgressPct = pct
	}

	if pastRoutes == nil {
		pastRoutes = []PastRouteStat{}
	}
	if routeStops == nil {
		routeStops = []RouteStopProgress{}
	}
	if completedPath == nil {
		completedPath = [][2]float64{}
	}
	if remainingPath == nil {
		remainingPath = [][2]float64{}
	}

	focusStops := s.SelectKeyStopsForLine(effLineID, effLineLabel, 6)
	if focusStops == nil {
		focusStops = []string{}
	}

	updatedAt := nowISO
	if stat != nil && stat.UpdatedAt != "" {
		updatedAt = stat.UpdatedAt
	}

	return VehicleAnalyticsResponse{
		OK:                true,
		VehicleID:         vehicleID,
		ServiceDate:       serviceDate,
		LineID:            effLineID,
		LineLabel:         effLineLabel,
		RouteColor:        routeColor,
		Headsign:          headsign,
		TelemetrySource:   telSource,
		MetricsMode:       metricsMode,
		LedgerBacked:      ledgerBacked,
		CurrentRoute:      curSummary,
		DaySummary:        daySummary,
		PastRoutes:        pastRoutes,
		RouteStops:        routeStops,
		CompletedPath:     completedPath,
		RemainingPath:     remainingPath,
		SampledFocusStops: focusStops,
		UpdatedAt:         updatedAt,
	}
}

func (s *ArtifactStore) matchTripLocked(vehicleID, lineID, lineLabel, headsign, curStopID, nextStopID string) *TripInfo {
	if s.gtfs == nil {
		return nil
	}
	// 1. Direct trip ID match for GTFS interpolated buses ("emt-<trip_id>")
	if strings.HasPrefix(vehicleID, "emt-") && !strings.HasPrefix(vehicleID, "emt-live-") {
		tripID := strings.TrimPrefix(vehicleID, "emt-")
		for i := range s.gtfs.Trips {
			if s.gtfs.Trips[i].TripID == tripID {
				return &s.gtfs.Trips[i]
			}
		}
	}

	// 2. Match by line + headsign + stop membership (best for LIVE_EMT_API vehicles)
	wantHead := strings.ToUpper(strings.TrimSpace(headsign))
	var best *TripInfo
	bestScore := -1
	for i := range s.gtfs.Trips {
		tr := &s.gtfs.Trips[i]
		lineMatch := (lineID != "" && (strings.EqualFold(tr.LineID, lineID) || strings.EqualFold(tr.LineLabel, lineID))) ||
			(lineLabel != "" && (strings.EqualFold(tr.LineLabel, lineLabel) || strings.EqualFold(tr.LineID, lineLabel)))
		if !lineMatch {
			continue
		}
		score := len(tr.StopTimes)
		trHead := strings.ToUpper(strings.TrimSpace(tr.Headsign))
		if wantHead != "" && trHead != "" {
			if trHead == wantHead {
				score += 500
			} else if strings.Contains(trHead, wantHead) || strings.Contains(wantHead, trHead) {
				score += 250
			}
		}
		if curStopID != "" || nextStopID != "" {
			for _, st := range tr.StopTimes {
				if curStopID != "" && st.StopID == curStopID {
					score += 200
				}
				if nextStopID != "" && st.StopID == nextStopID {
					score += 200
				}
			}
		}
		if score > bestScore {
			bestScore = score
			best = tr
		}
	}
	return best
}

func (s *ArtifactStore) locateTripStopIndexLocked(tr *TripInfo, curStopID, nextStopID string, lat, lon float64, now time.Time) int {
	if tr == nil || len(tr.StopTimes) == 0 {
		return 0
	}
	if curStopID != "" {
		for i, st := range tr.StopTimes {
			if st.StopID == curStopID {
				return i
			}
		}
	}
	if nextStopID != "" {
		for i, st := range tr.StopTimes {
			if st.StopID == nextStopID {
				if i > 0 {
					return i - 1
				}
				return 0
			}
		}
	}
	if lat != 0 || lon != 0 {
		bestIdx := 0
		bestDist := math.MaxFloat64
		for i, st := range tr.StopTimes {
			si, ok := s.stopByID[st.StopID]
			if !ok {
				continue
			}
			d := (si.Lat-lat)*(si.Lat-lat) + (si.Lon-lon)*(si.Lon-lon)
			if d < bestDist {
				bestDist = d
				bestIdx = i
			}
		}
		return bestIdx
	}
	// Fallback by Madrid schedule time
	secOfDay := now.Hour()*3600 + now.Minute()*60 + now.Second()
	for i := len(tr.StopTimes) - 1; i >= 0; i-- {
		if secOfDay >= tr.StopTimes[i].ArrivalSec {
			return i
		}
	}
	return 0
}
