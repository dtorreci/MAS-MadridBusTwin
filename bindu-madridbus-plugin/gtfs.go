package main

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	DefaultGTFSURL               = "http://servicios.emtmadrid.es:8080/GTFS/transitEMT.zip"
	DefaultCRTMInterurbanGTFSURL = "https://www.arcgis.com/sharing/rest/content/items/885399f83408473c8d815e40c5e702b7/data"
	SyntheticDwellSec            = 20.0
	SyntheticDepartSec           = 3.0
	TripKeepMinSpacingSec        = 1800 // 30-min spacing keeps active buses on all 237 lines 24/7 while keeping catalog fast (<1.5s load)
)

// RouteInfo describes one EMT or CRTM GTFS line.
type RouteInfo struct {
	LineID        string `json:"line_id"`
	LineLabel     string `json:"line_label"`
	RouteLongName string `json:"route_long_name"`
	RouteColor    string `json:"route_color"`
	StopsCount    int    `json:"stops_count"`
	IsNightOwl    bool   `json:"is_night_owl"`
	Network       string `json:"network,omitempty"`
}

// StopInfo describes one EMT or CRTM GTFS stop.
type StopInfo struct {
	StopID   string   `json:"stop_id"`
	StopCode string   `json:"stop_code,omitempty"`
	StopName string   `json:"stop_name"`
	Lat      float64  `json:"lat"`
	Lon      float64  `json:"lon"`
	Lines    []string `json:"lines,omitempty"`
	Network  string   `json:"network,omitempty"`
}

// StopTimeInfo represents one scheduled stop along a trip.
type StopTimeInfo struct {
	StopID            string  `json:"stop_id"`
	ArrivalSec        int     `json:"arrival_sec"`
	DepartureSec      int     `json:"departure_sec"`
	ShapeDistTraveled float64 `json:"shape_dist_traveled,omitempty"`
}

// TripInfo represents a GTFS trip schedule.
type TripInfo struct {
	TripID      string         `json:"trip_id"`
	LineID      string         `json:"line_id"`
	LineLabel   string         `json:"line_label"`
	ServiceID   string         `json:"service_id,omitempty"`
	DirectionID int            `json:"direction_id"`
	Headsign    string         `json:"headsign"`
	ShapeID     string         `json:"shape_id"`
	StopTimes   []StopTimeInfo `json:"stop_times"`
}

// ServiceCalendar represents active GTFS weekdays and date exceptions.
type ServiceCalendar struct {
	Days         [7]bool  `json:"days"` // 0=Mon..6=Sun
	StartDate    string   `json:"start_date,omitempty"`
	EndDate      string   `json:"end_date,omitempty"`
	AddedDates   []string `json:"added_dates,omitempty"`
	RemovedDates []string `json:"removed_dates,omitempty"`
}

// GTFSCatalog is the compact, full-network EMT catalog persisted to gtfs_catalog.json.
type GTFSCatalog struct {
	GeneratedAt string                     `json:"generated_at"`
	Source      string                     `json:"source"`
	RoutesCount int                        `json:"routes_count"`
	StopsCount  int                        `json:"stops_count"`
	ShapesCount int                        `json:"shapes_count"`
	TripsCount  int                        `json:"trips_count"`
	Routes      []RouteInfo                `json:"routes"`
	Stops       []StopInfo                 `json:"stops"`
	Shapes      map[string][][2]float64    `json:"shapes"`
	Trips       []TripInfo                 `json:"trips"`
	Services    map[string]ServiceCalendar `json:"services,omitempty"`

	// Runtime lookup indices (not serialized)
	routeByID    map[string]RouteInfo   `json:"-"`
	stopByID     map[string]StopInfo    `json:"-"`
	shapeCumDist map[string][]float64   `json:"-"`
}

// BuildIndices builds fast in-memory lookup maps after loading or generating a catalog.
func (c *GTFSCatalog) BuildIndices() {
	c.routeByID = make(map[string]RouteInfo, len(c.Routes)*2)
	for _, r := range c.Routes {
		c.routeByID[r.LineID] = r
		if r.LineLabel != "" {
			c.routeByID[r.LineLabel] = r
		}
	}
	c.stopByID = make(map[string]StopInfo, len(c.Stops))
	for _, st := range c.Stops {
		c.stopByID[st.StopID] = st
	}
	c.shapeCumDist = make(map[string][]float64, len(c.Shapes))
	for sid, pts := range c.Shapes {
		if len(pts) == 0 {
			continue
		}
		dists := make([]float64, len(pts))
		cum := 0.0
		for i := 1; i < len(pts); i++ {
			cum += haversineMeters(pts[i-1][1], pts[i-1][0], pts[i][1], pts[i][0])
			dists[i] = cum
		}
		c.shapeCumDist[sid] = dists
	}
}

