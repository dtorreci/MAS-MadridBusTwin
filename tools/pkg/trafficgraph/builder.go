package trafficgraph

import (
	"bytes"
	"container/heap"
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// GTFSCatalogSubset mirrors the fields we need from data/artifacts/gtfs_catalog.json.
type GTFSCatalogSubset struct {
	Routes []struct {
		LineID     string `json:"line_id"`
		LineLabel  string `json:"line_label"`
		IsNightOwl bool   `json:"is_night_owl"`
	} `json:"routes"`
	Stops []struct {
		StopID   string  `json:"stop_id"`
		StopName string  `json:"stop_name"`
		Lat      float64 `json:"lat"`
		Lon      float64 `json:"lon"`
	} `json:"stops"`
	Shapes map[string][][2]float64 `json:"shapes"`
	Trips  []struct {
		TripID      string `json:"trip_id"`
		LineID      string `json:"line_id"`
		LineLabel   string `json:"line_label"`
		DirectionID int    `json:"direction_id"`
		ShapeID     string `json:"shape_id"`
		StopTimes   []struct {
			StopID            string  `json:"stop_id"`
			ArrivalSec        int     `json:"arrival_sec"`
			DepartureSec      int     `json:"departure_sec"`
			ShapeDistTraveled float64 `json:"shape_dist_traveled"`
		} `json:"stop_times"`
	} `json:"trips"`
}

// OSMNetwork holds the directed road graph and spatial grid index.
type OSMNetwork struct {
	Source    string
	Edges     []DirectedEdge
	EdgeIndex map[string]int
	OutEdges  map[int64][]int
	InEdges   map[int64][]int
	Grid      map[gridKey][]int
}

type gridKey struct {
	gx int
	gy int
}

const gridCellDeg = 0.002 // ~200m in Madrid

func toGridKey(lon, lat float64) gridKey {
	return gridKey{
		gx: int(math.Floor(lon / gridCellDeg)),
		gy: int(math.Floor(lat / gridCellDeg)),
	}
}

func NewOSMNetwork(source string) *OSMNetwork {
	return &OSMNetwork{
		Source:    source,
		EdgeIndex: make(map[string]int),
		OutEdges:  make(map[int64][]int),
		InEdges:   make(map[int64][]int),
		Grid:      make(map[gridKey][]int),
	}
}

func (n *OSMNetwork) AddEdge(e DirectedEdge) {
	if e.LengthM <= 0 && len(e.Coords) >= 2 {
		for i := 1; i < len(e.Coords); i++ {
			e.LengthM += HaversineM(e.Coords[i-1][0], e.Coords[i-1][1], e.Coords[i][0], e.Coords[i][1])
		}
	}
	if e.MaxSpeedKMH <= 0 {
		e.MaxSpeedKMH = defaultSpeedByHighway(e.Highway)
	}
	if e.T0Sec <= 0 && e.LengthM > 0 {
		e.T0Sec = Round2(e.LengthM / (e.MaxSpeedKMH / 3.6))
	}
	if len(e.Coords) >= 2 {
		e.BearingDeg = Round2(BearingDeg(e.Coords[0][0], e.Coords[0][1], e.Coords[len(e.Coords)-1][0], e.Coords[len(e.Coords)-1][1]))
	}
	idx := len(n.Edges)
	n.Edges = append(n.Edges, e)
	n.EdgeIndex[e.EdgeID] = idx
	n.OutEdges[e.FromNode] = append(n.OutEdges[e.FromNode], idx)
	n.InEdges[e.ToNode] = append(n.InEdges[e.ToNode], idx)

	seen := make(map[gridKey]struct{})
	for _, c := range e.Coords {
		k := toGridKey(c[0], c[1])
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			n.Grid[k] = append(n.Grid[k], idx)
		}
	}
}

func (n *OSMNetwork) NearbyEdges(lon, lat float64) []int {
	center := toGridKey(lon, lat)
	var out []int
	seen := make(map[int]struct{})
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			k := gridKey{gx: center.gx + dx, gy: center.gy + dy}
			for _, idx := range n.Grid[k] {
				if _, ok := seen[idx]; !ok {
					seen[idx] = struct{}{}
					out = append(out, idx)
				}
			}
		}
	}
	return out
}

