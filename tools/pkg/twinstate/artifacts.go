// Package twinstate loads Madrid Catastro 3D building tiles and EMT GTFS
// catalogs from MADRIDBUS_ARTIFACTS_DIR, performs Madrid-time full-fleet
// interpolation with a synthetic 20s stop-dwell FSM, merges live Bindu SQL
// ledger state, and persists operator-saved stops atomically.
package twinstate

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultArtifactsDir = "/home/dtorreci/solutions/MAS-MadridBusTwin/data/artifacts"
	MaxBuildingFeatures = 3500
	maxCachedTiles      = 32
)

// BBox represents a WGS84 bounding box.
// Supports both {"min_lon":...,"min_lat":...,"max_lon":...,"max_lat":...}
// and [minLon, minLat, maxLon, maxLat] JSON formats.
type BBox struct {
	MinLon float64 `json:"min_lon"`
	MinLat float64 `json:"min_lat"`
	MaxLon float64 `json:"max_lon"`
	MaxLat float64 `json:"max_lat"`
}

func (b *BBox) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if strings.HasPrefix(trimmed, "[") {
		var arr []float64
		if err := json.Unmarshal(data, &arr); err != nil {
			return err
		}
		if len(arr) >= 4 {
			b.MinLon, b.MinLat, b.MaxLon, b.MaxLat = arr[0], arr[1], arr[2], arr[3]
		}
		return nil
	}
	type rawBBox struct {
		MinLon float64 `json:"min_lon"`
		MinLat float64 `json:"min_lat"`
		MaxLon float64 `json:"max_lon"`
		MaxLat float64 `json:"max_lat"`
	}
	var rb rawBBox
	if err := json.Unmarshal(data, &rb); err != nil {
		return err
	}
	*b = BBox(rb)
	return nil
}

func (b BBox) Intersects(other BBox) bool {
	if b.MaxLon < other.MinLon || b.MinLon > other.MaxLon {
		return false
	}
	if b.MaxLat < other.MinLat || b.MinLat > other.MaxLat {
		return false
	}
	return true
}

func (b BBox) IsZero() bool {
	return b.MinLon == 0 && b.MinLat == 0 && b.MaxLon == 0 && b.MaxLat == 0
}

// BuildingTileMeta describes one spatial grid tile in buildings_index.json.
type BuildingTileMeta struct {
	Key    string  `json:"key"`
	TileID string  `json:"tile_id"`
	GX     *int    `json:"gx,omitempty"`
	GY     *int    `json:"gy,omitempty"`
	File   string  `json:"file"`
	MinLon float64 `json:"min_lon"`
	MinLat float64 `json:"min_lat"`
	MaxLon float64 `json:"max_lon"`
	MaxLat float64 `json:"max_lat"`
	Count  int     `json:"count"`
}

func (t BuildingTileMeta) Bounds() BBox {
	return BBox{MinLon: t.MinLon, MinLat: t.MinLat, MaxLon: t.MaxLon, MaxLat: t.MaxLat}
}

// BuildingsIndex maps buildings_index.json.
type BuildingsIndex struct {
	GeneratedAt    string             `json:"generated_at"`
	Source         string             `json:"source"`
	CRS            string             `json:"crs"`
	TotalBuildings int                `json:"total_buildings"`
	BuildingsCount int                `json:"buildings_count"`
	TilesCount     int                `json:"tiles_count"`
	GridDeg        float64            `json:"grid_deg"`
	GridStepDeg    float64            `json:"grid_step_deg"`
	TileStepDeg    float64            `json:"tile_step_deg"`
	BBox           BBox               `json:"bbox"`
	Tiles          []BuildingTileMeta `json:"tiles"`
}

// GeoJSONFeatureCollection is a standard GeoJSON FeatureCollection.
type GeoJSONFeatureCollection struct {
	Type     string           `json:"type"`
	Features []GeoJSONFeature `json:"features"`
}

// GeoJSONFeature represents one 3D Catastro building polygon.
type GeoJSONFeature struct {
	Type       string         `json:"type"`
	ID         string         `json:"id,omitempty"`
	Properties map[string]any `json:"properties"`
	Geometry   GeoJSONGeom    `json:"geometry"`
	bounds     BBox           `json:"-"`
	hasBounds  bool           `json:"-"`
}

