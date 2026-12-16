# MAS-MadridBusTwin — Technical Architecture & Engineering Dossier

> **Solution ID:** `madrid-bus-twin-mas` | **Version:** `1.3.0` | **Platform:** Bindu Sovereign AI Fabric `1.0.8` | **Core Stack:** Pure Go Stdlib + `bindunet/sdk` + MapLibre GL JS `4.7.1` + deck.gl `9.0.35`

---

## 1. Executive Summary

**MAS-MadridBusTwin** is a declarative, event-driven **3D Urban Digital Twin & Predictive Transit Multi-Agent System** for the city of Madrid, built natively on **Bindu (`1.0.8`)**.

Instead of relying on monolithic batch ETL scripts, external Python ML runtimes, or heavy third-party GIS/CGO dependencies, the entire platform is implemented in **pure Go standard library** (plus `bindunet/sdk`) and **declarative Bindu JSON artifacts** (`MessageTypes`, `CEL Reactors`, `REST Reactors`, `Dashboards`, `MASSolutionSet`).

### What the System Delivers End-to-End

1. **100% City-Scale 3D Catastro Digital Twin (`28900-MADRID`):**
   - Streaming ZIP + GML parser (`bindu-madridbus-plugin/catastro.go`) transforming Spain's official Catastro INSPIRE 3D dataset (`A.ES.SDGC.BU.28900.zip`) from `EPSG:25830` (ETRS89 / UTM 30N) to `WGS84`.
   - Generates **`811,691` 3D buildings** partitioned into **`481` spatial grid tiles** (`0.01° × 0.01°`) under `data/artifacts/buildings_tiles/` outside the SQLite message ledger.
2. **Complete EMT Madrid Transit Network & Live Telemetry (`238` Lines, `4,939` Stops):**
   - Parses `transitEMT.zip` (`gtfs.go`) into `gtfs_catalog.json` (`238` lines including *Búho* `N*` and `C1`/`C2`, `4,939` stops, `474` shapes, `35,374` trips).
   - Fuses **keyless GTFS-RT `servicealerts/proto`** (via a pure-Go protobuf wire decoder in `emt_live.go`) with **MobilityLabs OpenAPI v2/v3** (`madridbus-emt-login` + `madridbus-emt-stop-arrives` REST reactors) on a **20-second cadence**.
   - Runs a deterministic stop-dwell state machine (`MOVING` → `DWELLING_AT_STOP` → `DEPARTING`) and tracks per-vehicle daily & route dwell KPIs (`BusVehicleTripStats`).
3. **OSM Directed Road Graph & BPR Traffic Interpolation (`bindu-traffic-graph-plugin`):**
   - Offline graph builder (`tools/cmd/build-madrid-graph`, `tools/pkg/trafficgraph/builder.go`) fuses OpenStreetMap road geometry, EMT bus routes, and Madrid Informo loop detectors (`pm.xml`) into `madrid_traffic_graph.json` (`12 MB`) and `madrid_bus_corridors.geojson` (`6.0 MB`) using a bounded **Network-IDW sparse weight matrix `W`** (`700 m` radius).
   - Live 5-minute traffic engine (`graph_engine.go`) ingests Informo `pm.xml` + Madrid Open Data road incidents (`202062-0-trafico-incidencias-viapublica.xml`) and evaluates congestion via the **Bureau of Public Roads (BPR)** travel-time model with bus-lane priority (`BusLaneGamma = 0.35` vs `SharedLaneGamma = 1.0`).
