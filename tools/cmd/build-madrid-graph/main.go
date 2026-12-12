package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"madridbus-tools/pkg/trafficgraph"
)

const defaultPMXMLURL = "https://informo.madrid.es/informo/tmadrid/pm.xml"

func main() {
	gtfsPath := flag.String("gtfs-catalog", "data/artifacts/gtfs_catalog.json", "Path to EMT gtfs_catalog.json")
	osmXMLPath := flag.String("osm-xml", "", "Optional path to Madrid OSM XML extract")
	fetchOSM := flag.Bool("fetch-osm", false, "Fetch Madrid arterial road network from Overpass API")
	sensorsXMLPath := flag.String("sensors-xml", "", "Optional path to Informo pm.xml for sensor coordinates")
	sensorsCSVPath := flag.String("sensors-csv", "", "Optional path to 202468-0-intensidad-trafico CSV")
	fetchSensors := flag.Bool("fetch-sensors", true, "Fetch live pm.xml from informo.madrid.es when no local sensor file is given")
	outGraphPath := flag.String("out-graph", "data/artifacts/traffic/madrid_traffic_graph.json", "Output traffic graph + sparse matrix W JSON")
	outGeoJSONPath := flag.String("out-geojson", "data/artifacts/traffic/madrid_bus_corridors.geojson", "Output static GeoJSON of bus corridors")
	radiusM := flag.Float64("radius-m", 700.0, "Network-IDW bounded graph radius in meters (500-800)")
	flag.Parse()

	log.Printf("[build_madrid_graph] Loading GTFS catalog from %s...", *gtfsPath)
	gtfsRaw, err := os.ReadFile(*gtfsPath)
	if err != nil {
		log.Fatalf("read gtfs catalog: %v", err)
	}
	var catalog trafficgraph.GTFSCatalogSubset
	if err := json.Unmarshal(gtfsRaw, &catalog); err != nil {
		log.Fatalf("parse gtfs catalog: %v", err)
	}
	log.Printf("[build_madrid_graph] Loaded %d routes, %d stops, %d shapes, %d trips",
		len(catalog.Routes), len(catalog.Stops), len(catalog.Shapes), len(catalog.Trips))

	var net *trafficgraph.OSMNetwork
	switch {
	case *osmXMLPath != "":
		f, err := os.Open(*osmXMLPath)
		if err != nil {
			log.Fatalf("open osm xml: %v", err)
		}
		defer f.Close()
		net, err = trafficgraph.ParseOSMXML(f)
		if err != nil {
			log.Fatalf("parse osm xml: %v", err)
		}
	case *fetchOSM:
		log.Printf("[build_madrid_graph] Fetching Madrid OSM road network from Overpass API...")
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		rawOSM, err := trafficgraph.FetchOverpassOSM(ctx, [4]float64{40.31, -3.84, 40.55, -3.53})
		if err != nil {
			log.Printf("[build_madrid_graph] Overpass fetch failed (%v); falling back to GTFS corridor graph", err)
			net = trafficgraph.BuildFromGTFSFallback(&catalog)
		} else {
			net, err = trafficgraph.ParseOSMXML(bytes.NewReader(rawOSM))
			if err != nil || len(net.Edges) == 0 {
				log.Printf("[build_madrid_graph] Overpass parse empty/error (%v); falling back to GTFS corridor graph", err)
				net = trafficgraph.BuildFromGTFSFallback(&catalog)
			}
		}
	default:
		net = trafficgraph.BuildFromGTFSFallback(&catalog)
	}
	log.Printf("[build_madrid_graph] Directed graph ready (%s): %d edges", net.Source, len(net.Edges))

	var rawSensors []trafficgraph.RawSensorMeta
	switch {
	case *sensorsCSVPath != "":
		f, err := os.Open(*sensorsCSVPath)
		if err != nil {
			log.Fatalf("open sensors csv: %v", err)
		}
		defer f.Close()
		rawSensors, err = trafficgraph.ParseSensorsCSV(f)
		if err != nil {
			log.Fatalf("parse sensors csv: %v", err)
		}
	case *sensorsXMLPath != "":
		f, err := os.Open(*sensorsXMLPath)
		if err != nil {
			log.Fatalf("open sensors xml: %v", err)
		}
		defer f.Close()
		rawSensors, err = trafficgraph.ParseSensorsPMXML(f)
		if err != nil {
			log.Fatalf("parse sensors xml: %v", err)
		}
	case *fetchSensors:
		log.Printf("[build_madrid_graph] Fetching sensor inventory from %s...", defaultPMXMLURL)
		client := &http.Client{Timeout: 20 * time.Second}
		resp, err := client.Get(defaultPMXMLURL)
		if err != nil {
			log.Printf("[build_madrid_graph] Warning: sensor fetch failed (%v); continuing with 0 sensors", err)
		} else {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			rawSensors, err = trafficgraph.ParseSensorsPMXML(bytes.NewReader(body))
			if err != nil {
				log.Printf("[build_madrid_graph] Warning: sensor parse failed (%v)", err)
			}
		}
	}
	log.Printf("[build_madrid_graph] Normalized sensors: %d", len(rawSensors))

	snapped, snapStats := trafficgraph.SnapSensorsToGraphWithStats(net, rawSensors, 80.0)
	log.Printf("[build_madrid_graph] Snapped sensors: snapped_sensors=%d rejected_angle_mismatch=%d ambiguous_candidates=%d",
		snapStats.SnappedSensors, snapStats.RejectedAngleMismatch, snapStats.AmbiguousCandidates)

	routes := trafficgraph.MapMatchRoutes(net, &catalog)
	log.Printf("[build_madrid_graph] Map-matched bus routes: %d", len(routes))

	routeEdgeSet := make(map[string]bool)
	for _, r := range routes {
		for _, eid := range r.EdgeIDs {
			routeEdgeSet[eid] = true
		}
	}

	// Keep only route-relevant edges + sensor-snapped edges so plugin RAM footprint stays compact
	keepSet := make(map[string]bool, len(routeEdgeSet)+len(snapped))
	for eid := range routeEdgeSet {
		keepSet[eid] = true
	}
	for _, s := range snapped {
		keepSet[s.EdgeID] = true
	}

	weights := trafficgraph.ComputeNetworkIDW(net, routeEdgeSet, snapped, *radiusM, 2.0, 10.0, 1.5, 0.7)
	log.Printf("[build_madrid_graph] Pre-computed sparse Network-IDW matrix W: %d non-zero entries", len(weights))

	// Compact edge list & remap weight edge indices so artifact is lean
	compactEdges := make([]trafficgraph.DirectedEdge, 0, len(keepSet))
	oldToNew := make(map[int]int, len(keepSet))
	for oldIdx, e := range net.Edges {
		if keepSet[e.EdgeID] {
			oldToNew[oldIdx] = len(compactEdges)
			compactEdges = append(compactEdges, e)
		}
	}
	compactWeights := make([]trafficgraph.SparseWeight, 0, len(weights))
	for _, w := range weights {
		if newIdx, ok := oldToNew[w.EdgeIdx]; ok {
			compactWeights = append(compactWeights, trafficgraph.SparseWeight{
				EdgeIdx:   newIdx,
				SensorIdx: w.SensorIdx,
				Weight:    w.Weight,
			})
		}
	}

	artifact := trafficgraph.TrafficGraphArtifact{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Source:      fmt.Sprintf("%s+gtfs_catalog", net.Source),
		Edges:       compactEdges,
		Sensors:     snapped,
		Routes:      routes,
		Weights:     compactWeights,
	}

	if err := os.MkdirAll(filepath.Dir(*outGraphPath), 0o755); err != nil {
		log.Fatalf("mkdir out-graph: %v", err)
	}
	artJSON, err := json.Marshal(artifact)
	if err != nil {
		log.Fatalf("marshal artifact: %v", err)
	}
	if err := os.WriteFile(*outGraphPath, artJSON, 0o644); err != nil {
		log.Fatalf("write artifact: %v", err)
	}
	log.Printf("[build_madrid_graph] Wrote %s (%d bytes, %d edges, %d sensors, %d routes, %d W entries)",
		*outGraphPath, len(artJSON), len(compactEdges), len(snapped), len(routes), len(compactWeights))

	if err := trafficgraph.ExportGeoJSON(net, routes, *outGeoJSONPath); err != nil {
		log.Fatalf("export geojson: %v", err)
	}
	log.Printf("[build_madrid_graph] Wrote static GeoJSON %s", *outGeoJSONPath)
}