func defaultSpeedByHighway(hw string) float64 {
	switch strings.ToLower(hw) {
	case "motorway":
		return 90
	case "trunk", "motorway_link":
		return 70
	case "primary", "trunk_link":
		return 50
	case "secondary", "primary_link", "busway":
		return 40
	case "tertiary", "secondary_link":
		return 30
	default:
		return 30
	}
}

func highwayCompatible(a, b string) bool {
	if a == b || a == "" || b == "" {
		return true
	}
	tier := func(h string) int {
		switch strings.ToLower(h) {
		case "motorway", "motorway_link", "trunk", "trunk_link":
			return 3
		case "primary", "primary_link", "secondary", "secondary_link", "busway":
			return 2
		default:
			return 1
		}
	}
	ta, tb := tier(a), tier(b)
	return int(math.Abs(float64(ta-tb))) <= 1
}

// ParseOSMXML parses an OpenStreetMap XML extract into a directed road graph.
func ParseOSMXML(r io.Reader) (*OSMNetwork, error) {
	dec := xml.NewDecoder(r)
	nodes := make(map[int64][2]float64)
	net := NewOSMNetwork("osm-xml")

	allowedHW := map[string]bool{
		"motorway": true, "motorway_link": true,
		"trunk": true, "trunk_link": true,
		"primary": true, "primary_link": true,
		"secondary": true, "secondary_link": true,
		"tertiary": true, "tertiary_link": true,
		"unclassified": true, "residential": true,
		"busway": true, "service": true,
	}

	type osmWay struct {
		ID   int64
		Nds  []int64
		Tags map[string]string
	}
	var curWay *osmWay

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse osm xml: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "node":
				var id int64
				var lat, lon float64
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "id":
						id, _ = strconv.ParseInt(a.Value, 10, 64)
					case "lat":
						lat, _ = strconv.ParseFloat(a.Value, 64)
					case "lon":
						lon, _ = strconv.ParseFloat(a.Value, 64)
					}
				}
				if id != 0 {
					nodes[id] = [2]float64{Round6(lon), Round6(lat)}
				}
			case "way":
				var id int64
				for _, a := range t.Attr {
					if a.Name.Local == "id" {
						id, _ = strconv.ParseInt(a.Value, 10, 64)
					}
				}
				curWay = &osmWay{ID: id, Tags: make(map[string]string)}
			case "nd":
				if curWay != nil {
					for _, a := range t.Attr {
						if a.Name.Local == "ref" {
							ref, _ := strconv.ParseInt(a.Value, 10, 64)
							if ref != 0 {
								curWay.Nds = append(curWay.Nds, ref)
							}
						}
					}
				}
			case "tag":
				if curWay != nil {
					var k, v string
					for _, a := range t.Attr {
						if a.Name.Local == "k" {
							k = a.Value
						} else if a.Name.Local == "v" {
							v = a.Value
						}
					}
					if k != "" {
						curWay.Tags[k] = v
					}
				}
			}
		case xml.EndElement:
			if t.Name.Local == "way" && curWay != nil {
				hw := curWay.Tags["highway"]
				if allowedHW[hw] && len(curWay.Nds) >= 2 {
					coords := make([][2]float64, 0, len(curWay.Nds))
					validNds := make([]int64, 0, len(curWay.Nds))
					for _, nd := range curWay.Nds {
						if pt, ok := nodes[nd]; ok {
							coords = append(coords, pt)
							validNds = append(validNds, nd)
						}
					}
					if len(coords) >= 2 {
						maxSpd := parseMaxSpeed(curWay.Tags["maxspeed"], hw)
						hasBus := hasBusLaneTags(curWay.Tags)
						name := curWay.Tags["name"]
						oneway := strings.ToLower(curWay.Tags["oneway"])

						addDir := func(suffix string, fwd bool) {
							c := make([][2]float64, len(coords))
							copy(c, coords)
							fromN, toN := validNds[0], validNds[len(validNds)-1]
							if !fwd {
								for i, j := 0, len(c)-1; i < j; i, j = i+1, j-1 {
									c[i], c[j] = c[j], c[i]
								}
								fromN, toN = toN, fromN
							}
							net.AddEdge(DirectedEdge{
								EdgeID:      fmt.Sprintf("osm_way_%d_%s", curWay.ID, suffix),
								WayID:       curWay.ID,
								FromNode:    fromN,
								ToNode:      toN,
								Coords:      c,
								MaxSpeedKMH: maxSpd,
								Highway:     hw,
								HasBusLane:  hasBus,
								Name:        name,
							})
						}

						switch oneway {
						case "yes", "1", "true":
							addDir("fwd", true)
						case "-1", "reverse":
							addDir("rev", false)
						default:
							addDir("fwd", true)
							if hw != "motorway" && hw != "motorway_link" {
								addDir("rev", false)
							}
						}
					}
				}
				curWay = nil
			}
		}
	}
	return net, nil
}

