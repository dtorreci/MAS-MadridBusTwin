package trafficgraph

import (
	"math"
	"strings"
	"testing"
)

func TestEPSG25830ToWGS84AndCommaFloat(t *testing.T) {
	x, err := ParseCommaFloat("436004,103195086")
	if err != nil {
		t.Fatalf("ParseCommaFloat x: %v", err)
	}
	y, err := ParseCommaFloat("4472588,47356732")
	if err != nil {
		t.Fatalf("ParseCommaFloat y: %v", err)
	}
	lon, lat := EPSG25830ToWGS84(x, y)
	if math.Abs(lat-40.402) > 0.02 || math.Abs(lon-(-3.754)) > 0.02 {
		t.Fatalf("unexpected Madrid coords: lon=%.6f lat=%.6f", lon, lat)
	}
}

func TestParseOSMXMLAndNetworkIDW(t *testing.T) {
	osmSample := `<?xml version="1.0" encoding="UTF-8"?>
<osm version="0.6">
  <node id="1" lat="40.4167" lon="-3.7038"/>
  <node id="2" lat="40.4177" lon="-3.7038"/>
  <node id="3" lat="40.4187" lon="-3.7038"/>
  <way id="100">
    <nd ref="1"/><nd ref="2"/>
    <tag k="highway" v="primary"/>
    <tag k="oneway" v="yes"/>
    <tag k="maxspeed" v="50"/>
    <tag k="lanes:bus" v="1"/>
    <tag k="name" v="Paseo Test 1"/>
  </way>
  <way id="101">
    <nd ref="2"/><nd ref="3"/>
    <tag k="highway" v="primary"/>
    <tag k="oneway" v="yes"/>
    <tag k="maxspeed" v="50"/>
    <tag k="name" v="Paseo Test 2"/>
  </way>
</osm>`

	net, err := ParseOSMXML(strings.NewReader(osmSample))
	if err != nil {
		t.Fatalf("ParseOSMXML: %v", err)
	}
	if len(net.Edges) != 2 {
		t.Fatalf("expected 2 directed edges, got %d", len(net.Edges))
	}
	if !net.Edges[0].HasBusLane || net.Edges[1].HasBusLane {
		t.Fatalf("unexpected bus lane flags: %v, %v", net.Edges[0].HasBusLane, net.Edges[1].HasBusLane)
	}

	pmXML := "\xef\xbb\xbf" + `<pms><fecha_hora>12/12/2026 12:30:02</fecha_hora>
  <pm>
    <idelem>9001</idelem>
    <st_x>440282,0</st_x>
    <st_y>4474350,0</st_y>
    <intensidadSat>2000</intensidadSat>
  </pm>
</pms>`
	rawSensors, err := ParseSensorsPMXML(strings.NewReader(pmXML))
	if err != nil {
		t.Fatalf("ParseSensorsPMXML: %v", err)
	}
	if len(rawSensors) != 1 || rawSensors[0].Idelem != "9001" {
		t.Fatalf("unexpected parsed sensors: %+v", rawSensors)
	}

	// Place sensor directly near way 101 midpoint
	rawSensors[0].Lat = 40.4182
	rawSensors[0].Lon = -3.7038
	snapped := SnapSensorsToGraph(net, rawSensors, 80.0)
	if len(snapped) != 1 || snapped[0].EdgeID != "osm_way_101_fwd" {
		t.Fatalf("expected sensor snapped to osm_way_101_fwd, got %+v", snapped)
	}

	weights := ComputeNetworkIDW(net, nil, snapped, 700.0, 2.0, 10.0, 1.5, 0.7)
	if len(weights) != 2 {
		t.Fatalf("expected 2 sparse weight entries (edge 0 downstream->edge 1, and edge 1 direct), got %d", len(weights))
	}
	for _, w := range weights {
		if math.Abs(float64(w.Weight)-1.0) > 1e-4 {
			t.Fatalf("expected normalized single-sensor weight 1.0, got %v", w.Weight)
		}
	}
}

func TestSnapParallelDualCarriageway(t *testing.T) {
	// Two parallel one-way primary edges separated by ~12m (~0.00014 deg lon at lat 40.42)
	// Edge 1: South->North (bearing ~0 deg), Edge 2: North->South (bearing ~180 deg)
	osmSample := `<?xml version="1.0" encoding="UTF-8"?>
<osm version="0.6">
  <node id="1" lat="40.4200" lon="-3.69000"/>
  <node id="2" lat="40.4220" lon="-3.69000"/>
  <node id="3" lat="40.4220" lon="-3.69014"/>
  <node id="4" lat="40.4200" lon="-3.69014"/>
  <way id="201">
    <nd ref="1"/><nd ref="2"/>
    <tag k="highway" v="primary"/>
    <tag k="oneway" v="yes"/>
    <tag k="name" v="Castellana Norte"/>
  </way>
  <way id="202">
    <nd ref="3"/><nd ref="4"/>
    <tag k="highway" v="primary"/>
    <tag k="oneway" v="yes"/>
    <tag k="name" v="Castellana Sur"/>
  </way>
</osm>`
	net, err := ParseOSMXML(strings.NewReader(osmSample))
	if err != nil {
		t.Fatalf("ParseOSMXML: %v", err)
	}
	// Place sensor equidistant (~6m) between both carriageways, with northbound bearing (S-N)
	sensors := []RawSensorMeta{
		{Idelem: "NB1", Lat: 40.4210, Lon: -3.69007, Description: "CASTELLANA S-N", HasExpectedBearing: true, ExpectedBearingDeg: 0.0},
	}
	snapped, stats := SnapSensorsToGraphWithStats(net, sensors, 80.0)
	if len(snapped) != 1 || snapped[0].EdgeID != "osm_way_201_fwd" {
		t.Fatalf("expected NB1 snapped to osm_way_201_fwd, got %+v", snapped)
	}
	if stats.RejectedAngleMismatch != 1 || stats.AmbiguousCandidates != 1 {
		t.Fatalf("expected RejectedAngleMismatch=1, AmbiguousCandidates=1, got %+v", stats)
	}

	weights := ComputeNetworkIDW(net, nil, snapped, 700.0, 2.0, 10.0, 1.5, 0.7)
	for _, w := range weights {
		if net.Edges[w.EdgeIdx].EdgeID == "osm_way_202_fwd" && w.Weight > 0 {
			t.Fatalf("expected zero weight on opposite carriageway osm_way_202_fwd, got %v", w.Weight)
		}
	}
}

