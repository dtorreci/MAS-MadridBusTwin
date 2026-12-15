# AGENTS.md — Agent Context & Engineering Guide for `MAS-MadridBusTwin`

## AVISO OBLIGATORIO — Actualización a Bindu 1.0.6

Bindu ha sido actualizado a la versión **1.0.6** (`release_label=1.0.6`, `build_sha=db3f23fe`).
Antes de modificar, validar o desplegar esta solución, **todos los agentes deben leer y atenerse estrictamente a toda la documentación oficial de Bindu 1.0.6**:

- Índice de documentación por perfil: `/home/dtorreci/.bindu/root/releases/1.0.6/public/console/docs/Bindu Docs Navigation by Profile.md`
- Guía maestra para agentes: `/home/dtorreci/.bindu/root/releases/1.0.6/public/console/docs/AGENTS.md`
- Documentación completa de la release: `/home/dtorreci/.bindu/root/releases/1.0.6/public/console/docs/` y `/home/dtorreci/.bindu/root/releases/1.0.6/README.md`
- SDK oficial BPR Go: `/home/dtorreci/.bindu/root/releases/1.0.6/sdk/`

## REGLA DURA — Convivencia: tu solución no puede degradar a las demás

Todas las soluciones comparten motor, colas y ledger. Una regla lenta o una ráfaga
tuya puede hacer que OTRAS soluciones pierdan entregas, y tus pruebas en solitario
no lo mostrarán. Detalle: ../BINDU_CONVIVENCIA.md

1. context_query: filtra por "$type", usa LIMIT ≤ 100 y no envuelvas "$when" ni
   "$arriveTime" en datetime(). Objetivo: ≤ 50 ms la consulta, p95 ≤ 25 ms la regla.
2. No pongas context_query en reglas de tipos que llegan en bloque.
3. Presupuesto de ráfaga: mensajes del bloque × coste por mensaje ≤ 1 s.
4. Los plugins emiten solo lo que ha cambiado, y reparten los lotes en el tiempo.
5. Antes de dar un cambio por bueno, ejecútalo con el resto del ecosistema activo y
   comprueba que no aparecen timeouts nuevos ("channel full") en ningún tipo.
6. Si no puedes cumplirlo, no despliegues: avisa al usuario. Tampoco lo resuelvas
   recortando información sin su permiso.

No arregles soluciones existentes que la incumplan sin que el usuario lo pida: se
conservan como caso de reproducción.

> **Purpose:** This file gives AI coding agents and autonomous collaborators an immediate, accurate mental model of what `MAS-MadridBusTwin` does, how it is structured, its non-negotiable architectural invariants, and how to build, test, and validate changes safely.

---

## 1. What This Project Is

**MAS-MadridBusTwin** (`solution_id: madrid-bus-twin-mas`, `v1.3.0`) is a declarative, event-driven **3D Urban Digital Twin & Predictive Transit Multi-Agent System** for Madrid, built on **Bindu Sovereign AI Fabric (`v0.52.520`)**.

In short, it fuses:
1. **100% of Madrid's 3D Catastro (`28900-MADRID`)** — `811,691` buildings partitioned into `481` spatial tiles.
2. **100% of EMT Madrid's bus network** — `238` lines (including *Búho* `N*` and `C1`/`C2`), `4,939` stops, `474` shapes, `35,374` trips.
3. **Live Transit Telemetry & Alerts** — 20s polling combining keyless GTFS-RT `servicealerts/proto` and MobilityLabs OpenAPI v2/v3 arrivals, driving a stop-dwell state machine (`MOVING` → `DWELLING_AT_STOP` → `DEPARTING`) and daily/route KPIs (`BusVehicleTripStats`).
4. **OSM Directed Road Graph & BPR Traffic Engine** — 5m polling of Madrid Informo loop detectors (`pm.xml`) + road incidents (`incidencias-viapublica.xml`), propagated over a sparse `700 m` Network-IDW matrix `W` with bus-lane-aware Bureau of Public Roads (BPR) physics (`BusLaneGamma = 0.35` vs. `SharedLaneGamma = 1.0`).
5. **Pure-Go GBDT ML Delay Predictor & EMT Alert Fusion** — A 19-feature, 35-tree Gradient Boosted Decision Tree (`max_depth=4`, `lr=0.08`) incorporating observed route/daily stop dwell times (`vehicle_daily_stats.json`), Spanish NLP alert classification (`manifestacion`, `acto_religioso`, `corte_obras`, etc.), hold-out BPR-vs-GBDT evaluation (`MLModelMetrics`), and background auto-retraining from live `BusStopArrival` observations.
6. **Hardened BFF Gateway & 3D WebGL Viewer** — `madridbus-gateway` (`127.0.0.1:8789`) serving self-hosted MapLibre GL JS `4.7.1` + deck.gl `9.0.35` with `--public-readonly` support.

---

## 2. Non-Negotiable Architectural Invariants

Agents working in this repository **MUST** respect these rules:

1. **Pure Go Stdlib + `bindunet/sdk` Only:**
   - Do **not** introduce CGO, Python ML runtimes, Node.js build pipelines, or heavy third-party GIS/protobuf/ML dependencies. Protobuf GTFS-RT decoding, `EPSG:25830 → WGS84` projection, GML parsing, BPR graph math, and GBDT training/inference are all pure Go.
2. **Bindu Official Mechanisms Only (No Direct SQLite Access):**
   - Never query or mutate `~/.bindu/**/runtime/data/*.db` directly with `sqlite3` or custom scripts. Always interact with Bindu via `bindu-studio` CLI, MQTTS/WSS, or `/api/v1/...` endpoints.