4. **Pure-Go GBDT ML Delay Predictor with Online Auto-Retraining & EMT Alert Fusion:**
   - Extracts a **19-feature vector** (`DelayMLFeatures` in `ml_predictor.go`) combining BPR physics, corridor traffic percentiles (`mean`, `p90`, `max`, `ring`, `delta_carga_15m`), bus-lane coverage, Informo incidents, cyclical time-of-day (`sin`/`cos`), **observed route & daily stop dwell times** (`route_avg_dwell_sec`, `daily_avg_dwell_sec` from `vehicle_daily_stats.json`), and **5 Spanish NLP alert-fusion features** (`alert_fusion.go`: `manifestacion`, `acto_religioso`, `corte_obras`, `evento_deportivo`, `evento_sociocultural`, `incidente`, `desvio`), emitting temporal hold-out BPR-vs-GBDT evaluation (`MLModelMetrics`).
   - Runs a **35-tree Gradient Boosted Decision Tree (`GBDT`)** (`max_depth=4`, `lr=0.08`) in pure Go (`ml_trainer.go`), bootstrapping from a 1,400-sample Madrid domain prior and automatically retraining in the background as real `BusStopArrival` observations accumulate in `ml_observations.jsonl` (`>= 50` initial, every `+100` observations, `10 min` cooldown, pure real data at `>= 200` samples), with atomic model replacement (`delay_ml_model.json`).
5. **Semantic AI Reactors & Guarded BFF Assistant (Bindu `1.0.8`):**
   - Two `AISemanticReactorSet` reactors (`poc_semantic_reactor_config.json`): `madridbus-delay-semantic-advisor` (`BusDelayAlert` → `BusDelayAdvisory`) and `madridbus-interactive-query-advisor` (`BusQueryRequest` → `BusQueryReply`), defaulting to local **Ollama** (`qwen2.5:0.5b` / `qwen2.5:3b`) and supporting **OpenAI**, **Anthropic Claude** (`/v1/messages`), or **Google Gemini** via Bindu's encrypted vault (`secret:<KEY>`).
   - `madridbus-gateway` enriches queries with deterministic GTFS route/stop context (`assistant_context.go`), filters out-of-domain / unsupported POI queries, accelerates repeat questions with a 2-level `SHA-256` + `SimHash` semantic cache (`assistant_cache.go`), and enforces a startup & runtime AI kill-switch (`--ai-enabled`, `GET/POST /api/v1/assistant/status`).
6. **Hardened BFF Gateway & Self-Hosted 3D WebGL Viewer (`127.0.0.1:8789`):**
   - `madridbus-gateway` isolates Bindu credentials and SQL/MQTTS endpoints from browsers, embeds **MapLibre GL JS `4.7.1`** and **deck.gl `9.0.35`** locally with **SRI SHA-384** hashes and strict `script-src 'self'` CSP, and supports `--public-readonly` mode for safe exposure via Cloudflare Tunnel.
   - Interactive 3D UI with `FOLLOW_CRUISE` ↔ `STOP_OVERVIEW` ↔ `FREE_ORBIT` camera modes, real-time corridor traffic overlay, ML delay badges, per-vehicle route/daily dwell analytics, multi-line filters, saved-stop ETAs, a dedicated AI chat tab, active visitor metrics (`/api/v1/visitors`), and a 6-step animated GIF tour (`static/tour/*.gif`).

---

## 2. End-to-End System Architecture

