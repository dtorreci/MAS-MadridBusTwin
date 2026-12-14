#!/usr/bin/env bash
# Monitor de estado de Bindu Root (solo mecanismos oficiales: systemd, CLI y API REST).
# Uso:
#   ./tools/scripts/bindu_monitor.sh
#   BINDU_AUTH='usuario:clave' ./tools/scripts/bindu_monitor.sh --watch 5
#   ./tools/scripts/bindu_monitor.sh --auth 'usuario:clave' --full

set -euo pipefail

BASE_DIR="${BINDU_BASE_DIR:-$HOME/.bindu/root}"
SQL_URL="${BINDU_SQL_URL:-https://127.0.0.1:8444/api/v1/messages/sql}"
CONSOLE_URL="${BINDU_CONSOLE_URL:-https://127.0.0.1:8080/console/login.html}"
AUTH="${BINDU_AUTH:-}"
WATCH_INTERVAL=0
FULL_CHECK=0

usage() {
  cat <<'EOF'
Uso: bindu_monitor.sh [opciones]

Opciones:
  -w, --watch [SEG]   Refresca cada SEG segundos (por defecto 5 si no se indica)
  -a, --auth USER:PW  Credenciales para /api/v1/messages/sql (o usar env BINDU_AUTH)
  -b, --base-dir DIR  Directorio base de Bindu (por defecto ~/.bindu/root)
  -f, --full          Incluye bindu-studio config-state (tarda ~2s extra)
  -h, --help          Muestra esta ayuda
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -w|--watch)
      if [[ $# -ge 2 && "$2" =~ ^[0-9]+$ ]]; then
        WATCH_INTERVAL="$2"
        shift 2
      else
        WATCH_INTERVAL=5
        shift
      fi
      ;;
    -a|--auth)
      AUTH="${2:-}"
      shift 2
      ;;
    -b|--base-dir)
      BASE_DIR="${2:-}"
      shift 2
      ;;
    -f|--full)
      FULL_CHECK=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Opción desconocida: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

human_bytes() {
  local bytes="${1:-0}"
  awk -v b="$bytes" 'BEGIN {
    split("B KB MB GB TB", u, " ");
    i = 1;
    while (b >= 1024 && i < 5) { b /= 1024; i++ }
    printf "%.1f %s", b, u[i]
  }'
}