3. **Bounded Ledger vs. Outside-Ledger Artifacts:**
   - High-frequency raw events (`RawBusTelemetry`, `RawStopArrival`, `EMTSessionToken`, `TransitPollTrigger`, `TrafficPollTrigger`, `TrafficSensorSnapshot`) **must** remain `persist: false`.
   - Materialized twins (`BusVehicleTwin`, `BusStopArrival`, `BusVehicleTripStats`, `CorridorTrafficState`, `BusDelayPrediction`, `BusDelayAlert`) use `retentionMode: "count"`.
   - Large spatial/ML payloads (`buildings_tiles/`, `gtfs_catalog.json`, `madrid_traffic_graph.json`, `madrid_bus_corridors.geojson`, `delay_ml_model.json`, `ml_observations.jsonl`, `vehicle_daily_stats.json`) live under `data/artifacts/`, never inside SQLite.
4. **Zero Secrets in Files or Browser:**
   - EMT credentials (`EMT_EMAIL`, `EMT_PASSWORD`) live exclusively in Bindu's encrypted secrets vault (`secret('...')` in `poc_rest_reactor_config.json`).
   - `madridbus-gateway` isolates all Bindu credentials/SQL from the browser, enforces `script-src 'self'` CSP with SRI SHA-384 hashes on local static JS/CSS, and disables mutating routes when `--public-readonly` is active.
5. **Atomic Artifact Writes & Safe Caching:**
   - ML model updates (`delay_ml_model.json`) and stats (`vehicle_daily_stats.json`) must be written atomically (temp file + rename).
   - When modifying `tools/cmd/madridbus-gateway/static/app.js` or `app.css`, verify cache-busting query versions in `ui.go`.

---

## 3. Repository Map for Agents

| Path | What Lives Here |
| :--- | :--- |
| `solution.json` | Level 3 `MASSolutionSet` manifest (`madrid-bus-twin-mas@1.3.0`). |
| `poc_message_types.json` | All 20 Bindu message schemas & retention policies (including `MLModelMetrics`). |
| `poc_cel_reactor_config.json` | 7 Google CEL reactors (twin materializers, 30m SQL cooldown delay alert, WhatsApp bridge, ML/traffic alert triggers, ML drift guard). |
| `poc_rest_reactor_config.json` | 2 REST reactors (`madridbus-emt-login`, `madridbus-emt-stop-arrives`). |
| `poc_dashboards.json` | 7 native Bindu Console dashboards. |
| `deploy_mas_solution.sh` | Preflight `--dry-run` sandbox + non-destructive `* merge --yes` deployer. |
| `bindu-madridbus-plugin/` | BPR plugin #1: `catastro.go`, `gtfs.go`, `emt_live.go`, `trip_tracker.go`, `main.go`. |
| `bindu-traffic-graph-plugin/` | BPR plugin #2: `graph_engine.go`, `ml_predictor.go`, `ml_trainer.go`, `alert_fusion.go`, `main.go`. |
| `tools/pkg/trafficgraph/` | Offline OSM + Informo + GTFS graph & sparse IDW matrix `W` builder. |
| `tools/pkg/twinstate/` | Trajectory interpolator, artifact loaders, saved stops, vehicle daily stats. |
| `tools/pkg/bindumqtt/` | Pure-Go Bindu MQTTS client. |
| `tools/cmd/build-madrid-graph/` | CLI to regenerate `madrid_traffic_graph.json` and `madrid_bus_corridors.geojson`. |
| `tools/cmd/madridbus-gateway/` | BFF HTTP server (`127.0.0.1:8789`) + embedded 3D WebGL frontend (`static/`). |
| `tools/tests/` | `e2e_test.go` and headless Chrome `cdp_test.go`. |
| `docs/ARCHITECTURE.md` | Full technical architecture dossier. |
| `docs/LIVE_ISO_AUDIT_REPORT.md` | Automated `bindu-studio iso audit` conformance report (6/6 standards). |

---

## 4. Essential Commands (Build, Test, Validate)

Always run these after making changes:

```bash
# 1. Offline Bindu preflight gate (uses an isolated temp --base-dir sandbox)
./deploy_mas_solution.sh --dry-run

# 2. Go race-detector test suites
(cd bindu-madridbus-plugin && go test -race -count=1 ./...)
(cd bindu-traffic-graph-plugin && go test -race -count=1 ./...)
(cd tools && go test -race -count=1 ./pkg/... ./cmd/...)

# 3. Security & ISO conformance audits
bindu-studio security audit --dir ./bindu-madridbus-plugin
bindu-studio security audit --dir ./bindu-traffic-graph-plugin
bindu-studio security audit --dir ./tools
bindu-studio iso audit --base-dir .
```

### Known Gotchas
- **Negative EMT Sentinels:** MobilityLabs APIs occasionally return negative `DistanceBus` or `ETA` sentinel values; keep clamping logic in `bindu-madridbus-plugin` intact so `BusStopArrival` schema validation never rejects payloads.
- **REST Reactor Payloads:** `madridbus-emt-stop-arrives` expects a JSON string body and must not inject `$producer` into `BusStopArrival` fields.
- **ML Cold Start vs. Real Data:** `bindu-traffic-graph-plugin` uses a 1,400-sample Madrid prior until `ml_observations.jsonl` reaches `200` real observations (`MinRealObsForPureReal`), with background retraining gated by `MinRealObsForAutoTrain = 50`, `RetrainObsGrowthStep = 100`, and `RetrainMinCooldown = 10m`.