```mermaid
flowchart LR
    subgraph EXT["External Data & Live Feeds"]
        CAT["Catastro INSPIRE 3D\n(28900-MADRID ZIP/GML)"]
        GTFS["EMT GTFS Static\n(transitEMT.zip)"]
        EMTRT["EMT GTFS-RT\n(servicealerts/proto)"]
        EMTAPI["MobilityLabs OpenAPI\nv2 / v3 (Auth + Arrivals)"]
        OSM["OpenStreetMap\nRoad Network"]
        INF["Informo Madrid\npm.xml + incidencias.xml"]
    end

    subgraph ART["Outside-Ledger Artifacts (data/artifacts/)"]
        TILES["buildings_tiles/\n481 tiles · 811,691 buildings"]
        CATJSON["gtfs_catalog.json\n238 lines · 4,939 stops"]
        GRAPH["traffic/madrid_traffic_graph.json\n+ madrid_bus_corridors.geojson"]
        MLMOD["traffic/delay_ml_model.json\n+ ml_observations.jsonl"]
        VSTATS["vehicle_daily_stats.json"]
    end

    subgraph BPR["Bindu Level 2 BPR Plugins (Go)"]
        P1["bindu-madridbus-plugin\n(20s transit-poll-tick)"]
        P2["bindu-traffic-graph-plugin\n(5m traffic-poll-tick + event-driven)"]
    end

    subgraph CORE["Bindu Core Fabric (1.0.8)"]
        MQTT["MQTTS (8883) / WSS (8084)\n& SQLite Bounded Ledger"]
        CEL["7 Google CEL Reactors\n(Materializers, Cooldowns, Alerts)"]
        REST["2 REST Reactors\n(EMT Login + Stop Arrivals)"]
        SEM["2 Semantic AI Reactors\n(Ollama / OpenAI / Claude / Gemini)"]
        VAULT["Encrypted Secrets Vault\n(EMT_*, LLM API Keys)"]
    end

    subgraph GW["BFF & 3D WebGL Client"]
        BFF["madridbus-gateway\n(127.0.0.1:8789 · --public-readonly\nAI Cache · Kill-Switch · Visitors)"]
        UI["MapLibre GL JS 4.7.1 + deck.gl 9.0.35\n(3D Map · AI Chat Tab · 6-Step GIF Tour)"]
    end

    CAT --> P1
    GTFS --> P1
    EMTRT --> P1
    P1 --> TILES
    P1 --> CATJSON
    P1 --> VSTATS

    OSM --> GRAPH
    INF --> GRAPH
    CATJSON --> GRAPH
    GRAPH --> P2
    INF --> P2
    P2 <--> MLMOD

    VAULT --> REST
    EMTAPI <--> REST
    REST -->|EMTSessionToken| P1
    P1 <-->|Raw/Twin/Alerts/Stats| MQTT
    P2 <-->|Traffic/Predictions| MQTT
    MQTT <--> CEL
    MQTT <--> SEM
    VAULT --> SEM

    MQTT <-->|MQTTS + Query API| BFF
    TILES --> BFF
    CATJSON --> BFF
    GRAPH --> BFF
    BFF --> UI
```

---

## 3. Repository & Component Map

