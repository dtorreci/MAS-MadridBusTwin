#!/usr/bin/env bash
# ==============================================================================
# MAS-MadridBusTwin — 3D Madrid & EMT Bus Digital Twin Deployment Pipeline
# Bindu Sovereign AI Fabric v0.52.520 | Isolated Dry-Run Gate + Non-Destructive Merge
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
STUDIO_BIN="${STUDIO_BIN:-$(command -v bindu-studio || echo "${HOME}/.local/bin/bindu-studio")}"
BINDU_ROOT_DIR="${BINDU_ROOT_DIR:-${HOME}/.bindu/root}"
AUTH="${BINDU_STUDIO_AUTH:-}"
ROOT_URL="${ROOT_URL:-}"
DRY_RUN=false

while [[ "$#" -gt 0 ]]; do
  case "$1" in
    --auth) AUTH="$2"; shift 2 ;;
    --root-url) ROOT_URL="$2"; shift 2 ;;
    --dry-run) DRY_RUN=true; shift ;;
    -y|--yes) shift ;;
    -h|--help)
      cat <<EOF
Usage: $0 [options]

Options:
  --auth <user:pass>    Basic auth credentials for Bindu Root Management API
  --root-url <url>      Bindu Root base URL (optional; defaults to binduConfig.json)
  --dry-run             Execute isolated temp --base-dir offline preflight gate only (zero cluster mutation)
  -y, --yes             Non-interactive mode
  -h, --help            Show this help message
EOF
      exit 0
      ;;
    *) echo "Unknown flag: $1"; exit 1 ;;
  esac
done

AUTH_FLAGS=()
if [[ -n "${AUTH}" ]]; then AUTH_FLAGS+=("--auth" "${AUTH}"); fi
if [[ -n "${ROOT_URL}" ]]; then AUTH_FLAGS+=("--root-url" "${ROOT_URL}"); fi

echo "================================================================="
echo "MAS-MadridBusTwin — BINDU v0.52.520 VALIDATION & DEPLOYMENT"
echo "================================================================="

SANDBOX_DIR="$(mktemp -d /tmp/madridbus-validate-XXXXXX)"
trap 'rm -rf "${SANDBOX_DIR}"' EXIT

mkdir -p "${SANDBOX_DIR}/runtime/config" "${SANDBOX_DIR}/runtime/plugins" "${SANDBOX_DIR}/runtime/staging"
if [[ -d "${BINDU_ROOT_DIR}/releases" ]]; then
  ln -s "${BINDU_ROOT_DIR}/releases" "${SANDBOX_DIR}/releases"
fi
echo '{"active_version":"0.52.520"}' > "${SANDBOX_DIR}/runtime/active.json"
echo '{"role":"root"}' > "${SANDBOX_DIR}/runtime/config/binduConfig.json"
cat > "${SANDBOX_DIR}/runtime/config/mesh.json" <<'EOF'
{
  "mesh_name": "madridbus-sandbox",
  "root": {
    "id": "root",
    "connectivity_kind": "gateway",
    "platform": { "os": "linux", "arch": "amd64" },
    "plugins": ["bindu-madridbus-plugin", "bindu-traffic-graph-plugin"],
    "bindu": { "channels": { "ws_integration": { "bind": "127.0.0.1:9444" } } }
  }
}
EOF

