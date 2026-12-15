package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultBPRAlpha     = 1.15
	DefaultBPRBeta      = 3.0
	BusLaneGamma        = 0.35
	SharedLaneGamma     = 1.0
	IncidentCargaFloor  = 75.0
	DeltaCargaThreshold = 3.0
)

type DirectedEdge struct {
	EdgeID      string       `json:"edge_id"`
	WayID       int64        `json:"way_id,omitempty"`
	FromNode    int64        `json:"from_node"`
	ToNode      int64        `json:"to_node"`
	Coords      [][2]float64 `json:"coords"`
	LengthM     float64      `json:"length_m"`
	MaxSpeedKMH float64      `json:"maxspeed_kmh"`
	T0Sec       float64      `json:"t0_sec"`
	Highway     string       `json:"highway"`
	HasBusLane  bool         `json:"has_bus_lane"`
	Name        string       `json:"name,omitempty"`
	BearingDeg  float64      `json:"bearing_deg"`
}

type SnappedSensor struct {
	Idelem       string  `json:"idelem"`
	EdgeID       string  `json:"edge_id"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
	IntensitySat int     `json:"intensidad_sat,omitempty"`
	DistM        float64 `json:"dist_m"`
}

type RouteStopRef struct {
	StopID       string  `json:"stop_id"`
	StopName     string  `json:"stop_name"`
	EdgeID       string  `json:"stop_edge_id,omitempty"`
	EdgeIDAlt    string  `json:"edge_id"`
	CumDistM     float64 `json:"cum_dist_m"`
	ScheduledSec int     `json:"scheduled_sec"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
}

type RouteSequence struct {
	LineID      string         `json:"line_id"`
	LineLabel   string         `json:"line_label"`
	DirectionID int            `json:"direction_id"`
	ShapeID     string         `json:"shape_id,omitempty"`
	EdgeIDs     []string       `json:"edge_ids"`
	Stops       []RouteStopRef `json:"stops"`
}

type SparseWeight struct {
	EdgeIdx   int     `json:"e"`
	SensorIdx int     `json:"s"`
	Weight    float32 `json:"w"`
}

type TrafficGraphArtifact struct {
	GeneratedAt string          `json:"generated_at"`
	Source      string          `json:"source"`
	Edges       []DirectedEdge  `json:"edges"`
	Sensors     []SnappedSensor `json:"sensors"`
	Routes      []RouteSequence `json:"routes"`
	Weights     []SparseWeight  `json:"weights"`
}

type SensorReading struct {
	Idelem        string   `json:"idelem"`
	EdgeID        string   `json:"edge_id,omitempty"`
	Lat           float64  `json:"lat"`
	Lon           float64  `json:"lon"`
	Intensidad    int      `json:"intensidad"`
	Ocupacion     int      `json:"ocupacion"`
	Carga         int      `json:"carga"`
	NivelServicio int      `json:"nivel_servicio"`
	VelocidadKMH  *float64 `json:"velocidad_kmh"`
}

type IncidentPoint struct {
	ID       string
	Title    string
	Severity string
	Lat      float64
	Lon      float64
}

type EdgeTrafficState struct {
	EdgeID           string  `json:"edge_id"`
	CargaInterpolada float64 `json:"carga_interpolada"`
	NivelServicioEst int     `json:"nivel_servicio_est"`
	HasBusLane       bool    `json:"has_bus_lane"`
	IncidentActive   bool    `json:"incident_active"`
	T0Sec            float64 `json:"t0_sec"`
	TEstSec          float64 `json:"t_est_sec"`
	Confidence       float64 `json:"confidence"`
}