| Component / Path | Bindu Level / Role | Key Responsibilities |
| :--- | :--- | :--- |
| [`solution.json`](../solution.json) | Level 3 — Manifest | `MASSolutionSet` (`madrid-bus-twin-mas@1.3.0`) declaring all 20 message types, 7 CEL reactors, 2 REST reactors, 2 BPR plugins, and 7 dashboards. |
| [`poc_message_types.json`](../poc_message_types.json) | Level 0 — Schemas | Ephemeral (`persist: false`) vs. bounded (`retentionMode: "count"`) schemas for telemetry, twins, traffic, ML predictions, and alerts. |
| [`poc_cel_reactor_config.json`](../poc_cel_reactor_config.json) | Level 2 — CEL | Sub-microsecond twin materializers, 30-minute SQL cooldown delay detector, WhatsApp bridge, and ML/traffic alert triggers. |
| [`poc_rest_reactor_config.json`](../poc_rest_reactor_config.json) | Level 2 — REST | MobilityLabs v3 scheduled auth (`0 */5 * * * *`) using `secret('EMT_EMAIL')`/`secret('EMT_PASSWORD')` and v2 stop-arrivals reactor. |
| [`poc_semantic_reactor_config.json`](../poc_semantic_reactor_config.json) | Level 2 — Semantic AI | Bindu `1.0.8` `AISemanticReactorSet` (`madridbus-delay-semantic-advisor`, `madridbus-interactive-query-advisor`) supporting Ollama or OpenAI/Anthropic/Gemini via `secret:<KEY>`. |
| [`poc_dashboards.json`](../poc_dashboards.json) | Level 2 — Console | 7 native Bindu Console dashboards (`madridbus-fleet-geolocagram`, `madridbus-live-fleet`, `madridbus-stop-arrivals`, `madridbus-batch-runs`, `madridbus-whatsapp-audit`, `madridbus-vehicle-trip-stats`, `madridbus-traffic-ml-observability`). |
| [`bindu-madridbus-plugin/`](../bindu-madridbus-plugin) | Level 2 — Go BPR | Catastro 3D tiling, EMT GTFS catalog, GTFS-RT protobuf service alerts, 20s live twin ticker, and `BusVehicleTripStats` dwell tracker. |
| [`bindu-traffic-graph-plugin/`](../bindu-traffic-graph-plugin) | Level 2 — Go BPR | OSM BPR traffic interpolation, Informo Madrid XML ingestion, EMT alert NLP fusion, pure-Go GBDT ML delay prediction & auto-retraining. |
| [`tools/cmd/build-madrid-graph/`](../tools/cmd/build-madrid-graph) | Offline CLI | Builds `madrid_traffic_graph.json` (directed OSM graph + sparse IDW matrix `W`) and `madrid_bus_corridors.geojson`. |
| [`tools/cmd/madridbus-gateway/`](../tools/cmd/madridbus-gateway) | BFF & 3D UI | Hardened Go HTTP server (`127.0.0.1:8789`), Bindu mTLS/MQTT client, trajectory interpolator, and embedded 3D WebGL app. |
| [`deploy_mas_solution.sh`](../deploy_mas_solution.sh) | Level 4 — Ops | Isolated `--dry-run` temp-sandbox preflight gate + non-destructive `* merge --yes` deployment script. |
| [`docs/LIVE_ISO_AUDIT_REPORT.md`](./LIVE_ISO_AUDIT_REPORT.md) | Conformance | Automated `bindu-studio iso audit` dossier (6/6 ISO/IEC standards conformant). |

---

## 4. Deep-Dive into Subsystems

### 4.1. Catastro INSPIRE 3D Spatial Tiling (`bindu-madridbus-plugin/catastro.go`)

- **Source:** Official Spanish Dirección General del Catastro INSPIRE dataset (`A.ES.SDGC.BU.28900.zip`).
- **Coordinate Transformation:** Pure-Go `EPSG:25830` (UTM Zone 30N, ETRS89) → `WGS84` (`lat`, `lon`) projection without GDAL/PROJ or CGO.
- **Bounded Storage Strategy:** Instead of bloating Bindu's SQLite ledger with 811k polygon geometries, the streaming ZIP/GML parser partitions all **`811,691` buildings** into **`481` spatial grid tiles** (`DefaultBuildingGridDeg = 0.01°`) under `data/artifacts/buildings_tiles/` plus `buildings_index.json`, emitting only a lightweight `BatchIngestionRun` summary into Bindu.

### 4.2. EMT Transit Network, Live Telemetry & Dwell Analytics (`gtfs.go`, `emt_live.go`, `trip_tracker.go`)

- **Static Network:** `transitEMT.zip` is parsed into `data/artifacts/gtfs_catalog.json` (`86 MB`), covering **`238` bus lines**, **`4,939` stops**, **`474` shapes**, and **`35,374` scheduled trips**.
- **Pure-Go GTFS-RT Protobuf Decoder:** `emt_live.go` decodes `https://openapi.emtmadrid.es/v1/bus/servicealerts/proto` directly from protobuf wire format without generated `protoc` codegen bloat, emitting `TransitAlertEvent` messages.
- **MobilityLabs OpenAPI v2/v3 Integration:**
  - `madridbus-emt-login` REST reactor authenticates every 5 minutes using Bindu's encrypted vault secrets (`EMT_EMAIL`, `EMT_PASSWORD`) and publishes ephemeral `EMTSessionToken` (`persist: false`).
  - `bindu-madridbus-plugin` clamps negative EMT `DistanceBus`/`ETA` sentinels to satisfy strict JSON schema validation, attaches deterministic `$id`, `$when`, `$producer`, and `$where` geo-coordinates (`RawBusTelemetry` → `BusVehicleTwin`), and deduplicates unchanged vehicle/arrival ticks with a 60s heartbeat fallback.