# Build sandbox messageTypesConfiguration.json: custom types + host WhatsApp built-ins
SANDBOX_TYPES="${SANDBOX_DIR}/runtime/config/messageTypesConfiguration.json"
if command -v jq >/dev/null 2>&1; then
  jq '.message_types += [
    {
      "name": "SendWhatsAppRequest",
      "description": "WhatsApp dispatch request consumed by bindu-whatsapp-plugin",
      "emoji": "\ud83d\udcac",
      "version": "1.0.0",
      "persist": true,
      "retentionMode": "count",
      "retentionValue": 50,
      "routing": ["local"],
      "properties": [
        {"name": "phone_number", "type": "string", "required": true, "description": "Destination E.164 phone"},
        {"name": "message_text", "type": "string", "required": true, "description": "Message body"},
        {"name": "epc_hex", "type": "string", "required": false, "description": "Anti-spam cooldown key"},
        {"name": "gtin14", "type": "string", "required": false, "description": "Optional identifier"},
        {"name": "serial_number", "type": "string", "required": false, "description": "Optional serial"},
        {"name": "rssi", "type": "number", "required": false, "description": "Optional metric"},
        {"name": "reader_mac", "type": "string", "required": false, "description": "Optional source"},
        {"name": "timestamp", "type": "string", "required": false, "description": "ISO-8601 timestamp"}
      ]
    },
    {
      "name": "SendWhatsAppResult",
      "description": "WhatsApp dispatch audit result emitted by bindu-whatsapp-plugin",
      "emoji": "\ud83d\udcf2",
      "version": "1.0.0",
      "persist": true,
      "retentionMode": "count",
      "retentionValue": 50,
      "routing": ["local"],
      "properties": [
        {"name": "status", "type": "string", "required": true, "description": "SENT or FAILED"},
        {"name": "recipient", "type": "string", "required": false, "description": "Contact name"},
        {"name": "phone_number", "type": "string", "required": true, "description": "Target phone"},
        {"name": "language", "type": "string", "required": false, "description": "Language"},
        {"name": "message_id", "type": "string", "required": false, "description": "Message ID"},
        {"name": "epc_hex", "type": "string", "required": false, "description": "Cooldown key"},
        {"name": "error_message", "type": "string", "required": false, "description": "Error detail"},
        {"name": "timestamp", "type": "string", "required": false, "description": "ISO-8601 timestamp"}
      ]
    }
  ]' "${SCRIPT_DIR}/poc_message_types.json" > "${SANDBOX_TYPES}"
else
  cp "${SCRIPT_DIR}/poc_message_types.json" "${SANDBOX_TYPES}"
fi

# =================================================================
# STEP 0: MANDATORY OFFLINE PREFLIGHT VALIDATION GATE (ZERO MUTATION)
# =================================================================
echo "[Step 0] Running Offline Preflight Validation Gate (isolated --base-dir sandbox)..."

echo "  • 0a. Validating Level 0 Message Types (poc_message_types.json)..."
"${STUDIO_BIN}" message-types validate \
  --base-dir "${SANDBOX_DIR}" \
  --config "${SCRIPT_DIR}/poc_message_types.json"

echo "  • 0b. Validating Level 2 CEL Reactors (poc_cel_reactor_config.json)..."
"${STUDIO_BIN}" cel-reactor validate \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}"

echo "  • 0c. Running in-process CEL dry-runs (Twin Materializers, Delay Cooldown Allow/Suppress, WhatsApp [Phone-here] Bridge)..."
VEH_MAT_OUT="$("${STUDIO_BIN}" cel-reactor dry-run \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}" \
  --reactor-id madridbus-vehicle-twin-materializer \
  --payload '{"vehicle_id":"emt-1-4102","line_id":"1","line_label":"1","direction":"0","headsign":"Cristo Rey","latitude":40.4192,"longitude":-3.6931,"bearing_deg":42.5,"speed_kmh":24.0,"dwell_state":"MOVING","next_stop_id":"72","next_stop_name":"Cibeles","eta_next_stop_sec":95,"telemetry_source":"LIVE_EMT_API","updated_at":"2026-12-11T10:35:00Z"}' \
  --json)"
echo "${VEH_MAT_OUT}" | grep -q '"filter_passed": true'

ARR_MAT_OUT="$("${STUDIO_BIN}" cel-reactor dry-run \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}" \
  --reactor-id madridbus-arrival-twin-materializer \
  --payload '{"stop_id":"72","stop_name":"Cibeles","line_id":"1","line_label":"1","destination":"Cristo Rey","estimate_arrive_sec":120,"distance_bus_m":420,"vehicle_id":"emt-1-4102","telemetry_source":"LIVE_EMT_API","updated_at":"2026-12-11T10:35:00Z"}' \
  --json)"