// IngestGTFS downloads (or reuses cached) transitEMT.zip, parses all routes,
// stops, shapes, calendars, and trip schedules, and atomically writes
// <artifactsDir>/gtfs_catalog.json.
func IngestGTFS(ctx context.Context, client *http.Client, artifactsDir, gtfsURL string, forceRefresh bool) (*GTFSCatalog, error) {
	trimmedURL := strings.TrimSpace(gtfsURL)
	customGTFS := trimmedURL != "" && trimmedURL != DefaultGTFSURL
	if trimmedURL == "" {
		gtfsURL = DefaultGTFSURL
	} else {
		gtfsURL = trimmedURL
	}
	rawPath := filepath.Join(artifactsDir, "raw", "transitEMT.zip")
	zipPath, err := downloadWithCache(ctx, client, gtfsURL, rawPath, forceRefresh)
	if err != nil {
		return nil, fmt.Errorf("gtfs download failed: %w", err)
	}

	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("gtfs zip open failed: %w", err)
	}
	defer zr.Close()

	entryMap := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		base := strings.ToLower(filepath.Base(f.Name))
		entryMap[base] = f
	}

	routes, routeMap, err := parseGTFSRoutes(entryMap["routes.txt"])
	if err != nil {
		return nil, fmt.Errorf("routes.txt: %w", err)
	}
	stops, stopMap, err := parseGTFSStops(entryMap["stops.txt"])
	if err != nil {
		return nil, fmt.Errorf("stops.txt: %w", err)
	}
	services, err := parseGTFSCalendars(entryMap["calendar.txt"], entryMap["calendar_dates.txt"])
	if err != nil {
		return nil, fmt.Errorf("calendar: %w", err)
	}
	shapes, err := parseGTFSShapes(ctx, entryMap["shapes.txt"])
	if err != nil {
		return nil, fmt.Errorf("shapes.txt: %w", err)
	}
	tripMetaMap, err := parseGTFSTrips(ctx, entryMap["trips.txt"], routeMap)
	if err != nil {
		return nil, fmt.Errorf("trips.txt: %w", err)
	}

	keptTrips, routeStopSets, stopLineSets, err := parseAndCompactStopTimes(ctx, entryMap["stop_times.txt"], tripMetaMap)
	if err != nil {
		return nil, fmt.Errorf("stop_times.txt: %w", err)
	}

	for i := range routes {
		if set := routeStopSets[routes[i].LineID]; len(set) > 0 {
			routes[i].StopsCount = len(set)
		}
	}
	for i := range stops {
		if set := stopLineSets[stops[i].StopID]; len(set) > 0 {
			lines := make([]string, 0, len(set))
			for ln := range set {
				lines = append(lines, ln)
			}
			sort.Strings(lines)
			stops[i].Lines = lines
		}
		stopMap[stops[i].StopID] = stops[i]
	}

	cat := &GTFSCatalog{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Source:      gtfsURL,
		RoutesCount: len(routes),
		StopsCount:  len(stops),
		ShapesCount: len(shapes),
		TripsCount:  len(keptTrips),
		Routes:      routes,
		Stops:       stops,
		Shapes:      shapes,
		Trips:       keptTrips,
		Services:    services,
	}

	if !customGTFS && !strings.EqualFold(strings.TrimSpace(os.Getenv("MADRIDBUS_INCLUDE_NORTH")), "false") {
		crtmURL := strings.TrimSpace(os.Getenv("MADRIDBUS_CRTM_GTFS_URL"))
		if crtmURL == "" {
			crtmURL = DefaultCRTMInterurbanGTFSURL
		}
		if err := mergeCRTMNorthGTFS(ctx, client, artifactsDir, crtmURL, forceRefresh, cat); err != nil {
			// Non-fatal: keep EMT catalog if CRTM feed is temporarily unreachable.
			fmt.Fprintf(os.Stderr, "[madridbus] warning: CRTM North GTFS merge failed (%s): %v\n", crtmURL, err)
		}
	}

	cat.BuildIndices()

	data, err := json.Marshal(cat)
	if err != nil {
		return nil, err
	}
	outPath := filepath.Join(artifactsDir, "gtfs_catalog.json")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return nil, err
	}
	tmpPath := outPath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(tmpPath, outPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}

	return cat, nil
}

// LoadGTFSCatalog loads an existing gtfs_catalog.json from disk.
func LoadGTFSCatalog(artifactsDir string) (*GTFSCatalog, error) {
	raw, err := os.ReadFile(filepath.Join(artifactsDir, "gtfs_catalog.json"))
	if err != nil {
		return nil, err
	}
	var cat GTFSCatalog
	if err := json.Unmarshal(raw, &cat); err != nil {
		return nil, err
	}
	cat.BuildIndices()
	return &cat, nil
}

func openCSVHeaderMap(zf *zip.File) (*csv.Reader, io.Closer, map[string]int, error) {
	if zf == nil {
		return nil, nil, nil, fmt.Errorf("missing csv file in zip")
	}
	rc, err := zf.Open()
	if err != nil {
		return nil, nil, nil, err
	}
	br := bufio.NewReaderSize(rc, 256*1024)
	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	cr.ReuseRecord = true

	hdr, err := cr.Read()
	if err != nil {
		_ = rc.Close()
		return nil, nil, nil, err
	}
	idx := make(map[string]int, len(hdr))
	for i, col := range hdr {
		clean := strings.TrimPrefix(col, "\ufeff")
		clean = strings.TrimSpace(strings.ToLower(clean))
		idx[clean] = i
	}
	return cr, rc, idx, nil
}

func csvField(rec []string, idx map[string]int, col string) string {
	i, ok := idx[col]
	if !ok || i < 0 || i >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[i])
}