- **Stop-Dwell State Machine & Daily KPIs (`trip_tracker.go`):**
  - Tracks every active bus across `MOVING` → `DWELLING_AT_STOP` → `DEPARTING`.
  - Computes `BusVehicleTripStats` (`persist: true`, `retentionMode: "count"`, `retentionValue: 3` per `$producer` vehicle) with `current_route_stops_done`, `current_route_avg_dwell_sec`, `current_route_max_dwell_sec`, `day_routes_completed`, `day_avg_dwell_sec`, `current_route_stops_json`, and `past_routes_json`, persisted across restarts in `data/artifacts/vehicle_daily_stats.json`.

### 4.3. OSM Directed Graph & BPR Traffic Engine (`tools/pkg/trafficgraph/`, `bindu-traffic-graph-plugin/graph_engine.go`)

1. **Offline Graph Construction (`build_madrid_graph`):**
   - Ingests Madrid's OSM road network (edges with `length_m`, `maxspeed_kmh`, `t0_sec`, `highway`, `has_bus_lane`, `bearing_deg`), snaps Informo Madrid loop sensors (`pm.xml`) onto directed edges, and precomputes a **sparse Network-IDW weight matrix `W`** within a bounded graph radius (`700 m`).
   - Maps all EMT GTFS route sequences onto directed OSM edge chains (`RouteSequence`), producing `madrid_traffic_graph.json` and `madrid_bus_corridors.geojson`.
2. **Live BPR Congestion & Travel-Time Model (`graph_engine.go`):**
   - Every 5 minutes (`0 */5 * * * *`), fetches live Informo loop readings (`pm.xml`: `intensidad`, `ocupacion`, `carga`, `nivel_servicio`, `velocidad_kmh`) and public-road incidents (`202062-0-trafico-incidencias-viapublica.xml`).
   - Incidents within proximity of an edge apply an elevated load floor (`IncidentCargaFloor = 75.0`).
   - Propagates sensor `carga` across road edges via sparse matrix `W` and computes edge travel time using a **bus-lane-aware Bureau of Public Roads (BPR)** function:
     - `DefaultBPRAlpha = 1.15`, `DefaultBPRBeta = 3.0`
     - `BusLaneGamma = 0.35` (dedicated bus lanes attenuate general traffic congestion) vs. `SharedLaneGamma = 1.0`.
   - Emits `TrafficSensorSnapshot` (`persist: false`), delta-compressed `CorridorTrafficState` (`persist: true`, `retentionMode: "count"`, `retentionValue: 5`, `DeltaCargaThreshold = 3.0`, capped at `MaxCorridorDeltaEdges = 200`), and `BusDelayPrediction` (`retentionMode: "count"`, `retentionValue: 5`, capped at `MaxDelayPredictions = 50` per cycle).

### 4.4. Pure-Go GBDT ML Delay Predictor, Online Retraining & EMT Alert Fusion

Implemented entirely in pure Go (`ml_predictor.go`, `ml_trainer.go`, `alert_fusion.go`):

- **19-Feature Vector (`DelayMLFeatures`):**
  - *Traffic & Corridor Physics (9):* `bpr_delay_sec`, `route_t0_sec`, `mean_carga`, `p90_carga`, `max_carga`, `ring_carga`, `delta_carga_15m`, `bus_lane_coverage`, `informo_incident_pct`.
  - *EMT Alert NLP Fusion (5):* `has_emt_alert`, `emt_alert_impact`, `emt_alert_active_now`, `emt_alert_lines_norm`, `emt_alert_stop_match`.
  - *Temporal Cyclical (3):* `hour_sin`, `hour_cos`, `is_weekend`.
  - *Observed Stop Dwell (2):* `route_avg_dwell_sec`, `daily_avg_dwell_sec`.
