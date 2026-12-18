package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"madridbus-tools/pkg/twinstate"
)

func BuildLatestVehiclesSQL() string {
	return `WITH ranked_vehicles AS (
  SELECT
    "$when" AS updated_at,
    "$producer" AS producer,
    COALESCE(json_extract(raw_json, '$.fields.vehicle_id'), "$producer") AS vehicle_id,
    COALESCE(json_extract(raw_json, '$.fields.line_id'), '') AS line_id,
    COALESCE(json_extract(raw_json, '$.fields.line_label'), '') AS line_label,
    COALESCE(json_extract(raw_json, '$.fields.direction'), '0') AS direction,
    COALESCE(json_extract(raw_json, '$.fields.headsign'), '') AS headsign,
    COALESCE(CAST(json_extract(raw_json, '$.fields.latitude') AS REAL), 0.0) AS latitude,
    COALESCE(CAST(json_extract(raw_json, '$.fields.longitude') AS REAL), 0.0) AS longitude,
    COALESCE(CAST(json_extract(raw_json, '$.fields.bearing_deg') AS REAL), 0.0) AS bearing_deg,
    COALESCE(CAST(json_extract(raw_json, '$.fields.speed_kmh') AS REAL), 0.0) AS speed_kmh,
    COALESCE(json_extract(raw_json, '$.fields.dwell_state'), 'MOVING') AS dwell_state,
    COALESCE(json_extract(raw_json, '$.fields.current_stop_id'), '') AS current_stop_id,
    COALESCE(json_extract(raw_json, '$.fields.current_stop_name'), '') AS current_stop_name,
    COALESCE(json_extract(raw_json, '$.fields.next_stop_id'), '') AS next_stop_id,
    COALESCE(json_extract(raw_json, '$.fields.next_stop_name'), '') AS next_stop_name,
    COALESCE(CAST(json_extract(raw_json, '$.fields.eta_next_stop_sec') AS INTEGER), 0) AS eta_next_stop_sec,
    COALESCE(json_extract(raw_json, '$.fields.telemetry_source'), 'GTFS_SCHEDULE_TWIN') AS telemetry_source,
    ROW_NUMBER() OVER (
      PARTITION BY COALESCE(json_extract(raw_json, '$.fields.vehicle_id'), "$producer")
      ORDER BY "$when" DESC, "$when" DESC
    ) AS rn
  FROM v_messages
  WHERE "$type" = 'BusVehicleTwin'
    AND "$when" >= strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '-10 minutes')
)
SELECT updated_at, producer, vehicle_id, line_id, line_label, direction, headsign,
  latitude, longitude, bearing_deg, speed_kmh, dwell_state,
  current_stop_id, current_stop_name, next_stop_id, next_stop_name,
  eta_next_stop_sec, telemetry_source
FROM ranked_vehicles
WHERE rn = 1
ORDER BY datetime(updated_at) DESC
LIMIT 300`
}

func BuildLatestArrivalsSQL() string {
	return `WITH ranked_arrivals AS (
  SELECT
    "$when" AS updated_at,
    "$producer" AS producer,
    COALESCE(json_extract(raw_json, '$.fields.stop_id'), '') AS stop_id,
    COALESCE(json_extract(raw_json, '$.fields.stop_name'), '') AS stop_name,
    COALESCE(json_extract(raw_json, '$.fields.line_id'), '') AS line_id,
    COALESCE(json_extract(raw_json, '$.fields.line_label'), '') AS line_label,
    COALESCE(json_extract(raw_json, '$.fields.destination'), '') AS destination,
    COALESCE(CAST(json_extract(raw_json, '$.fields.estimate_arrive_sec') AS INTEGER), 0) AS estimate_arrive_sec,
    COALESCE(CAST(json_extract(raw_json, '$.fields.distance_bus_m') AS INTEGER), 0) AS distance_bus_m,
    COALESCE(json_extract(raw_json, '$.fields.vehicle_id'), '') AS vehicle_id,
    COALESCE(json_extract(raw_json, '$.fields.telemetry_source'), 'GTFS_SCHEDULE_TWIN') AS telemetry_source,
    ROW_NUMBER() OVER (
      PARTITION BY COALESCE(json_extract(raw_json, '$.fields.stop_id'), '') || ':' || COALESCE(json_extract(raw_json, '$.fields.line_id'), '')
      ORDER BY "$when" DESC, "$when" DESC
    ) AS rn
  FROM v_messages
  WHERE "$type" = 'BusStopArrival'
    AND "$when" >= strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '-10 minutes')
)
SELECT updated_at, producer, stop_id, stop_name, line_id, line_label, destination,
  estimate_arrive_sec, distance_bus_m, vehicle_id, telemetry_source
FROM ranked_arrivals
WHERE rn = 1
ORDER BY datetime(updated_at) DESC
LIMIT 300`
}

func BuildLatestAlertsSQL() string {
	return `SELECT
  "$when" AS created_at,
  COALESCE(json_extract(raw_json, '$.fields.alert_id'), '') AS alert_id,
  COALESCE(json_extract(raw_json, '$.fields.line_id'), '') AS line_id,
  COALESCE(json_extract(raw_json, '$.fields.stop_id'), '') AS stop_id,
  COALESCE(json_extract(raw_json, '$.fields.severity'), 'INFO') AS severity,
  COALESCE(json_extract(raw_json, '$.fields.alert_type'), 'SERVICE_ALERT') AS alert_type,
  COALESCE(json_extract(raw_json, '$.fields.title'), '') AS title,
  COALESCE(json_extract(raw_json, '$.fields.description'), '') AS description,
  COALESCE(CAST(json_extract(raw_json, '$.fields.notify_whatsapp') AS INTEGER), 0) AS notify_whatsapp
FROM v_messages
WHERE "$type" = 'TransitAlertEvent'
ORDER BY "$when" DESC
LIMIT 50`
}