echo "${ARR_MAT_OUT}" | grep -q '"filter_passed": true'

DELAY_ALLOW_OUT="$("${STUDIO_BIN}" cel-reactor dry-run \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}" \
  --reactor-id madridbus-delay-alert-detector \
  --payload '{"stop_id":"72","stop_name":"Cibeles","line_id":"1","line_label":"1","destination":"Cristo Rey","estimate_arrive_sec":2700,"distance_bus_m":4200,"vehicle_id":"emt-1-4102","telemetry_source":"GTFS_SCHEDULE_TWIN","updated_at":"2026-12-10T15:00:00Z"}' \
  --db-rows '[]' \
  --json)"
echo "${DELAY_ALLOW_OUT}" | grep -q '"filter_passed": true'

DELAY_SUPPRESS_OUT="$("${STUDIO_BIN}" cel-reactor dry-run \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}" \
  --reactor-id madridbus-delay-alert-detector \
  --payload '{"stop_id":"72","stop_name":"Cibeles","line_id":"1","line_label":"1","destination":"Cristo Rey","estimate_arrive_sec":2700,"distance_bus_m":4200,"vehicle_id":"emt-1-4102","telemetry_source":"GTFS_SCHEDULE_TWIN","updated_at":"2026-12-10T15:00:00Z"}' \
  --db-rows '[{"alert_key":"1:72","line_id":"1","stop_id":"72","created_at":"2026-12-10T14:50:00Z"}]' \
  --json)"
echo "${DELAY_SUPPRESS_OUT}" | grep -q '"filter_passed": false'

WA_OUT="$("${STUDIO_BIN}" cel-reactor dry-run \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}" \
  --reactor-id madridbus-whatsapp-alert-bridge \
  --payload '{"alert_id":"delay-1-72","line_id":"1","stop_id":"72","severity":"WARNING","alert_type":"DELAY","title":"EMT Line 1 Severe Delay at Stop 72","description":"Estimated arrival 45 min.","notify_whatsapp":true,"created_at":"2026-12-10T15:00:00Z"}' \
  --json)"
echo "${WA_OUT}" | grep -q '"filter_passed": true'
echo "${WA_OUT}" | grep -Fq '"[Phone-here]"'

TRAFFIC_DELAY_OUT="$("${STUDIO_BIN}" cel-reactor dry-run \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}" \
  --reactor-id madridbus-traffic-delay-alert \
  --payload '{"line_id":"27","line_label":"27","direction":"outbound","bus_id":"EMT-CORRIDOR-27-0","current_edge_id":"gtfs_edge_10_fwd","target_stop_id":"2841","scheduled_eta_sec":420,"predicted_eta_sec":780,"predicted_delay_sec":360,"affected_by_incident":false,"bus_lane_coverage_pct":0.35}' \
  --json)"
echo "${TRAFFIC_DELAY_OUT}" | grep -q '"filter_passed": true'

TRAFFIC_SEM_OUT="$("${STUDIO_BIN}" cel-reactor dry-run \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SANDBOX_TYPES}" \
  --reactor-id madridbus-traffic-semantic-trigger \
  --payload '{"line_id":"27","line_label":"27","direction":"outbound","bus_id":"EMT-CORRIDOR-27-0","current_edge_id":"gtfs_edge_10_fwd","target_stop_id":"2841","scheduled_eta_sec":420,"predicted_eta_sec":960,"predicted_delay_sec":540,"affected_by_incident":true,"bus_lane_coverage_pct":0.40}' \
  --json)"
echo "${TRAFFIC_SEM_OUT}" | grep -q '"filter_passed": true'