- **Spanish NLP Alert Classifier (`alert_fusion.go`):**
  - Normalizes Spanish diacritics and extracts affected line tokens, time windows (`de HH:MM a HH:MM`), and street/plaza/avenue tokens from `TransitAlertEvent`.
  - Categorizes alerts with calibrated impact weights: `manifestacion` (`1.00`), `acto_religioso` (`0.90`), `corte_obras` (`0.85`), `evento_deportivo` (`0.80`), `incidente` (`0.75`), `evento_sociocultural` (`0.70`), `desvio` (`0.65`), `otro` (`0.40`).
- **GBDT Training & Continuous Auto-Retraining (`ml_trainer.go`, `main.go`):**
  - Trains an ensemble of **`35` regression trees** (`max_depth = 4`, `learning_rate = 0.08`, `min_samples_leaf = 12`, `subsample = 0.85`, model version `gbdt-madrid-v2-*`) predicting residual delay over the BPR physical baseline.
  - **Cold-start & Transition:** Uses `1,400` domain-calibrated Madrid bootstrap prior samples (`carga` in `0–100` matching production Informo scale) when real observations `< 200` (upweighting real samples 2×), then switches to pure real observations (`<= 12,000` sliding window) once `>= 200` real samples are collected. Legacy `v1` models on disk auto-migrate atomically on load.
  - **Background Auto-Retrain Loop:** Logs live `LIVE_EMT_API` stop-to-stop `BusStopArrival` ground-truth delay observations (ignoring `GTFS_SCHEDULE_TWIN` synthetic ticks) to `ml_observations.jsonl` (auto-rotated at `32 MB`). Triggers non-blocking background retraining when `num_real >= 50`, growth `>= 100` new observations, and `10 min` cooldown has elapsed, writing `delay_ml_model.json` atomically.
  - Emits `BusDelayPrediction` (with `predicted_delay_sec`, `predicted_delay_p90_sec`, `ml_confidence`, `ml_model_version`, `alert_category`, `matched_streets`, and human-readable `prediction_explanation`).

---

## 5. Declarative Bindu Fabric: Message Types & Reactors

### 5.1. Bounded vs. Ephemeral Message Types (`poc_message_types.json`)

| Message Type | Persist | Retention | Purpose |
| :--- | :---: | :--- | :--- |
| `RawBusTelemetry`, `RawStopArrival`, `EMTSessionToken`, `TransitPollTrigger`, `TrafficPollTrigger`, `TrafficSensorSnapshot` | `false` | Ephemeral | High-frequency raw ingestion & triggers that never bloat SQLite. |
| `BusVehicleTwin` | `true` | `count` | Materialized live 3D bus state (position, bearing, speed, dwell state, next stop ETA). |
| `BusStopArrival` | `true` | `count` | Materialized stop arrival ETAs & distances (`DistanceBus` clamped `>= 0`). |
| `BusVehicleTripStats` | `true` | `count` | Per-vehicle route progress, completed stops, and daily/route dwell KPIs. |
| `CorridorTrafficState` | `true` | `count` | Delta-updated OSM corridor congestion & travel-time multipliers. |
| `BusDelayPrediction` | `true` | `count` | Fused BPR + GBDT + EMT-alert delay forecasts with P90 & confidence. |
| `BusDelayAlert` | `true` | `count` | Actionable delay alerts (`WARNING` / `CRITICAL`) triggered by CEL reactors. |
| `BusDelayAdvisory` | `true` | `count` | Semantic AI operational summaries generated from `BusDelayAlert`. |
| `BusQueryRequest`, `BusQueryReply` | `true` | `count` | Interactive AI Bus Assistant request/reply pairs (`$correlation_id` isolated). |
| `TransitAlertEvent` | `true` | `count` | Decoded GTFS-RT service alerts & delay events. |
| `BatchIngestionTrigger`, `BatchIngestionRun`, `BusLineCatalog` | `true` | `count` | Batch Catastro/GTFS ingestion lifecycle & 238-line catalog. |
| `SendWhatsAppRequest`, `SendWhatsAppResult`, `SystemCronJob` | `true` | `count` | Optional WhatsApp alert bridge audit & scheduling. |