render_once() {
  local now
  now="$(date '+%Y-%m-%d %H:%M:%S %Z')"

  echo "=================================================================="
  echo " BINDU MONITOR — $now"
  echo "=================================================================="

  # 1. Servicio y proceso bindu-root
  local svc_state="desconocido"
  if command -v systemctl >/dev/null 2>&1; then
    svc_state="$(systemctl --user is-active bindu-root 2>/dev/null || true)"
    [[ -z "$svc_state" ]] && svc_state="inactivo"
  fi

  local root_pid
  root_pid="$(pgrep -x bindu-root | head -n1 || true)"

  local active_ver="?"
  if [[ -n "$root_pid" ]]; then
    local exe_path
    exe_path="$(readlink -f "/proc/$root_pid/exe" 2>/dev/null || true)"
    if [[ "$exe_path" =~ /releases/([^/]+)/ ]]; then
      active_ver="${BASH_REMATCH[1]}"
    fi
  fi
  if [[ "$active_ver" == "?" && -f "$BASE_DIR/releases/active.json" ]]; then
    active_ver="$(python3 -c "import json; d=json.load(open('$BASE_DIR/releases/active.json')); print(d.get('version') or d.get('active_version') or '?')" 2>/dev/null || echo "?")"
  fi
  echo "[Servicio]"
  echo "  systemd (user): $svc_state | release activa: $active_ver | base: $BASE_DIR"
  if [[ -n "$root_pid" ]]; then
    local ps_line
    ps_line="$(ps -p "$root_pid" -o pid=,%cpu=,%mem=,rss=,etime= 2>/dev/null || true)"
    read -r _p cpu mem rss_kb etime <<<"$ps_line"
    local rss_h
    rss_h="$(human_bytes $((rss_kb * 1024)))"
    local child_cnt
    child_cnt="$(pgrep -P "$root_pid" 2>/dev/null | wc -l || echo 0)"
    echo "  bindu-root PID: $root_pid | CPU: ${cpu}% | RAM: $rss_h (${mem}%) | Uptime: $etime | Hijos: $child_cnt"
  else
    echo "  bindu-root PID: NO EN EJECUCIÓN"
  fi

  # 2. Memoria del sistema y top 3 procesos
  echo
  echo "[Sistema & Top RAM]"
  free -h | awk 'NR==2{printf "  RAM: %s usada / %s total (disponible: %s)\n", $3, $2, $7} NR==3{printf "  Swap: %s usada / %s total\n", $3, $2}'
  ps -eo pid,%cpu,%mem,rss,comm --sort=-rss --no-headers | head -n 3 | while read -r pid cpu mem rss comm; do
    printf "  Top: %-18s PID=%-7s RAM=%-9s (%s%%) CPU=%s%%\n" "$comm" "$pid" "$(human_bytes $((rss * 1024)))" "$mem" "$cpu"
  done

  # 3. Disco: SQLite + WAL + Spools (solo stat/du, sin abrir la BD)
  echo
  echo "[Almacenamiento & Colas]"
  local data_dir="$BASE_DIR/runtime/data"
  for f in bindu_messages.db bindu_messages.db-wal bindu_messages.db-shm; do
    if [[ -f "$data_dir/$f" ]]; then
      local sz
      sz="$(stat -c%s "$data_dir/$f" 2>/dev/null || echo 0)"
      printf "  %-24s %s\n" "$f:" "$(human_bytes "$sz")"
    fi
  done
  for d in spool-sql spool-routing; do
    if [[ -d "$data_dir/$d" ]]; then
      local dsz dcnt
      dsz="$(du -sh "$data_dir/$d" 2>/dev/null | awk '{print $1}')"
      dcnt="$(find "$data_dir/$d" -maxdepth 2 -type f 2>/dev/null | wc -l)"
      printf "  %-24s %s (%s archivos)\n" "$d/:" "$dsz" "$dcnt"
    fi
  done

  # 4. Consola HTTPS
  echo
  echo "[Consola & API]"
  local http_res
  http_res="$(curl -sk -o /dev/null -w "HTTP %{http_code} (%{time_total}s)" --max-time 3 "$CONSOLE_URL" 2>/dev/null || echo "ERROR conexión")"
  echo "  Consola ($CONSOLE_URL): $http_res"

  # 5. Estado de ingesta y retención via API SQL oficial
  if [[ -n "$AUTH" ]]; then
    local sql_json
    sql_json="$(curl -sk -u "$AUTH" --max-time 8 -X POST "$SQL_URL" \
      -H 'Content-Type: application/json' \
      -d '{"sql":"SELECT COUNT(*) AS total_msgs, MAX(\"$arriveTime\") AS max_arrive, CAST((julianday('\''now'\'') - julianday(MAX(\"$arriveTime\"))) * 86400 AS INTEGER) AS lag_sec, SUM(CASE WHEN \"$type\" IN ('\''BatchIngestionTrigger'\'','\''BatchIngestionRun'\'','\''BusLineCatalog'\'','\''BusVehicleTwin'\'','\''BusStopArrival'\'','\''TransitAlertEvent'\'','\''BusVehicleTripStats'\'','\''CorridorTrafficState'\'','\''BusDelayPrediction'\'','\''BusDelayAlert'\'','\''MLModelMetrics'\'') AND datetime(\"$when\") < datetime('\''now'\'', '\''-24 hours'\'') THEN 1 ELSE 0 END) AS madrid_older_24h FROM v_messages"}' 2>/dev/null || true)"
    if [[ -n "$sql_json" ]]; then
      python3 - "$sql_json" <<'PY'
import json, sys
try:
    d = json.loads(sys.argv[1])
    if not d.get("success"):
        print(f"  SQL API error: {d.get('message')} — {d.get('details')}")
    else:
        row = d["details"]["rows"][0]
        lag = row.get("lag_sec")
        lag_str = f"{lag}s" if lag is not None else "?"
        print(f"  Mensajes en ledger: {row.get('total_msgs')} | Último arriveTime: {row.get('max_arrive')} (lag: {lag_str})")
        print(f"  MAS-MadridBusTwin >24h: {row.get('madrid_older_24h')}")
except Exception as e:
    print(f"  SQL API parse error: {e}")
PY
    else
      echo "  SQL API: sin respuesta ($SQL_URL)"
    fi
  else
    echo "  SQL API: omitida (pasa --auth user:pass o define BINDU_AUTH)"
  fi

  # 6. Config state opcional (--full)
  if [[ "$FULL_CHECK" -eq 1 && -n "$AUTH" ]] && command -v bindu-studio >/dev/null 2>&1; then
    echo
    echo "[Config State]"
    bindu-studio config-state --auth "$AUTH" 2>/dev/null | grep -E '^(bindu-root:|Component|---|system-config|mesh|plugins|access-control|  ℹ️)' | sed 's/^/  /' || true
  fi
}

if [[ "$WATCH_INTERVAL" -gt 0 ]]; then
  while true; do
    clear
    render_once
    echo
    echo "Refrescando cada ${WATCH_INTERVAL}s (Ctrl+C para salir)..."
    sleep "$WATCH_INTERVAL"
  done
else
  render_once
fi
