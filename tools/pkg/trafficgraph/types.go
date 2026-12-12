package trafficgraph

import (
	"math"
	"strconv"
	"strings"
)

// DirectedEdge represents one directed OSM road segment (oneway or one direction of a 2-way street).
type DirectedEdge struct {
	EdgeID      string       `json:"edge_id"`
	WayID       int64        `json:"way_id,omitempty"`
	FromNode    int64        `json:"from_node"`
	ToNode      int64        `json:"to_node"`
	Coords      [][2]float64 `json:"coords"` // [lon, lat] WGS84
	LengthM     float64      `json:"length_m"`
	MaxSpeedKMH float64      `json:"maxspeed_kmh"`
	T0Sec       float64      `json:"t0_sec"`
	Highway     string       `json:"highway"`
	HasBusLane  bool         `json:"has_bus_lane"`
	Name        string       `json:"name,omitempty"`
	BearingDeg  float64      `json:"bearing_deg"`
}

// SnappedSensor links a Madrid Informo sensor (idelem) to a directed OSM edge.
type SnappedSensor struct {
	Idelem       string  `json:"idelem"`
	EdgeID       string  `json:"edge_id"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
	IntensitySat int     `json:"intensidad_sat,omitempty"`
	DistM        float64 `json:"dist_m"`
}

// RouteStopRef binds a GTFS stop to a specific directed edge and cumulative route distance.
type RouteStopRef struct {
	StopID       string  `json:"stop_id"`
	StopName     string  `json:"stop_name"`
	EdgeID       string  `json:"edge_id"`
	CumDistM     float64 `json:"cum_dist_m"`
	ScheduledSec int     `json:"scheduled_sec"`
	Lat          float64 `json:"lat"`
	Lon          float64 `json:"lon"`
}

// RouteSequence is a map-matched EMT bus route (line + direction) as an ordered sequence of directed edges.
type RouteSequence struct {
	LineID      string         `json:"line_id"`
	LineLabel   string         `json:"line_label"`
	DirectionID int            `json:"direction_id"`
	ShapeID     string         `json:"shape_id,omitempty"`
	EdgeIDs     []string       `json:"edge_ids"`
	Stops       []RouteStopRef `json:"stops"`
}

// SparseWeight is one non-zero entry in the Network-IDW sparse matrix W (c_hat = W * c).
type SparseWeight struct {
	EdgeIdx   int     `json:"e"`
	SensorIdx int     `json:"s"`
	Weight    float32 `json:"w"`
}

// TrafficGraphArtifact is the serialized offline graph + route map-matching + sparse Network-IDW matrix W.
type TrafficGraphArtifact struct {
	GeneratedAt string          `json:"generated_at"`
	Source      string          `json:"source"`
	Edges       []DirectedEdge  `json:"edges"`
	Sensors     []SnappedSensor `json:"sensors"`
	Routes      []RouteSequence `json:"routes"`
	Weights     []SparseWeight  `json:"weights"`
}

// RawSensorMeta holds normalized sensor metadata before snapping.
type RawSensorMeta struct {
	Idelem             string
	Lat                float64
	Lon                float64
	IntensitySat       int
	Description        string
	ExpectedBearingDeg float64
	HasExpectedBearing bool
}

// SnapStats summarizes directional sensor-to-edge snapping quality.
type SnapStats struct {
	SnappedSensors        int `json:"snapped_sensors"`
	RejectedAngleMismatch int `json:"rejected_angle_mismatch"`
	AmbiguousCandidates   int `json:"ambiguous_candidates"`
}

// ParseCommaFloat parses a numeric string that may use a Spanish decimal comma (e.g. "436004,103").
func ParseCommaFloat(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", ".")
	return strconv.ParseFloat(s, 64)
}

// EPSG25830ToWGS84 converts ETRS89 / UTM Zone 30N (EPSG:25830) planar coordinates
// in meters to WGS84 (longitude, latitude) in decimal degrees.
func EPSG25830ToWGS84(easting, northing float64) (lon, lat float64) {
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

// HaversineM computes great-circle distance in meters between two WGS84 points.
func HaversineM(lon1, lat1, lon2, lat2 float64) float64 {
	const R = 6371000.0
	p1 := lat1 * math.Pi / 180.0
	p2 := lat2 * math.Pi / 180.0
	dp := (lat2 - lat1) * math.Pi / 180.0
	dl := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dp/2)*math.Sin(dp/2) + math.Cos(p1)*math.Cos(p2)*math.Sin(dl/2)*math.Sin(dl/2)
	return 2 * R * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

// BearingDeg computes initial compass bearing in degrees [0, 360) from point 1 to point 2.
func BearingDeg(lon1, lat1, lon2, lat2 float64) float64 {
	p1 := lat1 * math.Pi / 180.0
	p2 := lat2 * math.Pi / 180.0
	dl := (lon2 - lon1) * math.Pi / 180.0
	y := math.Sin(dl) * math.Cos(p2)
	x := math.Cos(p1)*math.Sin(p2) - math.Sin(p1)*math.Cos(p2)*math.Cos(dl)
	b := math.Atan2(y, x) * 180.0 / math.Pi
	if b < 0 {
		b += 360.0
	}
	return b
}

// PointToSegmentDistM approximates minimum distance in meters from point (lon, lat) to segment (lon1, lat1)-(lon2, lat2).
func PointToSegmentDistM(lon, lat, lon1, lat1, lon2, lat2 float64) float64 {
	// Local equirectangular projection around lat
	cosLat := math.Cos(lat * math.Pi / 180.0)
	const mPerDegLat = 111320.0
	mPerDegLon := mPerDegLat * cosLat

	px, py := lon*mPerDegLon, lat*mPerDegLat
	ax, ay := lon1*mPerDegLon, lat1*mPerDegLat
	bx, by := lon2*mPerDegLon, lat2*mPerDegLat

	dx, dy := bx-ax, by-ay
	len2 := dx*dx + dy*dy
	if len2 < 1e-6 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / len2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	cx, cy := ax+t*dx, ay+t*dy
	return math.Hypot(px-cx, py-cy)
}

func Round6(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}