func BuildLatestBatchRunsSQL() string {
	return `SELECT
  "$when" AS completed_at,
  COALESCE(json_extract(raw_json, '$.fields.run_id'), '') AS run_id,
  COALESCE(json_extract(raw_json, '$.fields.status'), '') AS status,
  COALESCE(CAST(json_extract(raw_json, '$.fields.buildings_count') AS INTEGER), 0) AS buildings_count,
  COALESCE(CAST(json_extract(raw_json, '$.fields.building_tiles_count') AS INTEGER), 0) AS building_tiles_count,
  COALESCE(CAST(json_extract(raw_json, '$.fields.gtfs_lines_count') AS INTEGER), 0) AS gtfs_lines_count,
  COALESCE(CAST(json_extract(raw_json, '$.fields.gtfs_stops_count') AS INTEGER), 0) AS gtfs_stops_count,
  COALESCE(CAST(json_extract(raw_json, '$.fields.gtfs_shapes_count') AS INTEGER), 0) AS gtfs_shapes_count,
  COALESCE(json_extract(raw_json, '$.fields.artifacts_dir'), '') AS artifacts_dir,
  COALESCE(json_extract(raw_json, '$.fields.catastro_source'), '') AS catastro_source,
  COALESCE(json_extract(raw_json, '$.fields.gtfs_source'), '') AS gtfs_source,
  COALESCE(json_extract(raw_json, '$.fields.error_detail'), '') AS error_detail
FROM v_messages
WHERE "$type" = 'BatchIngestionRun'
ORDER BY "$when" DESC
LIMIT 20`
}

func BuildLatestWhatsAppAuditsSQL() string {
	return `SELECT
  "$when" AS timestamp,
  COALESCE(json_extract(raw_json, '$.fields.status'), '') AS status,
  COALESCE(json_extract(raw_json, '$.fields.recipient'), '') AS recipient,
  COALESCE(json_extract(raw_json, '$.fields.phone_number'), '') AS phone_number,
  COALESCE(json_extract(raw_json, '$.fields.language'), '') AS language,
  COALESCE(json_extract(raw_json, '$.fields.message_id'), '') AS message_id,
  COALESCE(json_extract(raw_json, '$.fields.epc_hex'), '') AS epc_hex,
  COALESCE(json_extract(raw_json, '$.fields.error_message'), '') AS error_message
FROM v_messages
WHERE "$type" = 'SendWhatsAppResult'
  AND (
    json_extract(raw_json, '$.fields.phone_number') = '[Phone-here]'
    OR json_extract(raw_json, '$.fields.epc_hex') LIKE '%:%:%'
  )
ORDER BY "$when" DESC
LIMIT 30`
}

func sanitizeSQLIdentifier(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == ':' || r == '.' {
			b.WriteRune(r)
		}
		if b.Len() >= 80 {
			break
		}
	}
	return b.String()
}

func BuildVehicleTripStatsSQL(vehicleID string) string {
	cleanID := sanitizeSQLIdentifier(vehicleID)
	if cleanID == "" {
		return ""
	}
	return fmt.Sprintf(`SELECT
  "$when" AS updated_at,
  COALESCE(json_extract(raw_json, '$.fields.vehicle_id'), '') AS vehicle_id,
  COALESCE(json_extract(raw_json, '$.fields.service_date'), '') AS service_date,
  COALESCE(json_extract(raw_json, '$.fields.line_id'), '') AS line_id,
  COALESCE(json_extract(raw_json, '$.fields.line_label'), '') AS line_label,
  COALESCE(json_extract(raw_json, '$.fields.headsign'), '') AS headsign,
  COALESCE(json_extract(raw_json, '$.fields.telemetry_source'), 'GTFS_SCHEDULE_TWIN') AS telemetry_source,
  COALESCE(json_extract(raw_json, '$.fields.current_route_id'), '') AS current_route_id,
  COALESCE(json_extract(raw_json, '$.fields.current_route_started_at'), '') AS current_route_started_at,
  COALESCE(CAST(json_extract(raw_json, '$.fields.current_route_stops_done') AS INTEGER), 0) AS current_route_stops_done,
  COALESCE(CAST(json_extract(raw_json, '$.fields.current_route_stops_total') AS INTEGER), 0) AS current_route_stops_total,
  COALESCE(CAST(json_extract(raw_json, '$.fields.current_route_avg_dwell_sec') AS REAL), 0.0) AS current_route_avg_dwell_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.current_route_max_dwell_sec') AS REAL), 0.0) AS current_route_max_dwell_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.current_route_total_dwell_sec') AS REAL), 0.0) AS current_route_total_dwell_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.day_routes_completed') AS INTEGER), 0) AS day_routes_completed,
  COALESCE(CAST(json_extract(raw_json, '$.fields.day_stops_total') AS INTEGER), 0) AS day_stops_total,
  COALESCE(CAST(json_extract(raw_json, '$.fields.day_avg_dwell_sec') AS REAL), 0.0) AS day_avg_dwell_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.day_max_dwell_sec') AS REAL), 0.0) AS day_max_dwell_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.day_total_dwell_sec') AS REAL), 0.0) AS day_total_dwell_sec,
  COALESCE(json_extract(raw_json, '$.fields.current_route_stops_json'), '[]') AS current_route_stops_json,
  COALESCE(json_extract(raw_json, '$.fields.past_routes_json'), '[]') AS past_routes_json
FROM v_messages
WHERE "$type" = 'BusVehicleTripStats'
  AND json_extract(raw_json, '$.fields.vehicle_id') = '%s'
  AND "$when" >= strftime('%%Y-%%m-%%dT00:00:00Z', 'now')
ORDER BY "$when" DESC, "$when" DESC
LIMIT 1`, cleanID)
}