func parseMaxSpeed(raw, hw string) float64 {
	raw = strings.TrimSpace(strings.ToLower(raw))
	raw = strings.TrimSuffix(raw, "km/h")
	raw = strings.TrimSpace(raw)
	if v, err := strconv.ParseFloat(raw, 64); err == nil && v > 5 && v <= 130 {
		return v
	}
	return defaultSpeedByHighway(hw)
}

func hasBusLaneTags(tags map[string]string) bool {
	if strings.EqualFold(tags["highway"], "busway") {
		return true
	}
	if v := strings.TrimSpace(tags["lanes:bus"]); v != "" && v != "0" {
		return true
	}
	if v := strings.TrimSpace(tags["bus:lanes"]); v != "" {
		return true
	}
	if v := strings.TrimSpace(tags["psv"]); strings.EqualFold(v, "yes") || strings.EqualFold(v, "designated") {
		return true
	}
	if v := strings.TrimSpace(tags["busway"]); v != "" && !strings.EqualFold(v, "no") {
		return true
	}
	return false
}

// FetchOverpassOSM downloads Madrid's road network XML from Overpass API for bbox [south, west, north, east].
func FetchOverpassOSM(ctx context.Context, bbox [4]float64) ([]byte, error) {
	query := fmt.Sprintf(`[out:xml][timeout:60];way["highway"~"^(motorway|trunk|primary|secondary|tertiary|busway|motorway_link|trunk_link|primary_link|secondary_link)$"](%.5f,%.5f,%.5f,%.5f);(._;>;);out body;`,
		bbox[0], bbox[1], bbox[2], bbox[3])
	form := url.Values{}
	form.Set("data", query)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://overpass-api.de/api/interpreter", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "MAS-MadridBusTwin/1.2 (Bindu Sovereign AI Fabric)")
	client := &http.Client{Timeout: 90 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("overpass status %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// BuildFromGTFSFallback constructs a directed corridor graph directly from GTFS shapes when no OSM extract is provided.
// Each shape is segmented into ~120m directed edges sharing quantized endpoint nodes so Dijkstra & Network-IDW work offline.
func BuildFromGTFSFallback(catalog *GTFSCatalogSubset) *OSMNetwork {
	net := NewOSMNetwork("gtfs-corridor-fallback")
	nodeID := int64(1)
	nodeMap := make(map[string]int64)
	getNode := func(lon, lat float64) int64 {
		// Quantize to ~15m grid to merge intersections across overlapping bus lines
		key := fmt.Sprintf("%.4f,%.4f", math.Round(lon*7000)/7000, math.Round(lat*7000)/7000)
		if id, ok := nodeMap[key]; ok {
			return id
		}
		id := nodeID
		nodeID++
		nodeMap[key] = id
		return id
	}

	shapeIDs := make([]string, 0, len(catalog.Shapes))
	for sid := range catalog.Shapes {
		shapeIDs = append(shapeIDs, sid)
	}
	sort.Strings(shapeIDs)

	seenSeg := make(map[string]bool)
	edgeSeq := int64(1)

	for _, sid := range shapeIDs {
		pts := catalog.Shapes[sid]
		if len(pts) < 2 {
			continue
		}
		segCoords := [][2]float64{pts[0]}
		accM := 0.0
		for i := 1; i < len(pts); i++ {
			d := HaversineM(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1])
			segCoords = append(segCoords, pts[i])
			accM += d
			if accM >= 120.0 || i == len(pts)-1 {
				fromN := getNode(segCoords[0][0], segCoords[0][1])
				toN := getNode(segCoords[len(segCoords)-1][0], segCoords[len(segCoords)-1][1])
				if fromN != toN {
					segKey := fmt.Sprintf("%d->%d", fromN, toN)
					if !seenSeg[segKey] {
						seenSeg[segKey] = true
						net.AddEdge(DirectedEdge{
							EdgeID:      fmt.Sprintf("gtfs_edge_%d_fwd", edgeSeq),
							WayID:       edgeSeq,
							FromNode:    fromN,
							ToNode:      toN,
							Coords:      segCoords,
							LengthM:     Round2(accM),
							MaxSpeedKMH: 40,
							Highway:     "primary",
							HasBusLane:  false,
						})
						edgeSeq++
					}
				}
				segCoords = [][2]float64{pts[i]}
				accM = 0
			}
		}
	}
	return net
}

// ParseSensorsPMXML parses Madrid Informo pm.xml sensor coordinates and metadata,
// stripping UTF-8 BOM, normalizing Spanish comma decimals, and reprojecting EPSG:25830 -> WGS84.
func ParseSensorsPMXML(r io.Reader) ([]RawSensorMeta, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	type xmlPM struct {
		Idelem        string `xml:"idelem"`
		Descripcion   string `xml:"descripcion"`
		IntensidadSat string `xml:"intensidadSat"`
		StX           string `xml:"st_x"`
		StY           string `xml:"st_y"`
	}
	type xmlPMs struct {
		PMs []xmlPM `xml:"pm"`
	}
	var doc xmlPMs
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse pm.xml: %w", err)
	}
	out := make([]RawSensorMeta, 0, len(doc.PMs))
	for _, pm := range doc.PMs {
		id := strings.TrimSpace(pm.Idelem)
		if id == "" {
			continue
		}
		x, errX := ParseCommaFloat(pm.StX)
		y, errY := ParseCommaFloat(pm.StY)
		if errX != nil || errY != nil {
			continue
		}
		lon, lat := EPSG25830ToWGS84(x, y)
		if math.IsNaN(lon) || math.IsNaN(lat) || lat < 39.8 || lat > 41.0 || lon < -4.5 || lon > -3.0 {
			continue
		}
		sat, _ := strconv.Atoi(strings.TrimSpace(pm.IntensidadSat))
		out = append(out, RawSensorMeta{
			Idelem:       id,
			Lat:          Round6(lat),
			Lon:          Round6(lon),
			IntensitySat: sat,
			Description:  strings.TrimSpace(pm.Descripcion),
		})
	}
	return out, nil
}

// ParseSensorsCSV parses Madrid 202468-0-intensidad-trafico CSV (semicolon-delimited) into normalized sensors.
func ParseSensorsCSV(r io.Reader) ([]RawSensorMeta, error) {
	cr := csv.NewReader(r)
	cr.Comma = ';'
	cr.LazyQuotes = true
	cr.FieldsPerRecord = -1

	hdr, err := cr.Read()
	if err != nil {
		return nil, err
	}
	colIdx := make(map[string]int)
	for i, h := range hdr {
		h = strings.TrimPrefix(strings.TrimSpace(strings.ToLower(h)), "\ufeff")
		colIdx[h] = i
	}
	get := func(rec []string, keys ...string) string {
		for _, k := range keys {
			if idx, ok := colIdx[k]; ok && idx < len(rec) {
				return strings.TrimSpace(rec[idx])
			}
		}
		return ""
	}

	var out []RawSensorMeta
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		id := get(rec, "id", "idelem")
		if id == "" {
			continue
		}
		var lon, lat float64
		if slon := get(rec, "longitud", "lon"); slon != "" {
			if slat := get(rec, "latitud", "lat"); slat != "" {
				lon, _ = ParseCommaFloat(slon)
				lat, _ = ParseCommaFloat(slat)
			}
		}
		if lon == 0 || lat == 0 {
			x, errX := ParseCommaFloat(get(rec, "utm_x", "st_x"))
			y, errY := ParseCommaFloat(get(rec, "utm_y", "st_y"))
			if errX == nil && errY == nil {
				lon, lat = EPSG25830ToWGS84(x, y)
			}
		}
		if lat < 39.8 || lat > 41.0 || lon < -4.5 || lon > -3.0 {
			continue
		}
		out = append(out, RawSensorMeta{
			Idelem:      id,
			Lat:         Round6(lat),
			Lon:         Round6(lon),
			Description: get(rec, "nombre", "descripcion"),
		})
	}
	return out, nil
}

