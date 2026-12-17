# MAS-MadridBusTwin — 3D Live Digital Twin for Madrid & EMT Bus Network

[![Bindu Fabric](https://img.shields.io/badge/Bindu%20Fabric-v1.0.8-0f766e.svg)](#)
[![Core](https://img.shields.io/badge/Core-Pure%20Go%20Stdlib-1d4ed8.svg)](#)
[![Coverage](https://img.shields.io/badge/Madrid-811k%20Catastro%203D%20%2B%20238%20EMT%20Lines-15803d.svg)](#)
[![ISO Conformance](https://img.shields.io/badge/ISO%2FIEC-6%2F6%20Conformant-0369a1.svg)](./docs/LIVE_ISO_AUDIT_REPORT.md)

**A declarative, event-driven 3D Urban Digital Twin & Predictive Transit Multi-Agent System built on Bindu (`1.0.8`) covering Madrid's Catastro INSPIRE 3D buildings (`811,691` buildings across `481` spatial tiles) and the EMT Madrid bus network (`238` lines, `4,939` stops), with a self-hosted OpenStreetMap + MapLibre GL JS + deck.gl 3D viewer, real-time traffic/ML delay prediction, and a guarded AI Bus Assistant.**

> **Architecture & ISO/IEC Conformance:** See [`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md) for the complete technical dossier and [`docs/LIVE_ISO_AUDIT_REPORT.md`](./docs/LIVE_ISO_AUDIT_REPORT.md) for the automated `bindu-studio iso audit` conformance dossier.

---

## 1. What This Is & How to Use It (Non-Technical Guide)

**MAS-MadridBusTwin** turns Madrid's public bus network and city traffic into a **live 3D interactive map** with an **AI transit assistant**:

- **Live 3D Map of Madrid:** Explore 3D buildings across the entire city together with buses moving along their routes, color-coded street traffic, and live arrival times at each stop.
- **Interactive 6-Step GIF Tour (`Guía`):** Click the **Tour / Guía** button in the top bar of the web app to open a 6-step visual walkthrough with animated GIFs showing how to filter lines, inspect a bus, follow it in 3D, check stop arrivals, view traffic & ML delays, and use the AI Assistant.
- **AI Bus Assistant (Dedicated Chat Tab):** Ask questions in plain Spanish about Madrid urban buses—such as *"¿Cuánto tiempo tardo desde Plaza Castilla a Atocha en el 27?"*, *"¿Hay retrasos activos ahora?"*, or *"¿Qué paradas tiene la línea 14?"*.
  - *Strict Focus & Guardrails:* The assistant is locked to Madrid urban bus service, routes, stops, delays, and traffic incidents. Off-topic questions (shopping, weather, general chat) or external POI lookups (e.g., finding a supermarket) are politely declined.
  - *Fast Repeat Answers:* Repeated or very similar questions are served quickly from a built-in 2-level smart cache without waiting for the AI model every time.
  - *AI On/Off Switch:* Operators can enable or disable the AI Assistant at startup or live from the control bar when running in operator mode.
- **Traffic & Delay Predictions:** Combines Madrid's street loop sensors (*Informo*), road incidents, and EMT service alerts to highlight congested corridors and predict bus delays minutes ahead.
- **Public Demo Mode vs. Operator Mode:**
  - In **Public Read-Only Mode** (`--public-readonly`), visitors can freely explore the 3D map, filter lines, view delays, and ask the AI Assistant, while favorite stops stay private in their own browser (`localStorage`) and operator actions (WhatsApp alert tests, AI kill-switch toggles) are disabled.
  - In **Operator Mode**, transit staff also see live active visitor counts, can manage shared saved stops, toggle the AI Assistant, and trigger WhatsApp alert tests.

---

## 2. Technical Overview (Bindu 1.0.8 Architecture)

`MAS-MadridBusTwin` replaces monolithic offline batch workflows with a real-time, event-driven Bindu `1.0.8` Multi-Agent System:

- **Full-City 3D Catastro Ingestion (`28900-MADRID`):** Pure-Go streaming GML parser (`archive/zip` + `encoding/xml` + `EPSG:25830 → WGS84`) transforming Spain's official Catastro INSPIRE 3D dataset (`A.ES.SDGC.BU.28900.zip`) into `481` spatial grid tiles under `data/artifacts/buildings_tiles/` served on demand outside the SQLite message ledger.
- **Complete EMT Madrid Transit Network & Live Telemetry:** Parses `transitEMT.zip` (`238` lines including *Búho* `N*` and `C1`/`C2`, `4,939` stops, `474` shapes, `35,374` trips), fuses live GTFS-RT `servicealerts/proto` (pure-Go protobuf wire decoder) with MobilityLabs OpenAPI v2/v3 arrivals (`LIVE_EMT_API`) on a 20-second cadence, and drives a deterministic stop-dwell state machine (`MOVING` → `DWELLING_AT_STOP` → `DEPARTING`).
- **Bounded Digital Twins & Daily Vehicle KPIs:** `bindu-madridbus-plugin` emits ephemeral `RawBusTelemetry` and `RawStopArrival` (`persist: false`), materialized in sub-millisecond CEL reactors into bounded `BusVehicleTwin` (`count=100`) and `BusStopArrival` (`count=40`), plus incremental per-vehicle `BusVehicleTripStats` (`count=100`) tracking completed stops, current-route vs. full-day average dwell time, and past routes today.
- **OSM Directed Traffic Graph & BPR Interpolation (`bindu-traffic-graph-plugin`):** Builds a directed OpenStreetMap road graph with Informo Madrid (`pm.xml`) loop-detector snapping and a bounded Network-IDW sparse weight matrix `W` (`700 m` radius), fuses live road incidents (`incidencias-viapublica.xml`), and evaluates bus-lane-aware Bureau of Public Roads (BPR) corridor congestion (`BusLaneGamma = 0.35` vs `SharedLaneGamma = 1.0`).
- **Pure-Go GBDT ML Delay Predictor & EMT Alert Fusion:** Extracts a 19-feature vector (`DelayMLFeatures`) combining BPR physics, corridor traffic percentiles, observed route & daily stop dwell times (`vehicle_daily_stats.json`), Spanish NLP classification of EMT `TransitAlertEvent`s (`manifestacion`, `acto_religioso`, `corte_obras`, etc.), and cyclical time-of-day, running a 35-tree GBDT ensemble with temporal hold-out BPR-vs-GBDT evaluation (`MLModelMetrics`) and background auto-retraining from live `BusStopArrival` observations (`ml_observations.jsonl` → atomic `delay_ml_model.json`).
- **Semantic AI Reactors (`AISemanticReactorSet` on Bindu 1.0.8):**
  - `madridbus-delay-semantic-advisor` (`BusDelayAlert` → `BusDelayAdvisory`) and `madridbus-interactive-query-advisor` (`BusQueryRequest` → `BusQueryReply`).
  - Defaults to local **Ollama** (`qwen2.5:0.5b` / `qwen2.5:3b`), and in Bindu `1.0.8` also supports Cloud LLM providers (**OpenAI**, **Anthropic Claude** native `/v1/messages`, and **Google Gemini** OpenAI-compatible endpoint) using `secret:<KEY>` from Bindu's encrypted secrets vault.
- **Self-Hosted 3D WebGL Viewer & BFF Gateway (`127.0.0.1:8789`):** `madridbus-gateway` isolates Bindu credentials and SQL/MQTTS endpoints from browsers, embeds **MapLibre GL JS `4.7.1`** (BSD-3-Clause) and **deck.gl `9.0.35`** (MIT) locally with SRI SHA-384 hashes and strict `script-src 'self'` CSP over **OpenStreetMap / OpenFreeMap** (ODbL). Includes `FOLLOW_CRUISE` ↔ `STOP_OVERVIEW` ↔ `FREE_ORBIT` camera modes, corridor traffic & ML observability overlays, per-vehicle route/daily dwell analytics, `--public-readonly` mode, deterministic GTFS route context (`assistant_context.go`), 2-level `SHA-256` + `SimHash` semantic cache (`assistant_cache.go`), runtime/startup AI kill-switch (`--ai-enabled`, `MADRIDBUS_AI_ENABLED`, `GET/POST /api/v1/assistant/status`), active visitor tracking (`/api/v1/visitors`), and the 6-step animated GIF tour (`static/tour/*.gif`).
- **Optional WhatsApp Alert Bridge:** Declarative CEL delay detector (`>= 40 min` with 30-minute SQL cooldown) and WhatsApp notification bridge configurable to your target recipient (`[Phone-here]`, disabled by default with `notify_whatsapp: false`).

---

## 3. Repository Layout

| Path | Bindu Level / Role | Description |
| :--- | :--- | :--- |
| [`docs/ARCHITECTURE.md`](./docs/ARCHITECTURE.md) | Architecture | Full technical dossier: Mermaid dataflow, BPR traffic graph, pure-Go GBDT ML & alert fusion, and API reference. |
| [`docs/LIVE_ISO_AUDIT_REPORT.md`](./docs/LIVE_ISO_AUDIT_REPORT.md) | Conformance | Automated `bindu-studio iso audit` dossier (IEC 62443-4-1/4-2, ISO/IEC 25010, 42001, 27001, ISO 19111). |
| [`poc_message_types.json`](./poc_message_types.json) | Level 0 — Schemas | Ephemeral (`RawBusTelemetry`, `RawStopArrival`, `EMTSessionToken`, `TrafficSensorSnapshot`) + bounded (`BusVehicleTwin`, `BusStopArrival`, `BusVehicleTripStats`, `CorridorTrafficState`, `BusDelayPrediction`, `BusDelayAlert`, `TransitAlertEvent`, `BatchIngestionRun`, `BusLineCatalog`, `BusQueryRequest`, `BusQueryReply`, `BusDelayAdvisory`). |
| [`poc_cel_reactor_config.json`](./poc_cel_reactor_config.json) | Level 2 — CEL | Twin materializers, 30-min SQL cooldown delay detector, traffic/ML delay alert reactors, and optional WhatsApp alert bridge. |
| [`poc_rest_reactor_config.json`](./poc_rest_reactor_config.json) | Level 2 — REST | MobilityLabs OpenAPI v3 scheduled login (`cron: 0 */5 * * * *`, `secret('EMT_EMAIL')`/`secret('EMT_PASSWORD')`) & v2 stop arrivals reactor. |
| [`poc_semantic_reactor_config.json`](./poc_semantic_reactor_config.json) | Level 2 — Semantic AI | Bindu `1.0.8` `AISemanticReactorSet` (`madridbus-delay-semantic-advisor`, `madridbus-interactive-query-advisor`) supporting Ollama or OpenAI/Anthropic/Gemini via `secret:<KEY>`. |
| [`poc_dashboards.json`](./poc_dashboards.json) | Level 2 — Console | 7 native Bindu Console dashboards (2D fleet map on `BusVehicleTwin`, live fleet, stop arrivals, vehicle route/daily dwell KPIs, batch runs, alert audit, and Traffic & ML Delay Observability). |
| [`solution.json`](./solution.json) | Level 3 — Manifest | Declarative `MASSolutionSet` (`madrid-bus-twin-mas@1.3.0`). |
| [`deploy_mas_solution.sh`](./deploy_mas_solution.sh) | Level 4 — Ops | Isolated `--dry-run` preflight sandbox + non-destructive `* merge --yes` deployment. |
| [`bindu-madridbus-plugin/`](./bindu-madridbus-plugin) | Level 2 — Go BPR | Pure-Go stdlib + `bindunet/sdk` BPR plugin (Catastro 3D tiling, EMT GTFS catalog, GTFS-RT protobuf service alerts, 20s live twin ticker). |
| [`bindu-traffic-graph-plugin/`](./bindu-traffic-graph-plugin) | Level 2 — Go BPR | Pure-Go stdlib + `bindunet/sdk` BPR plugin (Informo `pm.xml` + incidents BPR interpolation, EMT alert NLP fusion, 35-tree GBDT ML predictor & auto-retraining). |
| [`tools/`](./tools) | BFF Gateway & CLI | Pure-Go stdlib `build-madrid-graph`, `bindumqtt`, `twinstate`, `trafficgraph`, `madridbus-gateway` (`127.0.0.1:8789`) with embedded 3D viewer, `--public-readonly` mode, systemd installer, and CDP E2E tests. |

---

## 4. Quick Start & Deployment

### Step 1 — Offline Validation & Unit Tests
```bash
# Full offline Bindu preflight gate (isolated temp --base-dir sandbox)
./deploy_mas_solution.sh --dry-run

# Go race tests (both BPR plugins + BFF gateway)
(cd bindu-madridbus-plugin && go test -race -count=1 ./...)
(cd bindu-traffic-graph-plugin && go test -race -count=1 ./...)
(cd tools && go test -race -count=1 ./pkg/... ./cmd/...)

# Vulnerability & ISO conformance audits
bindu-studio security audit --dir ./bindu-madridbus-plugin
bindu-studio security audit --dir ./bindu-traffic-graph-plugin
bindu-studio security audit --dir ./tools
bindu-studio iso audit --base-dir .
```

### Step 2 — Configure Encrypted Secrets (EMT & Optional Cloud LLM)
Store your MobilityLabs credentials inside Bindu's encrypted vault via stdin (never in plaintext files):
```bash
printf '%s' '<EMT_EMAIL>' | bindu-studio secrets set EMT_EMAIL --stdin --yes
printf '%s' '<EMT_PASSWORD>' | bindu-studio secrets set EMT_PASSWORD --stdin --yes
bindu-studio secrets validate --json
```
*(Without `EMT_*` secrets, `deploy_mas_solution.sh` skips merging `poc_rest_reactor_config.json` and the digital twin runs in `GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS` mode using schedule interpolation + keyless `servicealerts/proto`.)*

To switch `poc_semantic_reactor_config.json` from local Ollama to a Cloud LLM in Bindu `1.0.8` (OpenAI, Anthropic Claude, or Google Gemini), store the API key in the same vault (`OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, or `GEMINI_API_KEY`) and reference `api_key_secret: "secret:<KEY>"` in the reactor definition.

### Step 3 — Deploy MAS Solution to `bindu-root`
```bash
./deploy_mas_solution.sh --auth <user:pass> --yes
```

### Step 4 — Install & Start the BFF Gateway & 3D Viewer (`127.0.0.1:8789`)
```bash
./tools/scripts/install_gateway_service.sh
```
This script builds `madridbus-gateway`, exports Bindu's Root CA via `bindu-studio tls export-ca`, provisions a least-privilege `madridbus-gw` (`role: application`) user, and starts `madridbus-gateway.service` in `--public-readonly` mode on `http://127.0.0.1:8789`. You can disable the AI Assistant at startup with `--ai-enabled=false` (or `MADRIDBUS_AI_ENABLED=false`), or toggle it at runtime in operator mode via the UI or `POST /api/v1/assistant/status`.

### Step 5 — Verify Live Health
```bash
bindu-studio plugin list --auth <user:pass>
bindu-studio solution list --auth <user:pass>
bindu-studio message-samples export --types BusVehicleTwin,BusStopArrival --auth <user:pass> | head -n 30
curl -fsS http://127.0.0.1:8789/healthz
```
Open **`http://127.0.0.1:8789/`** (or your Cloudflare Tunnel hostname pointing to `http://127.0.0.1:8789`) in your browser to explore Madrid's live 3D bus digital twin.

---

## 5. Attribution & Open-Source Licenses

- **Map data:** © [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors (ODbL 1.0), vector tiles via [OpenFreeMap](https://openfreemap.org/).
- **3D buildings:** Dirección General del Catastro — INSPIRE `28900-MADRID`.
- **Transit data:** EMT Madrid MobilityLabs & CRTM Open Data (GTFS / GTFS-RT).
- **Frontend rendering:** [MapLibre GL JS](https://maplibre.org/) `4.7.1` (BSD-3-Clause) and [deck.gl](https://deck.gl/) `9.0.35` (MIT), self-hosted with SRI SHA-384 verification.

---

## License

Required Notice: Copyright (c) 2026 dtorreci (https://github.com/dtorreci)

This project is licensed under the **PolyForm Noncommercial License 1.0.0** — see [LICENSE](LICENSE) or <https://polyformproject.org/licenses/noncommercial/1.0.0>.

For commercial licenses or permissions outside the noncommercial scope, please contact **dtorreci** via GitHub (<https://github.com/dtorreci>).