echo "  • 0d. Validating Level 2 REST Reactors (poc_rest_reactor_config.json)..."
"${STUDIO_BIN}" rest-reactor validate \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_rest_reactor_config.json"

echo "  • 0e. Validating Level 2 Dashboards (poc_dashboards.json — 6 views)..."
"${STUDIO_BIN}" dashboard validate \
  --base-dir "${SANDBOX_DIR}" \
  --file "${SCRIPT_DIR}/poc_dashboards.json"

PLUGIN_DIR="${SCRIPT_DIR}/bindu-madridbus-plugin"
if [[ -f "${PLUGIN_DIR}/plugin.json" && -f "${PLUGIN_DIR}/main.go" ]]; then
  echo "  • 0f. Validating Integrated Go BPR Plugin (bindu-madridbus-plugin --strict)..."
  "${STUDIO_BIN}" plugin doctor \
    --base-dir "${SANDBOX_DIR}" \
    --source "${PLUGIN_DIR}" \
    --config "${SANDBOX_TYPES}" \
    --strict

  PLUGIN_BUNDLE="${SANDBOX_DIR}/bindu-madridbus-plugin.tar.gz"
  "${STUDIO_BIN}" plugin certify \
    --base-dir "${SANDBOX_DIR}" \
    --config "${SANDBOX_TYPES}" \
    --source "${PLUGIN_DIR}" \
    --out "${PLUGIN_BUNDLE}" >/dev/null
  tar -xzf "${PLUGIN_BUNDLE}" -C "${SANDBOX_DIR}/runtime/plugins" 2>/dev/null || true
  cp "${PLUGIN_BUNDLE}" "${SANDBOX_DIR}/runtime/staging/" 2>/dev/null || true

  TRAFFIC_PLUGIN_DIR="${SCRIPT_DIR}/bindu-traffic-graph-plugin"
  if [[ -f "${TRAFFIC_PLUGIN_DIR}/plugin.json" && -f "${TRAFFIC_PLUGIN_DIR}/main.go" ]]; then
    echo "  • 0f-2. Validating Go BPR Traffic Plugin (bindu-traffic-graph-plugin --strict)..."
    "${STUDIO_BIN}" plugin doctor \
      --base-dir "${SANDBOX_DIR}" \
      --source "${TRAFFIC_PLUGIN_DIR}" \
      --config "${SANDBOX_TYPES}" \
      --strict
    TRAFFIC_BUNDLE="${SANDBOX_DIR}/bindu-traffic-graph-plugin.tar.gz"
    "${STUDIO_BIN}" plugin certify \
      --base-dir "${SANDBOX_DIR}" \
      --config "${SANDBOX_TYPES}" \
      --source "${TRAFFIC_PLUGIN_DIR}" \
      --out "${TRAFFIC_BUNDLE}" >/dev/null
    tar -xzf "${TRAFFIC_BUNDLE}" -C "${SANDBOX_DIR}/runtime/plugins" 2>/dev/null || true
    cp "${TRAFFIC_BUNDLE}" "${SANDBOX_DIR}/runtime/staging/" 2>/dev/null || true
  fi

  echo "  • 0g. Validating Level 3 Solution Manifest (solution.json --strict)..."
  "${STUDIO_BIN}" solution validate \
    --base-dir "${SANDBOX_DIR}" \
    --file "${SCRIPT_DIR}/solution.json" \
    --strict
else
  echo "  • 0f/0g. bindu-madridbus-plugin/main.go not yet built (M3 in progress); validating solution.json in sandbox..."
  "${STUDIO_BIN}" solution validate \
    --base-dir "${SANDBOX_DIR}" \
    --file "${SCRIPT_DIR}/solution.json" \
    --strict
fi

echo "Step 0 Preflight Validation Gate PASSED (exit code 0)."

if [[ "${DRY_RUN}" == "true" ]]; then
  echo "Dry-run mode completed. Zero changes deployed to Bindu Root."
  exit 0
fi