type BusDelayPredictionItem struct {
	LineID                string          `json:"line_id"`
	LineLabel             string          `json:"line_label"`
	Direction             string          `json:"direction"`
	BusID                 string          `json:"bus_id"`
	CurrentEdgeID         string          `json:"current_edge_id"`
	TargetStopID          string          `json:"target_stop_id"`
	TargetStopName        string          `json:"target_stop_name"`
	ScheduledETASec       int             `json:"scheduled_eta_sec"`
	PredictedETASec       int             `json:"predicted_eta_sec"`
	PredictedDelaySec     int             `json:"predicted_delay_sec"`
	BPRDelaySec           int             `json:"bpr_delay_sec"`
	PredictedDelayP90Sec  int             `json:"predicted_delay_p90_sec"`
	MLConfidence          float64         `json:"ml_confidence"`
	MLModelVersion        string          `json:"ml_model_version"`
	AlertCategory         string          `json:"alert_category,omitempty"`
	AlertActiveNow        bool            `json:"alert_active_now"`
	MatchedStreets        []string        `json:"matched_streets,omitempty"`
	PredictionExplanation string          `json:"prediction_explanation"`
	BottleneckEdges       []string        `json:"bottleneck_edges"`
	AffectedByIncident    bool            `json:"affected_by_incident"`
	BusLaneCoveragePct    float64         `json:"bus_lane_coverage_pct"`
	Features              DelayMLFeatures `json:"-"`
}

type TrafficEngine struct {
	Artifact        TrafficGraphArtifact
	EdgeByID        map[string]int
	SensorByIdelem  map[string]int
	WeightsByEdge   [][]SparseWeight
	Predecessors    map[int][]int
	EdgeDirectCount []int
	RouteRingEdges  [][]int
}

func LoadTrafficEngine(path string) (*TrafficEngine, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var art TrafficGraphArtifact
	if err := json.Unmarshal(raw, &art); err != nil {
		return nil, err
	}
	return NewTrafficEngine(art), nil
}

func NewTrafficEngine(art TrafficGraphArtifact) *TrafficEngine {
	eng := &TrafficEngine{
		Artifact:        art,
		EdgeByID:        make(map[string]int, len(art.Edges)),
		SensorByIdelem:  make(map[string]int, len(art.Sensors)),
		WeightsByEdge:   make([][]SparseWeight, len(art.Edges)),
		Predecessors:    make(map[int][]int),
		EdgeDirectCount: make([]int, len(art.Edges)),
	}
	edgesByToNode := make(map[int64][]int)
	for i, e := range art.Edges {
		eng.EdgeByID[e.EdgeID] = i
		edgesByToNode[e.ToNode] = append(edgesByToNode[e.ToNode], i)
	}
	for i, e := range art.Edges {
		if preds := edgesByToNode[e.FromNode]; len(preds) > 0 {
			eng.Predecessors[i] = preds
		}
	}
	for i, s := range art.Sensors {
		eng.SensorByIdelem[s.Idelem] = i
		if eIdx, ok := eng.EdgeByID[s.EdgeID]; ok {
			eng.EdgeDirectCount[eIdx]++
		}
	}
	for _, w := range art.Weights {
		if w.EdgeIdx >= 0 && w.EdgeIdx < len(eng.WeightsByEdge) {
			eng.WeightsByEdge[w.EdgeIdx] = append(eng.WeightsByEdge[w.EdgeIdx], w)
		}
	}
	eng.buildRouteRingEdges()
	return eng
}

func (e *TrafficEngine) buildRouteRingEdges() {
	e.RouteRingEdges = make([][]int, len(e.Artifact.Routes))
	if len(e.Artifact.Edges) == 0 || len(e.Artifact.Routes) == 0 {
		return
	}
	// ~450m grid cells (0.004 deg lat/lon) for fast detour-ring edge lookup
	type cellKey struct{ gx, gy int }
	grid := make(map[cellKey][]int, len(e.Artifact.Edges))
	for i, edge := range e.Artifact.Edges {
		if len(edge.Coords) == 0 {
			continue
		}
		mid := edge.Coords[len(edge.Coords)/2]
		k := cellKey{int(math.Floor(mid[0] / 0.004)), int(math.Floor(mid[1] / 0.004))}
		grid[k] = append(grid[k], i)
	}
	for rIdx, r := range e.Artifact.Routes {
		onRoute := make(map[int]bool, len(r.EdgeIDs))
		for _, eid := range r.EdgeIDs {
			if idx, ok := e.EdgeByID[eid]; ok {
				onRoute[idx] = true
			}
		}
		seenRing := make(map[int]bool)
		var ring []int
		// Sample up to 12 stops along the route to bound ring size
		step := 1
		if len(r.Stops) > 12 {
			step = len(r.Stops) / 12
		}
		for sIdx := 0; sIdx < len(r.Stops); sIdx += step {
			st := r.Stops[sIdx]
			if st.Lat == 0 && st.Lon == 0 {
				continue
			}
			gx := int(math.Floor(st.Lon / 0.004))
			gy := int(math.Floor(st.Lat / 0.004))
			for dx := -1; dx <= 1; dx++ {
				for dy := -1; dy <= 1; dy++ {
					for _, eIdx := range grid[cellKey{gx + dx, gy + dy}] {
						if onRoute[eIdx] || seenRing[eIdx] {
							continue
						}
						seenRing[eIdx] = true
						ring = append(ring, eIdx)
						if len(ring) >= 40 {
							break
						}
					}
					if len(ring) >= 40 {
						break
					}
				}
				if len(ring) >= 40 {
					break
				}
			}
			if len(ring) >= 40 {
				break
			}
		}
		e.RouteRingEdges[rIdx] = ring
	}
}

func parseCommaFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", ".")
	return strconv.ParseFloat(s, 64)
}

func epsg25830ToWGS84(easting, northing float64) (lon, lat float64) {
	const (
		a             = 6378137.0
		f             = 1.0 / 298.257222101
		k0            = 0.9996
		lon0Deg       = -3.0
		falseEasting  = 500000.0
		falseNorthing = 0.0
	)
	lon0 := lon0Deg * math.Pi / 180.0
	e2 := 2*f - f*f
	ep2 := e2 / (1.0 - e2)
	x := easting - falseEasting
	y := northing - falseNorthing
	m := y / k0
	mu := m / (a * (1.0 - e2/4.0 - 3.0*e2*e2/64.0 - 5.0*e2*e2*e2/256.0))
	e1 := (1.0 - math.Sqrt(1.0-e2)) / (1.0 + math.Sqrt(1.0-e2))
	j1 := 3.0*e1/2.0 - 27.0*math.Pow(e1, 3)/32.0
	j2 := 21.0*e1*e1/16.0 - 55.0*math.Pow(e1, 4)/32.0
	j3 := 151.0 * math.Pow(e1, 3) / 96.0
	j4 := 1097.0 * math.Pow(e1, 4) / 512.0
	phi1 := mu + j1*math.Sin(2.0*mu) + j2*math.Sin(4.0*mu) + j3*math.Sin(6.0*mu) + j4*math.Sin(8.0*mu)
	sinPhi1 := math.Sin(phi1)
	cosPhi1 := math.Cos(phi1)
	tanPhi1 := math.Tan(phi1)
	c1 := ep2 * cosPhi1 * cosPhi1
	t1 := tanPhi1 * tanPhi1
	denom := 1.0 - e2*sinPhi1*sinPhi1
	n1 := a / math.Sqrt(denom)
	r1 := a * (1.0 - e2) / math.Pow(denom, 1.5)
	d := x / (n1 * k0)
	latRad := phi1 - (n1*tanPhi1/r1)*(d*d/2.0-(5.0+3.0*t1+10.0*c1-4.0*c1*c1-9.0*ep2)*math.Pow(d, 4)/24.0+(61.0+90.0*t1+298.0*c1+45.0*t1*t1-252.0*ep2-3.0*c1*c1)*math.Pow(d, 6)/720.0)
	lonRad := lon0 + (d-(1.0+2.0*t1+c1)*math.Pow(d, 3)/6.0+(5.0-2.0*c1+28.0*t1-3.0*c1*c1+8.0*ep2+24.0*t1*t1)*math.Pow(d, 5)/120.0)/cosPhi1
	return lonRad * 180.0 / math.Pi, latRad * 180.0 / math.Pi
}