// SnapSensorsToGraph snaps each sensor idelem to its nearest directed OSM edge within maxDistM.
func SnapSensorsToGraph(net *OSMNetwork, sensors []RawSensorMeta, maxDistM float64) []SnappedSensor {
	snapped, _ := SnapSensorsToGraphWithStats(net, sensors, maxDistM)
	return snapped
}

// SnapSensorsToGraphWithStats snaps each sensor to a directed OSM edge using distance,
// directional bearing (>45 deg mismatch penalty/rejection), and road hierarchy prioritization.
func SnapSensorsToGraphWithStats(net *OSMNetwork, sensors []RawSensorMeta, maxDistM float64) ([]SnappedSensor, SnapStats) {
	snapped := make([]SnappedSensor, 0, len(sensors))
	var stats SnapStats
	for _, s := range sensors {
		candidates := net.NearbyEdges(s.Lon, s.Lat)
		expBearing, hasBearing := inferSensorBearing(s)
		bestIdx := -1
		bestScore := math.MaxFloat64
		bestDist := maxDistM
		withinRadius := 0
		sawAngleMismatch := false

		for _, eIdx := range candidates {
			e := net.Edges[eIdx]
			d := minDistToPolylineM(s.Lon, s.Lat, e.Coords)
			if d >= maxDistM {
				continue
			}
			withinRadius++
			score := d + highwayTierPenalty(e.Highway)
			if hasBearing {
				angDiff := angularDiffDeg(expBearing, e.BearingDeg)
				if angDiff > 45.0 {
					sawAngleMismatch = true
					score += 50.0 + (angDiff - 45.0)
				}
			}
			if score < bestScore {
				bestScore = score
				bestDist = d
				bestIdx = eIdx
			}
		}
		if withinRadius > 1 {
			stats.AmbiguousCandidates++
		}
		if sawAngleMismatch {
			stats.RejectedAngleMismatch++
		}
		if bestIdx >= 0 && bestScore < maxDistM+30.0 {
			snapped = append(snapped, SnappedSensor{
				Idelem:       s.Idelem,
				EdgeID:       net.Edges[bestIdx].EdgeID,
				Lat:          s.Lat,
				Lon:          s.Lon,
				IntensitySat: s.IntensitySat,
				DistM:        Round2(bestDist),
			})
		}
	}
	sort.Slice(snapped, func(i, j int) bool { return snapped[i].Idelem < snapped[j].Idelem })
	stats.SnappedSensors = len(snapped)
	return snapped, stats
}