if [[ -z "${AUTH}" ]]; then
  echo "Credentials required for live deployment: ./deploy_mas_solution.sh --auth <user:pass> --yes"
  exit 1
fi

wait_bindu_ready() {
  sleep 4
  for _ in $(seq 1 90); do
    if (exec 3<>/dev/tcp/127.0.0.1/18080) 2>/dev/null && (exec 4<>/dev/tcp/127.0.0.1/9444) 2>/dev/null; then
      exec 3>&-
      exec 4>&-
      return 0
    fi
    sleep 0.5
  done
}

# =================================================================
# STEP 1-3: NON-DESTRUCTIVE MERGE ROLLOUT
# =================================================================
echo "[Step 1] Merging Level 0 Message Types..."
"${STUDIO_BIN}" message-types merge --in-path "${SCRIPT_DIR}/poc_message_types.json" --all --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready

echo "[Step 2] Merging CEL Reactors, Dashboards, BPR Plugin & Conditional EMT REST Reactors..."
"${STUDIO_BIN}" cel-reactor merge --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready

SECRETS_JSON="$("${STUDIO_BIN}" secrets list --json 2>/dev/null || echo '[]')"
if echo "${SECRETS_JSON}" | grep -q '"EMT_EMAIL"' && echo "${SECRETS_JSON}" | grep -q '"EMT_PASSWORD"'; then
  echo "  • EMT_EMAIL & EMT_PASSWORD detected in Bindu secrets vault; merging poc_rest_reactor_config.json..."
  "${STUDIO_BIN}" rest-reactor merge --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --yes "${AUTH_FLAGS[@]}"
  wait_bindu_ready
else
  echo "  • EMT_EMAIL / EMT_PASSWORD not configured yet (human MobilityLabs email activation required)."
  echo "    Skipping live rest-reactor merge so 'bindu-studio secrets validate' remains valid: true."
  echo "    Operating in GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS mode until EMT secrets are provisioned."
fi

"${STUDIO_BIN}" secrets validate --json

"${STUDIO_BIN}" dashboard merge --file "${SCRIPT_DIR}/poc_dashboards.json" --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready

if [[ ! -f "${PLUGIN_DIR}/plugin.json" || ! -f "${PLUGIN_DIR}/main.go" ]]; then
  echo "ERROR: bindu-madridbus-plugin/plugin.json and main.go are required for live deployment."
  exit 1
fi
"${STUDIO_BIN}" plugin certify --source "${PLUGIN_DIR}" --out "${SCRIPT_DIR}/bindu-madridbus-plugin-1.0.0.tar.gz"
"${STUDIO_BIN}" plugin apply --bundle "${SCRIPT_DIR}/bindu-madridbus-plugin-1.0.0.tar.gz" --target root "${AUTH_FLAGS[@]}"
wait_bindu_ready

TRAFFIC_PLUGIN_DIR="${SCRIPT_DIR}/bindu-traffic-graph-plugin"
"${STUDIO_BIN}" plugin certify --source "${TRAFFIC_PLUGIN_DIR}" --out "${SCRIPT_DIR}/bindu-traffic-graph-plugin-1.0.0.tar.gz"
"${STUDIO_BIN}" plugin apply --bundle "${SCRIPT_DIR}/bindu-traffic-graph-plugin-1.0.0.tar.gz" --target root "${AUTH_FLAGS[@]}"
wait_bindu_ready

echo "[Step 3] Registering solution manifest..."
"${STUDIO_BIN}" solution register --file "${SCRIPT_DIR}/solution.json" --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready

echo "  • Cleaning up legacy madridbus-vehicle-geolocagram reactor (now dereferenced from solution)..."
"${STUDIO_BIN}" cel-reactor delete --node root --reactor madridbus-vehicle-geolocagram --yes "${AUTH_FLAGS[@]}" || true

echo "================================================================="
echo "DEPLOYMENT COMPLETED: madrid-bus-twin-mas v1.2.0"
echo "================================================================="