### 5.2. CEL & REST Reactors

- **`madridbus-vehicle-twin-materializer`** (`RawBusTelemetry` → `BusVehicleTwin`): Sub-millisecond twin materialization keyed by `vehicle_id`.
- **`madridbus-arrival-twin-materializer`** (`RawStopArrival` → `BusStopArrival`): Materializes stop arrivals keyed by `stop_id:line_id:vehicle_id`.
- **`madridbus-delay-alert-detector`** (`BusVehicleTwin` → `TransitAlertEvent`): Detects `>= 40 min` delays with a **30-minute SQL cooldown** per vehicle/line.
- **`madridbus-whatsapp-alert-bridge`** (`TransitAlertEvent` → `SendWhatsAppRequest`): Optional WhatsApp bridge (`notify_whatsapp: false` by default).
- **`madridbus-traffic-delay-alert`** (`BusDelayPrediction` → `BusDelayAlert`): Fires when `predicted_delay_sec >= 300` (5 min) on low bus-lane corridors (`< 50%`) or incident-affected routes; classifies `CRITICAL` at `>= 480s` (8 min).
- **`madridbus-traffic-semantic-trigger`** (`BusDelayPrediction` → `BusDelayAlert`): Marks severe incident-linked delays (`>= 480s` + `affected_by_incident`) with `requires_semantic_ai: true`.
- **`madridbus-emt-login`** & **`madridbus-emt-stop-arrives`**: Declarative REST reactors interfacing with MobilityLabs OpenAPI v3/v2.

### 5.3. Semantic AI Reactors (`poc_semantic_reactor_config.json`, Bindu `1.0.8`)

- **`madridbus-delay-semantic-advisor`** (`BusDelayAlert` → `BusDelayAdvisory`): Summarizes severe corridor/route delays with `max_concurrency: 1` and `inference_timeout: 45s` (`qwen2.5:0.5b` by default).
- **`madridbus-interactive-query-advisor`** (`BusQueryRequest` → `BusQueryReply`): Answers natural-language Madrid urban bus queries using strict domain `system_instruction` guardrails and deterministic GTFS/live context injected by the BFF (`qwen2.5:3b` by default, `inference_timeout: 60s`).
- **Local & Cloud LLM Support:** Bindu `1.0.8` `AISemanticReactorSet` supports `"openai"` (local Ollama `/v1/chat/completions`, OpenAI, or Google Gemini OpenAI-compatible endpoint), `"anthropic"` (native `/v1/messages` with `x-api-key` and `tool_use`), and `"typesafe"`, resolving credentials via `api_key_secret: "secret:<KEY>"` without plaintext keys in JSON.

---

## 6. Hardened BFF Gateway & 3D WebGL Viewer (`madridbus-gateway`)

`madridbus-gateway` (`tools/cmd/madridbus-gateway/`, default `127.0.0.1:8789`) acts as a strict **Backend-for-Frontend (BFF)** isolating Bindu mTLS/MQTTS/SQL endpoints and credentials from browsers.