func decodeVehiclesRows(rows []map[string]any) []twinstate.VehicleTwin {
	out := make([]twinstate.VehicleTwin, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		vid := asString(r["vehicle_id"])
		if vid == "" || seen[vid] {
			continue
		}
		seen[vid] = true
		out = append(out, twinstate.VehicleTwin{
			VehicleID:       vid,
			LineID:          asString(r["line_id"]),
			LineLabel:       asString(r["line_label"]),
			Direction:       asString(r["direction"]),
			Headsign:        asString(r["headsign"]),
			Latitude:        asFloat(r["latitude"]),
			Longitude:       asFloat(r["longitude"]),
			BearingDeg:      asFloat(r["bearing_deg"]),
			SpeedKMH:        asFloat(r["speed_kmh"]),
			DwellState:      asString(r["dwell_state"]),
			CurrentStopID:   asString(r["current_stop_id"]),
			CurrentStopName: asString(r["current_stop_name"]),
			NextStopID:      asString(r["next_stop_id"]),
			NextStopName:    asString(r["next_stop_name"]),
			ETANextStopSec:  asInt(r["eta_next_stop_sec"]),
			TelemetrySource: asString(r["telemetry_source"]),
			UpdatedAt:       asString(r["updated_at"]),
		})
	}
	return out
}

func decodeArrivalsRows(rows []map[string]any) []twinstate.StopArrival {
	out := make([]twinstate.StopArrival, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		sid := asString(r["stop_id"])
		lid := asString(r["line_id"])
		vid := asString(r["vehicle_id"])
		if sid == "" || lid == "" {
			continue
		}
		key := sid + ":" + lid
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, twinstate.StopArrival{
			StopID:            sid,
			StopName:          asString(r["stop_name"]),
			LineID:            lid,
			LineLabel:         asString(r["line_label"]),
			Destination:       asString(r["destination"]),
			EstimateArriveSec: asInt(r["estimate_arrive_sec"]),
			DistanceBusM:      asInt(r["distance_bus_m"]),
			VehicleID:         vid,
			TelemetrySource:   asString(r["telemetry_source"]),
			UpdatedAt:         asString(r["updated_at"]),
		})
	}
	return out
}

func decodeAlertsRows(rows []map[string]any) []twinstate.TransitAlert {
	out := make([]twinstate.TransitAlert, 0, len(rows))
	for _, r := range rows {
		out = append(out, twinstate.TransitAlert{
			AlertID:        asString(r["alert_id"]),
			LineID:         asString(r["line_id"]),
			StopID:         asString(r["stop_id"]),
			Severity:       asString(r["severity"]),
			AlertType:      asString(r["alert_type"]),
			Title:          asString(r["title"]),
			Description:    asString(r["description"]),
			NotifyWhatsApp: asInt(r["notify_whatsapp"]) != 0 || strings.EqualFold(asString(r["notify_whatsapp"]), "true"),
			CreatedAt:      asString(r["created_at"]),
		})
	}
	return out
}

func decodeBatchRunsRows(rows []map[string]any) []twinstate.BatchIngestionRun {
	out := make([]twinstate.BatchIngestionRun, 0, len(rows))
	for _, r := range rows {
		out = append(out, twinstate.BatchIngestionRun{
			RunID:              asString(r["run_id"]),
			Status:             asString(r["status"]),
			BuildingsCount:     asInt(r["buildings_count"]),
			BuildingTilesCount: asInt(r["building_tiles_count"]),
			GTFSLinesCount:     asInt(r["gtfs_lines_count"]),
			GTFSStopsCount:     asInt(r["gtfs_stops_count"]),
			GTFSShapesCount:    asInt(r["gtfs_shapes_count"]),
			ArtifactsDir:       asString(r["artifacts_dir"]),
			CatastroSource:     asString(r["catastro_source"]),
			GTFSSource:         asString(r["gtfs_source"]),
			ErrorDetail:        asString(r["error_detail"]),
			CompletedAt:        asString(r["completed_at"]),
		})
	}
	return out
}

func decodeWhatsAppAuditsRows(rows []map[string]any) []twinstate.WhatsAppAudit {
	out := make([]twinstate.WhatsAppAudit, 0, len(rows))
	for _, r := range rows {
		out = append(out, twinstate.WhatsAppAudit{
			Status:       asString(r["status"]),
			Recipient:    asString(r["recipient"]),
			PhoneNumber:  asString(r["phone_number"]),
			Language:     asString(r["language"]),
			MessageID:    asString(r["message_id"]),
			EPC:          asString(r["epc_hex"]),
			ErrorMessage: asString(r["error_message"]),
			Timestamp:    asString(r["timestamp"]),
		})
	}
	return out
}