// GeoJSONGeom supports Polygon and MultiPolygon geometries.
type GeoJSONGeom struct {
	Type        string          `json:"type"`
	Coordinates json.RawMessage `json:"coordinates"`
}

func (f *GeoJSONFeature) Bounds() BBox {
	if f.hasBounds {
		return f.bounds
	}
	b := computeGeomBounds(f.Geometry)
	f.bounds = b
	f.hasBounds = true
	return b
}

func computeGeomBounds(g GeoJSONGeom) BBox {
	b := BBox{MinLon: 180, MinLat: 90, MaxLon: -180, MaxLat: -90}
	found := false
	updatePt := func(lon, lat float64) {
		found = true
		if lon < b.MinLon {
			b.MinLon = lon
		}
		if lon > b.MaxLon {
			b.MaxLon = lon
		}
		if lat < b.MinLat {
			b.MinLat = lat
		}
		if lat > b.MaxLat {
			b.MaxLat = lat
		}
	}
	switch strings.ToLower(strings.TrimSpace(g.Type)) {
	case "polygon":
		var rings [][][2]float64
		if err := json.Unmarshal(g.Coordinates, &rings); err == nil {
			for _, ring := range rings {
				for _, pt := range ring {
					updatePt(pt[0], pt[1])
				}
			}
		}
	case "multipolygon":
		var polys [][][][2]float64
		if err := json.Unmarshal(g.Coordinates, &polys); err == nil {
			for _, poly := range polys {
				for _, ring := range poly {
					for _, pt := range ring {
						updatePt(pt[0], pt[1])
					}
				}
			}
		}
	}
	if !found {
		return BBox{}
	}
	return b
}

// RouteInfo describes one EMT GTFS line.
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
	StopLat  float64  `json:"stop_lat,omitempty"`
	StopLon  float64  `json:"stop_lon,omitempty"`
	Lines    []string `json:"lines,omitempty"`
	Network  string   `json:"network,omitempty"`
}

// StopTimeInfo represents one scheduled stop along a trip.
type StopTimeInfo struct {
	StopID            string  `json:"stop_id"`
	StopName          string  `json:"stop_name,omitempty"`
	ArrivalSec        int     `json:"arrival_sec"`
	DepartureSec      int     `json:"departure_sec"`
	ArrivalTime       string  `json:"arrival_time,omitempty"`
	DepartureTime     string  `json:"departure_time,omitempty"`
	ShapeDistTraveled float64 `json:"shape_dist_traveled,omitempty"`
}