func haversineM(lon1, lat1, lon2, lat2 float64) float64 {
	const R = 6371000.0
	p1 := lat1 * math.Pi / 180.0
	p2 := lat2 * math.Pi / 180.0
	dp := (lat2 - lat1) * math.Pi / 180.0
	dl := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * R * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round6(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// ParsePMXML parses Madrid Informo pm.xml, normalizing Spanish decimal commas and EPSG:25830 -> WGS84.
func ParsePMXML(raw []byte) ([]SensorReading, error) {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	type xmlPM struct {
		Idelem        string `xml:"idelem"`
		Intensidad    string `xml:"intensidad"`
		Ocupacion     string `xml:"ocupacion"`
		Carga         string `xml:"carga"`
		NivelServicio string `xml:"nivelServicio"`
		Velocidad     string `xml:"velocidad"`
		Error         string `xml:"error"`
		StX           string `xml:"st_x"`
		StY           string `xml:"st_y"`
	}
	type xmlPMs struct {
		PMs []xmlPM `xml:"pm"`
	}
	var doc xmlPMs
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("unmarshal pm.xml: %w", err)
	}

	out := make([]SensorReading, 0, len(doc.PMs))
	for _, pm := range doc.PMs {
		id := strings.TrimSpace(pm.Idelem)
		if id == "" || strings.EqualFold(strings.TrimSpace(pm.Error), "S") {
			continue
		}
		x, errX := parseCommaFloat(pm.StX)
		y, errY := parseCommaFloat(pm.StY)
		if errX != nil || errY != nil {
			continue
		}
		lon, lat := epsg25830ToWGS84(x, y)
		if math.IsNaN(lon) || math.IsNaN(lat) || lat < 39.8 || lat > 41.0 || lon < -4.5 || lon > -3.0 {
			continue
		}
		intensidad, _ := strconv.Atoi(strings.TrimSpace(pm.Intensidad))
		ocupacion, _ := strconv.Atoi(strings.TrimSpace(pm.Ocupacion))
		carga, _ := strconv.Atoi(strings.TrimSpace(pm.Carga))
		nivel, _ := strconv.Atoi(strings.TrimSpace(pm.NivelServicio))
		if carga < 0 {
			carga = 0
		} else if carga > 100 {
			carga = 100
		}
		var vel *float64
		if strings.TrimSpace(pm.Velocidad) != "" {
			if v, err := parseCommaFloat(pm.Velocidad); err == nil && v >= 0 {
				vv := round1(v)
				vel = &vv
			}
		}
		out = append(out, SensorReading{
			Idelem:        id,
			Lat:           round6(lat),
			Lon:           round6(lon),
			Intensidad:    intensidad,
			Ocupacion:     ocupacion,
			Carga:         carga,
			NivelServicio: nivel,
			VelocidadKMH:  vel,
		})
	}
	return out, nil
}

// ParseIncidents parses Informo XML or KML public road incidents.
func ParseIncidents(raw []byte) []IncidentPoint {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if len(raw) == 0 {
		return nil
	}
	type xmlInc struct {
		ID          string `xml:"id"`
		Tipo        string `xml:"tipo"`
		Descripcion string `xml:"descripcion"`
		Lat         string `xml:"latitud"`
		Lon         string `xml:"longitud"`
	}
	type xmlIncidencias struct {
		Items []xmlInc `xml:"incidencia"`
	}
	var doc xmlIncidencias
	if err := xml.Unmarshal(raw, &doc); err == nil && len(doc.Items) > 0 {
		var out []IncidentPoint
		for _, it := range doc.Items {
			lat, err1 := parseCommaFloat(it.Lat)
			lon, err2 := parseCommaFloat(it.Lon)
			if err1 != nil || err2 != nil || lat < 39.8 || lat > 41.0 {
				continue
			}
			out = append(out, IncidentPoint{
				ID:       strings.TrimSpace(it.ID),
				Title:    strings.TrimSpace(it.Descripcion),
				Severity: strings.TrimSpace(it.Tipo),
				Lat:      lat,
				Lon:      lon,
			})
		}
		return out
	}

	// KML fallback
	type kmlPlacemark struct {
		Name  string `xml:"name"`
		Point struct {
			Coords string `xml:"coordinates"`
		} `xml:"Point"`
	}
	type kmlDoc struct {
		Placemarks []kmlPlacemark `xml:"Document>Placemark"`
	}
	var kml kmlDoc
	if err := xml.Unmarshal(raw, &kml); err == nil {
		var out []IncidentPoint
		for i, pm := range kml.Placemarks {
			parts := strings.Split(strings.TrimSpace(pm.Point.Coords), ",")
			if len(parts) < 2 {
				continue
			}
			lon, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			lat, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			if err1 != nil || err2 != nil || lat < 39.8 || lat > 41.0 {
				continue
			}
			out = append(out, IncidentPoint{
				ID:       fmt.Sprintf("kml-%d", i+1),
				Title:    strings.TrimSpace(pm.Name),
				Severity: "INCIDENT",
				Lat:      lat,
				Lon:      lon,
			})
		}
		return out
	}
	return nil
}

// ParseDGTDatex2Incidents parses DGT DATEX II v3.7 SituationPublication XML and
// returns road incidents located inside the Madrid + North Corridor (A-1/M-607/M-40/M-50) bbox.
func ParseDGTDatex2Incidents(raw []byte) []IncidentPoint {
	dec := xml.NewDecoder(strings.NewReader(string(raw)))
	var out []IncidentPoint
	seen := make(map[string]struct{})

	inRecord := false
	var recID, roadName, causeType, severity, latStr, lonStr string
	var currentElem string

	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			if name == "situationRecord" {
				inRecord = true
				recID, roadName, causeType, severity, latStr, lonStr = "", "", "", "", "", ""
				for _, a := range t.Attr {
					if a.Name.Local == "id" {
						recID = strings.TrimSpace(a.Value)
						break
					}
				}
			} else if inRecord {
				currentElem = name
			}
		case xml.CharData:
			if !inRecord || currentElem == "" {
				continue
			}
			val := strings.TrimSpace(string(t))
			if val == "" {
				continue
			}
			switch currentElem {
			case "roadName":
				if roadName == "" {
					roadName = val
				}
			case "causeType":
				if causeType == "" {
					causeType = val
				}
			case "severity":
				if severity == "" {
					severity = val
				}
			case "latitude":
				if latStr == "" {
					latStr = val
				}
			case "longitude":
				if lonStr == "" {
					lonStr = val
				}
			}
		case xml.EndElement:
			name := t.Name.Local
			if name == currentElem {
				currentElem = ""
			}
			if name == "situationRecord" && inRecord {
				inRecord = false
				lat, err1 := strconv.ParseFloat(strings.ReplaceAll(latStr, ",", "."), 64)
				lon, err2 := strconv.ParseFloat(strings.ReplaceAll(lonStr, ",", "."), 64)
				if err1 == nil && err2 == nil && lat >= 40.31 && lat <= 40.65 && lon >= -3.88 && lon <= -3.50 {
					id := recID
					if id == "" {
						id = fmt.Sprintf("dgt-%.4f-%.4f", lat, lon)
					}
					if _, dup := seen[id]; !dup {
						seen[id] = struct{}{}
						title := strings.TrimSpace(strings.Join([]string{roadName, causeType}, " - "))
						title = strings.Trim(title, " -")
						if title == "" {
							title = "Incidencia DGT"
						}
						sev := strings.ToUpper(strings.TrimSpace(severity))
						if sev == "" {
							sev = "INCIDENT"
						}
						out = append(out, IncidentPoint{
							ID:       "dgt-" + id,
							Title:    title,
							Severity: sev,
							Lat:      lat,
							Lon:      lon,
						})
					}
				}
			}
		}
	}
	return out
}