func inferSensorBearing(s RawSensorMeta) (float64, bool) {
	if s.HasExpectedBearing {
		b := math.Mod(s.ExpectedBearingDeg, 360.0)
		if b < 0 {
			b += 360.0
		}
		return b, true
	}
	desc := strings.ToUpper(strings.TrimSpace(s.Description))
	if desc == "" {
		return 0, false
	}
	switch {
	case strings.Contains(desc, "S-N") || strings.Contains(desc, "SENTIDO NORTE") || strings.Contains(desc, "DIR. NORTE"):
		return 0.0, true
	case strings.Contains(desc, "N-S") || strings.Contains(desc, "SENTIDO SUR") || strings.Contains(desc, "DIR. SUR"):
		return 180.0, true
	case strings.Contains(desc, "O-E") || strings.Contains(desc, "W-E") || strings.Contains(desc, "SENTIDO ESTE"):
		return 90.0, true
	case strings.Contains(desc, "E-O") || strings.Contains(desc, "E-W") || strings.Contains(desc, "SENTIDO OESTE"):
		return 270.0, true
	default:
		return 0, false
	}
}

func angularDiffDeg(a, b float64) float64 {
	diff := math.Abs(a - b)
	if diff > 180.0 {
		diff = 360.0 - diff
	}
	return diff
}