func decodeVehicleTripStatsRow(rows []map[string]any) *twinstate.VehicleTripStats {
	if len(rows) == 0 {
		return nil
	}
	r := rows[0]
	vid := asString(r["vehicle_id"])
	if vid == "" {
		return nil
	}
	st := &twinstate.VehicleTripStats{
		VehicleID:                 vid,
		ServiceDate:               asString(r["service_date"]),
		LineID:                    asString(r["line_id"]),
		LineLabel:                 asString(r["line_label"]),
		Headsign:                  asString(r["headsign"]),
		TelemetrySource:           asString(r["telemetry_source"]),
		CurrentRouteID:            asString(r["current_route_id"]),
		CurrentRouteStartedAt:     asString(r["current_route_started_at"]),
		CurrentRouteStopsDone:     asInt(r["current_route_stops_done"]),
		CurrentRouteStopsTotal:    asInt(r["current_route_stops_total"]),
		CurrentRouteAvgDwellSec:   asFloat(r["current_route_avg_dwell_sec"]),
		CurrentRouteMaxDwellSec:   asFloat(r["current_route_max_dwell_sec"]),
		CurrentRouteTotalDwellSec: asFloat(r["current_route_total_dwell_sec"]),
		DayRoutesCompleted:        asInt(r["day_routes_completed"]),
		DayStopsTotal:             asInt(r["day_stops_total"]),
		DayAvgDwellSec:            asFloat(r["day_avg_dwell_sec"]),
		DayMaxDwellSec:            asFloat(r["day_max_dwell_sec"]),
		DayTotalDwellSec:          asFloat(r["day_total_dwell_sec"]),
		UpdatedAt:                 asString(r["updated_at"]),
	}
	if rawStops := asString(r["current_route_stops_json"]); rawStops != "" {
		_ = json.Unmarshal([]byte(rawStops), &st.CurrentRouteStops)
	}
	if rawPast := asString(r["past_routes_json"]); rawPast != "" {
		_ = json.Unmarshal([]byte(rawPast), &st.PastRoutes)
	}
	return st
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	if s == "<nil>" {
		return ""
	}
	return s
}

func asInt(v any) int {
	switch tv := v.(type) {
	case int:
		return tv
	case int64:
		return int(tv)
	case float64:
		return int(tv)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(tv))
		return n
	default:
		return 0
	}
}

func asFloat(v any) float64 {
	switch tv := v.(type) {
	case float64:
		return tv
	case float32:
		return float64(tv)
	case int:
		return float64(tv)
	case int64:
		return float64(tv)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(tv), 64)
		return f
	default:
		return 0
	}
}

type CorridorEdgeState struct {
	EdgeID           string  `json:"edge_id"`
	CargaInterpolada float64 `json:"carga_interpolada"`
	NivelServicioEst int     `json:"nivel_servicio_est"`
	HasBusLane       bool    `json:"has_bus_lane"`
	IncidentActive   bool    `json:"incident_active"`
	T0Sec            float64 `json:"t0_sec"`
	TEstSec          float64 `json:"t_est_sec"`
	Confidence       float64 `json:"confidence"`
}

type BusDelayPredictionState struct {
	LineID             string   `json:"line_id"`
	LineLabel          string   `json:"line_label"`
	Direction          string   `json:"direction"`
	BusID              string   `json:"bus_id"`
	CurrentEdgeID      string   `json:"current_edge_id"`
	TargetStopID       string   `json:"target_stop_id"`
	TargetStopName     string   `json:"target_stop_name"`
	ScheduledETASec    int      `json:"scheduled_eta_sec"`
	PredictedETASec    int      `json:"predicted_eta_sec"`
	PredictedDelaySec  int      `json:"predicted_delay_sec"`
	BottleneckEdges    []string `json:"bottleneck_edges"`
	AffectedByIncident    bool     `json:"affected_by_incident"`
	BusLaneCoveragePct    float64  `json:"bus_lane_coverage_pct"`
	BPRDelaySec           float64  `json:"bpr_delay_sec"`
	PredictedDelayP90Sec  int      `json:"predicted_delay_p90_sec"`
	MLConfidence          float64  `json:"ml_confidence"`
	MLModelVersion        string   `json:"ml_model_version"`
	AlertCategory         string   `json:"alert_category"`
	AlertActiveNow        bool     `json:"alert_active_now"`
	MatchedStreets        string   `json:"matched_streets"`
	PredictionExplanation string   `json:"prediction_explanation"`
	UpdatedAt             string   `json:"updated_at"`
}

type BusDelayAlertState struct {
	AlertLevel            string  `json:"alert_level"`
	LineID                string  `json:"line_id"`
	BusID                 string  `json:"bus_id"`
	TargetStopID          string  `json:"target_stop_id"`
	PredictedDelaySec     int     `json:"predicted_delay_sec"`
	AffectedByIncident    bool    `json:"affected_by_incident"`
	MLConfidence          float64 `json:"ml_confidence"`
	AlertCategory         string  `json:"alert_category"`
	PredictionExplanation string  `json:"prediction_explanation"`
	Summary               string  `json:"summary"`
	UpdatedAt             string  `json:"updated_at"`
}

type BusDelayAdvisoryState struct {
	AlertID             string  `json:"alert_id"`
	LineID              string  `json:"line_id"`
	LineLabel           string  `json:"line_label"`
	BusID               string  `json:"bus_id"`
	TargetStopID        string  `json:"target_stop_id"`
	PredictedDelaySec   int     `json:"predicted_delay_sec"`
	Severity            string  `json:"severity"`
	RootCauseHypothesis string  `json:"root_cause_hypothesis"`
	PassengerAdvisoryES string  `json:"passenger_advisory_es"`
	DispatcherAction    string  `json:"dispatcher_action"`
	ConfidenceScore     float64 `json:"confidence_score"`
	CreatedAt           string  `json:"created_at"`
	UpdatedAt           string  `json:"updated_at"`
}

func BuildLatestCorridorTrafficSQL() string {
	return `SELECT
  "$when" AS updated_at,
  COALESCE(json_extract(raw_json, '$.fields.cycle_id'), '') AS cycle_id,
  COALESCE(json_extract(raw_json, '$.fields.edges'), '[]') AS edges_json
FROM v_messages
WHERE "$type" = 'CorridorTrafficState'
ORDER BY "$when" DESC, "$when" DESC
LIMIT 1`
}