type CycleResult struct {
	NormalizedSensors []SensorReading
	AllEdges          []EdgeTrafficState
	DeltaEdges        []EdgeTrafficState
	Predictions       []BusDelayPredictionItem
}

// EvaluateCycle executes c_hat = W * c, incident floor injection, BPR impedance, delta filtering, and bus delay predictions.
func (e *TrafficEngine) EvaluateCycle(
	readings []SensorReading,
	incidents []IncidentPoint,
	prevCarga map[string]float64,
	prevIncident map[string]bool,
	now time.Time,
) CycleResult {
	return e.EvaluateCycleWithAlertsAndML(readings, incidents, nil, nil, prevCarga, prevIncident, now)
}

// DwellLookupFunc returns (routeAvgDwellSec, dailyAvgDwellSec, hasObs) for a bus line.
type DwellLookupFunc func(lineID, lineLabel string) (float64, float64, bool)

// EvaluateCycleWithAlertsAndML executes c_hat = W * c, incident floor injection,
// BPR impedance, EMT alert fusion, and ML residual delay prediction.
func (e *TrafficEngine) EvaluateCycleWithAlertsAndML(
	readings []SensorReading,
	incidents []IncidentPoint,
	activeAlerts []ParsedTransitAlert,
	mlModel *DelayMLModel,
	prevCarga map[string]float64,
	prevIncident map[string]bool,
	now time.Time,
) CycleResult {
	return e.EvaluateCycleWithAlertsMLAndDwell(readings, incidents, activeAlerts, mlModel, nil, prevCarga, prevIncident, now)
}