func highwayTierPenalty(hw string) float64 {
	switch strings.ToLower(strings.TrimSpace(hw)) {
	case "motorway", "trunk", "primary", "busway":
		return 0.0
	case "secondary", "tertiary":
		return 6.0
	case "motorway_link", "trunk_link", "primary_link", "secondary_link", "tertiary_link":
		return 12.0
	case "service", "residential", "unclassified", "living_street":
		return 25.0
	default:
		return 10.0
	}
}

func minDistToPolylineM(lon, lat float64, coords [][2]float64) float64 {
	if len(coords) == 0 {
		return math.MaxFloat64
	}
	if len(coords) == 1 {
		return HaversineM(lon, lat, coords[0][0], coords[0][1])
	}
	best := math.MaxFloat64
	for i := 1; i < len(coords); i++ {
		d := PointToSegmentDistM(lon, lat, coords[i-1][0], coords[i-1][1], coords[i][0], coords[i][1])
		if d < best {
			best = d
		}
	}
	return best
}

// MapMatchRoutes matches one representative trip per (LineID, DirectionID) onto ordered directed graph edges.
func MapMatchRoutes(net *OSMNetwork, catalog *GTFSCatalogSubset) []RouteSequence {
	type ldKey struct {
		lineID string
		dirID  int
	}
	chosen := make(map[ldKey]int)
	for i, tr := range catalog.Trips {
		k := ldKey{lineID: tr.LineID, dirID: tr.DirectionID}
		if _, ok := chosen[k]; !ok || len(tr.StopTimes) > len(catalog.Trips[chosen[k]].StopTimes) {
			chosen[k] = i
		}
	}

	stopLookup := make(map[string]struct {
		name string
		lat  float64
		lon  float64
	}, len(catalog.Stops))
	for _, st := range catalog.Stops {
		stopLookup[st.StopID] = struct {
			name string
			lat  float64
			lon  float64
		}{name: st.StopName, lat: st.Lat, lon: st.Lon}
	}

	keys := make([]ldKey, 0, len(chosen))
	for k := range chosen {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].lineID != keys[j].lineID {
			return keys[i].lineID < keys[j].lineID
		}
		return keys[i].dirID < keys[j].dirID
	})

	routes := make([]RouteSequence, 0, len(keys))
	for _, k := range keys {
		tr := catalog.Trips[chosen[k]]
		pts := catalog.Shapes[tr.ShapeID]
		if len(pts) < 2 {
			continue
		}

		var edgeIDs []string
		lastEdgeID := ""
		for i := 0; i < len(pts)-1; i++ {
			p1, p2 := pts[i], pts[i+1]
			midLon := (p1[0] + p2[0]) / 2
			midLat := (p1[1] + p2[1]) / 2
			segBearing := BearingDeg(p1[0], p1[1], p2[0], p2[1])

			bestIdx := -1
			bestScore := 120.0 // max 120m snap tolerance
			for _, eIdx := range net.NearbyEdges(midLon, midLat) {
				e := net.Edges[eIdx]
				d := minDistToPolylineM(midLon, midLat, e.Coords)
				if d > 80.0 {
					continue
				}
				angDiff := math.Abs(segBearing - e.BearingDeg)
				if angDiff > 180 {
					angDiff = 360 - angDiff
				}
				if angDiff > 75 {
					continue // enforce directed alignment
				}
				score := d + angDiff*0.5
				if score < bestScore {
					bestScore = score
					bestIdx = eIdx
				}
			}
			if bestIdx >= 0 {
				eid := net.Edges[bestIdx].EdgeID
				if eid != lastEdgeID {
					edgeIDs = append(edgeIDs, eid)
					lastEdgeID = eid
				}
			}
		}

		// Link stops to nearest edge in route
		cumDist := make(map[string]float64, len(edgeIDs))
		acc := 0.0
		for _, eid := range edgeIDs {
			cumDist[eid] = acc
			if idx, ok := net.EdgeIndex[eid]; ok {
				acc += net.Edges[idx].LengthM
			}
		}

		var stopRefs []RouteStopRef
		baseSec := 0
		if len(tr.StopTimes) > 0 {
			baseSec = tr.StopTimes[0].ArrivalSec
		}
		for idx, st := range tr.StopTimes {
			meta, ok := stopLookup[st.StopID]
			if !ok {
				continue
			}
			bestEID := ""
			bestD := 150.0
			for _, eid := range edgeIDs {
				eIdx := net.EdgeIndex[eid]
				d := minDistToPolylineM(meta.lon, meta.lat, net.Edges[eIdx].Coords)
				if d < bestD {
					bestD = d
					bestEID = eid
				}
			}
			if bestEID == "" && len(edgeIDs) > 0 {
				bestEID = edgeIDs[0]
			}
			sched := st.ArrivalSec - baseSec
			if sched < 0 {
				sched = idx * 90
			}
			stopRefs = append(stopRefs, RouteStopRef{
				StopID:       st.StopID,
				StopName:     meta.name,
				EdgeID:       bestEID,
				CumDistM:     Round2(cumDist[bestEID]),
				ScheduledSec: sched,
				Lat:          meta.lat,
				Lon:          meta.lon,
			})
		}

		if len(edgeIDs) > 0 {
			routes = append(routes, RouteSequence{
				LineID:      tr.LineID,
				LineLabel:   tr.LineLabel,
				DirectionID: tr.DirectionID,
				ShapeID:     tr.ShapeID,
				EdgeIDs:     edgeIDs,
				Stops:       stopRefs,
			})
		}
	}
	return routes
}