func BuildLatestBusDelayPredictionsSQL() string {
	return `SELECT
  "$when" AS updated_at,
  COALESCE(json_extract(raw_json, '$.fields.line_id'), '') AS line_id,
  COALESCE(json_extract(raw_json, '$.fields.line_label'), '') AS line_label,
  COALESCE(json_extract(raw_json, '$.fields.direction'), '') AS direction,
  COALESCE(json_extract(raw_json, '$.fields.bus_id'), '') AS bus_id,
  COALESCE(json_extract(raw_json, '$.fields.current_edge_id'), '') AS current_edge_id,
  COALESCE(json_extract(raw_json, '$.fields.target_stop_id'), '') AS target_stop_id,
  COALESCE(json_extract(raw_json, '$.fields.target_stop_name'), '') AS target_stop_name,
  COALESCE(CAST(json_extract(raw_json, '$.fields.scheduled_eta_sec') AS INTEGER), 0) AS scheduled_eta_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.predicted_eta_sec') AS INTEGER), 0) AS predicted_eta_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.predicted_delay_sec') AS INTEGER), 0) AS predicted_delay_sec,
  COALESCE(json_extract(raw_json, '$.fields.bottleneck_edges'), '[]') AS bottleneck_edges_json,
  COALESCE(CAST(json_extract(raw_json, '$.fields.affected_by_incident') AS INTEGER), 0) AS affected_by_incident,
  COALESCE(CAST(json_extract(raw_json, '$.fields.bus_lane_coverage_pct') AS REAL), 0.0) AS bus_lane_coverage_pct,
  COALESCE(CAST(json_extract(raw_json, '$.fields.bpr_delay_sec') AS REAL), 0.0) AS bpr_delay_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.predicted_delay_p90_sec') AS INTEGER), 0) AS predicted_delay_p90_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.ml_confidence') AS REAL), 0.0) AS ml_confidence,
  COALESCE(json_extract(raw_json, '$.fields.ml_model_version'), '') AS ml_model_version,
  COALESCE(json_extract(raw_json, '$.fields.alert_category'), '') AS alert_category,
  COALESCE(CAST(json_extract(raw_json, '$.fields.alert_active_now') AS INTEGER), 0) AS alert_active_now,
  COALESCE(json_extract(raw_json, '$.fields.matched_streets'), '') AS matched_streets,
  COALESCE(json_extract(raw_json, '$.fields.prediction_explanation'), '') AS prediction_explanation
FROM v_messages
WHERE "$type" = 'BusDelayPrediction'
  AND "$when" >= strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '-30 minutes')
ORDER BY "$when" DESC, predicted_delay_sec DESC
LIMIT 40`
}

func BuildLatestBusDelayAlertsSQL() string {
	return `SELECT
  "$when" AS updated_at,
  COALESCE(json_extract(raw_json, '$.fields.severity'), json_extract(raw_json, '$.fields.alert_level'), '') AS alert_level,
  COALESCE(json_extract(raw_json, '$.fields.line_id'), '') AS line_id,
  COALESCE(json_extract(raw_json, '$.fields.bus_id'), '') AS bus_id,
  COALESCE(json_extract(raw_json, '$.fields.target_stop_id'), '') AS target_stop_id,
  COALESCE(CAST(json_extract(raw_json, '$.fields.predicted_delay_sec') AS INTEGER), 0) AS predicted_delay_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.affected_by_incident') AS INTEGER), 0) AS affected_by_incident,
  COALESCE(CAST(json_extract(raw_json, '$.fields.ml_confidence') AS REAL), 0.0) AS ml_confidence,
  COALESCE(json_extract(raw_json, '$.fields.alert_category'), '') AS alert_category,
  COALESCE(json_extract(raw_json, '$.fields.prediction_explanation'), '') AS prediction_explanation,
  COALESCE(json_extract(raw_json, '$.fields.summary'), '') AS summary
FROM v_messages
WHERE "$type" = 'BusDelayAlert'
  AND "$when" >= strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '-60 minutes')
ORDER BY "$when" DESC
LIMIT 20`
}

func BuildLatestBusDelayAdvisoriesSQL() string {
	return `SELECT
  "$when" AS updated_at,
  COALESCE(json_extract(raw_json, '$.fields.alert_id'), '') AS alert_id,
  COALESCE(json_extract(raw_json, '$.fields.line_id'), '') AS line_id,
  COALESCE(json_extract(raw_json, '$.fields.line_label'), '') AS line_label,
  COALESCE(json_extract(raw_json, '$.fields.bus_id'), '') AS bus_id,
  COALESCE(json_extract(raw_json, '$.fields.target_stop_id'), '') AS target_stop_id,
  COALESCE(CAST(json_extract(raw_json, '$.fields.predicted_delay_sec') AS INTEGER), 0) AS predicted_delay_sec,
  COALESCE(json_extract(raw_json, '$.fields.severity'), '') AS severity,
  COALESCE(json_extract(raw_json, '$.fields.root_cause_hypothesis'), '') AS root_cause_hypothesis,
  COALESCE(json_extract(raw_json, '$.fields.passenger_advisory_es'), '') AS passenger_advisory_es,
  COALESCE(json_extract(raw_json, '$.fields.dispatcher_action'), '') AS dispatcher_action,
  COALESCE(CAST(json_extract(raw_json, '$.fields.confidence_score') AS REAL), 0.0) AS confidence_score,
  COALESCE(json_extract(raw_json, '$.fields.created_at'), '') AS created_at
FROM v_messages
WHERE "$type" = 'BusDelayAdvisory'
  AND "$when" >= strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '-60 minutes')
ORDER BY "$when" DESC
LIMIT 20`
}