// TripInfo represents a GTFS trip schedule.
type TripInfo struct {
	TripID      string         `json:"trip_id"`
	RouteID     string         `json:"route_id,omitempty"`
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

// GTFSCatalog maps gtfs_catalog.json.
type GTFSCatalog struct {
	GeneratedAt string                     `json:"generated_at"`
	Source      string                     `json:"source"`
	Routes      []RouteInfo                `json:"routes"`
	Stops       []StopInfo                 `json:"stops"`
	Shapes      map[string][][2]float64    `json:"shapes"`
	Trips       []TripInfo                 `json:"trips"`
	Services    map[string]ServiceCalendar `json:"services,omitempty"`
}

type cachedTile struct {
	features []GeoJSONFeature
	lastUsed time.Time
}

// ArtifactStore provides thread-safe, hot-reloading access to Madrid Catastro
// 3D building tiles and the EMT GTFS catalog.
type ArtifactStore struct {
	dir string

	mu               sync.RWMutex
	buildingsIdx     *BuildingsIndex
	buildingsModTime time.Time
	tileCache        map[string]*cachedTile

	gtfs             *GTFSCatalog
	gtfsModTime      time.Time
	routeByID        map[string]RouteInfo
	stopByID         map[string]StopInfo
	tripsByLine      map[string][]TripInfo
	shapeCumDist     map[string][]float64
	lastRefreshCheck time.Time
}

// NewArtifactStore initializes an ArtifactStore for dir (defaults to DefaultArtifactsDir).
// If artifacts do not exist yet, it succeeds cleanly with zero counts.
func NewArtifactStore(dir string) *ArtifactStore {
	if strings.TrimSpace(dir) == "" {
		if env := strings.TrimSpace(os.Getenv("MADRIDBUS_ARTIFACTS_DIR")); env != "" {
			dir = env
		} else {
			dir = DefaultArtifactsDir
		}
	}
	s := &ArtifactStore{
		dir:          dir,
		tileCache:    make(map[string]*cachedTile),
		routeByID:    make(map[string]RouteInfo),
		stopByID:     make(map[string]StopInfo),
		tripsByLine:  make(map[string][]TripInfo),
		shapeCumDist: make(map[string][]float64),
	}
	s.RefreshIfChanged()
	return s
}

// Dir returns the configured artifacts directory.
func (s *ArtifactStore) Dir() string {
	return s.dir
}

// Stats returns current artifact counts.
func (s *ArtifactStore) Stats() (buildingsCount, gtfsLines, gtfsStops int) {
	s.maybeRefresh()
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.buildingsIdx != nil {
		buildingsCount = s.buildingsIdx.BuildingsCount
	}
	if s.gtfs != nil {
		gtfsLines = len(s.gtfs.Routes)
		gtfsStops = len(s.gtfs.Stops)
	}
	return buildingsCount, gtfsLines, gtfsStops
}

func (s *ArtifactStore) maybeRefresh() {
	s.mu.RLock()
	due := time.Since(s.lastRefreshCheck) > 5*time.Second
	s.mu.RUnlock()
	if due {
		s.RefreshIfChanged()
	}
}

// RefreshIfChanged reloads buildings_index.json and gtfs_catalog.json if their mtimes changed.
func (s *ArtifactStore) RefreshIfChanged() {
	s.mu.Lock()
	s.lastRefreshCheck = time.Now()
	s.mu.Unlock()

	bPath := filepath.Join(s.dir, "buildings_index.json")
	if info, err := os.Stat(bPath); err == nil {
		s.mu.RLock()
		unchanged := s.buildingsIdx != nil && info.ModTime().Equal(s.buildingsModTime)
		s.mu.RUnlock()
		if !unchanged {
			if raw, err := os.ReadFile(bPath); err == nil {
				var idx BuildingsIndex
				if err := json.Unmarshal(raw, &idx); err == nil {
					normalizeBuildingsIndex(&idx)
					s.mu.Lock()
					s.buildingsIdx = &idx
					s.buildingsModTime = info.ModTime()
					s.tileCache = make(map[string]*cachedTile)
					s.mu.Unlock()
				}
			}
		}
	}

	gPath := filepath.Join(s.dir, "gtfs_catalog.json")
	if info, err := os.Stat(gPath); err == nil {
		s.mu.RLock()
		unchanged := s.gtfs != nil && info.ModTime().Equal(s.gtfsModTime)
		s.mu.RUnlock()
		if !unchanged {
			if raw, err := os.ReadFile(gPath); err == nil {
				var cat GTFSCatalog
				if err := json.Unmarshal(raw, &cat); err == nil {
					s.installGTFSCatalog(&cat, info.ModTime())
				}
			}
		}
	}
}

func normalizeBuildingsIndex(idx *BuildingsIndex) {
	if idx.BuildingsCount == 0 && idx.TotalBuildings > 0 {
		idx.BuildingsCount = idx.TotalBuildings
	}
	if idx.GridStepDeg <= 0 && idx.GridDeg > 0 {
		idx.GridStepDeg = idx.GridDeg
	}
	if idx.GridStepDeg <= 0 && idx.TileStepDeg > 0 {
		idx.GridStepDeg = idx.TileStepDeg
	}
	step := idx.GridStepDeg
	if step <= 0 {
		step = 0.01
	}
	for i := range idx.Tiles {
		t := &idx.Tiles[i]
		if t.TileID == "" && t.Key != "" {
			t.TileID = t.Key
		}
		if t.TileID == "" && t.GX != nil && t.GY != nil {
			t.TileID = fmt.Sprintf("%d_%d", *t.GX, *t.GY)
		}
		if t.File == "" && t.TileID != "" {
			t.File = filepath.Join("buildings_tiles", t.TileID+".json")
		}
		if t.Bounds().IsZero() {
			if t.GX != nil && t.GY != nil {
				t.MinLon = float64(*t.GX) * step
				t.MaxLon = float64(*t.GX+1) * step
				t.MinLat = float64(*t.GY) * step
				t.MaxLat = float64(*t.GY+1) * step
			} else if t.TileID != "" {
				if gx, gy, ok := parseTileGridID(t.TileID); ok {
					t.MinLon = float64(gx) * step
					t.MaxLon = float64(gx+1) * step
					t.MinLat = float64(gy) * step
					t.MaxLat = float64(gy+1) * step
				}
			}
		}
	}
}

func parseTileGridID(id string) (int, int, bool) {
	parts := strings.Split(id, "_")
	if len(parts) != 2 {
		return 0, 0, false
	}
	gx, err1 := strconv.Atoi(parts[0])
	gy, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, false
	}
	return gx, gy, true
}

