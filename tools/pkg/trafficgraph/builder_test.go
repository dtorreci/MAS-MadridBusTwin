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