func decodeCorridorTrafficRows(rows []map[string]any) (cycleID, updatedAt string, edges []CorridorEdgeState) {
	if len(rows) == 0 {
		return "", "", nil
	}
	r := rows[0]
	cycleID = asString(r["cycle_id"])
	updatedAt = asString(r["updated_at"])
	rawEdges := asString(r["edges_json"])
	if rawEdges != "" {
		_ = json.Unmarshal([]byte(rawEdges), &edges)
	}
	return cycleID, updatedAt, edges
}

func decodeBusDelayPredictionRows(rows []map[string]any) []BusDelayPredictionState {
	out := make([]BusDelayPredictionState, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		busID := asString(r["bus_id"])
		lineID := asString(r["line_id"])
		key := busID + "|" + lineID
		if busID == "" || seen[key] {
			continue
		}
		seen[key] = true
		var bn []string
		if rawBN := asString(r["bottleneck_edges_json"]); rawBN != "" {
			_ = json.Unmarshal([]byte(rawBN), &bn)
		}
		out = append(out, BusDelayPredictionState{
			LineID:             lineID,
			LineLabel:          asString(r["line_label"]),
			Direction:          asString(r["direction"]),
			BusID:              busID,
			CurrentEdgeID:      asString(r["current_edge_id"]),
			TargetStopID:       asString(r["target_stop_id"]),
			TargetStopName:     asString(r["target_stop_name"]),
			ScheduledETASec:    asInt(r["scheduled_eta_sec"]),
			PredictedETASec:    asInt(r["predicted_eta_sec"]),
			PredictedDelaySec:  asInt(r["predicted_delay_sec"]),
			BottleneckEdges:    bn,
			AffectedByIncident:    asInt(r["affected_by_incident"]) != 0,
			BusLaneCoveragePct:    asFloat(r["bus_lane_coverage_pct"]),
			BPRDelaySec:           asFloat(r["bpr_delay_sec"]),
			PredictedDelayP90Sec:  asInt(r["predicted_delay_p90_sec"]),
			MLConfidence:          asFloat(r["ml_confidence"]),
			MLModelVersion:        asString(r["ml_model_version"]),
			AlertCategory:         asString(r["alert_category"]),
			AlertActiveNow:        asInt(r["alert_active_now"]) != 0,
			MatchedStreets:        asString(r["matched_streets"]),
			PredictionExplanation: asString(r["prediction_explanation"]),
			UpdatedAt:             asString(r["updated_at"]),
		})
	}
	return out
}

func decodeBusDelayAlertRows(rows []map[string]any) []BusDelayAlertState {
	out := make([]BusDelayAlertState, 0, len(rows))
	for _, r := range rows {
		out = append(out, BusDelayAlertState{
			AlertLevel:            asString(r["alert_level"]),
			LineID:                asString(r["line_id"]),
			BusID:                 asString(r["bus_id"]),
			TargetStopID:          asString(r["target_stop_id"]),
			PredictedDelaySec:     asInt(r["predicted_delay_sec"]),
			AffectedByIncident:    asInt(r["affected_by_incident"]) != 0,
			MLConfidence:          asFloat(r["ml_confidence"]),
			AlertCategory:         asString(r["alert_category"]),
			PredictionExplanation: asString(r["prediction_explanation"]),
			Summary:               asString(r["summary"]),
			UpdatedAt:             asString(r["updated_at"]),
		})
	}
	return out
}

func decodeBusDelayAdvisoryRows(rows []map[string]any) []BusDelayAdvisoryState {
	out := make([]BusDelayAdvisoryState, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		alertID := asString(r["alert_id"])
		if alertID != "" {
			if seen[alertID] {
				continue
			}
			seen[alertID] = true
		}
		out = append(out, BusDelayAdvisoryState{
			AlertID:             alertID,
			LineID:              asString(r["line_id"]),
			LineLabel:           asString(r["line_label"]),
			BusID:               asString(r["bus_id"]),
			TargetStopID:        asString(r["target_stop_id"]),
			PredictedDelaySec:   asInt(r["predicted_delay_sec"]),
			Severity:            asString(r["severity"]),
			RootCauseHypothesis: asString(r["root_cause_hypothesis"]),
			PassengerAdvisoryES: asString(r["passenger_advisory_es"]),
			DispatcherAction:    asString(r["dispatcher_action"]),
			ConfidenceScore:     asFloat(r["confidence_score"]),
			CreatedAt:           asString(r["created_at"]),
			UpdatedAt:           asString(r["updated_at"]),
		})
	}
	return out
}

type MLModelMetricsState struct {
	ModelVersion          string  `json:"model_version"`
	FeatureCount          int     `json:"feature_count"`
	TreeCount             int     `json:"tree_count"`
	TrainingPhase         string  `json:"training_phase"`
	RealObservationsCount int     `json:"real_observations_count"`
	ValidationSamples     int     `json:"validation_samples"`
	BPROnlyMAESec         float64 `json:"bpr_only_mae_sec"`
	BPROnlyRMSESec        float64 `json:"bpr_only_rmse_sec"`
	GBDTMAESec            float64 `json:"gbdt_mae_sec"`
	GBDTRMSESec           float64 `json:"gbdt_rmse_sec"`
	MAEImprovementPct     float64 `json:"mae_improvement_pct"`
	DwellFeatureEnabled   bool    `json:"dwell_feature_enabled"`
	TrainedAtUTC          string  `json:"trained_at_utc"`
	Source                string  `json:"source,omitempty"`
}