func parseGTFSRoutes(zf *zip.File) ([]RouteInfo, map[string]RouteInfo, error) {
	cr, rc, idx, err := openCSVHeaderMap(zf)
	if err != nil {
		return nil, nil, err
	}
	defer rc.Close()

	var routes []RouteInfo
	routeMap := make(map[string]RouteInfo, 256)
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		lineID := csvField(rec, idx, "route_id")
		if lineID == "" {
			continue
		}
		label := csvField(rec, idx, "route_short_name")
		if label == "" {
			label = lineID
		}
		longName := csvField(rec, idx, "route_long_name")
		color := strings.TrimPrefix(csvField(rec, idx, "route_color"), "#")
		isNight := strings.HasPrefix(strings.ToUpper(label), "N")
		if color == "" {
			if isNight {
				color = "6366F1"
			} else {
				color = "0178BC"
			}
		}
		color = "#" + strings.ToUpper(color)

		r := RouteInfo{
			LineID:        lineID,
			LineLabel:     label,
			RouteLongName: longName,
			RouteColor:    color,
			IsNightOwl:    isNight,
		}
		routes = append(routes, r)
		routeMap[lineID] = r
	}
	sort.Slice(routes, func(i, j int) bool {
		return routes[i].LineID < routes[j].LineID
	})
	return routes, routeMap, nil
}

func parseGTFSStops(zf *zip.File) ([]StopInfo, map[string]StopInfo, error) {
	cr, rc, idx, err := openCSVHeaderMap(zf)
	if err != nil {
		return nil, nil, err
	}
	defer rc.Close()

	var stops []StopInfo
	stopMap := make(map[string]StopInfo, 5120)
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		sid := csvField(rec, idx, "stop_id")
		if sid == "" {
			continue
		}
		lat, err1 := strconv.ParseFloat(csvField(rec, idx, "stop_lat"), 64)
		lon, err2 := strconv.ParseFloat(csvField(rec, idx, "stop_lon"), 64)
		if err1 != nil || err2 != nil {
			continue
		}
		st := StopInfo{
			StopID:   sid,
			StopName: csvField(rec, idx, "stop_name"),
			Lat:      roundCoord(lat),
			Lon:      roundCoord(lon),
		}
		stops = append(stops, st)
		stopMap[sid] = st
	}
	sort.Slice(stops, func(i, j int) bool {
		return stops[i].StopID < stops[j].StopID
	})
	return stops, stopMap, nil
}

func parseGTFSCalendars(calFile, calDatesFile *zip.File) (map[string]ServiceCalendar, error) {
	services := make(map[string]ServiceCalendar)
	if calFile != nil {
		cr, rc, idx, err := openCSVHeaderMap(calFile)
		if err != nil {
			return nil, err
		}
		dayCols := []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
		for {
			rec, err := cr.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				_ = rc.Close()
				return nil, err
			}
			sid := csvField(rec, idx, "service_id")
			if sid == "" {
				continue
			}
			var sc ServiceCalendar
			for d, col := range dayCols {
				sc.Days[d] = csvField(rec, idx, col) == "1"
			}
			sc.StartDate = csvField(rec, idx, "start_date")
			sc.EndDate = csvField(rec, idx, "end_date")
			services[sid] = sc
		}
		_ = rc.Close()
	}

	if calDatesFile != nil {
		cr, rc, idx, err := openCSVHeaderMap(calDatesFile)
		if err != nil {
			return nil, err
		}
		for {
			rec, err := cr.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				_ = rc.Close()
				return nil, err
			}
			sid := csvField(rec, idx, "service_id")
			date := csvField(rec, idx, "date")
			exType := csvField(rec, idx, "exception_type")
			if sid == "" || date == "" {
				continue
			}
			sc := services[sid]
			switch exType {
			case "1":
				sc.AddedDates = append(sc.AddedDates, date)
			case "2":
				sc.RemovedDates = append(sc.RemovedDates, date)
			}
			services[sid] = sc
		}
		_ = rc.Close()
	}
	return services, nil
}

type shapePt struct {
	seq int
	lon float64
	lat float64
}

func parseGTFSShapes(ctx context.Context, zf *zip.File) (map[string][][2]float64, error) {
	if zf == nil {
		return map[string][][2]float64{}, nil
	}
	cr, rc, idx, err := openCSVHeaderMap(zf)
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	raw := make(map[string][]shapePt, 512)
	row := 0
	for {
		row++
		if row&0x3fff == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		sid := csvField(rec, idx, "shape_id")
		if sid == "" {
			continue
		}
		lat, err1 := strconv.ParseFloat(csvField(rec, idx, "shape_pt_lat"), 64)
		lon, err2 := strconv.ParseFloat(csvField(rec, idx, "shape_pt_lon"), 64)
		seq, _ := strconv.Atoi(csvField(rec, idx, "shape_pt_sequence"))
		if err1 != nil || err2 != nil {
			continue
		}
		raw[sid] = append(raw[sid], shapePt{
			seq: seq,
			lon: roundCoord(lon),
			lat: roundCoord(lat),
		})
	}

	shapes := make(map[string][][2]float64, len(raw))
	for sid, pts := range raw {
		sort.Slice(pts, func(i, j int) bool {
			return pts[i].seq < pts[j].seq
		})
		coords := make([][2]float64, len(pts))
		for i, p := range pts {
			coords[i] = [2]float64{p.lon, p.lat}
		}
		shapes[sid] = coords
	}
	return shapes, nil
}

