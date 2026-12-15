package twinstate

import (
	_ "time/tzdata"

	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// VehicleTwin represents a live or schedule-interpolated bus in the 3D twin.
type VehicleTwin struct {
	VehicleID       string  `json:"vehicle_id"`
	LineID          string  `json:"line_id"`
	LineLabel       string  `json:"line_label"`
	RouteColor      string  `json:"route_color"`
	Direction       string  `json:"direction"`
	Headsign        string  `json:"headsign"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	BearingDeg      float64 `json:"bearing_deg"`
	SpeedKMH        float64 `json:"speed_kmh"`
	DwellState      string  `json:"dwell_state"` // MOVING | DWELLING_AT_STOP | DEPARTING
	CurrentStopID   string  `json:"current_stop_id"`
	CurrentStopName string  `json:"current_stop_name"`
	NextStopID      string  `json:"next_stop_id"`
	NextStopName    string  `json:"next_stop_name"`
	ETANextStopSec  int     `json:"eta_next_stop_sec"`
	TelemetrySource string  `json:"telemetry_source"` // LIVE_EMT_API | GTFS_SCHEDULE_TWIN
	UpdatedAt       string  `json:"updated_at"`
}

// StopArrival represents an upcoming bus arrival at a stop.
type StopArrival struct {
	StopID            string `json:"stop_id"`
	StopName          string `json:"stop_name"`
	LineID            string `json:"line_id"`
	LineLabel         string `json:"line_label"`
	Destination       string `json:"destination"`
	EstimateArriveSec int    `json:"estimate_arrive_sec"`
	DistanceBusM      int    `json:"distance_bus_m"`
	VehicleID         string `json:"vehicle_id"`
	TelemetrySource   string `json:"telemetry_source"`
	UpdatedAt         string `json:"updated_at"`
}

// TransitAlert represents a live GTFS-RT / Bindu transit alert.
type TransitAlert struct {
	AlertID        string `json:"alert_id"`
	LineID         string `json:"line_id"`
	StopID         string `json:"stop_id"`
	Severity       string `json:"severity"`
	AlertType      string `json:"alert_type"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	NotifyWhatsApp bool   `json:"notify_whatsapp"`
	CreatedAt      string `json:"created_at"`
}

// BatchIngestionRun represents a batch ingestion status record from Bindu.
type BatchIngestionRun struct {
	RunID               string `json:"run_id"`
	Status              string `json:"status"`
	BuildingsCount      int    `json:"buildings_count"`
	BuildingTilesCount  int    `json:"building_tiles_count"`
	GTFSLinesCount      int    `json:"gtfs_lines_count"`
	GTFSStopsCount      int    `json:"gtfs_stops_count"`
	GTFSShapesCount     int    `json:"gtfs_shapes_count"`
	ArtifactsDir        string `json:"artifacts_dir"`
	CatastroSource      string `json:"catastro_source"`
	GTFSSource          string `json:"gtfs_source"`
	ErrorDetail         string `json:"error_detail"`
	CompletedAt         string `json:"completed_at"`
}

// WhatsAppAudit represents a SendWhatsAppResult ledger record.
type WhatsAppAudit struct {
	Status       string `json:"status"`
	Recipient    string `json:"recipient"`
	PhoneNumber  string `json:"phone_number"`
	Language     string `json:"language"`
	MessageID    string `json:"message_id"`
	EPC          string `json:"epc_hex"`
	ErrorMessage string `json:"error_message"`
	Timestamp    string `json:"timestamp"`
}

// TwinStateResponse is returned by GET /api/v1/twin/state.
type TwinStateResponse struct {
	OK             bool                `json:"ok"`
	GeneratedAt    string              `json:"generated_at"`
	TelemetryMode  string              `json:"telemetry_mode"`
	EMTAuthStatus  string              `json:"emt_auth_status"`
	LedgerBacked   bool                `json:"ledger_backed"`
	BinduSQLOK     bool                `json:"bindu_sql_ok"`
	LastLedgerSync string              `json:"last_ledger_sync"`
	Vehicles       []VehicleTwin       `json:"vehicles"`
	Arrivals       []StopArrival       `json:"arrivals"`
	Alerts         []TransitAlert      `json:"alerts"`
	BatchRuns      []BatchIngestionRun `json:"batch_runs"`
	WhatsAppAudits []WhatsAppAudit     `json:"whatsapp_audits"`
}

// MadridNow returns current time in Europe/Madrid.
func MadridNow() time.Time {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return time.Now().UTC().Add(1 * time.Hour)
	}
	return time.Now().In(loc)
}