func BuildLatestMLModelMetricsSQL() string {
	return `SELECT
  "$when" AS updated_at,
  COALESCE(json_extract(raw_json, '$.fields.model_version'), '') AS model_version,
  COALESCE(CAST(json_extract(raw_json, '$.fields.feature_count') AS INTEGER), 0) AS feature_count,
  COALESCE(CAST(json_extract(raw_json, '$.fields.tree_count') AS INTEGER), 0) AS tree_count,
  COALESCE(json_extract(raw_json, '$.fields.training_phase'), '') AS training_phase,
  COALESCE(CAST(json_extract(raw_json, '$.fields.real_observations_count') AS INTEGER), 0) AS real_observations_count,
  COALESCE(CAST(json_extract(raw_json, '$.fields.validation_samples') AS INTEGER), 0) AS validation_samples,
  COALESCE(CAST(json_extract(raw_json, '$.fields.bpr_only_mae_sec') AS REAL), 0.0) AS bpr_only_mae_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.bpr_only_rmse_sec') AS REAL), 0.0) AS bpr_only_rmse_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.gbdt_mae_sec') AS REAL), 0.0) AS gbdt_mae_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.gbdt_rmse_sec') AS REAL), 0.0) AS gbdt_rmse_sec,
  COALESCE(CAST(json_extract(raw_json, '$.fields.mae_improvement_pct') AS REAL), 0.0) AS mae_improvement_pct,
  COALESCE(CAST(json_extract(raw_json, '$.fields.dwell_feature_enabled') AS INTEGER), 0) AS dwell_feature_enabled,
  COALESCE(json_extract(raw_json, '$.fields.trained_at_utc'), '') AS trained_at_utc
FROM v_messages
WHERE "$type" = 'MLModelMetrics'
ORDER BY "$when" DESC, "$when" DESC
LIMIT 1`
}

func decodeMLModelMetricsRows(rows []map[string]any) *MLModelMetricsState {
	if len(rows) == 0 {
		return nil
	}
	r := rows[0]
	mv := asString(r["model_version"])
	if mv == "" && asString(r["training_phase"]) == "" {
		return nil
	}
	return &MLModelMetricsState{
		ModelVersion:          mv,
		FeatureCount:          asInt(r["feature_count"]),
		TreeCount:             asInt(r["tree_count"]),
		TrainingPhase:         asString(r["training_phase"]),
		RealObservationsCount: asInt(r["real_observations_count"]),
		ValidationSamples:     asInt(r["validation_samples"]),
		BPROnlyMAESec:         asFloat(r["bpr_only_mae_sec"]),
		BPROnlyRMSESec:        asFloat(r["bpr_only_rmse_sec"]),
		GBDTMAESec:            asFloat(r["gbdt_mae_sec"]),
		GBDTRMSESec:           asFloat(r["gbdt_rmse_sec"]),
		MAEImprovementPct:     asFloat(r["mae_improvement_pct"]),
		DwellFeatureEnabled:   asInt(r["dwell_feature_enabled"]) != 0,
		TrainedAtUTC:          asString(r["trained_at_utc"]),
		Source:                "bindu_sql",
	}
}