// EvaluateCycleWithAlertsMLAndDwell executes the full traffic + alert + dwell + ML cycle.
func (e *TrafficEngine) EvaluateCycleWithAlertsMLAndDwell(
	readings []SensorReading,
	incidents []IncidentPoint,
	activeAlerts []ParsedTransitAlert,
	mlModel *DelayMLModel,
	dwellLookup DwellLookupFunc,
	prevCarga map[string]float64,
	prevIncident map[string]bool,
	now time.Time,
) CycleResult {
	cVec := make([]float64, len(e.Artifact.Sensors))
	hasReading := make([]bool, len(e.Artifact.Sensors))

	for i := range readings {
		if sIdx, ok := e.SensorByIdelem[readings[i].Idelem]; ok {
			readings[i].EdgeID = e.Artifact.Sensors[sIdx].EdgeID
			cVec[sIdx] = float64(readings[i].Carga)
			hasReading[sIdx] = true
		}
	}

	// 1. Sparse matrix-vector multiply c_hat = W * c
	cHat := make([]float64, len(e.Artifact.Edges))
	conf := make([]float64, len(e.Artifact.Edges))
	for eIdx, ws := range e.WeightsByEdge {
		var num, den float64
		for _, w := range ws {
			if hasReading[w.SensorIdx] {
				num += float64(w.Weight) * cVec[w.SensorIdx]
				den += float64(w.Weight)
			}
		}
		if den > 0 {
			cHat[eIdx] = num / den
			conf[eIdx] = math.Min(1.0, 0.55+0.45*den)
			if e.EdgeDirectCount[eIdx] > 0 {
				conf[eIdx] = math.Min(1.0, conf[eIdx]+0.15)
			}
		}
	}

	// 2. Incident injection on affected edges + immediate predecessors
	incidentEdge := make([]bool, len(e.Artifact.Edges))
	if len(incidents) > 0 {
		for eIdx, edge := range e.Artifact.Edges {
			if len(edge.Coords) == 0 {
				continue
			}
			mid := edge.Coords[len(edge.Coords)/2]
			for _, inc := range incidents {
				if haversineM(mid[0], mid[1], inc.Lon, inc.Lat) <= 75.0 {
					incidentEdge[eIdx] = true
					for _, pred := range e.Predecessors[eIdx] {
						incidentEdge[pred] = true
					}
					break
				}
			}
		}
	}

	// Capture previous carga snapshot before updating prevCarga for delta_carga_15m feature
	oldCarga := make(map[string]float64, len(prevCarga))
	for k, v := range prevCarga {
		oldCarga[k] = v
	}

	// 3. BPR impedance & delta emission
	allEdges := make([]EdgeTrafficState, len(e.Artifact.Edges))
	var deltaEdges []EdgeTrafficState
	edgeStateByID := make(map[string]EdgeTrafficState, len(e.Artifact.Edges))

	for eIdx, edge := range e.Artifact.Edges {
		carga := cHat[eIdx]
		if incidentEdge[eIdx] && carga < IncidentCargaFloor {
			carga = IncidentCargaFloor
		}
		if carga < 0 {
			carga = 0
		} else if carga > 100 {
			carga = 100
		}

		gamma := SharedLaneGamma
		if edge.HasBusLane && !incidentEdge[eIdx] {
			gamma = BusLaneGamma
		}
		t0 := edge.T0Sec
		if t0 <= 0 {
			t0 = 10.0
		}
		ratio := carga / 100.0
		tEst := t0 * (1.0 + DefaultBPRAlpha*gamma*math.Pow(ratio, DefaultBPRBeta))

		ns := 0
		switch {
		case carga >= 75:
			ns = 3
		case carga >= 50:
			ns = 2
		case carga >= 25:
			ns = 1
		}

		st := EdgeTrafficState{
			EdgeID:           edge.EdgeID,
			CargaInterpolada: round1(carga),
			NivelServicioEst: ns,
			HasBusLane:       edge.HasBusLane,
			IncidentActive:   incidentEdge[eIdx],
			T0Sec:            round2(t0),
			TEstSec:          round2(tEst),
			Confidence:       round2(conf[eIdx]),
		}
		allEdges[eIdx] = st
		edgeStateByID[edge.EdgeID] = st

		prevC, hadPrev := prevCarga[edge.EdgeID]
		prevInc := prevIncident[edge.EdgeID]
		if !hadPrev || math.Abs(st.CargaInterpolada-prevC) >= DeltaCargaThreshold || st.IncidentActive != prevInc {
			deltaEdges = append(deltaEdges, st)
			prevCarga[edge.EdgeID] = st.CargaInterpolada
			prevIncident[edge.EdgeID] = st.IncidentActive
		}
	}

	// Sort deltas by highest congestion so downstream consumers always see critical deltas first
	sort.Slice(deltaEdges, func(i, j int) bool {
		return deltaEdges[i].CargaInterpolada > deltaEdges[j].CargaInterpolada
	})

	// 4. Bus delay prediction per route/corridor (BPR + EMT Alert Fusion + ML Residual)
	localNow := now
	if loc, err := time.LoadLocation("Europe/Madrid"); err == nil {
		localNow = now.In(loc)
	}
	hourFrac := float64(localNow.Hour()) + float64(localNow.Minute())/60.0
	hourSin := math.Sin(2.0 * math.Pi * hourFrac / 24.0)
	hourCos := math.Cos(2.0 * math.Pi * hourFrac / 24.0)
	isWeekend := 0.0
	if localNow.Weekday() == time.Saturday || localNow.Weekday() == time.Sunday {
		isWeekend = 1.0
	}

	var preds []BusDelayPredictionItem
	for rIdx, r := range e.Artifact.Routes {
		if len(r.EdgeIDs) == 0 || len(r.Stops) < 2 {
			continue
		}
		var sumT0, sumTEst float64
		var sumCarga, maxCarga, sumDeltaCarga float64
		var busLaneCount, incEdgeCount, validEdges int
		var affectedInc bool
		var bottlenecks []string
		cargas := make([]float64, 0, len(r.EdgeIDs))

		for _, eid := range r.EdgeIDs {
			st, ok := edgeStateByID[eid]
			if !ok {
				continue
			}
			validEdges++
			sumT0 += st.T0Sec
			sumTEst += st.TEstSec
			sumCarga += st.CargaInterpolada
			cargas = append(cargas, st.CargaInterpolada)
			if st.CargaInterpolada > maxCarga {
				maxCarga = st.CargaInterpolada
			}
			if oc, had := oldCarga[eid]; had {
				sumDeltaCarga += st.CargaInterpolada - oc
			}
			if st.HasBusLane {
				busLaneCount++
			}
			if st.IncidentActive {
				affectedInc = true
				incEdgeCount++
			}
			if st.CargaInterpolada >= 55.0 && len(bottlenecks) < 5 {
				bottlenecks = append(bottlenecks, eid)
			}
		}

		bprDelaySec := int(math.Round(sumTEst - sumT0))
		if bprDelaySec < 0 {
			bprDelaySec = 0
		}

		var meanCarga, meanDeltaCarga, incPct float64
		if validEdges > 0 {
			meanCarga = sumCarga / float64(validEdges)
			meanDeltaCarga = sumDeltaCarga / float64(validEdges)
			incPct = float64(incEdgeCount) / float64(validEdges)
		}
		p90Carga := percentile90(cargas)

		// Ring carga (parallel/nearby edges within ~400m to capture detour spillover)
		var ringCarga float64
		if rIdx < len(e.RouteRingEdges) && len(e.RouteRingEdges[rIdx]) > 0 {
			var rSum float64
			for _, reIdx := range e.RouteRingEdges[rIdx] {
				rSum += allEdges[reIdx].CargaInterpolada
			}
			ringCarga = rSum / float64(len(e.RouteRingEdges[rIdx]))
		} else {
			ringCarga = meanCarga
		}

		covPct := round2(float64(busLaneCount) / float64(len(r.EdgeIDs)))
		alertMatch := MatchRouteAlerts(r, activeAlerts, now)

		var hasAlertF, activeAlertF float64
		if alertMatch.HasAlert {
			hasAlertF = 1.0
		}
		if alertMatch.AlertActiveNow {
			activeAlertF = 1.0
		}
		linesNorm := math.Min(1.0, float64(alertMatch.AffectedLinesCount)/30.0)
		routeDwell, dailyDwell := DefaultDwellSec, DefaultDwellSec
		if dwellLookup != nil {
			rd, dd, _ := dwellLookup(r.LineID, r.LineLabel)
			routeDwell = sanitizeDwellSec(rd)
			dailyDwell = sanitizeDwellSec(dd)
		}

		feats := DelayMLFeatures{
			BPRDelaySec:        float64(bprDelaySec),
			RouteT0Sec:         round2(sumT0),
			MeanCarga:          round1(meanCarga),
			P90Carga:           round1(p90Carga),
			MaxCarga:           round1(maxCarga),
			RingCarga:          round1(ringCarga),
			DeltaCarga15m:      round2(meanDeltaCarga),
			BusLaneCoverage:    covPct,
			InformoIncidentPct: round2(incPct),
			HasEMTAlert:        hasAlertF,
			EMTAlertImpact:     round2(alertMatch.AlertImpactScore),
			EMTAlertActiveNow:  activeAlertF,
			EMTAlertLinesNorm:  round2(linesNorm),
			EMTAlertStopMatch:  alertMatch.MatchedStopPct,
			HourSin:            round2(hourSin),
			HourCos:            round2(hourCos),
			IsWeekend:          isWeekend,
			RouteAvgDwellSec:   routeDwell,
			DailyAvgDwellSec:   dailyDwell,
		}
		mlOut := PredictDelay(mlModel, feats, alertMatch)

		lastStop := r.Stops[len(r.Stops)-1]
		schedETA := lastStop.ScheduledSec
		if schedETA <= 0 {
			schedETA = int(math.Round(sumT0)) + len(r.Stops)*15
		}
		dir := "outbound"
		if r.DirectionID == 1 {
			dir = "inbound"
		}
		curEdge := r.EdgeIDs[0]

		preds = append(preds, BusDelayPredictionItem{
			LineID:                r.LineID,
			LineLabel:             r.LineLabel,
			Direction:             dir,
			BusID:                 fmt.Sprintf("EMT-CORRIDOR-%s-%d", r.LineLabel, r.DirectionID),
			CurrentEdgeID:         curEdge,
			TargetStopID:          lastStop.StopID,
			TargetStopName:        lastStop.StopName,
			ScheduledETASec:       schedETA,
			PredictedETASec:       schedETA + mlOut.PredictedDelaySec,
			PredictedDelaySec:     mlOut.PredictedDelaySec,
			BPRDelaySec:           bprDelaySec,
			PredictedDelayP90Sec:  mlOut.PredictedDelayP90Sec,
			MLConfidence:          mlOut.Confidence,
			MLModelVersion:        mlOut.ModelVersion,
			AlertCategory:         alertMatch.BestCategory,
			AlertActiveNow:        alertMatch.AlertActiveNow,
			MatchedStreets:        alertMatch.MatchedStreets,
			PredictionExplanation: mlOut.Explanation,
			BottleneckEdges:       bottlenecks,
			AffectedByIncident:    affectedInc || (alertMatch.HasAlert && alertMatch.AlertActiveNow),
			BusLaneCoveragePct:    covPct,
			Features:              feats,
		})
	}

	sort.Slice(preds, func(i, j int) bool {
		return preds[i].PredictedDelaySec > preds[j].PredictedDelaySec
	})

	return CycleResult{
		NormalizedSensors: readings,
		AllEdges:          allEdges,
		DeltaEdges:        deltaEdges,
		Predictions:       preds,
	}
}