func isServiceActive(services map[string]ServiceCalendar, serviceID string, madridTime time.Time) bool {
	if len(services) == 0 || serviceID == "" {
		return true
	}
	cal, ok := services[serviceID]
	if !ok {
		return true
	}
	dateStr := madridTime.Format("20060102")
	for _, rm := range cal.RemovedDates {
		if rm == dateStr {
			return false
		}
	}
	for _, add := range cal.AddedDates {
		if add == dateStr {
			return true
		}
	}
	if cal.StartDate != "" && dateStr < cal.StartDate {
		return false
	}
	if cal.EndDate != "" && dateStr > cal.EndDate {
		return false
	}
	// Go Weekday: Sunday=0, Monday=1..Saturday=6 -> map to Mon=0..Sun=6
	wd := (int(madridTime.Weekday()) + 6) % 7
	return cal.Days[wd]
}

// InterpolateFleet computes live Madrid-time vehicle positions across all GTFS lines
// (or filtered lines) and upcoming arrivals for targetStops.
func (s *ArtifactStore) InterpolateFleet(now time.Time, linesCSV string, targetStops []string) ([]VehicleTwin, []StopArrival) {
	s.maybeRefresh()
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.gtfs == nil || len(s.gtfs.Trips) == 0 {
		return []VehicleTwin{}, []StopArrival{}
	}

	loc, err := time.LoadLocation("Europe/Madrid")
	if err == nil {
		now = now.In(loc)
	}
	secOfDay := float64(now.Hour()*3600+now.Minute()*60+now.Second()) + float64(now.Nanosecond())/1e9
	yesterday := now.Add(-24 * time.Hour)

	lineFilter := parseLineFilter(linesCSV)
	stopSet := make(map[string]bool, len(targetStops))
	for _, sid := range targetStops {
		if t := strings.TrimSpace(sid); t != "" {
			stopSet[t] = true
		}
	}

	nowISO := now.UTC().Format(time.RFC3339)
	vehicles := make([]VehicleTwin, 0, 256)
	arrivals := make([]StopArrival, 0, 64)

	for _, tr := range s.gtfs.Trips {
		if len(tr.StopTimes) < 2 {
			continue
		}
		if len(lineFilter) > 0 && !lineFilter[strings.ToUpper(tr.LineID)] && !lineFilter[strings.ToUpper(tr.LineLabel)] {
			continue
		}

		firstArr := float64(tr.StopTimes[0].ArrivalSec)
		lastDep := float64(tr.StopTimes[len(tr.StopTimes)-1].DepartureSec)
		todayActive := isServiceActive(s.gtfs.Services, tr.ServiceID, now)
		yesterdayActive := isServiceActive(s.gtfs.Services, tr.ServiceID, yesterday)

		var evalSec float64
		active := false
		if secOfDay >= firstArr && secOfDay <= lastDep && todayActive {
			evalSec = secOfDay
			active = true
		} else if secOfDay+86400 >= firstArr && secOfDay+86400 <= lastDep && yesterdayActive {
			evalSec = secOfDay + 86400
			active = true
		}

		// Collect upcoming arrivals at requested stops for both today's service day (secOfDay)
		// and yesterday's post-midnight night-owl ("Búho") trips (secOfDay + 86400).
		if len(stopSet) > 0 && (todayActive || (yesterdayActive && lastDep >= 86400)) {
			for _, st := range tr.StopTimes {
				if !stopSet[st.StopID] {
					continue
				}
				eta := -1
				if todayActive {
					cand := int(math.Round(float64(st.ArrivalSec) - secOfDay))
					if cand >= 0 && cand <= 3600 {
						eta = cand
					}
				}
				if eta < 0 && yesterdayActive && float64(st.ArrivalSec) >= 86400 {
					cand := int(math.Round(float64(st.ArrivalSec) - (secOfDay + 86400)))
					if cand >= 0 && cand <= 3600 {
						eta = cand
					}
				}
				if eta >= 0 {
					stopName := st.StopName
					if stopName == "" {
						if si, ok := s.stopByID[st.StopID]; ok {
							stopName = si.StopName
						}
					}
					distM := int(math.Round(float64(eta) * 6.8)) // ~24.5 km/h = 6.8 m/s
					arrivals = append(arrivals, StopArrival{
						StopID:            st.StopID,
						StopName:          stopName,
						LineID:            tr.LineID,
						LineLabel:         tr.LineLabel,
						Destination:       tr.Headsign,
						EstimateArriveSec: eta,
						DistanceBusM:      distM,
						VehicleID:         "emt-" + tr.TripID,
						TelemetrySource:   "GTFS_SCHEDULE_TWIN",
						UpdatedAt:         nowISO,
					})
				}
			}
		}

		if !active {
			continue
		}

		vt, ok := s.interpolateTripAt(&tr, evalSec, nowISO)
		if ok {
			vehicles = append(vehicles, vt)
		}
	}

	sort.Slice(vehicles, func(i, j int) bool {
		if vehicles[i].LineLabel != vehicles[j].LineLabel {
			return vehicles[i].LineLabel < vehicles[j].LineLabel
		}
		return vehicles[i].VehicleID < vehicles[j].VehicleID
	})

	sort.Slice(arrivals, func(i, j int) bool {
		return arrivals[i].EstimateArriveSec < arrivals[j].EstimateArriveSec
	})

	return vehicles, arrivals
}