type BinduTypeProcessingStat struct {
	Type         string  `json:"type"`
	Count5m      int     `json:"count_5m"`
	Count1h      int     `json:"count_1h"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
	LastSeen     string  `json:"last_seen"`
}

type BinduProcessingStats struct {
	Window5mTotal   int                       `json:"window_5m_total"`
	Window1hTotal   int                       `json:"window_1h_total"`
	RatePerMin      float64                   `json:"rate_per_min"`
	AvgLatencyMs    float64                   `json:"avg_latency_ms"`
	ActiveTypes5m   int                       `json:"active_types_5m"`
	ConfiguredTypes int                       `json:"configured_types"`
	LastArriveAt    string                    `json:"last_arrive_at"`
	ByType          []BinduTypeProcessingStat `json:"by_type"`
	Cached          bool                      `json:"cached,omitempty"`
}

var madridBusMessageTypes = []string{
	"BusVehicleTwin",
	"BusStopArrival",
	"BusVehicleTripStats",
	"TransitAlertEvent",
	"CorridorTrafficState",
	"BusDelayPrediction",
	"BusDelayAlert",
	"BusDelayAdvisory",
	"BusQueryRequest",
	"BusQueryReply",
	"MLModelMetrics",
	"BatchIngestionRun",
	"SendWhatsAppResult",
	"BusLineCatalog",
	"RawBusTelemetry",
	"RawStopArrival",
	"TrafficSensorSnapshot",
	"TransitPollTrigger",
	"TrafficPollTrigger",
	"EMTSessionToken",
}

// BuildBinduProcessingStatsSQL queries real-time message throughput and ledger
// ingress latency for MAS-MadridBusTwin message types over the last 1h / 5m.
func BuildBinduProcessingStatsSQL() string {
	quoted := make([]string, 0, len(madridBusMessageTypes))
	for _, tp := range madridBusMessageTypes {
		quoted = append(quoted, "'"+tp+"'")
	}
	return fmt.Sprintf(`SELECT
  "$type" AS msg_type,
  SUM(CASE WHEN "$arriveTime" >= strftime('%%Y-%%m-%%dT%%H:%%M:%%SZ', 'now', '-5 minutes') THEN 1 ELSE 0 END) AS count_5m,
  COUNT(*) AS count_1h,
  COALESCE(ROUND(AVG(CASE
    WHEN "$arriveTime" >= strftime('%%Y-%%m-%%dT%%H:%%M:%%SZ', 'now', '-5 minutes')
      AND "$when" != '' AND "$arriveTime" != ''
      AND julianday("$arriveTime") >= julianday("$when")
    THEN (julianday("$arriveTime") - julianday("$when")) * 86400000.0
  END), 1), 0.0) AS avg_latency_ms,
  MAX("$arriveTime") AS last_seen
FROM v_messages
WHERE "$type" IN (%s)
  AND "$arriveTime" >= strftime('%%Y-%%m-%%dT%%H:%%M:%%SZ', 'now', '-1 hour')
GROUP BY "$type"
ORDER BY count_5m DESC, count_1h DESC
LIMIT 30`, strings.Join(quoted, ", "))
}

func decodeBinduProcessingStats(rows []map[string]any) BinduProcessingStats {
	stats := BinduProcessingStats{
		ConfiguredTypes: len(madridBusMessageTypes),
		ByType:          make([]BinduTypeProcessingStat, 0, len(rows)),
	}
	var weightedLatSum float64
	var weightedLatCnt int
	for _, r := range rows {
		tp := asString(r["msg_type"])
		if tp == "" {
			continue
		}
		c5 := asInt(r["count_5m"])
		c1h := asInt(r["count_1h"])
		lat := asFloat(r["avg_latency_ms"])
		if lat < 0 {
			lat = 0
		}
		lastSeen := asString(r["last_seen"])
		stats.Window5mTotal += c5
		stats.Window1hTotal += c1h
		if c5 > 0 {
			stats.ActiveTypes5m++
			if lat > 0 {
				weightedLatSum += lat * float64(c5)
				weightedLatCnt += c5
			}
		}
		if lastSeen > stats.LastArriveAt {
			stats.LastArriveAt = lastSeen
		}
		stats.ByType = append(stats.ByType, BinduTypeProcessingStat{
			Type:         tp,
			Count5m:      c5,
			Count1h:      c1h,
			AvgLatencyMs: lat,
			LastSeen:     lastSeen,
		})
	}
	if stats.Window5mTotal > 0 {
		stats.RatePerMin = float64(int(float64(stats.Window5mTotal)/5.0*10+0.5)) / 10.0
	}
	if weightedLatCnt > 0 {
		stats.AvgLatencyMs = float64(int((weightedLatSum/float64(weightedLatCnt))*10+0.5)) / 10.0
	}
	return stats
}

// BuildSignalFlowSummarySQL queries bounded periodic summaries of in-memory
// (persist: false) signals emitted by BPR plugins over the last hour.
func BuildSignalFlowSummarySQL() string {
	return `SELECT "$arriveTime" AS arrive_time, counts_json
FROM v_messages
WHERE "$type" = 'SignalFlowSummary'
  AND "$arriveTime" >= strftime('%Y-%m-%dT%H:%M:%SZ', 'now', '-1 hour')
ORDER BY "$arriveTime" DESC
LIMIT 100`
}

func mergeSignalFlowSummaryRows(stats *BinduProcessingStats, rows []map[string]any, now time.Time) {
	if stats == nil || len(rows) == 0 {
		return
	}
	cutoff5m := now.UTC().Add(-5 * time.Minute)
	byType := make(map[string]*BinduTypeProcessingStat, len(stats.ByType)+8)
	for i := range stats.ByType {
		st := stats.ByType[i]
		byType[st.Type] = &st
	}

	for _, r := range rows {
		rawCounts := asString(r["counts_json"])
		if rawCounts == "" {
			continue
		}
		var counts map[string]int
		if err := json.Unmarshal([]byte(rawCounts), &counts); err != nil || len(counts) == 0 {
			continue
		}
		arriveStr := asString(r["arrive_time"])
		if arriveStr == "" {
			arriveStr = asString(r["$arriveTime"])
		}
		in5m := false
		if arriveTS, err := time.Parse(time.RFC3339Nano, arriveStr); err == nil {
			in5m = !arriveTS.Before(cutoff5m)
		} else if arriveTS, err := time.Parse(time.RFC3339, arriveStr); err == nil {
			in5m = !arriveTS.Before(cutoff5m)
		}
		if arriveStr > stats.LastArriveAt {
			stats.LastArriveAt = arriveStr
		}
		for msgType, cnt := range counts {
			if msgType == "" || cnt <= 0 {
				continue
			}
			st, exists := byType[msgType]
			if !exists {
				st = &BinduTypeProcessingStat{Type: msgType}
				byType[msgType] = st
			}
			st.Count1h += cnt
			if in5m {
				st.Count5m += cnt
			}
			if arriveStr > st.LastSeen {
				st.LastSeen = arriveStr
			}
		}
	}

	merged := make([]BinduTypeProcessingStat, 0, len(byType))
	var w5, w1h, active5m int
	for _, st := range byType {
		w5 += st.Count5m
		w1h += st.Count1h
		if st.Count5m > 0 {
			active5m++
		}
		merged = append(merged, *st)
	}
	sort.Slice(merged, func(i, j int) bool {
		if merged[i].Count5m != merged[j].Count5m {
			return merged[i].Count5m > merged[j].Count5m
		}
		if merged[i].Count1h != merged[j].Count1h {
			return merged[i].Count1h > merged[j].Count1h
		}
		return merged[i].Type < merged[j].Type
	})
	stats.ByType = merged
	stats.Window5mTotal = w5
	stats.Window1hTotal = w1h
	stats.ActiveTypes5m = active5m
	if w5 > 0 {
		stats.RatePerMin = float64(int(float64(w5)/5.0*10+0.5)) / 10.0
	} else {
		stats.RatePerMin = 0
	}
}