func (s *ArtifactStore) installGTFSCatalog(cat *GTFSCatalog, modTime time.Time) {
	routeByID := make(map[string]RouteInfo, len(cat.Routes))
	for i := range cat.Routes {
		r := &cat.Routes[i]
		if r.LineID == "" {
			r.LineID = r.LineLabel
		}
		if r.LineLabel == "" {
			r.LineLabel = r.LineID
		}
		if r.RouteColor != "" && !strings.HasPrefix(r.RouteColor, "#") {
			r.RouteColor = "#" + r.RouteColor
		}
		if r.RouteColor == "" {
			if r.IsNightOwl || strings.HasPrefix(strings.ToUpper(r.LineLabel), "N") {
				r.RouteColor = "#6366f1"
			} else {
				r.RouteColor = "#0ea5e9"
			}
		}
		routeByID[r.LineID] = *r
		if r.LineLabel != "" {
			routeByID[r.LineLabel] = *r
		}
	}

	stopLinesMap := make(map[string]map[string]bool)
	stopByID := make(map[string]StopInfo, len(cat.Stops))
	for i := range cat.Stops {
		st := &cat.Stops[i]
		if st.Lat == 0 && st.StopLat != 0 {
			st.Lat = st.StopLat
		}
		if st.Lon == 0 && st.StopLon != 0 {
			st.Lon = st.StopLon
		}
		if len(st.Lines) > 0 {
			m := make(map[string]bool, len(st.Lines))
			for _, ln := range st.Lines {
				m[ln] = true
			}
			stopLinesMap[st.StopID] = m
		}
		stopByID[st.StopID] = *st
	}

	tripsByLine := make(map[string][]TripInfo)
	for i := range cat.Trips {
		tr := &cat.Trips[i]
		if tr.LineID == "" {
			tr.LineID = tr.RouteID
		}
		if tr.LineLabel == "" {
			if r, ok := routeByID[tr.LineID]; ok {
				tr.LineLabel = r.LineLabel
			} else {
				tr.LineLabel = tr.LineID
			}
		}
		for j := range tr.StopTimes {
			st := &tr.StopTimes[j]
			if st.ArrivalSec == 0 && st.ArrivalTime != "" {
				st.ArrivalSec = parseGTFSTimeSec(st.ArrivalTime)
			}
			if st.DepartureSec == 0 && st.DepartureTime != "" {
				st.DepartureSec = parseGTFSTimeSec(st.DepartureTime)
			}
			if st.DepartureSec < st.ArrivalSec {
				st.DepartureSec = st.ArrivalSec
			}
			if st.StopName == "" {
				if si, ok := stopByID[st.StopID]; ok {
					st.StopName = si.StopName
				}
			}
			if tr.LineLabel != "" {
				if stopLinesMap[st.StopID] == nil {
					stopLinesMap[st.StopID] = make(map[string]bool)
				}
				stopLinesMap[st.StopID][tr.LineLabel] = true
			}
		}
		tripsByLine[tr.LineID] = append(tripsByLine[tr.LineID], *tr)
	}

	for i := range cat.Stops {
		st := &cat.Stops[i]
		if len(st.Lines) == 0 && len(stopLinesMap[st.StopID]) > 0 {
			lines := make([]string, 0, len(stopLinesMap[st.StopID]))
			for ln := range stopLinesMap[st.StopID] {
				lines = append(lines, ln)
			}
			st.Lines = lines
			stopByID[st.StopID] = *st
		}
	}

	shapeCumDist := make(map[string][]float64, len(cat.Shapes))
	for sid, pts := range cat.Shapes {
		if len(pts) == 0 {
			continue
		}
		dists := make([]float64, len(pts))
		cum := 0.0
		for i := 1; i < len(pts); i++ {
			cum += haversineMeters(pts[i-1][1], pts[i-1][0], pts[i][1], pts[i][0])
			dists[i] = cum
		}
		shapeCumDist[sid] = dists
	}

	s.mu.Lock()
	s.gtfs = cat
	s.gtfsModTime = modTime
	s.routeByID = routeByID
	s.stopByID = stopByID
	s.tripsByLine = tripsByLine
	s.shapeCumDist = shapeCumDist
	s.mu.Unlock()
}