func (s *ArtifactStore) interpolateTripAt(tr *TripInfo, evalSec float64, nowISO string) (VehicleTwin, bool) {
	sts := tr.StopTimes
	var segIdx int
	found := false
	for i := 0; i < len(sts)-1; i++ {
		if evalSec >= float64(sts[i].ArrivalSec) && evalSec <= float64(sts[i+1].ArrivalSec) {
			segIdx = i
			found = true
			break
		}
	}
	if !found {
		last := sts[len(sts)-1]
		if evalSec > float64(last.ArrivalSec) && evalSec <= float64(last.DepartureSec) {
			si, ok := s.stopByID[last.StopID]
			if !ok {
				return VehicleTwin{}, false
			}
			return VehicleTwin{
				VehicleID:       "emt-" + tr.TripID,
				LineID:          tr.LineID,
				LineLabel:       tr.LineLabel,
				RouteColor:      s.routeColorFor(tr.LineID, tr.LineLabel),
				Direction:       strconv.Itoa(tr.DirectionID),
				Headsign:        tr.Headsign,
				Latitude:        si.Lat,
				Longitude:       si.Lon,
				BearingDeg:      0,
				SpeedKMH:        0,
				DwellState:      "DWELLING_AT_STOP",
				CurrentStopID:   last.StopID,
				CurrentStopName: last.StopName,
				NextStopID:      last.StopID,
				NextStopName:    last.StopName,
				ETANextStopSec:  0,
				TelemetrySource: "GTFS_SCHEDULE_TWIN",
				UpdatedAt:       nowISO,
			}, true
		}
		return VehicleTwin{}, false
	}

	cur := sts[segIdx]
	nxt := sts[segIdx+1]
	dwellState, speedKMH, frac := ComputeDwellWindow(
		float64(cur.ArrivalSec),
		float64(cur.DepartureSec),
		float64(nxt.ArrivalSec),
		evalSec,
	)

	curStop, ok1 := s.stopByID[cur.StopID]
	nxtStop, ok2 := s.stopByID[nxt.StopID]
	if !ok1 || !ok2 {
		return VehicleTwin{}, false
	}
	if dwellState == "MOVING" {
		speedKMH = segmentSpeedKMH(
			strings.HasPrefix(tr.LineID, "crtm_"),
			curStop, nxtStop,
			float64(cur.ArrivalSec), float64(cur.DepartureSec), float64(nxt.ArrivalSec),
		)
	}

	lat, lon, brg := s.positionAlongSegment(tr.ShapeID, curStop, nxtStop, cur.ShapeDistTraveled, nxt.ShapeDistTraveled, frac)
	eta := int(math.Max(0, math.Round(float64(nxt.ArrivalSec)-evalSec)))
	if dwellState == "DWELLING_AT_STOP" {
		lat = curStop.Lat
		lon = curStop.Lon
	}

	return VehicleTwin{
		VehicleID:       "emt-" + tr.TripID,
		LineID:          tr.LineID,
		LineLabel:       tr.LineLabel,
		RouteColor:      s.routeColorFor(tr.LineID, tr.LineLabel),
		Direction:       strconv.Itoa(tr.DirectionID),
		Headsign:        tr.Headsign,
		Latitude:        math.Round(lat*1e6) / 1e6,
		Longitude:       math.Round(lon*1e6) / 1e6,
		BearingDeg:      brg,
		SpeedKMH:        speedKMH,
		DwellState:      dwellState,
		CurrentStopID:   cur.StopID,
		CurrentStopName: curStop.StopName,
		NextStopID:      nxt.StopID,
		NextStopName:    nxtStop.StopName,
		ETANextStopSec:  eta,
		TelemetrySource: "GTFS_SCHEDULE_TWIN",
		UpdatedAt:       nowISO,
	}, true
}