type tripMeta struct {
	tripID      string
	lineID      string
	lineLabel   string
	serviceID   string
	directionID int
	headsign    string
	shapeID     string
}

func parseGTFSTrips(ctx context.Context, zf *zip.File, routeMap map[string]RouteInfo) (map[string]tripMeta, error) {
	cr, rc, idx, err := openCSVHeaderMap(zf)
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	trips := make(map[string]tripMeta, 90000)
	row := 0
	for {
		row++
		if row&0x3fff == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		tid := csvField(rec, idx, "trip_id")
		lid := csvField(rec, idx, "route_id")
		if tid == "" || lid == "" {
			continue
		}
		label := lid
		if r, ok := routeMap[lid]; ok && r.LineLabel != "" {
			label = r.LineLabel
		}
		dir, _ := strconv.Atoi(csvField(rec, idx, "direction_id"))
		trips[tid] = tripMeta{
			tripID:      tid,
			lineID:      lid,
			lineLabel:   label,
			serviceID:   csvField(rec, idx, "service_id"),
			directionID: dir,
			headsign:    csvField(rec, idx, "trip_headsign"),
			shapeID:     csvField(rec, idx, "shape_id"),
		}
	}
	return trips, nil
}

type seqStopTime struct {
	seq int
	st  StopTimeInfo
}

func parseAndCompactStopTimes(
	ctx context.Context,
	zf *zip.File,
	tripMetaMap map[string]tripMeta,
) ([]TripInfo, map[string]map[string]bool, map[string]map[string]bool, error) {
	cr, rc, idx, err := openCSVHeaderMap(zf)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rc.Close()

	routeStopSets := make(map[string]map[string]bool)
	stopLineSets := make(map[string]map[string]bool)

	type rawTrip struct {
		meta      tripMeta
		startSec  int
		stopTimes []seqStopTime
	}

	byTrip := make(map[string]*rawTrip, len(tripMetaMap))
	row := 0
	for {
		row++
		if row&0x7fff == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, nil, err
			}
		}
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, nil, err
		}
		tid := csvField(rec, idx, "trip_id")
		meta, ok := tripMetaMap[tid]
		if !ok {
			continue
		}
		sid := csvField(rec, idx, "stop_id")
		if sid == "" {
			continue
		}
		arrSec := parseGTFSTimeSec(csvField(rec, idx, "arrival_time"))
		depSec := parseGTFSTimeSec(csvField(rec, idx, "departure_time"))
		if depSec < arrSec {
			depSec = arrSec
		}
		seq, _ := strconv.Atoi(csvField(rec, idx, "stop_sequence"))
		dist, _ := strconv.ParseFloat(csvField(rec, idx, "shape_dist_traveled"), 64)

		if routeStopSets[meta.lineID] == nil {
			routeStopSets[meta.lineID] = make(map[string]bool)
		}
		routeStopSets[meta.lineID][sid] = true

		if stopLineSets[sid] == nil {
			stopLineSets[sid] = make(map[string]bool)
		}
		stopLineSets[sid][meta.lineLabel] = true

		rt := byTrip[tid]
		if rt == nil {
			rt = &rawTrip{
				meta:     meta,
				startSec: arrSec,
			}
			byTrip[tid] = rt
		} else if arrSec < rt.startSec {
			rt.startSec = arrSec
		}
		rt.stopTimes = append(rt.stopTimes, seqStopTime{
			seq: seq,
			st: StopTimeInfo{
				StopID:            sid,
				ArrivalSec:        arrSec,
				DepartureSec:      depSec,
				ShapeDistTraveled: dist,
			},
		})
	}

	type patternKey struct {
		lineID    string
		serviceID string
		dirID     int
		shapeID   string
	}
	byPattern := make(map[patternKey][]*rawTrip, 1600)
	for _, rt := range byTrip {
		if len(rt.stopTimes) < 2 {
			continue
		}
		pk := patternKey{
			lineID:    rt.meta.lineID,
			serviceID: rt.meta.serviceID,
			dirID:     rt.meta.directionID,
			shapeID:   rt.meta.shapeID,
		}
		byPattern[pk] = append(byPattern[pk], rt)
	}
	// Release full map early to keep peak memory low
	byTrip = nil

	kept := make([]TripInfo, 0, len(byPattern)*16)
	for _, grp := range byPattern {
		sort.Slice(grp, func(i, j int) bool {
			if grp[i].startSec != grp[j].startSec {
				return grp[i].startSec < grp[j].startSec
			}
			return grp[i].meta.tripID < grp[j].meta.tripID
		})

		lastKeptSec := -1000000
		for i, rt := range grp {
			isFirst := i == 0
			isLast := i == len(grp)-1
			if !isFirst && !isLast && (rt.startSec-lastKeptSec) < TripKeepMinSpacingSec {
				continue
			}
			lastKeptSec = rt.startSec
			sort.Slice(rt.stopTimes, func(a, b int) bool {
				return rt.stopTimes[a].seq < rt.stopTimes[b].seq
			})
			sts := make([]StopTimeInfo, len(rt.stopTimes))
			for k, item := range rt.stopTimes {
				sts[k] = item.st
			}
			kept = append(kept, TripInfo{
				TripID:      rt.meta.tripID,
				LineID:      rt.meta.lineID,
				LineLabel:   rt.meta.lineLabel,
				ServiceID:   rt.meta.serviceID,
				DirectionID: rt.meta.directionID,
				Headsign:    rt.meta.headsign,
				ShapeID:     rt.meta.shapeID,
				StopTimes:   sts,
			})
		}
	}

	sort.Slice(kept, func(i, j int) bool {
		if kept[i].LineID != kept[j].LineID {
			return kept[i].LineID < kept[j].LineID
		}
		if kept[i].ServiceID != kept[j].ServiceID {
			return kept[i].ServiceID < kept[j].ServiceID
		}
		return kept[i].TripID < kept[j].TripID
	})

	return kept, routeStopSets, stopLineSets, nil
}