type dijkstraItem struct {
	node int64
	dist float64
}

type dijkstraHeap []dijkstraItem

func (h dijkstraHeap) Len() int           { return len(h) }
func (h dijkstraHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h dijkstraHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *dijkstraHeap) Push(x any)        { *h = append(*h, x.(dijkstraItem)) }
func (h *dijkstraHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

// ComputeNetworkIDW computes the sparse directed Network-IDW matrix W (c_hat = W * c)
// with bounded Dijkstra (radiusM ~ 500-800m), downstream asymmetry alphaDown > alphaUp.
func ComputeNetworkIDW(
	net *OSMNetwork,
	routeEdges map[string]bool,
	sensors []SnappedSensor,
	radiusM, power, epsM, alphaDown, alphaUp float64,
) []SparseWeight {
	sensorsByEdge := make(map[string][]int)
	for sIdx, s := range sensors {
		sensorsByEdge[s.EdgeID] = append(sensorsByEdge[s.EdgeID], sIdx)
	}

	var weights []SparseWeight
	for eIdx, e := range net.Edges {
		if len(routeEdges) > 0 && !routeEdges[e.EdgeID] {
			continue
		}

		// Direct sensors on this edge get exact distance 0 downstream
		sensorWeights := make(map[int]float64)
		for _, sIdx := range sensorsByEdge[e.EdgeID] {
			sensorWeights[sIdx] = alphaDown / math.Pow(epsM, power)
		}

		// Bounded forward Dijkstra (downstream from e.ToNode: queues propagate backward onto e)
		runBoundedDijkstra(net, e.ToNode, e.Highway, radiusM, true, func(edgeIdx int, distM float64) {
			eid := net.Edges[edgeIdx].EdgeID
			for _, sIdx := range sensorsByEdge[eid] {
				w := alphaDown / math.Pow(distM+epsM, power)
				if w > sensorWeights[sIdx] {
					sensorWeights[sIdx] = w
				}
			}
		})

		// Bounded backward Dijkstra (upstream from e.FromNode)
		runBoundedDijkstra(net, e.FromNode, e.Highway, radiusM, false, func(edgeIdx int, distM float64) {
			eid := net.Edges[edgeIdx].EdgeID
			for _, sIdx := range sensorsByEdge[eid] {
				w := alphaUp / math.Pow(distM+epsM, power)
				if w > sensorWeights[sIdx] {
					sensorWeights[sIdx] = w
				}
			}
		})

		if len(sensorWeights) == 0 {
			continue
		}

		var total float64
		for _, w := range sensorWeights {
			total += w
		}
		if total <= 0 {
			continue
		}

		sIDs := make([]int, 0, len(sensorWeights))
		for sIdx := range sensorWeights {
			sIDs = append(sIDs, sIdx)
		}
		sort.Ints(sIDs)
		for _, sIdx := range sIDs {
			weights = append(weights, SparseWeight{
				EdgeIdx:   eIdx,
				SensorIdx: sIdx,
				Weight:    float32(sensorWeights[sIdx] / total),
			})
		}
	}
	return weights
}

func runBoundedDijkstra(net *OSMNetwork, startNode int64, refHighway string, maxDistM float64, forward bool, visit func(edgeIdx int, distM float64)) {
	best := map[int64]float64{startNode: 0}
	pq := &dijkstraHeap{{node: startNode, dist: 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(dijkstraItem)
		if cur.dist > best[cur.node] {
			continue
		}
		var adj []int
		if forward {
			adj = net.OutEdges[cur.node]
		} else {
			adj = net.InEdges[cur.node]
		}
		for _, eIdx := range adj {
			e := net.Edges[eIdx]
			if !highwayCompatible(refHighway, e.Highway) {
				continue
			}
			nd := cur.dist + e.LengthM
			if nd > maxDistM {
				continue
			}
			visit(eIdx, cur.dist+e.LengthM*0.5)
			nextNode := e.ToNode
			if !forward {
				nextNode = e.FromNode
			}
			if prev, ok := best[nextNode]; !ok || nd < prev {
				best[nextNode] = nd
				heap.Push(pq, dijkstraItem{node: nextNode, dist: nd})
			}
		}
	}
}

// ExportGeoJSON writes a static GeoJSON FeatureCollection of bus corridor edges for the web frontend.
func ExportGeoJSON(net *OSMNetwork, routes []RouteSequence, outPath string) error {
	edgeLines := make(map[string][]string)
	seenLine := make(map[string]map[string]bool)
	for _, r := range routes {
		for _, eid := range r.EdgeIDs {
			if seenLine[eid] == nil {
				seenLine[eid] = make(map[string]bool)
			}
			if !seenLine[eid][r.LineLabel] {
				seenLine[eid][r.LineLabel] = true
				edgeLines[eid] = append(edgeLines[eid], r.LineLabel)
			}
		}
	}

	type feature struct {
		Type       string         `json:"type"`
		Properties map[string]any `json:"properties"`
		Geometry   struct {
			Type        string       `json:"type"`
			Coordinates [][2]float64 `json:"coordinates"`
		} `json:"geometry"`
	}
	fc := struct {
		Type     string    `json:"type"`
		Features []feature `json:"features"`
	}{
		Type:     "FeatureCollection",
		Features: make([]feature, 0, len(edgeLines)),
	}

	for _, e := range net.Edges {
		lines := edgeLines[e.EdgeID]
		if len(lines) == 0 {
			continue
		}
		sort.Strings(lines)
		var feat feature
		feat.Type = "Feature"
		feat.Properties = map[string]any{
			"edge_id":      e.EdgeID,
			"highway":      e.Highway,
			"has_bus_lane": e.HasBusLane,
			"maxspeed_kmh": e.MaxSpeedKMH,
			"length_m":     Round2(e.LengthM),
			"t0_sec":       e.T0Sec,
			"name":         e.Name,
			"lines":        lines,
		}
		feat.Geometry.Type = "LineString"
		feat.Geometry.Coordinates = e.Coords
		fc.Features = append(fc.Features, feat)
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(fc)
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, data, 0o644)
}