func (s *ArtifactStore) routeColorFor(lineID, lineLabel string) string {
	if r, ok := s.routeByID[lineID]; ok && r.RouteColor != "" {
		return r.RouteColor
	}
	if r, ok := s.routeByID[lineLabel]; ok && r.RouteColor != "" {
		return r.RouteColor
	}
	if strings.HasPrefix(strings.ToUpper(lineLabel), "N") {
		return "#6366f1"
	}
	return "#0ea5e9"
}

func (s *ArtifactStore) positionAlongSegment(shapeID string, cur, nxt StopInfo, d1, d2, frac float64) (lat, lon, brg float64) {
	pts := s.gtfs.Shapes[shapeID]
	dists := s.shapeCumDist[shapeID]
	if len(pts) >= 2 && len(dists) == len(pts) {
		total := dists[len(dists)-1]
		if total > 0 {
			i1 := nearestShapeIndex(pts, cur.Lat, cur.Lon)
			i2 := nearestShapeIndexFrom(pts, nxt.Lat, nxt.Lon, i1)
			if i2 > i1 {
				startDist := dists[i1]
				endDist := dists[i2]
				targetDist := startDist + frac*(endDist-startDist)
				for k := i1; k < i2; k++ {
					if targetDist >= dists[k] && targetDist <= dists[k+1] {
						span := dists[k+1] - dists[k]
						localF := 0.0
						if span > 0 {
							localF = (targetDist - dists[k]) / span
						}
						lon = pts[k][0] + localF*(pts[k+1][0]-pts[k][0])
						lat = pts[k][1] + localF*(pts[k+1][1]-pts[k][1])
						brg = bearingDegrees(pts[k][1], pts[k][0], pts[k+1][1], pts[k+1][0])
						return lat, lon, brg
					}
				}
			}
		}
	}

	lat = cur.Lat + frac*(nxt.Lat-cur.Lat)
	lon = cur.Lon + frac*(nxt.Lon-cur.Lon)
	brg = bearingDegrees(cur.Lat, cur.Lon, nxt.Lat, nxt.Lon)
	return lat, lon, brg
}

func nearestShapeIndex(pts [][2]float64, lat, lon float64) int {
	return nearestShapeIndexFrom(pts, lat, lon, 0)
}