func parseGTFSTimeSec(raw string) int {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 3 {
		return 0
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	sec, _ := strconv.Atoi(parts[2])
	return h*3600 + m*60 + sec
}

// QueryBuildings returns viewport-clipped Catastro 3D building GeoJSON capped at limit (<= 3500).
func (s *ArtifactStore) QueryBuildings(minLon, minLat, maxLon, maxLat float64, limit int) GeoJSONFeatureCollection {
	s.maybeRefresh()
	if limit <= 0 || limit > MaxBuildingFeatures {
		limit = MaxBuildingFeatures
	}
	out := GeoJSONFeatureCollection{
		Type:     "FeatureCollection",
		Features: []GeoJSONFeature{},
	}

	s.mu.RLock()
	idx := s.buildingsIdx
	s.mu.RUnlock()
	if idx == nil {
		return out
	}

	reqBox := BBox{MinLon: minLon, MinLat: minLat, MaxLon: maxLon, MaxLat: maxLat}
	for _, tile := range idx.Tiles {
		tb := tile.Bounds()
		if !tb.IsZero() && !tb.Intersects(reqBox) {
			continue
		}
		feats := s.loadTileFeatures(tile.File)
		for i := range feats {
			fb := feats[i].Bounds()
			if !fb.IsZero() && !fb.Intersects(reqBox) {
				continue
			}
			out.Features = append(out.Features, feats[i])
			if len(out.Features) >= limit {
				return out
			}
		}
	}
	return out
}

func (s *ArtifactStore) loadTileFeatures(relPath string) []GeoJSONFeature {
	if relPath == "" {
		return nil
	}
	s.mu.RLock()
	if ct, ok := s.tileCache[relPath]; ok {
		ct.lastUsed = time.Now()
		feats := ct.features
		s.mu.RUnlock()
		return feats
	}
	s.mu.RUnlock()

	fullPath := relPath
	if !filepath.IsAbs(fullPath) {
		candidate := filepath.Join(s.dir, relPath)
		if _, err := os.Stat(candidate); err != nil && !strings.Contains(relPath, "/") && !strings.Contains(relPath, string(filepath.Separator)) {
			candidate = filepath.Join(s.dir, "buildings_tiles", relPath)
		}
		fullPath = candidate
	}
	// Prevent directory traversal outside s.dir
	cleanDir := filepath.Clean(s.dir)
	cleanFull := filepath.Clean(fullPath)
	if !strings.HasPrefix(cleanFull, cleanDir+string(filepath.Separator)) {
		return nil
	}

	raw, err := os.ReadFile(cleanFull)
	if err != nil {
		return nil
	}
	var fc GeoJSONFeatureCollection
	if err := json.Unmarshal(raw, &fc); err != nil {
		return nil
	}
	for i := range fc.Features {
		f := &fc.Features[i]
		if f.Properties == nil {
			f.Properties = map[string]any{}
		}
		if f.ID != "" {
			if _, ok := f.Properties["id"]; !ok {
				f.Properties["id"] = f.ID
			}
		}
		if _, ok := f.Properties["height_m"]; !ok {
			f.Properties["height_m"] = 9.6
		}
		_ = f.Bounds()
	}

	s.mu.Lock()
	if len(s.tileCache) >= maxCachedTiles {
		var oldestKey string
		var oldestTime time.Time
		for k, v := range s.tileCache {
			if oldestKey == "" || v.lastUsed.Before(oldestTime) {
				oldestKey = k
				oldestTime = v.lastUsed
			}
		}
		if oldestKey != "" {
			delete(s.tileCache, oldestKey)
		}
	}
	s.tileCache[relPath] = &cachedTile{features: fc.Features, lastUsed: time.Now()}
	s.mu.Unlock()

	return fc.Features
}

// NetworkResponse represents GET /api/v1/network.
type NetworkResponse struct {
	OK          bool                   `json:"ok"`
	GeneratedAt string                 `json:"generated_at,omitempty"`
	Source      string                 `json:"source,omitempty"`
	RoutesCount int                    `json:"routes_count"`
	StopsCount  int                    `json:"stops_count"`
	ShapesCount int                    `json:"shapes_count"`
	Routes      []RouteInfo            `json:"routes"`
	Stops       []StopInfo             `json:"stops"`
	Shapes      map[string][][2]float64 `json:"shapes"`
}

// Network returns routes, stops, and shapes (optionally filtered by comma-separated line IDs/labels).
func (s *ArtifactStore) Network(linesCSV string, includeShapes bool) NetworkResponse {
	s.maybeRefresh()
	s.mu.RLock()
	defer s.mu.RUnlock()

	resp := NetworkResponse{
		OK:     true,
		Routes: []RouteInfo{},
		Stops:  []StopInfo{},
		Shapes: map[string][][2]float64{},
	}
	if s.gtfs == nil {
		return resp
	}
	resp.GeneratedAt = s.gtfs.GeneratedAt
	resp.Source = s.gtfs.Source

	filterSet := parseLineFilter(linesCSV)
	if len(filterSet) == 0 {
		resp.Routes = append(resp.Routes, s.gtfs.Routes...)
		resp.Stops = append(resp.Stops, s.gtfs.Stops...)
		if includeShapes {
			for k, v := range s.gtfs.Shapes {
				resp.Shapes[k] = v
			}
		}
	} else {
		matchedLineIDs := make(map[string]bool)
		matchedLabels := make(map[string]bool)
		for _, r := range s.gtfs.Routes {
			if filterSet[strings.ToUpper(r.LineID)] || filterSet[strings.ToUpper(r.LineLabel)] {
				resp.Routes = append(resp.Routes, r)
				matchedLineIDs[r.LineID] = true
				matchedLabels[strings.ToUpper(r.LineLabel)] = true
			}
		}
		shapeIDs := make(map[string]bool)
		stopIDs := make(map[string]bool)
		for _, tr := range s.gtfs.Trips {
			if matchedLineIDs[tr.LineID] || matchedLabels[strings.ToUpper(tr.LineLabel)] {
				if tr.ShapeID != "" {
					shapeIDs[tr.ShapeID] = true
				}
				for _, st := range tr.StopTimes {
					stopIDs[st.StopID] = true
				}
			}
		}
		for _, st := range s.gtfs.Stops {
			include := stopIDs[st.StopID]
			if !include {
				for _, ln := range st.Lines {
					if matchedLabels[strings.ToUpper(ln)] || matchedLineIDs[ln] {
						include = true
						break
					}
				}
			}
			if include {
				resp.Stops = append(resp.Stops, st)
			}
		}
		if includeShapes {
			for sid := range shapeIDs {
				if pts, ok := s.gtfs.Shapes[sid]; ok {
					resp.Shapes[sid] = pts
				}
			}
		}
	}
	resp.RoutesCount = len(resp.Routes)
	resp.StopsCount = len(resp.Stops)
	resp.ShapesCount = len(resp.Shapes)
	return resp
}

// GetStop returns stop metadata if known in the GTFS catalog.
func (s *ArtifactStore) GetStop(stopID string) (StopInfo, bool) {
	s.maybeRefresh()
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.stopByID[strings.TrimSpace(stopID)]
	return st, ok
}

func parseLineFilter(csv string) map[string]bool {
	out := make(map[string]bool)
	for _, raw := range strings.Split(csv, ",") {
		v := strings.ToUpper(strings.TrimSpace(raw))
		if v != "" {
			out[v] = true
		}
	}
	return out
}

func haversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000.0
	p1 := lat1 * math.Pi / 180.0
	p2 := lat2 * math.Pi / 180.0
	dp := (lat2 - lat1) * math.Pi / 180.0
	dl := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * R * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func bearingDegrees(lat1, lon1, lat2, lon2 float64) float64 {
	if math.Abs(lat1-lat2) < 1e-9 && math.Abs(lon1-lon2) < 1e-9 {
		return 0
	}
	p1 := lat1 * math.Pi / 180.0
	p2 := lat2 * math.Pi / 180.0
	dl := (lon2 - lon1) * math.Pi / 180.0
	y := math.Sin(dl) * math.Cos(p2)
	x := math.Cos(p1)*math.Sin(p2) - math.Sin(p1)*math.Cos(p2)*math.Cos(dl)
	deg := math.Atan2(y, x) * 180.0 / math.Pi
	if deg < 0 {
		deg += 360.0
	}
	return math.Round(deg*10) / 10
}

// ComputeDwellWindow evaluates the deterministic synthetic 20s DWELLING_AT_STOP +
// 3s DEPARTING -> MOVING state machine for a stop segment.
func ComputeDwellWindow(arrivalSec, departureSec, segEndArrivalSec, nowSec float64) (state string, speedKMH float64, moveFrac float64) {
	segDur := segEndArrivalSec - arrivalSec
	if segDur <= 0 {
		return "DWELLING_AT_STOP", 0, 0
	}
	dwellDur := 20.0
	departDur := 3.0
	if departureSec > arrivalSec {
		d := departureSec - arrivalSec
		if d > dwellDur {
			dwellDur = d
		}
	}
	if segDur <= dwellDur+departDur {
		// Short inter-stop hop: cap dwell proportionately so bus still progresses smoothly
		dwellDur = math.Min(20.0, segDur*0.45)
		departDur = math.Min(3.0, segDur*0.15)
	}
	elapsed := nowSec - arrivalSec
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed < dwellDur {
		return "DWELLING_AT_STOP", 0.0, 0.0
	}
	if elapsed < dwellDur+departDur {
		frac := (elapsed - dwellDur) / math.Max(segDur-dwellDur, 1.0)
		if frac > 1 {
			frac = 1
		}
		return "DEPARTING", 12.0, frac
	}
	travelSpan := math.Max(segDur-dwellDur, 1.0)
	frac := (elapsed - dwellDur) / travelSpan
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	return "MOVING", 24.5, frac
}

// LookupStop returns stop metadata from the loaded GTFS catalog.
func (s *ArtifactStore) LookupStop(stopID string) (StopInfo, bool) {
	if s == nil || s.gtfs == nil {
		return StopInfo{}, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, st := range s.gtfs.Stops {
		if st.StopID == stopID {
			return st, true
		}
	}
	return StopInfo{}, false
}

// UpcomingStopArrivals computes scheduled GTFS arrivals for a specific stop around now.
func (s *ArtifactStore) UpcomingStopArrivals(now time.Time, stopID string, limit int) []StopArrival {
	if s == nil || s.gtfs == nil || stopID == "" {
		return nil
	}
	if limit <= 0 {
		limit = 12
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	var stopName string
	for _, st := range s.gtfs.Stops {
		if st.StopID == stopID {
			stopName = st.StopName
			break
		}
	}

	nowSec := now.Hour()*3600 + now.Minute()*60 + now.Second()
	yesterday := now.AddDate(0, 0, -1)
	var out []StopArrival

	for _, tr := range s.gtfs.Trips {
		todayActive := isServiceActive(s.gtfs.Services, tr.ServiceID, now)
		yesterdayActive := isServiceActive(s.gtfs.Services, tr.ServiceID, yesterday)
		if !todayActive && !yesterdayActive {
			continue
		}
		for _, st := range tr.StopTimes {
			if st.StopID != stopID {
				continue
			}
			var eta int
			if todayActive && st.ArrivalSec >= nowSec-30 && st.ArrivalSec <= nowSec+5400 {
				eta = st.ArrivalSec - nowSec
			} else if yesterdayActive && st.ArrivalSec >= 86400+nowSec-30 && st.ArrivalSec <= 86400+nowSec+5400 {
				eta = st.ArrivalSec - (86400 + nowSec)
			} else {
				continue
			}
			if eta < 0 {
				eta = 0
			}
			out = append(out, StopArrival{
				StopID:            stopID,
				StopName:          stopName,
				LineID:            tr.LineID,
				LineLabel:         tr.LineLabel,
				Destination:       tr.Headsign,
				EstimateArriveSec: eta,
				DistanceBusM:      0,
				VehicleID:         "gtfs-" + tr.TripID,
				TelemetrySource:   "GTFS_SCHEDULE_TWIN",
				UpdatedAt:         now.UTC().Format(time.RFC3339),
			})
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].EstimateArriveSec == out[j].EstimateArriveSec {
			return out[i].LineLabel < out[j].LineLabel
		}
		return out[i].EstimateArriveSec < out[j].EstimateArriveSec
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// format unused import check
var _ = fmt.Sprint