### HTTP API Surface

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/healthz` | `GET` | Gateway liveness, Bindu connectivity, and active twin/traffic mode status. |
| `/api/v1/network` | `GET` | Serves EMT 238-line shapes and 4,939 stops from `gtfs_catalog.json`. |
| `/api/v1/buildings` | `GET` | Spatial-bbox query over the 481 Catastro 3D building tiles. |
| `/api/v1/twin/state` | `GET` | Live interpolated `BusVehicleTwin` positions, dwell states, and active `TransitAlertEvent`s. |
| `/api/v1/vehicle/stats` | `GET` | Per-vehicle `BusVehicleTripStats` (completed stops, route/daily avg dwell, past routes). |
| `/api/v1/stops/saved` | `GET`/`POST`/`DELETE` | Saved favorite stops with live `BusStopArrival` ETAs (disabled in `--public-readonly`). |
| `/api/v1/traffic/corridors` | `GET` | Static/cached OSM bus corridor GeoJSON (`madrid_bus_corridors.geojson`). |
| `/api/v1/traffic/state` | `GET` | Live `CorridorTrafficState`, `BusDelayPrediction`, and `BusDelayAlert` overlay state. |
| `/api/v1/traffic/ml-metrics` | `GET` | Read-only latest `MLModelMetrics` snapshot (Bindu SQL or `delay_ml_model.json` fallback). |
| `/api/v1/assistant/query` | `POST` | Guarded AI Bus Assistant (`assistant_context.go` + 2-level `SHA-256`/`SimHash` cache in `assistant_cache.go` + MQTTS `request-reply`; returns `503 ai_disabled` when AI kill-switch is off). |
| `/api/v1/assistant/status` | `GET`/`POST` | Reports AI Assistant runtime status (`ai_enabled`); `POST` toggles AI On/Off at runtime (blocked with `403` in `--public-readonly`). |
| `/api/v1/visitors` | `GET` | Tracks and returns active visitor sessions & recent user activity (`visitor_metrics.go`). |
| `/api/v1/alerts/test-whatsapp` | `POST` | Manual WhatsApp bridge test trigger (disabled in `--public-readonly`). |

### Frontend Security & UX Highlights

- **Self-Hosted Assets:** MapLibre GL JS `4.7.1` (BSD-3-Clause) and deck.gl `9.0.35` (MIT) served from `/static/` with **SRI SHA-384** verification and strict `script-src 'self'` CSP (zero external JS CDNs).
- **3D & Operational UX:** Extruded 3D Catastro buildings over OpenStreetMap / OpenFreeMap vector tiles, 3D bus meshes with `FOLLOW_CRUISE` ↔ `STOP_OVERVIEW` ↔ `FREE_ORBIT` camera modes, color-coded corridor congestion overlay, ML delay & confidence badges, per-vehicle stop-halo analytics, a dedicated AI Chat tab with request lock & kill-switch banner, and a 6-step animated GIF interactive tour (`static/tour/step1_map.gif` .. `step6_assistant.gif`).

---

## 7. Security, Verification & ISO/IEC Conformance

- **ISO/IEC Conformance (`docs/LIVE_ISO_AUDIT_REPORT.md`):** Automated `bindu-studio iso audit` verified **6/6** standards as **CONFORMANT**:
  - `IEC-62443-4-2` (90%), `IEC-62443-4-1` (95%), `ISO/IEC 25010` (95%), `ISO/IEC 42001` (85%), `ISO/IEC 27001` (85%), `ISO 19111` (85%).
- **Automated Preflight & Race Testing:**
  - `./deploy_mas_solution.sh --dry-run` validates all schemas, CEL expressions, REST configs, plugins, and dashboards inside an isolated temporary `--base-dir` sandbox before touching `bindu-root`.
  - Pure-Go `-race` unit/regression test suites across `bindu-madridbus-plugin`, `bindu-traffic-graph-plugin`, and `tools` (`pkg/twinstate`, `pkg/trafficgraph`, `pkg/bindumqtt`, `cmd/madridbus-gateway`), plus headless Chrome CDP E2E tests (`tools/tests/cdp_test.go`).
  - `bindu-studio security audit` (`govulncheck`) call-graph reachability verification.