func nearestShapeIndexFrom(pts [][2]float64, lat, lon float64, start int) int {
	if start < 0 || start >= len(pts) {
		start = 0
	}
	bestIdx := start
	bestDist := math.MaxFloat64
	for i := start; i < len(pts); i++ {
		pt := pts[i]
		d := (pt[1]-lat)*(pt[1]-lat) + (pt[0]-lon)*(pt[0]-lon)
		if d < bestDist {
			bestDist = d
			bestIdx = i
		}
	}
	return bestIdx
}

// MergeTwinState combines interpolated GTFS fleet/arrivals with live Bindu SQL
// ledger records and labels telemetry_mode and ledger_backed truthfully.
func (s *ArtifactStore) MergeTwinState(
	now time.Time,
	linesCSV string,
	targetStops []string,
	ledgerVehicles []VehicleTwin,
	ledgerArrivals []StopArrival,
	alerts []TransitAlert,
	batchRuns []BatchIngestionRun,
	waAudits []WhatsAppAudit,
	binduSQLOK bool,
	lastLedgerSync string,
) TwinStateResponse {
	interpVehicles, interpArrivals := s.InterpolateFleet(now, linesCSV, targetStops)

	lineFilter := parseLineFilter(linesCSV)
	stopFilter := make(map[string]bool, len(targetStops))
	for _, st := range targetStops {
		if t := strings.TrimSpace(st); t != "" {
			stopFilter[t] = true
		}
	}

	byVehicle := make(map[string]VehicleTwin, len(interpVehicles)+len(ledgerVehicles))
	for _, v := range interpVehicles {
		byVehicle[v.VehicleID] = v
	}
	liveEMT := false
	for _, lv := range ledgerVehicles {
		if lv.TelemetrySource == "LIVE_EMT_API" {
			liveEMT = true
		}
		if len(lineFilter) > 0 && !lineFilter[strings.ToUpper(lv.LineID)] && !lineFilter[strings.ToUpper(lv.LineLabel)] {
			continue
		}
		if lv.RouteColor == "" {
			lv.RouteColor = s.routeColorFor(lv.LineID, lv.LineLabel)
		}
		// Schedule twins stored in the ledger are older copies of what was just
		// interpolated; letting them win would make buses jump backwards.
		if lv.TelemetrySource != "LIVE_EMT_API" && len(interpVehicles) > 0 {
			continue
		}
		byVehicle[lv.VehicleID] = lv
	}

	mergedVehicles := make([]VehicleTwin, 0, len(byVehicle))
	for _, v := range byVehicle {
		mergedVehicles = append(mergedVehicles, v)
	}
	sort.Slice(mergedVehicles, func(i, j int) bool {
		if mergedVehicles[i].LineLabel != mergedVehicles[j].LineLabel {
			return mergedVehicles[i].LineLabel < mergedVehicles[j].LineLabel
		}
		return mergedVehicles[i].VehicleID < mergedVehicles[j].VehicleID
	})

	arrKey := func(a StopArrival) string {
		return a.StopID + "|" + a.LineID + "|" + a.VehicleID
	}
	byArrival := make(map[string]StopArrival, len(interpArrivals)+len(ledgerArrivals))
	for _, a := range interpArrivals {
		byArrival[arrKey(a)] = a
	}
	for _, la := range ledgerArrivals {
		if la.TelemetrySource == "LIVE_EMT_API" {
			liveEMT = true
		}
		if len(stopFilter) > 0 && !stopFilter[la.StopID] {
			continue
		}
		if len(lineFilter) > 0 && !lineFilter[strings.ToUpper(la.LineID)] && !lineFilter[strings.ToUpper(la.LineLabel)] {
			continue
		}
		byArrival[arrKey(la)] = la
	}

	mergedArrivals := make([]StopArrival, 0, len(byArrival))
	for _, a := range byArrival {
		mergedArrivals = append(mergedArrivals, a)
	}
	sort.Slice(mergedArrivals, func(i, j int) bool {
		if mergedArrivals[i].EstimateArriveSec != mergedArrivals[j].EstimateArriveSec {
			return mergedArrivals[i].EstimateArriveSec < mergedArrivals[j].EstimateArriveSec
		}
		return mergedArrivals[i].StopID < mergedArrivals[j].StopID
	})

	// ledger_backed is true ONLY when Bindu SQL returned actual twin rows.
	ledgerBacked := binduSQLOK && (len(ledgerVehicles) > 0 || len(ledgerArrivals) > 0)

	telemetryMode := "GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS"
	emtAuth := "UNPROVISIONED"
	if liveEMT {
		telemetryMode = "LIVE_EMT_API"
		emtAuth = "OK"
	}

	if alerts == nil {
		alerts = []TransitAlert{}
	}
	if batchRuns == nil {
		batchRuns = []BatchIngestionRun{}
	}
	if waAudits == nil {
		waAudits = []WhatsAppAudit{}
	}

	return TwinStateResponse{
		OK:             true,
		GeneratedAt:    now.UTC().Format(time.RFC3339),
		TelemetryMode:  telemetryMode,
		EMTAuthStatus:  emtAuth,
		LedgerBacked:   ledgerBacked,
		BinduSQLOK:     binduSQLOK,
		LastLedgerSync: lastLedgerSync,
		Vehicles:       mergedVehicles,
		Arrivals:       mergedArrivals,
		Alerts:         alerts,
		BatchRuns:      batchRuns,
		WhatsAppAudits: waAudits,
	}
}