func TestSnapTrunkOverAdjacentServiceRoad(t *testing.T) {
	osmSample := `<?xml version="1.0" encoding="UTF-8"?>
<osm version="0.6">
  <node id="1" lat="40.4300" lon="-3.69000"/>
  <node id="2" lat="40.4320" lon="-3.69000"/>
  <node id="3" lat="40.4300" lon="-3.69015"/>
  <node id="4" lat="40.4320" lon="-3.69015"/>
  <way id="301">
    <nd ref="1"/><nd ref="2"/>
    <tag k="highway" v="trunk"/>
    <tag k="oneway" v="yes"/>
    <tag k="name" v="Castellana Tronco"/>
  </way>
  <way id="302">
    <nd ref="3"/><nd ref="4"/>
    <tag k="highway" v="service"/>
    <tag k="oneway" v="yes"/>
    <tag k="name" v="Castellana Lateral"/>
  </way>
</osm>`
	net, err := ParseOSMXML(strings.NewReader(osmSample))
	if err != nil {
		t.Fatalf("ParseOSMXML: %v", err)
	}
	// Sensor is closer to service road (~4m) than trunk (~9m), but trunk priority must win
	sensors := []RawSensorMeta{
		{Idelem: "TRK1", Lat: 40.4310, Lon: -3.69010, HasExpectedBearing: true, ExpectedBearingDeg: 0.0},
	}
	snapped, stats := SnapSensorsToGraphWithStats(net, sensors, 80.0)
	if len(snapped) != 1 || snapped[0].EdgeID != "osm_way_301_fwd" {
		t.Fatalf("expected TRK1 snapped to trunk osm_way_301_fwd, got %+v", snapped)
	}
	if stats.AmbiguousCandidates != 1 {
		t.Fatalf("expected AmbiguousCandidates=1, got %+v", stats)
	}
}

func TestNetworkIDWDownstreamVsUpstreamAsymmetry(t *testing.T) {
	// 3 sequential edges e1 -> e2 -> e3 (~200m each, well within 700m radius)
	osmSample := `<?xml version="1.0" encoding="UTF-8"?>
<osm version="0.6">
  <node id="1" lat="40.4000" lon="-3.7000"/>
  <node id="2" lat="40.4018" lon="-3.7000"/>
  <node id="3" lat="40.4036" lon="-3.7000"/>
  <node id="4" lat="40.4054" lon="-3.7000"/>
  <way id="401"><nd ref="1"/><nd ref="2"/><tag k="highway" v="primary"/><tag k="oneway" v="yes"/></way>
  <way id="402"><nd ref="2"/><nd ref="3"/><tag k="highway" v="primary"/><tag k="oneway" v="yes"/></way>
  <way id="403"><nd ref="3"/><nd ref="4"/><tag k="highway" v="primary"/><tag k="oneway" v="yes"/></way>
</osm>`
	net, err := ParseOSMXML(strings.NewReader(osmSample))
	if err != nil {
		t.Fatalf("ParseOSMXML: %v", err)
	}
	sensors := []RawSensorMeta{
		{Idelem: "UP_S1", Lat: 40.4009, Lon: -3.7000},   // on e1 (upstream of e2)
		{Idelem: "DOWN_S3", Lat: 40.4045, Lon: -3.7000}, // on e3 (downstream of e2)
	}
	snapped := SnapSensorsToGraph(net, sensors, 80.0)
	if len(snapped) != 2 {
		t.Fatalf("expected 2 snapped sensors, got %d", len(snapped))
	}
	weights := ComputeNetworkIDW(net, nil, snapped, 700.0, 2.0, 10.0, 1.5, 0.7)

	// Find sensor indices (snapped is sorted by Idelem: 0=DOWN_S3, 1=UP_S1)
	downIdx, upIdx := -1, -1
	for i, s := range snapped {
		if s.Idelem == "DOWN_S3" {
			downIdx = i
		} else if s.Idelem == "UP_S1" {
			upIdx = i
		}
	}
	e2Idx := -1
	for i, e := range net.Edges {
		if e.EdgeID == "osm_way_402_fwd" {
			e2Idx = i
		}
	}
	var wDown, wUp float32
	for _, w := range weights {
		if w.EdgeIdx == e2Idx {
			if w.SensorIdx == downIdx {
				wDown = w.Weight
			} else if w.SensorIdx == upIdx {
				wUp = w.Weight
			}
		}
	}
	if wDown <= wUp || wUp <= 0 {
		t.Fatalf("expected downstream weight (%v) > upstream weight (%v) > 0 on e2", wDown, wUp)
	}
}
