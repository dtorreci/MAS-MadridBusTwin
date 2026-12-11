#!/usr/bin/env bash
set -euo pipefail

# Installs and starts MAS-MadridBusTwin's BFF gateway & 3D Digital Twin viewer
# as a systemd --user service on http://127.0.0.1:8789.
#
# Uses ONLY official Bindu mechanisms:
#   - bindu-studio access-control add-user (role: application, least privilege)
#   - bindu-studio tls export-ca (official Bindu Cluster Root CA export — zero curl -k)
#   - MQTT TLS 127.0.0.1:1885 (bindu/in) + HTTPS 127.0.0.1:8444 (/api/v1/messages/sql)

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOLS_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
REPO_ROOT="$(cd "${TOOLS_DIR}/.." && pwd)"

BINDU_SVC_USER="${MADRIDBUS_BINDU_USER:-madridbus-gw}"
ARTIFACTS_DIR="${MADRIDBUS_ARTIFACTS_DIR:-${REPO_ROOT}/data/artifacts}"
CONFIG_DIR="${HOME}/.config/madridbus-gateway"
ENV_FILE="${CONFIG_DIR}/env"
SAVED_STOPS_FILE="${CONFIG_DIR}/saved_stops.json"
CA_FILE="${CONFIG_DIR}/bindu-ca.crt"
UNIT_DIR="${HOME}/.config/systemd/user"
UNIT_FILE="${UNIT_DIR}/madridbus-gateway.service"

mkdir -p "${CONFIG_DIR}" "${UNIT_DIR}" "${ARTIFACTS_DIR}"
chmod 700 "${CONFIG_DIR}"

echo "[1/5] Testing and building madridbus-gateway..."
(cd "${TOOLS_DIR}" && go test ./pkg/... ./cmd/... && mkdir -p bin && go build -o bin/madridbus-gateway ./cmd/madridbus-gateway)

echo "[2/5] Exporting Bindu Cluster Root CA via official 'bindu-studio tls export-ca'..."
bindu-studio tls export-ca --out "${CA_FILE}"
chmod 600 "${CA_FILE}"

echo "[3/5] Ensuring least-privilege Bindu user '${BINDU_SVC_USER}' (role: application)..."
NEED_RESTART=0
if ! bindu-studio access-control list 2>/dev/null | awk '{print $1}' | grep -qx "${BINDU_SVC_USER}" || [[ ! -f "${ENV_FILE}" ]]; then
  SVC_PASS="Mb9$(openssl rand -hex 12)xQ"
  bindu-studio access-control add-user \
    --username "${BINDU_SVC_USER}" \
    --password "${SVC_PASS}" \
    --role application \
    --yes
  cat > "${ENV_FILE}" <<EOF
BINDU_AUTH_USER=${BINDU_SVC_USER}
BINDU_AUTH_PASS=${SVC_PASS}
MADRIDBUS_ARTIFACTS_DIR=${ARTIFACTS_DIR}
EOF
  chmod 600 "${ENV_FILE}"
  unset SVC_PASS
  NEED_RESTART=1
else
  echo "  • User '${BINDU_SVC_USER}' and ${ENV_FILE} already configured."
fi

if [[ "${NEED_RESTART}" -eq 1 ]]; then
  echo "  • Restarting bindu-root.service to load updated accessControlConfig..."
  systemctl --user restart bindu-root.service
  for _ in $(seq 1 30); do
    if curl -fsS --cacert "${CA_FILE}" https://127.0.0.1:8444/api/v1/ca.crt >/dev/null 2>&1; then
      break
    fi
    sleep 0.5
  done
fi

echo "[4/5] Installing systemd --user service (${UNIT_FILE})..."
cat > "${UNIT_FILE}" <<EOF
[Unit]
Description=MAS-MadridBusTwin BFF Bindu Gateway & 3D Digital Twin Viewer
After=network-online.target bindu-root.service
Wants=bindu-root.service

[Service]
Type=simple
WorkingDirectory=${TOOLS_DIR}
EnvironmentFile=${ENV_FILE}
ExecStart=${TOOLS_DIR}/bin/madridbus-gateway \\
  --listen 127.0.0.1:8789 \\
  --artifacts-dir ${ARTIFACTS_DIR} \\
  --saved-stops ${SAVED_STOPS_FILE} \\
  --bindu-mqtt 127.0.0.1:1885 \\
  --bindu-sql https://127.0.0.1:8444/api/v1/messages/sql \\
  --bindu-ca ${CA_FILE} \\
  --public-readonly
Restart=always
RestartSec=3

[Install]
WantedBy=default.target
EOF

systemctl --user daemon-reload
systemctl --user enable --now madridbus-gateway.service
sleep 1

echo "[5/5] Verifying local health..."
curl -fsS http://127.0.0.1:8789/healthz && echo ""