func isHighwayStopName(name string) bool {
	u := strings.ToUpper(name)
	return strings.Contains(u, "CTRA.A1") ||
		strings.Contains(u, "CTRA. A1") ||
		strings.Contains(u, "A-1") ||
		strings.Contains(u, "M-607") ||
		strings.Contains(u, "CTRA.IRÚN") ||
		strings.Contains(u, "CTRA. IRUN") ||
		strings.Contains(u, "AUTOVÍA") ||
		strings.Contains(u, "AUTOVIA")
}

func segmentSpeedKMH(isCRTM bool, curStop, nxtStop StopInfo, curArr, curDep, nextArr float64) float64 {
	segDur := nextArr - curArr
	if segDur <= 0 {
		segDur = nextArr - curDep
	}
	distM := haversineMeters(curStop.Lat, curStop.Lon, nxtStop.Lat, nxtStop.Lon)
	if segDur <= 0 || distM <= 0 {
		if isCRTM {
			return 60.0
		}
		return 28.0
	}
	dwellDur := math.Max(curDep-curArr, 20.0)
	if dwellDur > segDur*0.45 {
		dwellDur = segDur * 0.45
	}
	departDur := math.Min(3.0, math.Max(0, (segDur-dwellDur)*0.3))
	moveDur := segDur - dwellDur - departDur
	if moveDur <= 0 {
		moveDur = segDur
	}
	// Map interpolation covers 88% of segment along ~1.18x street tortuosity during moveDur.
	kmh := ((distM * 1.04) / moveDur) * 3.6
	if isCRTM {
		if isHighwayStopName(curStop.StopName) && isHighwayStopName(nxtStop.StopName) {
			if kmh < 85.0 {
				kmh = 85.0
			} else if kmh > 100.0 {
				kmh = 100.0
			}
		} else if distM >= 1200 {
			if kmh < 75.0 {
				kmh = 75.0
			} else if kmh > 100.0 {
				kmh = 100.0
			}
		} else {
			if kmh < 22.0 {
				kmh = 22.0
			} else if kmh > 55.0 {
				kmh = 55.0
			}
		}
	} else {
		if isHighwayStopName(curStop.StopName) && isHighwayStopName(nxtStop.StopName) {
			if kmh < 60.0 {
				kmh = 60.0
			} else if kmh > 80.0 {
				kmh = 80.0
			}
		} else if distM >= 1000 {
			if kmh < 40.0 {
				kmh = 40.0
			} else if kmh > 65.0 {
				kmh = 65.0
			}
		} else {
			if kmh < 24.0 {
				kmh = 24.0
			} else if kmh > 52.0 {
				kmh = 52.0
			}
		}
	}
	return math.Round(kmh*10) / 10
}