// parseGTFSTimeSec parses GTFS HH:MM:SS (supporting >= 24:00:00 for night lines).
func parseGTFSTimeSec(raw string) int {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 3 {
		return 0
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	s, _ := strconv.Atoi(parts[2])
	return h*3600 + m*60 + s
}

// MadridNow returns the current time in Europe/Madrid (CET+1 / CEST+2).
func MadridNow() time.Time {
	loc, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		return time.Now().UTC().Add(1 * time.Hour)
	}
	return time.Now().In(loc)
}

func isGTFSServiceActive(services map[string]ServiceCalendar, serviceID string, madridTime time.Time) bool {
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
	wd := (int(madridTime.Weekday()) + 6) % 7 // Mon=0..Sun=6
	return cal.Days[wd]
}

// ComputeDwellFSM calculates the synthetic 20s DWELLING_AT_STOP + 3s DEPARTING + MOVING
// state and segment interpolation fraction [0, 1] even when arrival_sec == departure_sec.
func ComputeDwellFSM(curArr, curDep, nextArr, evalSec float64) (dwellState string, speedKMH float64, frac float64) {
	if nextArr <= curArr {
		return "DWELLING_AT_STOP", 0.0, 0.0
	}
	segDur := nextArr - curArr
	dwellDur := math.Max(curDep-curArr, SyntheticDwellSec)
	if dwellDur > segDur*0.45 {
		dwellDur = segDur * 0.45
	}
	dwellEnd := curArr + dwellDur
	departDur := math.Min(SyntheticDepartSec, math.Max(0, (nextArr-dwellEnd)*0.3))
	departEnd := dwellEnd + departDur

	if evalSec <= dwellEnd {
		return "DWELLING_AT_STOP", 0.0, 0.0
	}
	if evalSec <= departEnd {
		if departDur > 0 && segDur > dwellDur {
			frac = (evalSec - dwellEnd) / (nextArr - dwellEnd) * 0.12
		}
		return "DEPARTING", 8.0, math.Min(1.0, math.Max(0.0, frac))
	}
	moveDur := nextArr - departEnd
	if moveDur <= 0 {
		return "MOVING", 22.0, 1.0
	}
	rawFrac := (evalSec - departEnd) / moveDur
	frac = 0.12 + 0.88*math.Min(1.0, math.Max(0.0, rawFrac))
	return "MOVING", 24.5, frac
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
	dwellDur := math.Max(curDep-curArr, SyntheticDwellSec)
	if dwellDur > segDur*0.45 {
		dwellDur = segDur * 0.45
	}
	departDur := math.Min(SyntheticDepartSec, math.Max(0, (segDur-dwellDur)*0.3))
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

// VehicleTwinPayload represents a BusVehicleTwin payload.
type VehicleTwinPayload struct {
	VehicleID       string  `json:"vehicle_id"`
	LineID          string  `json:"line_id"`
	LineLabel       string  `json:"line_label"`
	Direction       int     `json:"direction"`
	Headsign        string  `json:"headsign"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	BearingDeg      float64 `json:"bearing_deg"`
	SpeedKMH        float64 `json:"speed_kmh"`
	DwellState      string  `json:"dwell_state"`
	CurrentStopID   string  `json:"current_stop_id"`
	CurrentStopName string  `json:"current_stop_name"`
	NextStopID      string  `json:"next_stop_id"`
	NextStopName    string  `json:"next_stop_name"`
	ETANextStopSec  int     `json:"eta_next_stop_sec"`
	TelemetrySource string  `json:"telemetry_source"`
	UpdatedAt       string  `json:"updated_at"`
}

// StopArrivalPayload represents a BusStopArrival payload.
type StopArrivalPayload struct {
	StopID            string `json:"stop_id"`
	StopName          string `json:"stop_name"`
	LineID            string `json:"line_id"`
	LineLabel         string `json:"line_label"`
	Destination       string `json:"destination"`
	EstimateArriveSec int    `json:"estimate_arrive_sec"`
	DistanceBusM      int    `json:"distance_bus_m"`
	VehicleID         string `json:"vehicle_id"`
	TelemetrySource   string `json:"telemetry_source"`
	IsSentinel        bool   `json:"is_sentinel,omitempty"`
	UpdatedAt         string `json:"updated_at"`
}

// InterpolateCatalog computes active buses and upcoming stop arrivals at madridTime.
func (c *GTFSCatalog) InterpolateCatalog(madridTime time.Time, lineFilter map[string]bool, targetStops map[string]bool) ([]VehicleTwinPayload, []StopArrivalPayload) {
	if c == nil || len(c.Trips) == 0 {
		return nil, nil
	}
	loc, err := time.LoadLocation("Europe/Madrid")
	if err == nil {
		madridTime = madridTime.In(loc)
	}
	secOfDay := float64(madridTime.Hour()*3600+madridTime.Minute()*60+madridTime.Second()) + float64(madridTime.Nanosecond())/1e9
	yesterday := madridTime.Add(-24 * time.Hour)
	nowISO := madridTime.UTC().Format(time.RFC3339)

	vehicles := make([]VehicleTwinPayload, 0, 256)
	bestArrival := make(map[string]StopArrivalPayload, 64)

	for i := range c.Trips {
		tr := &c.Trips[i]
		if len(tr.StopTimes) < 2 {
			continue
		}
		if len(lineFilter) > 0 && !lineFilter[strings.ToUpper(tr.LineID)] && !lineFilter[strings.ToUpper(tr.LineLabel)] {
			continue
		}
		firstArr := float64(tr.StopTimes[0].ArrivalSec)
		lastDep := float64(tr.StopTimes[len(tr.StopTimes)-1].DepartureSec)

		var evalSec float64
		active := false
		todayActive := isGTFSServiceActive(c.Services, tr.ServiceID, madridTime)
		yesterdayActive := isGTFSServiceActive(c.Services, tr.ServiceID, yesterday)
		if secOfDay >= firstArr && secOfDay <= lastDep && todayActive {
			evalSec = secOfDay
			active = true
		} else if secOfDay+86400 >= firstArr && secOfDay+86400 <= lastDep && yesterdayActive {
			evalSec = secOfDay + 86400
			active = true
		}

		if len(targetStops) > 0 && (todayActive || (yesterdayActive && lastDep >= 86400)) {
			recordArrivalsAt := func(refSec float64) {
				for _, st := range tr.StopTimes {
					if !targetStops[st.StopID] {
						continue
					}
					eta := int(math.Round(float64(st.ArrivalSec) - refSec))
					if eta >= 0 && eta <= 3600 {
						stopName := st.StopID
						if si, ok := c.stopByID[st.StopID]; ok && si.StopName != "" {
							stopName = si.StopName
						}
						key := st.StopID + ":" + tr.LineID
						prev, exists := bestArrival[key]
						if !exists || eta < prev.EstimateArriveSec {
							bestArrival[key] = StopArrivalPayload{
								StopID:            st.StopID,
								StopName:          stopName,
								LineID:            tr.LineID,
								LineLabel:         tr.LineLabel,
								Destination:       tr.Headsign,
								EstimateArriveSec: eta,
								DistanceBusM:      int(math.Round(float64(eta) * 6.8)),
								VehicleID:         "emt-" + tr.TripID,
								TelemetrySource:   "GTFS_SCHEDULE_TWIN",
								UpdatedAt:         nowISO,
							}
						}
					}
				}
			}
			if todayActive {
				recordArrivalsAt(secOfDay)
			}
			if yesterdayActive && lastDep >= 86400 {
				recordArrivalsAt(secOfDay + 86400)
			}
		}

		if !active {
			continue
		}
		if vt, ok := c.interpolateTrip(tr, evalSec, nowISO); ok {
			vehicles = append(vehicles, vt)
		}
	}

	sort.Slice(vehicles, func(i, j int) bool {
		if vehicles[i].LineLabel != vehicles[j].LineLabel {
			return vehicles[i].LineLabel < vehicles[j].LineLabel
		}
		return vehicles[i].VehicleID < vehicles[j].VehicleID
	})

	arrivals := make([]StopArrivalPayload, 0, len(bestArrival))
	for _, a := range bestArrival {
		arrivals = append(arrivals, a)
	}
	sort.Slice(arrivals, func(i, j int) bool {
		if arrivals[i].EstimateArriveSec != arrivals[j].EstimateArriveSec {
			return arrivals[i].EstimateArriveSec < arrivals[j].EstimateArriveSec
		}
		return arrivals[i].StopID < arrivals[j].StopID
	})

	return vehicles, arrivals
}

func (c *GTFSCatalog) interpolateTrip(tr *TripInfo, evalSec float64, nowISO string) (VehicleTwinPayload, bool) {
	sts := tr.StopTimes
	segIdx := -1
	for i := 0; i < len(sts)-1; i++ {
		if evalSec >= float64(sts[i].ArrivalSec) && evalSec <= float64(sts[i+1].ArrivalSec) {
			segIdx = i
			break
		}
	}
	if segIdx < 0 {
		last := sts[len(sts)-1]
		if evalSec > float64(last.ArrivalSec) && evalSec <= float64(last.DepartureSec) {
			si, ok := c.stopByID[last.StopID]
			if !ok {
				return VehicleTwinPayload{}, false
			}
			return VehicleTwinPayload{
				VehicleID:       "emt-" + tr.TripID,
				LineID:          tr.LineID,
				LineLabel:       tr.LineLabel,
				Direction:       tr.DirectionID,
				Headsign:        tr.Headsign,
				Latitude:        si.Lat,
				Longitude:       si.Lon,
				BearingDeg:      0,
				SpeedKMH:        0,
				DwellState:      "DWELLING_AT_STOP",
				CurrentStopID:   last.StopID,
				CurrentStopName: si.StopName,
				NextStopID:      last.StopID,
				NextStopName:    si.StopName,
				ETANextStopSec:  0,
				TelemetrySource: "GTFS_SCHEDULE_TWIN",
				UpdatedAt:       nowISO,
			}, true
		}
		return VehicleTwinPayload{}, false
	}

	cur := sts[segIdx]
	nxt := sts[segIdx+1]
	curStop, ok1 := c.stopByID[cur.StopID]
	nxtStop, ok2 := c.stopByID[nxt.StopID]
	if !ok1 || !ok2 {
		return VehicleTwinPayload{}, false
	}

	dwellState, speedKMH, frac := ComputeDwellFSM(
		float64(cur.ArrivalSec),
		float64(cur.DepartureSec),
		float64(nxt.ArrivalSec),
		evalSec,
	)
	if dwellState == "MOVING" {
		speedKMH = segmentSpeedKMH(
			strings.HasPrefix(tr.LineID, "crtm_"),
			curStop, nxtStop,
			float64(cur.ArrivalSec), float64(cur.DepartureSec), float64(nxt.ArrivalSec),
		)
	}

	lat, lon, brg := c.positionAlongSegment(tr.ShapeID, curStop, nxtStop, frac)
	if dwellState == "DWELLING_AT_STOP" {
		lat = curStop.Lat
		lon = curStop.Lon
	}
	eta := int(math.Max(0, math.Round(float64(nxt.ArrivalSec)-evalSec)))

	return VehicleTwinPayload{
		VehicleID:       "emt-" + tr.TripID,
		LineID:          tr.LineID,
		LineLabel:       tr.LineLabel,
		Direction:       tr.DirectionID,
		Headsign:        tr.Headsign,
		Latitude:        roundCoord(lat),
		Longitude:       roundCoord(lon),
		BearingDeg:      math.Round(brg*10) / 10,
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

func (c *GTFSCatalog) positionAlongSegment(shapeID string, cur, nxt StopInfo, frac float64) (lat, lon, brg float64) {
	pts := c.Shapes[shapeID]
	dists := c.shapeCumDist[shapeID]
	if len(pts) >= 2 && len(dists) == len(pts) {
		i1 := nearestShapePointIndex(pts, cur.Lat, cur.Lon)
		i2 := nearestShapePointIndex(pts, nxt.Lat, nxt.Lon)
		if i2 > i1 {
			startDist := dists[i1]
			endDist := dists[i2]
			targetDist := startDist + frac*(endDist-startDist)
			for k := i1; k < i2; k++ {
				if targetDist >= dists[k] && targetDist <= dists[k+1] {
					seg := dists[k+1] - dists[k]
					f := 0.0
					if seg > 0 {
						f = (targetDist - dists[k]) / seg
					}
					lon = pts[k][0] + f*(pts[k+1][0]-pts[k][0])
					lat = pts[k][1] + f*(pts[k+1][1]-pts[k][1])
					brg = bearingDegrees(pts[k][1], pts[k][0], pts[k+1][1], pts[k+1][0])
					return lat, lon, brg
				}
			}
			lon = pts[i2][0]
			lat = pts[i2][1]
			brg = bearingDegrees(pts[i1][1], pts[i1][0], pts[i2][1], pts[i2][0])
			return lat, lon, brg
		}
	}
	lon = cur.Lon + frac*(nxt.Lon-cur.Lon)
	lat = cur.Lat + frac*(nxt.Lat-cur.Lat)
	brg = bearingDegrees(cur.Lat, cur.Lon, nxt.Lat, nxt.Lon)
	return lat, lon, brg
}

func nearestShapePointIndex(pts [][2]float64, lat, lon float64) int {
	bestIdx := 0
	bestD2 := math.MaxFloat64
	for i, p := range pts {
		dx := p[0] - lon
		dy := p[1] - lat
		d2 := dx*dx + dy*dy
		if d2 < bestD2 {
			bestD2 = d2
			bestIdx = i
		}
	}
	return bestIdx
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earthR = 6371000.0
	p1 := lat1 * math.Pi / 180.0
	p2 := lat2 * math.Pi / 180.0
	dp := (lat2 - lat1) * math.Pi / 180.0
	dl := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * earthR * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func bearingDegrees(lat1, lon1, lat2, lon2 float64) float64 {
	if lat1 == lat2 && lon1 == lon2 {
		return 0
	}
	p1 := lat1 * math.Pi / 180.0
	p2 := lat2 * math.Pi / 180.0
	dl := (lon2 - lon1) * math.Pi / 180.0
	y := math.Sin(dl) * math.Cos(p2)
	x := math.Cos(p1)*math.Sin(p2) - math.Sin(p1)*math.Cos(p2)*math.Cos(dl)
	brg := math.Atan2(y, x) * 180.0 / math.Pi
	if brg < 0 {
		brg += 360.0
	}
	return brg
}

// isNorthZoneCoreStop returns true if the stop lies within Alcobendas or San Sebastián de los Reyes.
func isNorthZoneCoreStop(lat, lon float64) bool {
	return lat >= 40.525 && lat <= 40.615 && lon >= -3.705 && lon <= -3.575
}

// mergeCRTMNorthGTFS downloads (or reuses cached) CRTM interurban GTFS, filters to routes
// serving Alcobendas / San Sebastián de los Reyes, prefixes IDs with "crtm_" to avoid
// collisions with EMT IDs, and merges them into cat.
func mergeCRTMNorthGTFS(
	ctx context.Context,
	client *http.Client,
	artifactsDir, crtmURL string,
	forceRefresh bool,
	cat *GTFSCatalog,
) error {
	rawPath := filepath.Join(artifactsDir, "raw", "crtm_interurbanos.zip")
	zipPath, err := downloadWithCache(ctx, client, crtmURL, rawPath, forceRefresh)
	if err != nil {
		return err
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	entryMap := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		entryMap[strings.ToLower(filepath.Base(f.Name))] = f
	}

	routes, routeMap, err := parseGTFSRoutes(entryMap["routes.txt"])
	if err != nil {
		return err
	}
	stops, stopMap, err := parseGTFSStops(entryMap["stops.txt"])
	if err != nil {
		return err
	}
	services, err := parseGTFSCalendars(entryMap["calendar.txt"], entryMap["calendar_dates.txt"])
	if err != nil {
		return err
	}
	shapes, err := parseGTFSShapes(ctx, entryMap["shapes.txt"])
	if err != nil {
		return err
	}
	tripMetaMap, err := parseGTFSTrips(ctx, entryMap["trips.txt"], routeMap)
	if err != nil {
		return err
	}
	keptTrips, _, _, err := parseAndCompactStopTimes(ctx, entryMap["stop_times.txt"], tripMetaMap)
	if err != nil {
		return err
	}

	// Identify routes that serve at least one stop in Alcobendas / San Sebastián de los Reyes.
	northRoutes := make(map[string]bool)
	for _, tr := range keptTrips {
		if northRoutes[tr.LineID] {
			continue
		}
		for _, st := range tr.StopTimes {
			if s, ok := stopMap[st.StopID]; ok && isNorthZoneCoreStop(s.Lat, s.Lon) {
				northRoutes[tr.LineID] = true
				break
			}
		}
	}
	if len(northRoutes) == 0 {
		return nil
	}

	usedStops := make(map[string]bool)
	usedShapes := make(map[string]bool)
	usedServices := make(map[string]bool)
	routeStopSets := make(map[string]map[string]bool)
	stopLineSets := make(map[string]map[string]bool)

	for _, tr := range keptTrips {
		if !northRoutes[tr.LineID] {
			continue
		}
		prefLineID := "crtm_" + tr.LineID
		prefShapeID := ""
		if tr.ShapeID != "" {
			prefShapeID = "crtm_" + tr.ShapeID
			usedShapes[tr.ShapeID] = true
		}
		prefSvcID := ""
		if tr.ServiceID != "" {
			prefSvcID = "crtm_" + tr.ServiceID
			usedServices[tr.ServiceID] = true
		}
		if routeStopSets[tr.LineID] == nil {
			routeStopSets[tr.LineID] = make(map[string]bool)
		}
		prefStopTimes := make([]StopTimeInfo, 0, len(tr.StopTimes))
		for _, st := range tr.StopTimes {
			usedStops[st.StopID] = true
			routeStopSets[tr.LineID][st.StopID] = true
			if stopLineSets[st.StopID] == nil {
				stopLineSets[st.StopID] = make(map[string]bool)
			}
			stopLineSets[st.StopID][tr.LineLabel] = true
			st.StopID = "crtm_" + st.StopID
			prefStopTimes = append(prefStopTimes, st)
		}
		cat.Trips = append(cat.Trips, TripInfo{
			TripID:      "crtm_" + tr.TripID,
			LineID:      prefLineID,
			LineLabel:   tr.LineLabel,
			ServiceID:   prefSvcID,
			DirectionID: tr.DirectionID,
			Headsign:    tr.Headsign,
			ShapeID:     prefShapeID,
			StopTimes:   prefStopTimes,
		})
	}

	for _, r := range routes {
		if !northRoutes[r.LineID] {
			continue
		}
		color := "#16A34A"
		if r.IsNightOwl {
			color = "#6366F1"
		}
		cat.Routes = append(cat.Routes, RouteInfo{
			LineID:        "crtm_" + r.LineID,
			LineLabel:     r.LineLabel,
			RouteLongName: r.RouteLongName,
			RouteColor:    color,
			StopsCount:    len(routeStopSets[r.LineID]),
			IsNightOwl:    r.IsNightOwl,
			Network:       "CRTM",
		})
	}

	for _, s := range stops {
		if !usedStops[s.StopID] {
			continue
		}
		var lines []string
		for ln := range stopLineSets[s.StopID] {
			lines = append(lines, ln)
		}
		sort.Strings(lines)
		cat.Stops = append(cat.Stops, StopInfo{
			StopID:   "crtm_" + s.StopID,
			StopCode: s.StopID,
			StopName: s.StopName,
			Lat:      s.Lat,
			Lon:      s.Lon,
			Lines:    lines,
			Network:  "CRTM",
		})
	}

	for sid, pts := range shapes {
		if usedShapes[sid] {
			cat.Shapes["crtm_"+sid] = pts
		}
	}
	for svcID, cal := range services {
		if usedServices[svcID] {
			if cat.Services == nil {
				cat.Services = make(map[string]ServiceCalendar)
			}
			cat.Services["crtm_"+svcID] = cal
		}
	}

	cat.Source = cat.Source + "," + crtmURL
	cat.RoutesCount = len(cat.Routes)
	cat.StopsCount = len(cat.Stops)
	cat.ShapesCount = len(cat.Shapes)
	cat.TripsCount = len(cat.Trips)
	return nil
}
