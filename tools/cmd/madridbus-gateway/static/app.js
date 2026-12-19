const I18N = {
  es: {
    follow_btn: 'Seguir Bus',
    overview_btn: 'Vista Madrid',
    north_zone_btn: 'Zona Norte',
    traffic_btn: 'Tráfico BPR',
    followed_bus_hdr: 'Telemetría Bus 3D',
    no_bus_selected: 'Haz clic en un bus 3D o pulsa "Seguir Bus".',
    lines_hdr: 'Líneas EMT y CRTM',
    line_search_ph: 'Buscar línea o municipio (ej. 1, 151, N101, Alcobendas)...',
    chip_all: 'Todas',
    chip_crtm: 'Interurbanos',
    chip_hubs: 'Troncales',
    chip_night: 'Búhos (N*)',
    saved_stops_hdr: 'Paradas Guardadas',
    stop_search_ph: 'Buscar cualquier parada EMT (ej. 72, Cibeles, Sol)...',
    alerts_hdr: 'Alertas & WhatsApp',
    alerts_hdr_public: 'Alertas de Servicio EMT',
    ai_query_hdr: 'Asistente IA Operativo (Bindu)',
    ai_query_btn: 'Enviar',
    ai_clear_btn: 'Limpiar',
    ai_toggle_on: 'IA: Activa',
    ai_toggle_off: 'IA: Desactivada',
    ai_disabled_banner: 'Asistente IA desactivado temporalmente por el operador.',
    ai_query_ph: 'Pregunta sobre líneas, paradas o retrasos...',
    ai_query_sending: 'Consultando a IA...',
    ai_query_empty: 'Escribe una pregunta sobre líneas o incidencias.',
    ai_welcome_msg: 'Hola. Soy el asistente del gemelo digital de autobuses de Madrid. Pregúntame por líneas, paradas, retrasos o incidencias en tiempo real.',
    ai_you_label: 'Tú',
    ai_bot_label: 'Asistente Bindu',
    ai_sugg_1: '¿Cómo va la línea 27?',
    ai_sugg_2: '¿Hay retrasos activos ahora?',
    ai_sugg_3: 'Estado del tráfico en Castellana',
    test_wa_btn: 'Enviar Alerta Test',
    fly_stop: 'Volar',
    remove_stop: 'Quitar',
    save_stop: '+ Guardar',
    saved_lbl: 'Guardada',
    no_arrivals: 'Sin llegadas próximas en catálogo',
    no_alerts: 'Sin alertas activas en el ledger.',
    lbl_line: 'Línea',
    lbl_speed: 'Velocidad',
    lbl_cur_stop: 'Parada Actual',
    lbl_next_stop: 'Siguiente Parada',
    lbl_source: 'Fuente',
    lbl_eta: 'ETA',
    ledger_yes: 'LEDGER BINDU ACTIVO',
    ledger_no: 'INTERPOLACIÓN GTFS',
    wa_sending: 'Publicando TransitAlertEvent en bindu/in...',
    wa_ok: 'Alerta TEST_ALERT enviada a bindu/in.',
    wa_err: 'Error enviando alerta: ',
    analytics_route_hdr: 'Ruta actual',
    analytics_day_hdr: 'Cómputo del día (mismo bus)',
    analytics_past_hdr: 'Rutas pasadas hoy',
    analytics_stops_done: 'Paradas',
    analytics_avg_dwell: 'Media parada',
    analytics_max_dwell: 'Máx. parada',
    analytics_day_routes: 'Rutas hoy',
    analytics_day_stops: 'Paradas día',
    analytics_day_avg: 'Media día',
    analytics_no_past: 'Sin rutas cerradas todavía hoy',
    analytics_live_badge: 'MEDIDO EN VIVO (EMT)',
    analytics_gtfs_badge: 'ESTIMADO HORARIO (GTFS)',
    analytics_loading: 'Cargando analítica de ruta...',
    tab_bus: 'Bus',
    tab_lines: 'Líneas',
    tab_stops: 'Paradas',
    tab_alerts: 'Alertas',
    tab_assistant: 'Asistente IA',
    tab_assistant_short: 'IA',
    sheet_hide: 'Mapa',
    sheet_show: 'Panel',
    alert_view_map: 'Ver en el mapa',
    alert_follow_bus: 'Seguir bus',
    alert_close: 'Cerrar',
    alert_locate_title: 'Ir a la zona en el mapa',
    alert_no_location: 'Esta alerta no incluye parada, bus ni tramo geolocalizable.',
    alert_loc_bus: 'Ubicado en bus en vivo',
    alert_loc_stop: 'Ubicado en parada',
    alert_loc_corridor: 'Ubicado en tramo vial',
    alert_loc_line: 'Ubicado en recorrido de la línea',
    alert_lbl_line: 'Línea',
    alert_lbl_bus: 'Bus',
    alert_lbl_stop: 'Parada',
    alert_lbl_delay: 'Retraso est.',
    alert_lbl_conf: 'Confianza ML',
    alert_lbl_cat: 'Categoría',
    alert_lbl_incident: 'Incidente vial',
    alert_lbl_updated: 'Actualizada',
    alert_lbl_timestamp: 'Timestamp',
    dwell_moving: 'En ruta',
    dwell_at_stop: 'En parada',
    dwell_departing: 'Saliendo',
    alert_lbl_eta: 'ETA prog. / ML',
    alert_lbl_bus_lane: 'Carril bus',
    alert_lbl_streets: 'Calles afectadas',
    alert_lbl_edge: 'Tramo',
    alert_lbl_type: 'Tipo',
    alert_yes: 'Sí',
    alert_no: 'No',
    status_hdr: 'Estado del Gemelo Digital',
    layers_btn: 'Capas',
    layers_hdr: 'Capas 3D y Leyenda',
    layer_catastro: 'Edificios Catastro 3D',
    layer_traffic: 'Tráfico BPR (Corredores)',
    layer_routes: 'Rutas EMT',
    layer_stops: 'Paradas',
    layer_buses: 'Buses 3D',
    legend_traffic: 'Congestión BPR',
    tab_bus_twin: 'Bus 3D',
    tab_traffic: 'Tráfico & ML',
    tab_traffic_short: 'Tráfico',
    traffic_ml_hdr: 'Observatorio BPR & ML',
    chip_delayed: 'Con retraso ML',
    filter_all: 'Todas',
    filter_ml: 'ML Retrasos',
    filter_emt: 'EMT',
    hud_release: 'Soltar',
    ml_obs_progress: 'Observaciones reales',
    ml_bpr_mae: 'BPR',
    ml_gbdt_mae: 'GBDT',
    traffic_net_hdr: 'Red de Corredores BPR',
    traffic_edges_lbl: 'Tramos',
    traffic_cong_lbl: 'Congest. ≥50%',
    traffic_inc_lbl: 'Incidencias',
    traffic_top_hdr: 'Corredores más congestionados',
    traffic_no_data: 'Esperando datos BPR...',
    bindu_stats_hdr: 'Bindu Ledger · Tiempo Real',
    bindu_rate_lbl: 'msg/min (5m)',
    bindu_5m_lbl: 'Últimos 5m',
    bindu_1h_lbl: 'Última 1h',
    bindu_lat_lbl: 'Latencia media',
    bindu_types_lbl: 'Tipos activos (5m)',
    bindu_by_type_hdr: 'Flujo por tipo de mensaje',
    bindu_no_data: 'Sin mensajes recientes en el ledger.',
    bus_stepper_hdr: 'Secuencia de paradas',
    tour_btn: '? Guía',
    tour_prev: 'Anterior',
    tour_next: 'Siguiente',
    tour_done: 'Finalizar',
    tour_dont_show: 'No volver a mostrar'
  },
  en: {
    follow_btn: 'Follow Bus',
    overview_btn: 'Madrid Overview',
    north_zone_btn: 'North Zone',
    traffic_btn: 'BPR Traffic',
    followed_bus_hdr: '3D Bus Telemetry',
    no_bus_selected: 'Click a 3D bus or press "Follow Bus".',
    lines_hdr: 'EMT & CRTM Lines',
    line_search_ph: 'Filter line or town (e.g. 1, 151, N101, Alcobendas)...',
    chip_all: 'All Lines',
    chip_crtm: 'Interurban (CRTM)',
    chip_hubs: 'Core Hubs',
    chip_night: 'Night Owls',
    saved_stops_hdr: 'Saved Stops',
    stop_search_ph: 'Search any EMT stop (e.g. 72, Cibeles, Sol)...',
    alerts_hdr: 'Alerts & WhatsApp',
    alerts_hdr_public: 'EMT Service Alerts',
    ai_query_hdr: 'Operational AI Assistant (Bindu)',
    ai_query_btn: 'Send',
    ai_clear_btn: 'Clear',
    ai_toggle_on: 'AI: Enabled',
    ai_toggle_off: 'AI: Disabled',
    ai_disabled_banner: 'AI assistant is temporarily disabled by the operator.',
    ai_query_ph: 'Ask about lines, stops, or delays...',
    ai_query_sending: 'Querying AI...',
    ai_query_empty: 'Enter a question about lines or incidents.',
    ai_welcome_msg: 'Hello. I am the Madrid bus digital twin assistant. Ask me about bus lines, stops, delays, or live incidents.',
    ai_you_label: 'You',
    ai_bot_label: 'Bindu Assistant',
    ai_sugg_1: 'How is line 27 doing?',
    ai_sugg_2: 'Are there active delays right now?',
    ai_sugg_3: 'Traffic status on Castellana',
    test_wa_btn: 'Send Test Alert',
    fly_stop: 'Fly to Stop',
    remove_stop: 'Remove',
    save_stop: '+ Save',
    saved_lbl: 'Saved',
    no_arrivals: 'No upcoming arrivals in window',
    no_alerts: 'No active alerts in ledger.',
    lbl_line: 'Line',
    lbl_speed: 'Speed',
    lbl_cur_stop: 'Current Stop',
    lbl_next_stop: 'Next Stop',
    lbl_source: 'Source',
    lbl_eta: 'ETA',
    ledger_yes: 'BINDU LEDGER BACKED',
    ledger_no: 'GTFS INTERPOLATION',
    wa_sending: 'Publishing TransitAlertEvent to bindu/in...',
    wa_ok: 'TEST_ALERT published to bindu/in.',
    wa_err: 'Alert dispatch failed: ',
    analytics_route_hdr: 'Current Route',
    analytics_day_hdr: 'Full-Day Aggregate (Same Bus)',
    analytics_past_hdr: 'Past Routes Today',
    analytics_stops_done: 'Stops Done',
    analytics_avg_dwell: 'Avg Stop Time',
    analytics_max_dwell: 'Max Stop Time',
    analytics_day_routes: 'Past Trips',
    analytics_day_stops: 'Day Stops',
    analytics_day_avg: 'Daily Avg Stop',
    analytics_no_past: 'No completed trips yet today',
    analytics_live_badge: 'LIVE MEASURED (EMT)',
    analytics_gtfs_badge: 'GTFS SCHEDULE EST.',
    analytics_loading: 'Loading route analytics...',
    tab_bus: 'Bus',
    tab_lines: 'Lines',
    tab_stops: 'Stops',
    tab_alerts: 'Alerts',
    tab_assistant: 'AI Chat',
    tab_assistant_short: 'AI',
    sheet_hide: 'Map',
    sheet_show: 'Panel',
    alert_view_map: 'View on map',
    alert_follow_bus: 'Follow bus',
    alert_close: 'Close',
    alert_locate_title: 'Fly to zone on map',
    alert_no_location: 'This alert has no geolocatable stop, bus, or road segment.',
    alert_loc_bus: 'Located at live bus',
    alert_loc_stop: 'Located at stop',
    alert_loc_corridor: 'Located at road segment',
    alert_loc_line: 'Located along line route',
    alert_lbl_line: 'Line',
    alert_lbl_bus: 'Bus',
    alert_lbl_stop: 'Stop',
    alert_lbl_delay: 'Est. delay',
    alert_lbl_conf: 'ML confidence',
    alert_lbl_cat: 'Category',
    alert_lbl_incident: 'Road incident',
    alert_lbl_updated: 'Updated',
    alert_lbl_timestamp: 'Timestamp',
    dwell_moving: 'Moving',
    dwell_at_stop: 'At stop',
    dwell_departing: 'Departing',
    alert_lbl_eta: 'Sched. / ML ETA',
    alert_lbl_bus_lane: 'Bus lane',
    alert_lbl_streets: 'Affected streets',
    alert_lbl_edge: 'Segment',
    alert_lbl_type: 'Type',
    alert_yes: 'Yes',
    alert_no: 'No',
    status_hdr: 'Digital Twin Status',
    layers_btn: 'Layers',
    layers_hdr: '3D Layers & Legend',
    layer_catastro: '3D Catastro Buildings',
    layer_traffic: 'BPR Traffic Corridors',
    layer_routes: 'EMT Routes',
    layer_stops: 'Stops',
    layer_buses: '3D Buses',
    legend_traffic: 'BPR Congestion',
    tab_bus_twin: 'Bus 3D',
    tab_traffic: 'Traffic & ML',
    tab_traffic_short: 'Traffic',
    traffic_ml_hdr: 'BPR & ML Observatory',
    chip_delayed: 'ML Delayed',
    filter_all: 'All',
    filter_ml: 'ML Delays',
    filter_emt: 'EMT',
    hud_release: 'Release',
    ml_obs_progress: 'Real observations',
    ml_bpr_mae: 'BPR',
    ml_gbdt_mae: 'GBDT',
    traffic_net_hdr: 'BPR Corridor Network',
    traffic_edges_lbl: 'Segments',
    traffic_cong_lbl: 'Congest. ≥50%',
    traffic_inc_lbl: 'Incidents',
    traffic_top_hdr: 'Most congested corridors',
    traffic_no_data: 'Waiting for BPR data...',
    bindu_stats_hdr: 'Bindu Ledger · Live Stream',
    bindu_rate_lbl: 'msg/min (5m)',
    bindu_5m_lbl: 'Last 5m',
    bindu_1h_lbl: 'Last 1h',
    bindu_lat_lbl: 'Avg latency',
    bindu_types_lbl: 'Active types (5m)',
    bindu_by_type_hdr: 'Throughput by message type',
    bindu_no_data: 'No recent messages in ledger.',
    bus_stepper_hdr: 'Stop sequence',
    tour_btn: '? Tour',
    tour_prev: 'Previous',
    tour_next: 'Next',
    tour_done: 'Finish',
    tour_dont_show: "Don't show again"
  }
};

const FALLBACK_DARK_STYLE = {
  version: 8,
  name: 'Madrid Dark Canvas Fallback',
  sources: {},
  layers: [
    { id: 'bg', type: 'background', paint: { 'background-color': '#0b1120' } }
  ]
};

const state = {
  lang: 'es',
  cameraMode: 'FREE_ORBIT', // FOLLOW_CRUISE | STOP_OVERVIEW | FREE_ORBIT
  followedVehicleId: null,
  followedVehicleStats: null,
  lastStatsFetchMs: 0,
  lineFilter: new Set(),
  routes: [],
  stops: [],
  shapes: {},
  vehicles: [],
  motion: new Map(),
  staticLayers: null,
  arrivals: [],
  alerts: [],
  trafficCorridors: [],
  trafficEdgeState: {},
  trafficPredictions: [],
  trafficAlerts: [],
  renderedAlerts: [],
  activeAlertModalItem: null,
  highlightedAlertPoint: null,
  mlMetrics: null,
  binduStats: null,
  showCatastroLayer: true,
  showTrafficLayer: true,
  showRoutesLayer: true,
  showStopsLayer: true,
  showBusesLayer: true,
  alertFilter: 'all',
  delayedOnlyFilter: false,
  crtmOnlyFilter: false,
  leftTab: 'lines',
  rightTab: 'stops',
  savedStops: [],
  buildings: { type: 'FeatureCollection', features: [] },
  telemetryMode: 'GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS',
  ledgerBacked: false,
  binduSQLOK: false,
  aiEnabled: true,
  lastLedgerSync: '',
  fallbackStyleApplied: false,
  lastTwinFetchMs: 0
};

let map = null;
let deckOverlay = null;
let buildingFetchTimer = null;

function t(k) {
  return (I18N[state.lang] && I18N[state.lang][k]) || I18N.en[k] || k;
}

function setLang(lang) {
  state.lang = (lang === 'en') ? 'en' : 'es';
  document.documentElement.lang = state.lang;
  const sel = document.getElementById('langSel');
  if (sel) sel.value = state.lang;
  document.querySelectorAll('[data-i18n]').forEach(el => {
    el.textContent = t(el.getAttribute('data-i18n'));
  });
  const ls = document.getElementById('line-filter');
  if (ls) ls.placeholder = t('line_search_ph');
  const ss = document.getElementById('stopSearchInp');
  if (ss) ss.placeholder = t('stop_search_ph');
  const aq = document.getElementById('aiQueryInput');
  if (aq) aq.placeholder = t('ai_query_ph');
  initAssistantChat(false);
  renderBadges();
  renderFollowedBusCard();
  renderSavedStops();
  renderAlerts();
  renderBinduStats();
  renderBinduTicker();
}

function setCameraMode(mode) {
  if (mode !== 'FOLLOW_CRUISE' && mode !== 'STOP_OVERVIEW' && mode !== 'FREE_ORBIT') return;
  state.cameraMode = mode;
  renderBadges();
}

function setLeftTab(tab) {
  state.leftTab = tab;
  document.querySelectorAll('[data-left-tab]').forEach(b => {
    b.classList.toggle('active', b.getAttribute('data-left-tab') === tab);
  });
  document.querySelectorAll('[data-left-panel]').forEach(p => {
    p.classList.toggle('active', p.getAttribute('data-left-panel') === tab);
  });
}

function setRightTab(tab) {
  state.rightTab = tab;
  document.querySelectorAll('[data-right-tab]').forEach(b => {
    b.classList.toggle('active', b.getAttribute('data-right-tab') === tab);
  });
  document.querySelectorAll('[data-right-panel]').forEach(p => {
    p.classList.toggle('active', p.getAttribute('data-right-panel') === tab);
  });
}

function showMapTooltip(info, html) {
  const tt = document.getElementById('mapTooltip');
  if (!tt) return;
  if (!info || !info.object || !html) {
    tt.style.display = 'none';
    return;
  }
  tt.innerHTML = html;
  const x = Math.min(window.innerWidth - 270, Math.max(8, (info.x || 0) + 14));
  const y = Math.min(window.innerHeight - 100, Math.max(8, (info.y || 0) + 14));
  tt.style.left = x + 'px';
  tt.style.top = y + 'px';
  tt.style.display = 'block';
}

function hideMapTooltip() {
  const tt = document.getElementById('mapTooltip');
  if (tt) tt.style.display = 'none';
}

function updateFollowHud() {
  const hud = document.getElementById('followHud');
  if (!hud) return;
  const bus = state.vehicles.find(v => v.vehicle_id === state.followedVehicleId);
  if (!bus || state.cameraMode === 'FREE_ORBIT') {
    hud.style.display = 'none';
    return;
  }
  const lineEl = document.getElementById('followHudLine');
  const titleEl = document.getElementById('followHudTitle');
  const subEl = document.getElementById('followHudSub');
  if (lineEl) {
    lineEl.textContent = bus.line_label || bus.line_id || '--';
    lineEl.style.background = bus.route_color || '#0ea5e9';
  }
  if (titleEl) {
    titleEl.textContent = (bus.vehicle_id || '') + ' · ' + (bus.headsign || '');
  }
  if (subEl) {
    subEl.textContent = Number(bus.speed_kmh || 0).toFixed(1) + ' km/h · ' + formatDwellState(bus.dwell_state);
  }
  hud.style.display = 'flex';
}

function renderBadges() {
  const camEl = document.getElementById('cameraModeBadge');
  if (camEl) {
    camEl.textContent = state.cameraMode;
    camEl.className = 'badge ' + (
      state.cameraMode === 'FOLLOW_CRUISE' ? 'b-ok' :
      state.cameraMode === 'STOP_OVERVIEW' ? 'b-warn' : 'b-acc'
    );
  }
  const telEl = document.getElementById('telemetryBadge');
  if (telEl) {
    telEl.textContent = state.telemetryMode || 'GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS';
    telEl.className = 'badge ' + (state.telemetryMode === 'LIVE_EMT_API' ? 'b-ok' : 'b-acc');
  }
  const ledEl = document.getElementById('ledgerBadge');
  if (ledEl) {
    ledEl.textContent = state.ledgerBacked ? t('ledger_yes') : t('ledger_no');
    ledEl.className = 'badge ' + (state.ledgerBacked ? 'b-ok' : 'b-warn');
  }
  const bCount = (state.buildings && state.buildings.features) ? state.buildings.features.length : 0;
  const summaryText = state.vehicles.length + ' buses · ' + bCount + ' 3D';
  const cntEl = document.getElementById('countsBadge');
  if (cntEl) cntEl.textContent = summaryText;
  const pillSummary = document.getElementById('statusPillSummary');
  if (pillSummary) pillSummary.textContent = summaryText;
  renderBinduStatusBadge();
  const dot = document.getElementById('livePulseDot');
  if (dot) {
    const live = state.telemetryMode === 'LIVE_EMT_API' || state.ledgerBacked;
    dot.style.background = live ? 'var(--ok)' : 'var(--acc)';
    dot.style.boxShadow = live ? '0 0 8px var(--ok)' : '0 0 8px var(--acc)';
  }
  updateFollowHud();
}

function ensureCatastroLayer() {
  if (!map || (!state.styleReady && !map.isStyleLoaded())) return;
  try {
    if (!map.getSource('catastro-buildings')) {
      map.addSource('catastro-buildings', {
        type: 'geojson',
        data: state.buildings
      });
    } else if (state.buildings) {
      map.getSource('catastro-buildings').setData(state.buildings);
    }
    if (!map.getLayer('catastro-buildings-3d')) {
      map.addLayer({
        id: 'catastro-buildings-3d',
        type: 'fill-extrusion',
        source: 'catastro-buildings',
        layout: {
          visibility: state.showCatastroLayer ? 'visible' : 'none'
        },
        paint: {
          'fill-extrusion-color': [
            'interpolate', ['linear'], ['coalesce', ['get', 'height_m'], 10],
            6, '#1e293b',
            20, '#334155',
            45, '#475569',
            80, '#64748b'
          ],
          'fill-extrusion-height': ['coalesce', ['get', 'height_m'], 10],
          'fill-extrusion-base': 0,
          'fill-extrusion-opacity': 0.85
        }
      });
    }
  } catch (_) {}
}

function ensureStopsLayer() {
  if (!map || (!state.styleReady && !map.isStyleLoaded())) return;
  try {
    if (!map.getSource('emt-stops-src')) {
      map.addSource('emt-stops-src', {
        type: 'geojson',
        data: { type: 'FeatureCollection', features: [] }
      });
    }
    if (!map.getLayer('emt-stops-native')) {
      const beforeId = map.getLayer('catastro-buildings-3d') ? 'catastro-buildings-3d' : undefined;
      map.addLayer({
        id: 'emt-stops-native',
        type: 'circle',
        source: 'emt-stops-src',
        layout: {
          visibility: state.showStopsLayer ? 'visible' : 'none'
        },
        paint: {
          'circle-pitch-alignment': 'map',
          'circle-pitch-scale': 'map',
          'circle-radius': [
            'interpolate', ['linear'], ['zoom'],
            12, ['case', ['==', ['get', 'selected'], true], 6, ['==', ['get', 'saved'], true], 5, 2.5],
            15, ['case', ['==', ['get', 'selected'], true], 9, ['==', ['get', 'saved'], true], 7.5, 5],
            17, ['case', ['==', ['get', 'selected'], true], 11, ['==', ['get', 'saved'], true], 9, 7.5]
          ],
          'circle-color': [
            'case',
            ['==', ['get', 'selected'], true], 'rgba(56, 189, 248, 0.25)',
            ['==', ['get', 'saved'], true], 'rgba(245, 158, 11, 0.22)',
            'rgba(255, 255, 255, 0.08)'
          ],
          'circle-stroke-color': [
            'case',
            ['==', ['get', 'selected'], true], '#38bdf8',
            ['==', ['get', 'saved'], true], '#f59e0b',
            ['==', ['get', 'is_crtm'], true], '#10b981',
            'rgba(148, 163, 184, 0.7)'
          ],
          'circle-stroke-width': [
            'case',
            ['==', ['get', 'selected'], true], 2.5,
            ['==', ['get', 'saved'], true], 2,
            1.25
          ]
        }
      }, beforeId);
    }
    if (!state.stopsEventsBound) {
      state.stopsEventsBound = true;
      map.on('mousemove', 'emt-stops-native', (e) => {
        if (!e || !e.features || !e.features.length) return;
        map.getCanvas().style.cursor = 'pointer';
        const p = e.features[0].properties || {};
        showMapTooltip({ x: e.point.x, y: e.point.y }, '<b>Parada ' + esc(p.stop_id) + '</b><div class="tt-sub">' + esc(p.stop_name || '') + '</div>');
      });
      map.on('mouseleave', 'emt-stops-native', () => {
        map.getCanvas().style.cursor = '';
        hideMapTooltip();
      });
      map.on('click', 'emt-stops-native', (e) => {
        if (!e || !e.features || !e.features.length) return;
        const p = e.features[0].properties || {};
        const st = state.stops.find(s => String(s.stop_id) === String(p.stop_id)) || {
          stop_id: p.stop_id,
          stop_name: p.stop_name,
          lat: Number(p.lat),
          lon: Number(p.lon)
        };
        selectStopAndLoadArrivals(st);
      });
    }
  } catch (_) {}
}

function syncStopsLayer() {
  if (!map || (!state.styleReady && !map.isStyleLoaded())) return;
  ensureStopsLayer();
  try {
    if (map.getLayer('emt-stops-native')) {
      map.setLayoutProperty('emt-stops-native', 'visibility', state.showStopsLayer ? 'visible' : 'none');
    }
    const src = map.getSource('emt-stops-src');
    if (!src) return;
    const savedSet = new Set(state.savedStops.map(s => String(s.stop_id)));
    const selId = state.selectedStopId ? String(state.selectedStopId) : '';
    const features = [];
    for (const st of state.stops) {
      const lat = Number(st.lat || st.stop_lat || 0);
      const lon = Number(st.lon || st.stop_lon || 0);
      if (!lat || !lon) continue;
      const id = String(st.stop_id);
      features.push({
        type: 'Feature',
        geometry: { type: 'Point', coordinates: [lon, lat] },
        properties: {
          stop_id: id,
          stop_name: st.stop_name || '',
          lat,
          lon,
          is_crtm: id.startsWith('crtm_') || st.network === 'CRTM',
          selected: selId !== '' && id === selId,
          saved: savedSet.has(id)
        }
      });
    }
    src.setData({ type: 'FeatureCollection', features });
  } catch (_) {}
}

function switchToFallbackStyle() {
  if (!map || state.fallbackStyleApplied) return;
  state.fallbackStyleApplied = true;
  state.styleReady = false;
  try {
    map.setStyle(FALLBACK_DARK_STYLE);
  } catch (_) {}
}

function initMap() {
  if (typeof maplibregl === 'undefined') {
    return;
  }
  try {
    map = new maplibregl.Map({
      container: 'map',
      style: 'https://tiles.openfreemap.org/styles/liberty',
      center: [-3.6931, 40.4193],
      zoom: 15.6,
      pitch: 52,
      bearing: -15,
      antialias: true,
      attributionControl: false
    });
  } catch (_) {
    try {
      map = new maplibregl.Map({
        container: 'map',
        style: FALLBACK_DARK_STYLE,
        center: [-3.6931, 40.4193],
        zoom: 15.6,
        pitch: 52,
        bearing: -15,
        attributionControl: false
      });
    } catch (_) {
      return;
    }
  }

  map.on('error', (e) => {
    // Only fall back when the root basemap style itself fails to load;
    // ignore transient tile/sprite/glyph errors once a style is active.
    if (state.styleReady) return;
    const style = (() => { try { return map.getStyle(); } catch (_) { return null; } })();
    const hasBasemapLayers = style && Array.isArray(style.layers) && style.layers.length > 5;
    if (!hasBasemapLayers && (!e || !e.sourceId)) {
      switchToFallbackStyle();
    }
  });

  map.on('styleimagemissing', (e) => {
    try {
      if (e && e.id && !map.hasImage(e.id)) {
        map.addImage(e.id, { width: 1, height: 1, data: new Uint8Array(4) });
      }
    } catch (_) {}
  });

  map.on('style.load', () => {
    state.styleReady = true;
    ensureCatastroLayer();
    syncStopsLayer();
  });

  map.on('load', () => {
    state.styleReady = true;
    ensureCatastroLayer();
    syncStopsLayer();
    initDeckOverlay();
    scheduleBuildingsFetch();
  });

  // Fallback timer only if external liberty style itself never loaded
  setTimeout(() => {
    if (!map || state.fallbackStyleApplied || state.styleReady || map.isStyleLoaded()) return;
    const style = (() => { try { return map.getStyle(); } catch (_) { return null; } })();
    const hasBasemapLayers = style && Array.isArray(style.layers) && style.layers.length > 5;
    if (!hasBasemapLayers) {
      switchToFallbackStyle();
    }
  }, 12000);

  // Genuine user interaction -> FREE_ORBIT (never triggered by programmatic easeTo/flyTo)
  ['dragstart', 'rotatestart', 'pitchstart', 'wheel'].forEach(evt => {
    map.on(evt, (e) => {
      if (e && e.originalEvent) {
        setCameraMode('FREE_ORBIT');
      }
    });
  });

  map.on('moveend', () => {
    scheduleBuildingsFetch();
    renderDeckLayers();
  });
}

function initDeckOverlay() {
  if (!map || typeof deck === 'undefined' || !deck.MapboxOverlay) return;
  try {
    deckOverlay = new deck.MapboxOverlay({
      interleaved: false,
      layers: []
    });
    map.addControl(deckOverlay);
    renderDeckLayers();
  } catch (_) {
    deckOverlay = null;
  }
}

function hexToRgba(hex, alpha) {
  let h = (hex || '#38bdf8').replace('#', '').trim();
  if (h.length === 3) h = h[0]+h[0]+h[1]+h[1]+h[2]+h[2];
  if (h.length !== 6) return [56, 189, 248, alpha];
  const n = parseInt(h, 16);
  if (Number.isNaN(n)) return [56, 189, 248, alpha];
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255, alpha];
}

function busFootprintPolygon(v) {
  const lat = Number(v.latitude) || 40.4193;
  const lon = Number(v.longitude) || -3.6931;
  const theta = ((Number(v.bearing_deg) || 0) * Math.PI) / 180;
  const fx = Math.sin(theta), fy = Math.cos(theta);
  const rx = Math.cos(theta), ry = -Math.sin(theta);
  const halfLen = 6.5; // 13m bus
  const halfWid = 1.45; // 2.9m wide
  const mLat = 111320.0;
  const mLon = 111320.0 * Math.cos((lat * Math.PI) / 180);
  const corners = [
    [halfLen, halfWid],
    [halfLen, -halfWid],
    [-halfLen, -halfWid],
    [-halfLen, halfWid]
  ];
  return corners.map(([f, r]) => {
    const east = f * fx + r * rx;
    const north = f * fy + r * ry;
    return [lon + east / mLon, lat + north / mLat];
  });
}

function getFilteredVehicles() {
  if (state.lineFilter.size === 0) return state.vehicles;
  return state.vehicles.filter(v =>
    state.lineFilter.has(String(v.line_id || '').toUpperCase()) ||
    state.lineFilter.has(String(v.line_label || '').toUpperCase())
  );
}

function renderDeckLayers() {
  syncStopsLayer();
  if (!deckOverlay || typeof deck === 'undefined') return;
  try {
    const filteredVehicles = getFilteredVehicles();
    const shapeEntries = Object.entries(state.shapes || {}).slice(0, 80).map(([id, path]) => ({ id, path }));

    const layers = [
      new deck.PathLayer({
        id: 'osm-traffic-corridors',
        data: state.showTrafficLayer ? state.trafficCorridors : [],
        pickable: true,
        widthUnits: 'pixels',
        getPath: d => d.path,
        getColor: d => {
          const st = state.trafficEdgeState[d.edge_id];
          if (st) {
            if (st.incident_active) return [220, 38, 38, 255];
            const c = Number(st.carga_interpolada) || 0;
            if (c >= 75) return [239, 68, 68, 245];
            if (c >= 50) return [245, 158, 11, 235];
            if (c >= 25) return [234, 179, 8, 220];
            return d.has_bus_lane ? [16, 185, 129, 200] : [34, 197, 94, 170];
          }
          return d.has_bus_lane ? [16, 185, 129, 155] : [100, 116, 139, 95];
        },
        getWidth: d => {
          const st = state.trafficEdgeState[d.edge_id];
          if (st && (st.incident_active || Number(st.carga_interpolada) >= 50)) return 6.5;
          if (st && Number(st.carga_interpolada) >= 25) return 4.5;
          return d.has_bus_lane ? 3.5 : 2.2;
        },
        widthMinPixels: 2,
        updateTriggers: {
          getColor: [state.trafficEdgeState, state.showTrafficLayer],
          getWidth: [state.trafficEdgeState, state.showTrafficLayer]
        },
        onHover: info => {
          if (!info || !info.object) { hideMapTooltip(); return; }
          const d = info.object;
          const st = state.trafficEdgeState[d.edge_id];
          const load = st ? Math.round(Number(st.carga_interpolada) || 0) + '%' : '--';
          const lane = d.has_bus_lane ? 'Carril bus' : 'Mixto';
          const inc = st && st.incident_active ? ' · <span style="color:#fca5a5">Incidente activo</span>' : '';
          showMapTooltip(info, '<b>Tramo ' + esc(d.edge_id) + '</b><div class="tt-sub">Carga: ' + load + ' · ' + lane + inc + '</div>');
        }
      }),
      new deck.PathLayer({
        id: 'emt-routes',
        data: state.showRoutesLayer ? shapeEntries : [],
        getPath: d => d.path,
        getColor: [56, 189, 248, 70],
        getWidth: 2.5,
        widthMinPixels: 1.5
      })
    ];

    const vStats = state.followedVehicleStats;
    if (vStats && vStats.vehicle_id === state.followedVehicleId) {
      if (Array.isArray(vStats.remaining_path) && vStats.remaining_path.length >= 2) {
        layers.push(new deck.PathLayer({
          id: 'followed-route-remaining',
          data: [{ path: vStats.remaining_path }],
          getPath: d => d.path,
          getColor: [148, 163, 184, 145],
          getWidth: 4,
          widthMinPixels: 3
        }));
      }
      if (Array.isArray(vStats.completed_path) && vStats.completed_path.length >= 2) {
        layers.push(new deck.PathLayer({
          id: 'followed-route-completed',
          data: [{ path: vStats.completed_path }],
          getPath: d => d.path,
          getColor: [34, 197, 94, 235],
          getWidth: 6,
          widthMinPixels: 4
        }));
      }
      if (Array.isArray(vStats.route_stops) && vStats.route_stops.length > 0) {
        layers.push(new deck.ScatterplotLayer({
          id: 'followed-route-stops',
          data: vStats.route_stops.filter(s => s.lat && s.lon),
          pickable: true,
          getPosition: d => [Number(d.lon), Number(d.lat)],
          getRadius: d => {
            if (d.status === 'current') return 16;
            if (d.status === 'done') return Math.min(18, Math.max(9, 8 + (Number(d.dwell_sec) || 15) * 0.14));
            return 7;
          },
          radiusMinPixels: 4,
          radiusMaxPixels: 12,
          getFillColor: d => {
            if (d.status === 'current') return [250, 204, 21, 255];
            if (d.status === 'done') {
              if (!d.observed_live) return [56, 189, 248, 220];
              const dw = Number(d.dwell_sec) || 0;
              if (dw > 45) return [239, 68, 68, 245];
              if (dw >= 20) return [245, 158, 11, 240];
              return [34, 197, 94, 240];
            }
            return [148, 163, 184, 140];
          },
          onClick: info => {
            if (info && info.object) selectStopAndLoadArrivals(info.object);
          }
        }));
      }
    }

    if (state.highlightedAlertPoint && state.highlightedAlertPoint.lon && state.highlightedAlertPoint.lat) {
      layers.push(new deck.ScatterplotLayer({
        id: 'highlighted-alert-zone',
        data: [state.highlightedAlertPoint],
        pickable: false,
        stroked: true,
        filled: true,
        getPosition: d => [d.lon, d.lat],
        getRadius: 42,
        radiusMinPixels: 14,
        radiusMaxPixels: 34,
        getFillColor: [245, 158, 11, 55],
        getLineColor: [245, 158, 11, 255],
        lineWidthMinPixels: 3
      }));
    }

    state.staticLayers = layers.slice();
    layers.push(buildBusLayer(filteredVehicles));
    deckOverlay.setProps({ layers });
  } catch (_) {}
}

// Redraws only the buses, reusing the other layers between data refreshes.
function renderVehicleFrame() {
  if (!deckOverlay || !state.staticLayers) return;
  try {
    deckOverlay.setProps({ layers: [...state.staticLayers, buildBusLayer(getFilteredVehicles().slice())] });
  } catch (_) {}
}

function buildBusLayer(filteredVehicles) {
  return (
      new deck.PolygonLayer({
        id: 'emt-buses-3d',
        data: state.showBusesLayer ? filteredVehicles : [],
        extruded: true,
        wireframe: true,
        pickable: true,
        getPolygon: busFootprintPolygon,
        getElevation: d => d.vehicle_id === state.followedVehicleId ? 4.4 : 3.4,
        getFillColor: d => hexToRgba(d.route_color || '#38bdf8', d.vehicle_id === state.followedVehicleId ? 255 : 225),
        getLineColor: d => d.vehicle_id === state.followedVehicleId ? [255, 255, 255, 255] : [15, 23, 42, 210],
        lineWidthMinPixels: 1,
        onHover: info => {
          if (!info || !info.object) { hideMapTooltip(); return; }
          const d = info.object;
          showMapTooltip(info, '<b>L' + esc(d.line_label || d.line_id) + ' · ' + esc(d.vehicle_id) + '</b><div class="tt-sub">' + Number(d.speed_kmh || 0).toFixed(1) + ' km/h · ' + esc(formatDwellState(d.dwell_state)) + '</div>');
        },
        onClick: info => {
          if (info && info.object) followVehicle(info.object.vehicle_id);
        }
      })
  );
}

function scheduleBuildingsFetch() {
  if (buildingFetchTimer) clearTimeout(buildingFetchTimer);
  buildingFetchTimer = setTimeout(fetchBuildingsForViewport, 200);
}

async function fetchBuildingsForViewport() {
  let minLon = -3.715, minLat = 40.405, maxLon = -3.680, maxLat = 40.430;
  if (map) {
    try {
      const b = map.getBounds();
      minLon = b.getWest();
      minLat = b.getSouth();
      maxLon = b.getEast();
      maxLat = b.getNorth();
    } catch (_) {}
  }
  try {
    const url = '/api/v1/buildings?minLon=' + minLon.toFixed(5) + '&minLat=' + minLat.toFixed(5) + '&maxLon=' + maxLon.toFixed(5) + '&maxLat=' + maxLat.toFixed(5);
    const res = await fetch(url);
    if (!res.ok) return;
    const fc = await res.json();
    if (fc && fc.type === 'FeatureCollection') {
      state.buildings = fc;
      if (map && map.getSource('catastro-buildings')) {
        map.getSource('catastro-buildings').setData(fc);
      }
      renderBadges();
    }
  } catch (_) {}
}

async function fetchNetwork() {
  try {
    const lines = Array.from(state.lineFilter).join(',');
    const url = '/api/v1/network' + (lines ? ('?lines=' + encodeURIComponent(lines)) : '');
    const res = await fetch(url);
    if (!res.ok) return;
    const data = await res.json();
    if (data && data.ok) {
      if (state.lineFilter.size === 0 || state.routes.length === 0) {
        state.routes = data.routes || [];
        state.stops = data.stops || [];
      }
      state.shapes = data.shapes || {};
      renderLinesList();
      renderDeckLayers();
      renderAlerts();
    }
  } catch (_) {}
}

const PUBLIC_STOPS_STORAGE_KEY = 'madridbus_saved_stops_v1';

function isPublicReadOnlyMode() {
  return document.body && document.body.dataset && document.body.dataset.publicReadonly === 'true';
}

function loadLocalSavedStops() {
  try {
    const raw = window.localStorage.getItem(PUBLIC_STOPS_STORAGE_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw);
    if (Array.isArray(parsed)) return parsed;
  } catch (_) {}
  return null;
}

function saveLocalSavedStops(stops) {
  try {
    window.localStorage.setItem(PUBLIC_STOPS_STORAGE_KEY, JSON.stringify(stops));
  } catch (_) {}
}

async function fetchSavedStops() {
  if (isPublicReadOnlyMode()) {
    const localStops = loadLocalSavedStops();
    if (localStops !== null) {
      state.savedStops = localStops;
      renderSavedStops();
      renderDeckLayers();
      return;
    }
  }
  try {
    const res = await fetch('/api/v1/stops/saved');
    if (!res.ok) return;
    const data = await res.json();
    if (data && data.ok && Array.isArray(data.stops)) {
      state.savedStops = data.stops;
      if (isPublicReadOnlyMode()) saveLocalSavedStops(state.savedStops);
      renderSavedStops();
      renderDeckLayers();
    }
  } catch (_) {}
}

async function fetchTwinState() {
  try {
    const lines = Array.from(state.lineFilter).join(',');
    const stops = state.savedStops.map(s => s.stop_id).join(',');
    const params = new URLSearchParams();
    if (lines) params.set('lines', lines);
    if (stops) params.set('stops', stops);
    const res = await fetch('/api/v1/twin/state?' + params.toString());
    if (!res.ok) return;
    const payload = await res.json();
    applyTwinState(payload);
  } catch (_) {}
}

function applyTwinState(payload) {
  if (!payload || typeof payload !== 'object') return;
  state.vehicles = Array.isArray(payload.vehicles) ? payload.vehicles : [];
  planVehicleMotion(state.vehicles, Date.now());
  state.arrivals = Array.isArray(payload.arrivals) ? payload.arrivals : [];
  state.alerts = Array.isArray(payload.alerts) ? payload.alerts : [];
  state.telemetryMode = payload.telemetry_mode || state.telemetryMode;
  state.ledgerBacked = Boolean(payload.ledger_backed);
  state.binduSQLOK = Boolean(payload.bindu_sql_ok);
  state.lastLedgerSync = payload.last_ledger_sync || '';
  state.lastTwinFetchMs = Date.now();

  if (state.followedVehicleId && state.cameraMode !== 'FREE_ORBIT') {
    const bus = state.vehicles.find(v => v.vehicle_id === state.followedVehicleId);
    if (bus) {
      // Aim where the bus will be at the next poll so the camera glides with it.
      const m = state.motion.get(bus.vehicle_id);
      const ahead = m ? motionPosition(m, Date.now() + 5000) : {};
      updateCameraForFollowedBus({ ...bus, ...ahead }, 5000);
    }
  }
  if (state.followedVehicleId && Date.now() - state.lastStatsFetchMs >= 10000) {
    fetchFollowedVehicleStats(false);
  }

  renderBadges();
  renderFollowedBusCard();
  renderSavedStops();
  renderAlerts();
  renderDeckLayers();
}

function updateCameraForFollowedBus(bus, glideMs) {
  const timing = glideMs ? { duration: glideMs, easing: t => t } : { duration: 850 };
  if (!bus || state.cameraMode === 'FREE_ORBIT') return;
  const targetMode = (bus.dwell_state === 'DWELLING_AT_STOP') ? 'STOP_OVERVIEW' : 'FOLLOW_CRUISE';
  setCameraMode(targetMode);
  if (!map) return;
  try {
    if (targetMode === 'STOP_OVERVIEW') {
      map.easeTo({
        center: [Number(bus.longitude), Number(bus.latitude)],
        zoom: 15.6,
        pitch: 42,
        ...timing
      });
    } else {
      map.easeTo({
        center: [Number(bus.longitude), Number(bus.latitude)],
        zoom: 17.5,
        pitch: 60,
        bearing: Number(bus.bearing_deg) || 0,
        ...timing
      });
    }
  } catch (_) {}
}

function followVehicle(vehicleId) {
  const bus = state.vehicles.find(v => v.vehicle_id === vehicleId);
  if (!bus) return false;
  const changed = state.followedVehicleId !== bus.vehicle_id;
  state.followedVehicleId = bus.vehicle_id;
  if (changed) {
    state.followedVehicleStats = null;
  }
  state.cameraMode = (bus.dwell_state === 'DWELLING_AT_STOP') ? 'STOP_OVERVIEW' : 'FOLLOW_CRUISE';
  updateCameraForFollowedBus(bus);
  renderBadges();
  renderFollowedBusCard();
  renderDeckLayers();
  fetchFollowedVehicleStats(true);
  setLeftTab('bus');
  document.getElementById('sidebarLeft')?.classList.remove('collapsed');
  if (isMobileViewport()) {
    setMobileTab('bus', true);
  }
  return true;
}

async function fetchFollowedVehicleStats(force) {
  const vid = state.followedVehicleId;
  if (!vid) return;
  if (!force && Date.now() - state.lastStatsFetchMs < 8000) return;
  const bus = state.vehicles.find(v => v.vehicle_id === vid);
  const lineId = bus ? (bus.line_id || bus.line_label || '') : '';
  state.lastStatsFetchMs = Date.now();
  try {
    const params = new URLSearchParams({ vehicle_id: vid });
    if (lineId) params.set('line_id', lineId);
    const res = await fetch('/api/v1/vehicle/stats?' + params.toString());
    if (!res.ok) return;
    const data = await res.json();
    if (data && data.ok && state.followedVehicleId === vid) {
      state.followedVehicleStats = data;
      renderFollowedBusCard();
      renderDeckLayers();
    }
  } catch (_) {}
}

function followSelectedOrFirst() {
  const filtered = getFilteredVehicles();
  let target = filtered.find(v => v.vehicle_id === state.followedVehicleId);
  if (!target && filtered.length > 0) {
    target = filtered.find(v => v.dwell_state === 'MOVING') || filtered[0];
  }
  if (!target && state.vehicles.length > 0) {
    target = state.vehicles.find(v => v.dwell_state === 'MOVING') || state.vehicles[0];
  }
  if (!target) {
    // Allow camera follow engagement when catalog has stops/routes before trip ticks arrive
    const s = state.stops[0] || { stop_id: '72', stop_name: 'Cibeles', lat: 40.4193, lon: -3.6931 };
    const r = state.routes[0] || { line_id: '1', line_label: '1', route_color: '#0ea5e9' };
    target = {
      vehicle_id: 'emt-preview-1',
      line_id: r.line_id || '1',
      line_label: r.line_label || '1',
      route_color: r.route_color || '#0ea5e9',
      headsign: s.stop_name || 'Cibeles',
      latitude: Number(s.lat || 40.4193),
      longitude: Number(s.lon || -3.6931),
      bearing_deg: 0,
      speed_kmh: 24,
      dwell_state: 'MOVING',
      current_stop_id: s.stop_id || '72',
      current_stop_name: s.stop_name || 'Cibeles',
      next_stop_id: s.stop_id || '72',
      next_stop_name: s.stop_name || 'Cibeles',
      eta_next_stop_sec: 45,
      telemetry_source: 'GTFS_SCHEDULE_TWIN'
    };
    state.vehicles.push(target);
  }
  followVehicle(target.vehicle_id);
}

function simulateDwellState(dwellState) {
  if (!state.followedVehicleId) {
    followSelectedOrFirst();
  }
  const bus = state.vehicles.find(v => v.vehicle_id === state.followedVehicleId);
  if (!bus) return false;
  bus.dwell_state = dwellState;
  bus.speed_kmh = dwellState === 'DWELLING_AT_STOP' ? 0 : (dwellState === 'DEPARTING' ? 12 : 24);
  if (state.cameraMode !== 'FREE_ORBIT') {
    updateCameraForFollowedBus(bus);
  }
  renderBadges();
  renderFollowedBusCard();
  renderDeckLayers();
  return true;
}

function applyVehicleState(patch) {
  if (!patch || typeof patch !== 'object') return false;
  if (!state.followedVehicleId) {
    followSelectedOrFirst();
  }
  const bus = state.vehicles.find(v => v.vehicle_id === state.followedVehicleId);
  if (!bus) return false;
  Object.assign(bus, patch);
  if (state.cameraMode !== 'FREE_ORBIT') {
    updateCameraForFollowedBus(bus);
  }
  renderBadges();
  renderFollowedBusCard();
  renderDeckLayers();
  return true;
}

function resetMadridOverview() {
  setCameraMode('FREE_ORBIT');
  if (!map) return;
  try {
    map.flyTo({ center: [-3.6931, 40.4193], zoom: 13.4, pitch: 48, bearing: 0, duration: 900 });
  } catch (_) {}
}

function flyToStop(stopId) {
  const saved = state.savedStops.find(s => String(s.stop_id) === String(stopId));
  const catalog = state.stops.find(s => String(s.stop_id) === String(stopId));
  const target = saved || catalog;
  if (!target) return false;
  flyToStopObj(target);
  if (isMobileViewport()) {
    setMobileSheetCollapsed(true);
  }
  return true;
}

function flyToStopObj(stop) {
  setCameraMode('FREE_ORBIT');
  const lat = Number(stop.lat || stop.stop_lat);
  const lon = Number(stop.lon || stop.stop_lon);
  if (!map || !lat || !lon) return;
  try {
    map.flyTo({ center: [lon, lat], zoom: 16.5, pitch: 50, duration: 850 });
  } catch (_) {}
}

function flyToNorthZone() {
  setCameraMode('FREE_ORBIT');
  if (!map) return;
  try {
    map.flyTo({ center: [-3.635, 40.548], zoom: 13.4, pitch: 48, bearing: 10, duration: 1000 });
  } catch (_) {}
}

async function selectStopAndLoadArrivals(stop) {
  if (!stop || !stop.stop_id) return;
  flyToStopObj(stop);
  const stopID = String(stop.stop_id);
  const box = document.getElementById('selectedStopBox');
  if (box) {
    const net = (String(stopID).startsWith('crtm_') || stop.network === 'CRTM') ? 'CRTM' : 'EMT';
    box.innerHTML = '<div class="stop-card" style="border-color:rgba(56,189,248,0.45)">' +
      '<div class="stop-hdr"><div><b>' + esc(stopID) + '</b> · ' + esc(stop.stop_name || '') + '</div>' +
      '<span class="badge">' + esc(net) + '</span></div>' +
      '<div style="font-size:11px;color:var(--dim);padding-top:4px">' + (state.lang === 'en' ? 'Loading live arrivals...' : 'Consultando llegadas en tiempo real...') + '</div>' +
    '</div>';
  }
  setRightTab('stops');
  document.getElementById('sidebarRight')?.classList.remove('collapsed');
  if (isMobileViewport()) {
    setMobileTab('stops', true);
  }
  try {
    const res = await fetch('/api/v1/stops/arrives?stop_id=' + encodeURIComponent(stopID));
    const data = await res.json();
    renderSelectedStopCard(data, stop);
  } catch (_) {
    if (box) {
      box.innerHTML = '<div class="stop-card"><div style="font-size:11px;color:#f87171">Error al consultar parada.</div></div>';
    }
  }
}

function renderSelectedStopCard(data, fallbackStop) {
  const box = document.getElementById('selectedStopBox');
  if (!box) return;
  if (!data || !data.ok) {
    box.innerHTML = '';
    return;
  }
  const stopID = String(data.stop_id || (fallbackStop && fallbackStop.stop_id) || '');
  const isSaved = state.savedStops.some(s => String(s.stop_id) === stopID);
  const srcLabel = data.source === 'LIVE_CRTM' ? 'LIVE CRTM'
    : (data.source === 'LIVE_EMT' || data.source === 'LIVE_EMT_LEDGER' ? 'LIVE EMT' : 'GTFS / BPR');
  const srcColor = String(data.source || '').startsWith('LIVE_') ? 'background:rgba(16,185,129,0.22);color:#34d399' : '';
  const arrs = Array.isArray(data.arrivals) ? data.arrivals.slice(0, 6) : [];
  const arrHtml = arrs.length
    ? arrs.map(a =>
        '<div class="arr-row arrival-row">' +
          '<span><span class="line-pill" style="background:' + (data.network === 'CRTM' ? '#10b981' : '#0ea5e9') + '">' + esc(a.line_label || a.line_id) + '</span> ' + esc(a.destination || '') + '</span>' +
          '<b>' + formatETA(a.estimate_arrive_sec) + '</b>' +
        '</div>'
      ).join('')
    : '<div style="font-size:11px;color:var(--dim);padding-top:4px">' + t('no_arrivals') + '</div>';

  box.innerHTML = '<div class="stop-card" style="border-color:rgba(56,189,248,0.55);background:rgba(15,23,42,0.88)">' +
    '<div class="stop-hdr">' +
      '<div><b>' + esc(stopID) + '</b> · ' + esc(data.stop_name || '') + '</div>' +
      '<div style="display:flex;gap:4px;align-items:center">' +
        '<span class="badge" style="' + srcColor + '">' + esc(srcLabel) + '</span>' +
        '<button class="sm sec" data-action="toggle-save-stop" data-stop-id="' + escAttr(stopID) + '">' + (isSaved ? t('remove_stop') : t('save_stop')) + '</button>' +
      '</div>' +
    '</div>' +
    arrHtml +
  '</div>';
}

function formatDwellSec(sec) {
  const v = Number(sec);
  if (!v || v <= 0) return '--';
  return v.toFixed(1).replace(/\.0$/, '') + 's';
}

function formatShortTime(iso) {
  if (!iso) return '--:--';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '--:--';
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}

function formatTimestamp(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return String(iso);
  return d.toLocaleString(state.lang === 'en' ? 'en-GB' : 'es-ES', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  });
}

function formatDwellState(dwellState) {
  if (dwellState === 'DWELLING_AT_STOP') return t('dwell_at_stop');
  if (dwellState === 'DEPARTING') return t('dwell_departing');
  return t('dwell_moving');
}

function getAlertRawTimestamp(item) {
  const d = (item && item.raw) || {};
  return d.updated_at || d.created_at || d.timestamp || '';
}

function getAlertTimestampMs(item) {
  const raw = getAlertRawTimestamp(item);
  if (!raw) return 0;
  const ms = Date.parse(raw);
  return Number.isNaN(ms) ? 0 : ms;
}

function renderFollowedBusCard() {
  const box = document.getElementById('busDetailBox');
  const pill = document.getElementById('busDwellBadge');
  const bus = state.vehicles.find(v => v.vehicle_id === state.followedVehicleId);
  if (!bus) {
    if (pill) { pill.textContent = '--'; pill.className = 'badge'; }
    if (box) box.innerHTML = '<div style="color:var(--dim)">' + t('no_bus_selected') + '</div>';
    return;
  }
  if (pill) {
    pill.textContent = formatDwellState(bus.dwell_state);
    pill.className = 'badge ' + (
      bus.dwell_state === 'DWELLING_AT_STOP' ? 'b-warn' :
      bus.dwell_state === 'DEPARTING' ? 'b-acc' : 'b-ok'
    );
  }
  if (box) {
    const st = (state.followedVehicleStats && state.followedVehicleStats.vehicle_id === bus.vehicle_id)
      ? state.followedVehicleStats
      : null;

    let analyticsHtml = '<div class="kpi-sec" style="color:var(--dim);font-size:11px">' + t('analytics_loading') + '</div>';
    if (st) {
      const cr = st.current_route || {};
      const ds = st.day_summary || {};
      const isLive = st.metrics_mode === 'LIVE_OBSERVED';
      const modeBadge = '<span class="badge ' + (isLive ? 'b-ok' : 'b-acc') + '" style="font-size:9px;padding:2px 6px">' +
        (isLive ? t('analytics_live_badge') : t('analytics_gtfs_badge')) + '</span>';

      const stopsLabel = cr.stops_total > 0
        ? (String(cr.stops_done || 0) + ' / ' + String(cr.stops_total))
        : String(cr.stops_done || 0);
      const pct = Math.max(0, Math.min(100, Number(cr.progress_pct) || 0));

      let deltaHtml = '';
      const delta = Number(ds.delta_avg_dwell_sec) || 0;
      if (delta !== 0) {
        deltaHtml = '<span class="' + (delta > 0 ? 'delta-up' : 'delta-down') + '">' +
          (delta > 0 ? '+' : '') + delta.toFixed(1) + 's</span>';
      }

      const past = Array.isArray(st.past_routes) ? st.past_routes : [];
      const pastHtml = past.length
        ? past.slice(0, 6).map(pr =>
            '<div class="past-route-row">' +
              '<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' +
                '<b>' + esc(pr.line_label || st.line_label) + '</b> ' + esc(pr.headsign || pr.route_id) +
                ' <span style="color:var(--dim)">(' + formatShortTime(pr.started_at) + '–' + formatShortTime(pr.ended_at) + ')</span>' +
              '</span>' +
              '<b style="white-space:nowrap">' + String(pr.stops_done || 0) + 'p · ' + formatDwellSec(pr.avg_dwell_sec) + '</b>' +
            '</div>'
          ).join('')
        : '<div style="color:var(--dim);font-size:11px;padding-top:3px">' + t('analytics_no_past') + '</div>';

      const rStops = Array.isArray(st.route_stops) ? st.route_stops : [];
      const curIdx = rStops.findIndex(rs => rs.status === 'current');
      const startIdx = curIdx > 2 ? curIdx - 2 : 0;
      const slicedStops = rStops.slice(startIdx, startIdx + 8);
      const stepperHtml = slicedStops.length
        ? '<div class="kpi-sec"><div class="kpi-hdr"><span>' + t('bus_stepper_hdr') + '</span><span>' + String(rStops.length) + '</span></div>' +
          '<div class="stop-stepper">' +
          slicedStops.map(rs => {
            const isCur = rs.status === 'current';
            const isDone = rs.status === 'done';
            const dw = Number(rs.dwell_sec) || 0;
            const dotCol = isCur ? '#fde047' : (isDone ? (!rs.observed_live ? '#38bdf8' : (dw > 45 ? '#ef4444' : (dw >= 20 ? '#f59e0b' : '#22c55e'))) : '#475569');
            const rightLbl = isCur ? '●' : (isDone && dw > 0 ? formatDwellSec(dw) : '');
            return '<div class="stepper-item ' + (isCur ? 'is-current' : (isDone ? 'is-done' : '')) + '">' +
              '<i class="stepper-dot" style="background:' + dotCol + '"></i>' +
              '<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + esc(rs.stop_name || rs.stop_id) + '</span>' +
              '<span class="tnum" style="flex-shrink:0;color:var(--dim)">' + esc(rightLbl) + '</span>' +
            '</div>';
          }).join('') +
          '</div></div>'
        : '';

      analyticsHtml =
        '<div class="kpi-sec">' +
          '<div class="kpi-hdr"><span>' + t('analytics_route_hdr') + '</span>' + modeBadge + '</div>' +
          '<div class="kpi-bar"><div class="kpi-bar-fill" style="width:' + pct + '%"></div></div>' +
          '<div class="kpi-grid">' +
            '<div class="kpi-tile"><span>' + t('analytics_stops_done') + '</span><b>' + esc(stopsLabel) + '</b></div>' +
            '<div class="kpi-tile"><span>' + t('analytics_avg_dwell') + '</span><b>' + formatDwellSec(cr.avg_dwell_sec) + '</b></div>' +
            '<div class="kpi-tile"><span>' + t('analytics_max_dwell') + '</span><b>' + formatDwellSec(cr.max_dwell_sec) + '</b></div>' +
          '</div>' +
          '<div class="dwell-legend">' +
            '<span><i style="background:#22c55e"></i>&lt;20s</span>' +
            '<span><i style="background:#f59e0b"></i>20-45s</span>' +
            '<span><i style="background:#ef4444"></i>&gt;45s</span>' +
            '<span><i style="background:#38bdf8"></i>GTFS</span>' +
          '</div>' +
        '</div>' +
        stepperHtml +
        '<div class="kpi-sec">' +
          '<div class="kpi-hdr"><span>' + t('analytics_day_hdr') + '</span>' + deltaHtml + '</div>' +
          '<div class="kpi-grid">' +
            '<div class="kpi-tile"><span>' + t('analytics_day_routes') + '</span><b>' + String(ds.routes_completed || 0) + '</b></div>' +
            '<div class="kpi-tile"><span>' + t('analytics_day_stops') + '</span><b>' + String(ds.stops_total || 0) + '</b></div>' +
            '<div class="kpi-tile"><span>' + t('analytics_day_avg') + '</span><b>' + formatDwellSec(ds.avg_dwell_sec) + '</b></div>' +
          '</div>' +
        '</div>' +
        '<div class="kpi-sec">' +
          '<div class="kpi-hdr"><span>' + t('analytics_past_hdr') + '</span><span>' + String(past.length) + '</span></div>' +
          '<div class="past-routes">' + pastHtml + '</div>' +
        '</div>';
    }

    box.innerHTML =
      '<div style="display:flex;justify-content:space-between;align-items:center">' +
        '<b>' + esc(bus.vehicle_id) + '</b>' +
        '<span class="line-pill" style="background:' + esc(bus.route_color || '#0ea5e9') + '">' + esc(bus.line_label || bus.line_id) + '</span>' +
      '</div>' +
      '<div style="color:var(--dim);font-size:11px;margin-top:2px">' + esc(bus.headsign || '') + '</div>' +
      '<div class="kv">' +
        '<div><span>' + t('lbl_speed') + '</span><b>' + Number(bus.speed_kmh || 0).toFixed(1) + ' km/h</b></div>' +
        '<div><span>' + t('lbl_eta') + '</span><b>' + (bus.eta_next_stop_sec || 0) + 's</b></div>' +
        '<div><span>' + t('lbl_cur_stop') + '</span><b>' + esc(bus.current_stop_name || bus.current_stop_id || '-') + '</b></div>' +
        '<div><span>' + t('lbl_next_stop') + '</span><b>' + esc(bus.next_stop_name || bus.next_stop_id || '-') + '</b></div>' +
      '</div>' +
      analyticsHtml +
      '<div style="margin-top:6px;font-size:10px;color:var(--dim)">' + t('lbl_source') + ': ' + esc(bus.telemetry_source || '') + '</div>';
  }
}

function renderLinesList() {
  const listEl = document.getElementById('linesList');
  const cntEl = document.getElementById('linesCountBadge');
  const q = (document.getElementById('line-filter')?.value || '').trim().toLowerCase();
  const busCounts = {};
  for (const v of state.vehicles) {
    const k = String(v.line_label || v.line_id || '').toUpperCase();
    busCounts[k] = (busCounts[k] || 0) + 1;
  }
  const delayedLines = new Set(
    (state.trafficPredictions || [])
      .filter(p => Number(p.predicted_delay_sec) >= 120)
      .map(p => String(p.line_label || p.line_id || '').toUpperCase())
  );
  const isCRTM = r => String(r.network || '').toUpperCase() === 'CRTM' || String(r.line_id || '').toLowerCase().startsWith('crtm_');
  const routes = state.routes.filter(r => {
    const key = String(r.line_label || r.line_id).toUpperCase();
    if (state.crtmOnlyFilter && !isCRTM(r)) return false;
    if (state.delayedOnlyFilter && !delayedLines.has(key)) return false;
    if (!q) return true;
    return String(r.line_label).toLowerCase().includes(q) ||
      String(r.line_id).toLowerCase().includes(q) ||
      String(r.network || '').toLowerCase().includes(q) ||
      String(r.route_long_name || '').toLowerCase().includes(q);
  });
  if (cntEl) cntEl.textContent = String(routes.length);
  if (!listEl) return;
  listEl.innerHTML = routes.map(r => {
    const key = String(r.line_label || r.line_id).toUpperCase();
    const checked = state.lineFilter.has(key) ? 'checked' : '';
    const color = r.route_color || (r.is_night_owl ? '#6366f1' : '#0ea5e9');
    const activeCount = busCounts[key] || 0;
    const crtmBadge = isCRTM(r) ? '<span class="net-badge crtm">CRTM</span>' : '';
    const delayBadge = delayedLines.has(key) ? '<span class="badge b-warn" style="font-size:9px;padding:1px 5px">ML</span>' : '';
    const countHtml = activeCount > 0 ? '<span class="tnum" style="font-size:10px;color:var(--dim)">' + activeCount + '</span>' : '';
    return '<label class="line-row">' +
      '<input type="checkbox" ' + checked + ' data-line-key="' + escAttr(key) + '" style="width:auto">' +
      '<span class="line-pill" style="background:' + esc(color) + '">' + esc(r.line_label || r.line_id) + '</span>' +
      '<span style="flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + esc(r.route_long_name || r.line_id) + '</span>' +
      crtmBadge + delayBadge + countHtml +
    '</label>';
  }).join('');
}

function toggleLineFilter(lineKey) {
  const k = String(lineKey).toUpperCase();
  if (state.lineFilter.has(k)) state.lineFilter.delete(k);
  else state.lineFilter.add(k);
  updateLineChipsUI();
  fetchNetwork();
  fetchTwinState();
}

function clearLineFilter() {
  state.lineFilter.clear();
  state.delayedOnlyFilter = false;
  state.crtmOnlyFilter = false;
  updateLineChipsUI();
  renderLinesList();
  fetchNetwork();
  fetchTwinState();
}

function presetLineFilter(arr) {
  state.delayedOnlyFilter = false;
  state.crtmOnlyFilter = false;
  state.lineFilter = new Set(arr.map(x => x.toUpperCase()));
  updateLineChipsUI();
  renderLinesList();
  fetchNetwork();
  fetchTwinState();
}

function presetNightFilter() {
  const nights = state.routes.filter(r => r.is_night_owl || String(r.line_label).toUpperCase().startsWith('N')).map(r => String(r.line_label || r.line_id).toUpperCase());
  presetLineFilter(nights.length ? nights : ['N1', 'N2', 'N3']);
}

function toggleCRTMFilter() {
  state.crtmOnlyFilter = !state.crtmOnlyFilter;
  updateLineChipsUI();
  renderLinesList();
}

function toggleDelayedFilter() {
  state.delayedOnlyFilter = !state.delayedOnlyFilter;
  updateLineChipsUI();
  renderLinesList();
}

function updateLineChipsUI() {
  const all = document.getElementById('chipAll');
  if (all) all.className = 'chip line-chip' + (state.lineFilter.size === 0 && !state.delayedOnlyFilter && !state.crtmOnlyFilter ? ' active' : '');
  const crtm = document.getElementById('chipCRTM');
  if (crtm) crtm.className = 'chip line-chip' + (state.crtmOnlyFilter ? ' active' : '');
  const del = document.getElementById('chipDelayed');
  if (del) del.className = 'chip line-chip' + (state.delayedOnlyFilter ? ' active' : '');
}

function renderStopSearch() {
  const q = (document.getElementById('stopSearchInp')?.value || '').trim().toLowerCase();
  const box = document.getElementById('stopSearchResults');
  if (!box) return;
  if (!q) {
    box.style.display = 'none';
    box.innerHTML = '';
    return;
  }
  const savedSet = new Set(state.savedStops.map(s => String(s.stop_id)));
  const matches = state.stops.filter(s =>
    String(s.stop_id).toLowerCase().includes(q) ||
    String(s.stop_name || '').toLowerCase().includes(q)
  ).slice(0, 18);
  box.style.display = 'block';
  box.innerHTML = matches.map(s => {
    const isSaved = savedSet.has(String(s.stop_id));
    return '<div class="search-item">' +
      '<span><b>' + esc(s.stop_id) + '</b> · ' + esc(s.stop_name) + '</span>' +
      '<button class="sm ' + (isSaved ? 'sec' : '') + '" data-action="toggle-save-stop" data-stop-id="' + escAttr(s.stop_id) + '">' + (isSaved ? t('saved_lbl') : t('save_stop')) + '</button>' +
    '</div>';
  }).join('') || '<div class="search-item" style="color:var(--dim)">0 matches</div>';
}

async function toggleSaveStop(stopID) {
  const isSaved = state.savedStops.some(s => String(s.stop_id) === String(stopID));
  const catalog = state.stops.find(s => String(s.stop_id) === String(stopID));
  if (isPublicReadOnlyMode()) {
    if (isSaved) {
      state.savedStops = state.savedStops.filter(s => String(s.stop_id) !== String(stopID));
    } else {
      state.savedStops = state.savedStops.concat([{
        stop_id: String(stopID),
        stop_name: catalog ? catalog.stop_name : ('Stop ' + String(stopID)),
        lat: catalog ? Number(catalog.lat || catalog.stop_lat || 0) : 0,
        lon: catalog ? Number(catalog.lon || catalog.stop_lon || 0) : 0
      }]);
    }
    saveLocalSavedStops(state.savedStops);
    renderStopSearch();
    renderSavedStops();
    renderDeckLayers();
    fetchTwinState();
    return;
  }
  try {
    const res = await fetch('/api/v1/stops/saved', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        action: isSaved ? 'remove' : 'add',
        stop_id: String(stopID),
        stop_name: catalog ? catalog.stop_name : '',
        lat: catalog ? Number(catalog.lat || catalog.stop_lat || 0) : 0,
        lon: catalog ? Number(catalog.lon || catalog.stop_lon || 0) : 0
      })
    });
    const data = await res.json();
    if (data && data.ok && Array.isArray(data.stops)) {
      state.savedStops = data.stops;
      renderStopSearch();
      renderSavedStops();
      renderDeckLayers();
      fetchTwinState();
    }
  } catch (_) {}
}

function renderSavedStops() {
  const box = document.getElementById('savedStopsList');
  const cnt = document.getElementById('savedCountBadge');
  if (cnt) cnt.textContent = String(state.savedStops.length);
  if (!box) return;
  box.innerHTML = state.savedStops.map(st => {
    const arrs = state.arrivals.filter(a => String(a.stop_id) === String(st.stop_id)).slice(0, 4);
    const arrHtml = arrs.length
      ? arrs.map(a =>
          '<div class="arr-row arrival-row" data-arrival-item="' + escAttr(a.stop_id + ':' + a.line_id) + '">' +
            '<span><span class="line-pill" style="background:#0ea5e9">' + esc(a.line_label || a.line_id) + '</span> ' + esc(a.destination || '') + '</span>' +
            '<b>' + formatETA(a.estimate_arrive_sec) + '</b>' +
          '</div>'
        ).join('')
      : '<div style="font-size:11px;color:var(--dim);padding-top:4px">' + t('no_arrivals') + '</div>';

    return '<div class="stop-card saved-stop-card" data-stop-item="' + escAttr(st.stop_id) + '">' +
      '<div class="stop-hdr">' +
        '<div><b>' + esc(st.stop_id) + '</b> · ' + esc(st.stop_name) + '</div>' +
        '<div style="display:flex;gap:4px">' +
          '<button class="sm fly-to-stop-btn" data-action="fly-to-stop" data-stop-id="' + escAttr(st.stop_id) + '">' + t('fly_stop') + '</button>' +
          '<button class="sm sec" data-action="toggle-save-stop" data-stop-id="' + escAttr(st.stop_id) + '">' + t('remove_stop') + '</button>' +
        '</div>' +
      '</div>' +
      arrHtml +
    '</div>';
  }).join('');
}

function normalizeLineToken(v) {
  return String(v || '').trim().toUpperCase().replace(/^L(?=\d)/, '').replace(/^0+(?=\d)/, '');
}

function findStopById(stopId) {
  const id = String(stopId || '').trim();
  if (!id) return null;
  return (state.savedStops || []).find(s => String(s.stop_id) === id) ||
    (state.stops || []).find(s => String(s.stop_id) === id) || null;
}

function resolveAlertLocation(item) {
  if (!item || !item.raw) return null;
  const d = item.raw;

  const busId = String(d.bus_id || d.vehicle_id || '').trim();
  if (busId) {
    const v = (state.vehicles || []).find(x => String(x.vehicle_id) === busId);
    if (v && Number(v.lat) && Number(v.lon)) {
      return {
        lon: Number(v.lon),
        lat: Number(v.lat),
        zoom: 16.3,
        kind: 'bus',
        vehicleId: v.vehicle_id,
        label: t('alert_loc_bus') + ' (' + v.vehicle_id + ')'
      };
    }
  }

  const stopId = String(d.target_stop_id || d.stop_id || '').trim();
  if (stopId) {
    const st = findStopById(stopId);
    if (st) {
      const lat = Number(st.lat || st.stop_lat);
      const lon = Number(st.lon || st.stop_lon);
      if (lat && lon) {
        return {
          lon,
          lat,
          zoom: 16.5,
          kind: 'stop',
          stopId: st.stop_id,
          label: t('alert_loc_stop') + ' ' + st.stop_id + (st.stop_name ? ' · ' + st.stop_name : '')
        };
      }
    }
  }

  const edgeId = String(d.current_edge_id || (Array.isArray(d.bottleneck_edges) && d.bottleneck_edges[0]) || '').trim();
  if (edgeId) {
    const corr = (state.trafficCorridors || []).find(c => String(c.edge_id) === edgeId);
    if (corr && Array.isArray(corr.path) && corr.path.length > 0) {
      const mid = corr.path[Math.floor(corr.path.length / 2)];
      if (Array.isArray(mid) && mid.length >= 2) {
        return {
          lon: Number(mid[0]),
          lat: Number(mid[1]),
          zoom: 15.6,
          kind: 'corridor',
          label: t('alert_loc_corridor') + ' (' + edgeId + ')'
        };
      }
    }
  }

  const lineTok = normalizeLineToken(d.line_label || d.line_id);
  if (lineTok) {
    const lineVeh = (state.vehicles || []).find(v =>
      normalizeLineToken(v.line_label) === lineTok || normalizeLineToken(v.line_id) === lineTok
    );
    if (lineVeh && Number(lineVeh.lat) && Number(lineVeh.lon)) {
      return {
        lon: Number(lineVeh.lon),
        lat: Number(lineVeh.lat),
        zoom: 15.2,
        kind: 'line',
        vehicleId: lineVeh.vehicle_id,
        label: t('alert_loc_line') + ' L' + (d.line_label || d.line_id)
      };
    }
    const route = (state.routes || []).find(r =>
      normalizeLineToken(r.line_label) === lineTok || normalizeLineToken(r.line_id) === lineTok
    );
    const shapeEntries = Object.entries(state.shapes || {});
    const matchShape = route && route.shape_id && state.shapes[route.shape_id]
      ? state.shapes[route.shape_id]
      : (shapeEntries.find(([sid]) => normalizeLineToken(sid).startsWith(lineTok)) || [])[1];
    if (Array.isArray(matchShape) && matchShape.length > 0) {
      const mid = matchShape[Math.floor(matchShape.length / 2)];
      if (Array.isArray(mid) && mid.length >= 2) {
        return {
          lon: Number(mid[0]),
          lat: Number(mid[1]),
          zoom: 14.2,
          kind: 'line',
          label: t('alert_loc_line') + ' L' + (d.line_label || d.line_id)
        };
      }
    }
  }

  return null;
}

function flyToAlertZone(item) {
  const loc = resolveAlertLocation(item);
  if (!loc) return false;
  setCameraMode('FREE_ORBIT');
  state.highlightedAlertPoint = { lon: loc.lon, lat: loc.lat, label: loc.label };
  renderDeckLayers();
  if (map) {
    try {
      map.flyTo({ center: [loc.lon, loc.lat], zoom: loc.zoom || 16, pitch: 50, duration: 850 });
    } catch (_) {}
  }
  if (isMobileViewport()) {
    setMobileSheetCollapsed(true);
  }
  return true;
}

function alertSeverityClass(levelOrSev) {
  const s = String(levelOrSev || '').toUpperCase();
  if (s.includes('CRIT') || s.includes('SEVERE') || s.includes('HIGH') || s.includes('MAJOR')) return 'sev-critical';
  if (s.includes('INFO') || s.includes('LOW')) return 'sev-info';
  return 'sev-warn';
}

function alertBadgeClass(levelOrSev) {
  const s = String(levelOrSev || '').toUpperCase();
  if (s.includes('CRIT') || s.includes('SEVERE') || s.includes('HIGH') || s.includes('MAJOR')) return 'b-bad';
  if (s.includes('INFO') || s.includes('LOW')) return 'b-acc';
  return 'b-warn';
}

function openAlertModal(idx) {
  const item = state.renderedAlerts[idx];
  if (!item) return;
  const modal = document.getElementById('alertModal');
  const badgesEl = document.getElementById('alertModalBadges');
  const titleEl = document.getElementById('alertModalTitle');
  const bodyEl = document.getElementById('alertModalBody');
  const locHintEl = document.getElementById('alertModalLocHint');
  const flyBtn = document.getElementById('alertModalFlyBtn');
  const followBtn = document.getElementById('alertModalFollowBtn');
  if (!modal || !badgesEl || !titleEl || !bodyEl) return;

  state.activeAlertModalItem = item;
  const d = item.raw || {};
  const loc = resolveAlertLocation(item);

  const kvRow = (label, val) => {
    if (val === undefined || val === null || val === '') return '';
    return '<div class="modal-kv-item"><span>' + esc(label) + '</span><b>' + esc(String(val)) + '</b></div>';
  };

  let badgesHtml = '';
  let titleText = '';
  let descText = '';
  let kvHtml = '';

  const rawTs = getAlertRawTimestamp(item);
  const tsLabel = rawTs ? formatTimestamp(rawTs) : '--';

  if (item.kind === 'ml_alert') {
    const lvl = d.alert_level || 'DELAY';
    badgesHtml += '<span class="badge ' + alertBadgeClass(lvl) + '">ML ' + esc(lvl) + '</span>';
    if (d.alert_category && d.alert_category !== 'NONE') {
      badgesHtml += '<span class="badge b-acc">' + esc(d.alert_category) + '</span>';
    }
    titleText = 'L' + (d.line_id || '--') + ' · +' + Math.round((Number(d.predicted_delay_sec) || 0) / 60) + ' min';
    descText = d.prediction_explanation || d.summary || '';
    const st = d.target_stop_id ? findStopById(d.target_stop_id) : null;
    const stopLabel = d.target_stop_id ? (d.target_stop_id + (st && st.stop_name ? ' · ' + st.stop_name : '')) : '';
    const conf = Number(d.ml_confidence) > 0 ? Math.round(Number(d.ml_confidence) * 100) + '%' : '--';
    kvHtml = [
      kvRow(t('alert_lbl_line'), d.line_id ? 'L' + d.line_id : ''),
      kvRow(t('alert_lbl_bus'), d.bus_id),
      kvRow(t('alert_lbl_stop'), stopLabel),
      kvRow(t('alert_lbl_delay'), '+' + Math.round((Number(d.predicted_delay_sec) || 0) / 60) + ' min (' + (Number(d.predicted_delay_sec) || 0) + 's)'),
      kvRow(t('alert_lbl_conf'), conf),
      kvRow(t('alert_lbl_incident'), d.affected_by_incident ? t('alert_yes') : t('alert_no')),
      kvRow(t('alert_lbl_timestamp'), tsLabel)
    ].join('');
  } else if (item.kind === 'ml_pred') {
    badgesHtml += '<span class="badge b-warn">ML ETA</span>';
    if (d.alert_category && d.alert_category !== 'NONE') {
      badgesHtml += '<span class="badge b-acc">' + esc(d.alert_category) + '</span>';
    }
    titleText = 'L' + (d.line_label || d.line_id || '--') + ' · ' + (d.target_stop_name || d.target_stop_id || '');
    descText = d.prediction_explanation || '';
    const conf = Number(d.ml_confidence) > 0 ? Math.round(Number(d.ml_confidence) * 100) + '%' : '--';
    const etaStr = formatETA(d.scheduled_eta_sec) + ' -> ' + formatETA(d.predicted_eta_sec);
    kvHtml = [
      kvRow(t('alert_lbl_line'), 'L' + (d.line_label || d.line_id || '--') + (d.direction ? ' (' + d.direction + ')' : '')),
      kvRow(t('alert_lbl_bus'), d.bus_id),
      kvRow(t('alert_lbl_stop'), d.target_stop_name || d.target_stop_id),
      kvRow(t('alert_lbl_delay'), '+' + Math.round((Number(d.predicted_delay_sec) || 0) / 60) + ' min'),
      kvRow(t('alert_lbl_eta'), etaStr),
      kvRow(t('alert_lbl_conf'), conf),
      kvRow(t('alert_lbl_bus_lane'), Math.round((Number(d.bus_lane_coverage_pct) || 0) * 100) + '%'),
      kvRow(t('alert_lbl_streets'), d.matched_streets),
      kvRow(t('alert_lbl_edge'), d.current_edge_id),
      kvRow(t('alert_lbl_timestamp'), tsLabel)
    ].join('');
  } else {
    const sev = d.severity || 'INFO';
    badgesHtml += '<span class="badge ' + alertBadgeClass(sev) + '">' + esc(sev) + '</span>';
    if (d.alert_type) badgesHtml += '<span class="badge">' + esc(d.alert_type) + '</span>';
    titleText = (d.line_id ? 'L' + d.line_id + ' · ' : '') + (d.title || d.alert_type || 'EMT');
    descText = d.description || '';
    const st = d.stop_id ? findStopById(d.stop_id) : null;
    const stopLabel = d.stop_id ? (d.stop_id + (st && st.stop_name ? ' · ' + st.stop_name : '')) : '';
    kvHtml = [
      kvRow(t('alert_lbl_line'), d.line_id),
      kvRow(t('alert_lbl_stop'), stopLabel),
      kvRow(t('alert_lbl_type'), d.alert_type),
      kvRow(t('alert_lbl_timestamp'), tsLabel)
    ].join('');
  }

  badgesEl.innerHTML = badgesHtml;
  titleEl.textContent = titleText;
  bodyEl.innerHTML = (descText ? '<div class="modal-desc">' + esc(descText) + '</div>' : '') +
    (kvHtml ? '<div class="modal-kv">' + kvHtml + '</div>' : '');

  if (flyBtn) {
    flyBtn.disabled = !loc;
    flyBtn.style.display = loc ? '' : 'none';
  }
  if (locHintEl) {
    locHintEl.style.display = 'block';
    locHintEl.textContent = loc ? loc.label : t('alert_no_location');
  }

  const liveBusId = String(d.bus_id || d.vehicle_id || '').trim();
  const hasLiveBus = Boolean(liveBusId && (state.vehicles || []).some(v => String(v.vehicle_id) === liveBusId));
  if (followBtn) {
    followBtn.style.display = hasLiveBus ? '' : 'none';
    followBtn.dataset.busId = liveBusId;
  }

  modal.style.display = 'flex';
}

function closeAlertModal() {
  const modal = document.getElementById('alertModal');
  if (modal) modal.style.display = 'none';
  state.activeAlertModalItem = null;
}

function renderAlerts() {
  const box = document.getElementById('alertsList');
  if (!box) return;
  const allItems = [];
  (state.trafficAdvisories || []).slice(0, 5).forEach(ad => allItems.push({ kind: 'ml_advisory', raw: ad }));
  (state.trafficAlerts || []).slice(0, 6).forEach(al => allItems.push({ kind: 'ml_alert', raw: al }));
  (state.trafficPredictions || []).filter(p => Number(p.predicted_delay_sec) >= 180).slice(0, 4).forEach(p => allItems.push({ kind: 'ml_pred', raw: p }));
  (state.alerts || []).slice(0, 8).forEach(al => allItems.push({ kind: 'emt', raw: al }));

  allItems.sort((a, b) => getAlertTimestampMs(b) - getAlertTimestampMs(a));
  const countBadge = document.getElementById('alertsTabCount');
  if (countBadge) {
    countBadge.textContent = String(allItems.length);
    countBadge.style.display = allItems.length > 0 ? 'inline-block' : 'none';
  }

  const items = allItems.filter(it => {
    if (state.alertFilter === 'ml') return it.kind === 'ml_advisory' || it.kind === 'ml_alert' || it.kind === 'ml_pred';
    if (state.alertFilter === 'emt') return it.kind === 'emt';
    return true;
  });
  state.renderedAlerts = items;
  if (!items.length) {
    box.innerHTML = '<div style="color:var(--dim);font-size:11px">' + t('no_alerts') + '</div>';
    return;
  }

  box.innerHTML = items.map((item, idx) => {
    const loc = resolveAlertLocation(item);
    const rawTs = getAlertRawTimestamp(item);
    const timeHtml = rawTs ? '<span class="alert-item-time">' + esc(formatShortTime(rawTs)) + '</span>' : '';
    const locBtn = loc
      ? '<button type="button" class="alert-locate-btn" data-action="locate-alert" data-alert-idx="' + idx + '" title="' + escAttr(t('alert_locate_title')) + '" aria-label="' + escAttr(t('alert_locate_title')) + '">📍</button>'
      : '';

    if (item.kind === 'ml_advisory') {
      const ad = item.raw;
      const conf = Number(ad.confidence_score) > 0 ? ' · IA ' + Math.round(Number(ad.confidence_score) * 100) + '%' : '';
      return '<div class="alert-item ' + alertSeverityClass(ad.severity) + '" role="button" tabindex="0" data-alert-idx="' + idx + '">' +
        '<div class="alert-item-hdr">' +
          '<div class="alert-item-title"><b>[IA ' + esc(ad.severity || 'ADVISORY') + '] L' + esc(ad.line_label || ad.line_id || '') + '</b> · +' + Math.round((Number(ad.predicted_delay_sec) || 0) / 60) + ' min' + conf + '</div>' +
          timeHtml + locBtn +
        '</div>' +
        '<div style="color:var(--fg)">' + esc(ad.passenger_advisory_es || ad.root_cause_hypothesis || '') + '</div>' +
        (ad.dispatcher_action ? '<div style="color:var(--dim)">Acción: ' + esc(ad.dispatcher_action) + '</div>' : '') +
      '</div>';
    }

    if (item.kind === 'ml_alert') {
      const al = item.raw;
      const conf = Number(al.ml_confidence) > 0 ? ' · ML ' + Math.round(Number(al.ml_confidence) * 100) + '%' : '';
      const cat = al.alert_category && al.alert_category !== 'NONE' ? ' [' + esc(al.alert_category) + ']' : '';
      const detail = al.prediction_explanation || al.summary || (al.bus_id + ' -> ' + al.target_stop_id);
      return '<div class="alert-item ' + alertSeverityClass(al.alert_level) + '" role="button" tabindex="0" data-alert-idx="' + idx + '">' +
        '<div class="alert-item-hdr">' +
          '<div class="alert-item-title"><b>[ML ' + esc(al.alert_level || 'DELAY') + '] L' + esc(al.line_id || '') + '</b>' + cat + ' · +' + Math.round((Number(al.predicted_delay_sec) || 0) / 60) + ' min' + conf + '</div>' +
          timeHtml + locBtn +
        '</div>' +
        '<div style="color:var(--dim)">' + esc(detail) + '</div>' +
      '</div>';
    }

    if (item.kind === 'ml_pred') {
      const p = item.raw;
      const conf = Number(p.ml_confidence) > 0 ? ' · ML ' + Math.round(Number(p.ml_confidence) * 100) + '%' : '';
      const cat = p.alert_category && p.alert_category !== 'NONE' ? ' · ' + esc(p.alert_category) : '';
      const expl = p.prediction_explanation ? '<div style="color:var(--dim)">' + esc(p.prediction_explanation) + '</div>' : '';
      return '<div class="alert-item sev-warn" role="button" tabindex="0" data-alert-idx="' + idx + '">' +
        '<div class="alert-item-hdr">' +
          '<div class="alert-item-title"><b>[ML ETA] L' + esc(p.line_label || p.line_id || '') + '</b> · ' + esc(p.target_stop_name || p.target_stop_id || '') + ' (+' + Math.round(Number(p.predicted_delay_sec) / 60) + 'm' + conf + ')</div>' +
          timeHtml + locBtn +
        '</div>' +
        '<div style="color:var(--dim)">Bus ' + esc(p.bus_id || '') + ' · Carril bus ' + Math.round((Number(p.bus_lane_coverage_pct) || 0) * 100) + '%' + cat + '</div>' +
        expl +
      '</div>';
    }

    const al = item.raw;
    return '<div class="alert-item ' + alertSeverityClass(al.severity) + '" role="button" tabindex="0" data-alert-idx="' + idx + '">' +
      '<div class="alert-item-hdr">' +
        '<div class="alert-item-title"><b>[' + esc(al.severity || 'INFO') + '] ' + esc(al.line_id || '') + '</b> · ' + esc(al.title || al.alert_type || '') + '</div>' +
        timeHtml + locBtn +
      '</div>' +
      '<div style="color:var(--dim)">' + esc(al.description || '') + '</div>' +
    '</div>';
  }).join('');
}

async function fetchTrafficCorridors() {
  try {
    const res = await fetch('/api/v1/traffic/corridors');
    if (!res.ok) return;
    const fc = await res.json();
    if (!fc || !Array.isArray(fc.features)) return;
    state.trafficCorridors = fc.features
      .filter(f => f && f.geometry && Array.isArray(f.geometry.coordinates) && f.geometry.coordinates.length >= 2)
      .map(f => ({
        edge_id: (f.properties && f.properties.edge_id) || '',
        has_bus_lane: Boolean(f.properties && f.properties.has_bus_lane),
        highway: (f.properties && f.properties.highway) || '',
        path: f.geometry.coordinates
      }));
    renderDeckLayers();
  } catch (_) {}
}

async function fetchTrafficState() {
  try {
    const res = await fetch('/api/v1/traffic/state');
    if (!res.ok) return;
    const data = await res.json();
    if (!data || !data.ok) return;
    const edgeMap = {};
    if (Array.isArray(data.edges)) {
      for (const e of data.edges) {
        if (e && e.edge_id) edgeMap[e.edge_id] = e;
      }
    }
    state.trafficEdgeState = edgeMap;
    state.trafficPredictions = Array.isArray(data.predictions) ? data.predictions : [];
    state.trafficAlerts = Array.isArray(data.alerts) ? data.alerts : [];
    state.trafficAdvisories = Array.isArray(data.advisories) ? data.advisories : [];
    const btn = document.getElementById('btn-traffic-layer');
    if (btn) {
      const n = Object.keys(edgeMap).length;
      btn.textContent = t('traffic_btn') + (n > 0 ? ' (' + n + ')' : '');
    }
    renderDeckLayers();
    renderAlerts();
    renderTrafficSummary();
    renderLinesList();
  } catch (_) {}
}

async function fetchMLMetrics() {
  try {
    const res = await fetch('/api/v1/traffic/ml-metrics');
    if (!res.ok) return;
    const data = await res.json();
    if (!data || !data.ok) return;
    state.mlMetrics = data.metrics || null;
    renderMLMetrics();
    renderBinduTicker();
  } catch (_) {}
}

function renderBinduStatusBadge() {
  const bEl = document.getElementById('binduThroughputBadge');
  if (!bEl) return;
  const bs = state.binduStats;
  if (!bs || !bs.bindu_sql_ok) {
    bEl.textContent = 'Bindu: -- msg/min';
    bEl.className = 'badge b-warn';
    return;
  }
  const rate = Number(bs.rate_per_min || 0).toFixed(1);
  const lat = Number(bs.avg_latency_ms || 0).toFixed(0);
  bEl.textContent = 'Bindu: ' + rate + ' msg/min · ' + lat + ' ms';
  bEl.className = 'badge ' + (Number(bs.window_5m_total || 0) > 0 ? 'b-ok' : 'b-acc');
}

async function fetchBinduStats() {
  try {
    const res = await fetch('/api/v1/bindu/stats', { cache: 'no-store' });
    if (!res.ok) return;
    const data = await res.json();
    if (!data || !data.stats) return;
    state.binduStats = Object.assign({ bindu_sql_ok: Boolean(data.bindu_sql_ok) }, data.stats);
    renderBinduStatusBadge();
    renderBinduStats();
    renderBinduTicker();
  } catch (_) {}
}

function formatRelativeAge(isoStr) {
  if (!isoStr) return '--';
  const ms = Date.parse(isoStr);
  if (!Number.isFinite(ms)) return '--';
  const sec = Math.max(0, Math.round((Date.now() - ms) / 1000));
  if (sec < 60) return sec + 's';
  if (sec < 3600) return Math.round(sec / 60) + 'm';
  return Math.round(sec / 3600) + 'h';
}

function renderBinduStats() {
  const box = document.getElementById('binduStatsCard');
  if (!box) return;
  const bs = state.binduStats;
  if (!bs) {
    box.style.display = 'none';
    return;
  }
  const byType = Array.isArray(bs.by_type) ? bs.by_type : [];
  const max1h = byType.reduce((acc, item) => Math.max(acc, Number(item.count_1h || 0)), 1);
  const rateStr = Number(bs.rate_per_min || 0).toFixed(1);
  const latStr = Number(bs.avg_latency_ms || 0).toFixed(1) + ' ms';
  const activeTypes = Number(bs.active_types_5m || 0) + ' / ' + Number(bs.configured_types || 0);

  box.innerHTML =
    '<div class="ml-phase-row">' +
      '<span class="ml-phase">' + esc(t('bindu_stats_hdr')) + '</span>' +
      '<span class="badge ' + (bs.bindu_sql_ok ? 'b-ok' : 'b-warn') + ' tnum">' + esc(rateStr) + ' ' + esc(t('bindu_rate_lbl')) + '</span>' +
    '</div>' +
    '<div class="kpi-grid">' +
      '<div class="kpi-tile"><span>' + esc(t('bindu_5m_lbl')) + '</span><b class="tnum">' + Number(bs.window_5m_total || 0) + '</b></div>' +
      '<div class="kpi-tile"><span>' + esc(t('bindu_1h_lbl')) + '</span><b class="tnum">' + Number(bs.window_1h_total || 0) + '</b></div>' +
      '<div class="kpi-tile"><span>' + esc(t('bindu_lat_lbl')) + '</span><b class="tnum">' + esc(latStr) + '</b></div>' +
      '<div class="kpi-tile"><span>' + esc(t('bindu_types_lbl')) + '</span><b class="tnum">' + esc(activeTypes) + '</b></div>' +
    '</div>' +
    (byType.length
      ? '<div class="kpi-hdr" style="margin-top:8px"><span>' + esc(t('bindu_by_type_hdr')) + '</span></div>' +
        '<div class="bindu-type-list">' +
          byType.slice(0, 8).map(item => {
            const c5 = Number(item.count_5m || 0);
            const c1h = Number(item.count_1h || 0);
            const lat = Number(item.avg_latency_ms || 0);
            const pct = Math.max(4, Math.min(100, Math.round((c1h / max1h) * 100)));
            return '<div class="bindu-type-row">' +
              '<span class="bindu-type-name" title="' + esc(item.type) + '">' + esc(item.type) + '</span>' +
              '<span class="bindu-type-meta">' +
                '<b>' + c5 + '</b>/5m · ' + c1h + '/1h' +
                (lat > 0 ? (' · ' + lat.toFixed(0) + 'ms') : '') +
                ' · ' + esc(formatRelativeAge(item.last_seen)) +
              '</span>' +
              '<div class="bindu-type-bar-wrap"><div class="bindu-type-bar-fill" style="width:' + pct + '%"></div></div>' +
            '</div>';
          }).join('') +
        '</div>'
      : '<div style="color:var(--dim);font-size:11px;margin-top:6px">' + esc(t('bindu_no_data')) + '</div>');
  box.style.display = 'block';
}

function renderBinduTicker() {
  const ticker = document.getElementById('binduNewsTicker');
  const track = document.getElementById('binduTickerTrack');
  if (!ticker || !track) return;
  const bs = state.binduStats;
  const ml = state.mlMetrics;
  if (!bs && !ml) {
    ticker.style.display = 'none';
    return;
  }
  const isEn = state.lang === 'en';
  const segments = [];

  if (bs) {
    const rateStr = Number(bs.rate_per_min || 0).toFixed(1);
    const latStr = Number(bs.avg_latency_ms || 0).toFixed(1);
    const c5 = Number(bs.window_5m_total || 0);
    const c1h = Number(bs.window_1h_total || 0);
    const act = Number(bs.active_types_5m || 0);
    const cfg = Number(bs.configured_types || 0);

    segments.push(
      '<b>' + esc(rateStr) + ' msg/min</b>',
      (isEn ? '5m: ' : 'Últ. 5m: ') + '<b>' + c5 + '</b> · 1h: <b>' + c1h + '</b>',
      (isEn ? 'Avg latency: ' : 'Latencia media: ') + '<b>' + esc(latStr) + ' ms</b>',
      (isEn ? 'Active types: ' : 'Tipos activos: ') + '<b>' + act + '/' + cfg + '</b>'
    );

    const byType = Array.isArray(bs.by_type) ? bs.by_type : [];
    byType.slice(0, 5).forEach(item => {
      const tc5 = Number(item.count_5m || 0);
      const tc1h = Number(item.count_1h || 0);
      const tLat = Number(item.avg_latency_ms || 0);
      segments.push(
        '<b>' + esc(item.type) + '</b> ' + tc5 + '/5m · ' + tc1h + '/1h' +
        (tLat > 0 ? (' (' + tLat.toFixed(0) + ' ms)') : '')
      );
    });
  }

  if (ml) {
    const phaseLabel = ml.training_phase === 'pure_real' ? 'real' : (ml.training_phase === 'hybrid' ? 'hybrid' : 'prior');
    const trees = Number(ml.tree_count || 35);
    const feats = Number(ml.feature_count || 19);
    const obs = Number(ml.real_observations_count || 0);
    const bprMae = Number(ml.bpr_only_mae_sec || 0);
    const gbdtMae = Number(ml.gbdt_mae_sec || 0);
    const imp = Number(ml.mae_improvement_pct || 0);
    const impStr = (imp >= 0 ? '+' : '') + imp.toFixed(1) + '%';

    segments.push(
      'ML GBDT: <b>' + esc(phaseLabel) + '</b> (' + trees + ' ' + (isEn ? 'trees' : 'árboles') + ' · ' + feats + ' feat)'
    );
    if (Number(ml.validation_samples || 0) > 0) {
      segments.push(
        'ML MAE: <b>' + gbdtMae.toFixed(1) + 's</b> vs BPR ' + bprMae.toFixed(1) + 's (<b>' + esc(impStr) + '</b>)'
      );
    }
    segments.push(
      (isEn ? 'ML real obs: ' : 'ML obs. reales: ') + '<b>' + obs + '/200</b>'
    );
  }

  const ctaHtml =
    '<a class="bindu-ticker-cta" href="https://github.com/carloarteaga/bindu-mas-docs/releases" target="_blank" rel="noopener noreferrer" title="Try Bindu — Releases">⚡ Try Bindu ↗</a>';

  const parts = [];
  segments.forEach((seg, idx) => {
    if (idx % 4 === 0) {
      parts.push(ctaHtml);
    }
    parts.push('<span class="bindu-ticker-item">' + seg + '</span>');
  });
  const stripHtml = parts.join('<span class="bindu-ticker-sep">•</span>') + '<span class="bindu-ticker-sep">•</span>';
  const fullHtml = stripHtml + stripHtml;
  if (track.dataset.lastHtml !== fullHtml) {
    track.dataset.lastHtml = fullHtml;
    track.innerHTML = fullHtml;
  }
  ticker.style.display = 'flex';
  syncTickerMobileTop();
  const half = Math.round(track.scrollWidth / 2);
  if (half > 0 && track.dataset.half !== String(half)) {
    track.dataset.half = String(half);
    track.style.setProperty('--ticker-shift', '-' + half + 'px');
    track.style.setProperty('--ticker-dur', Math.max(20, half / 36).toFixed(1) + 's');
  }
}

function syncTickerMobileTop() {
  const ticker = document.getElementById('binduNewsTicker');
  if (!ticker) return;
  if (window.innerWidth > 900) {
    ticker.style.removeProperty('--ticker-mobile-top');
    return;
  }
  const topbar = document.querySelector('.topbar');
  if (!topbar) return;
  const rect = topbar.getBoundingClientRect();
  if (rect.bottom > 0) {
    ticker.style.setProperty('--ticker-mobile-top', Math.round(rect.bottom + 6) + 'px');
  }
}
window.addEventListener('resize', syncTickerMobileTop);

function renderMLMetrics() {
  const el = document.getElementById('mlMetricsBadge');
  if (!el) return;
  const m = state.mlMetrics;
  if (!m) {
    el.style.display = 'none';
    return;
  }
  const phaseLabel = m.training_phase === 'pure_real' ? 'real' : (m.training_phase === 'hybrid' ? 'hybrid' : 'prior');
  const bprMae = Number(m.bpr_only_mae_sec || 0);
  const gbdtMae = Number(m.gbdt_mae_sec || 0);
  const imp = Number(m.mae_improvement_pct || 0);
  const impText = (imp >= 0 ? '+' : '') + imp.toFixed(1) + '%';
  const obs = Number(m.real_observations_count || 0);
  const obsPct = Math.max(0, Math.min(100, Math.round((obs / 200) * 100)));
  const maxMae = Math.max(bprMae, gbdtMae, 1);
  const bprW = Math.round((bprMae / maxMae) * 100);
  const gbdtW = Math.round((gbdtMae / maxMae) * 100);
  const hasVal = Number(m.validation_samples || 0) > 0;

  el.innerHTML =
    '<div class="ml-phase-row">' +
      '<span class="ml-phase">GBDT · ' + esc(phaseLabel) + '</span>' +
      '<span class="badge ' + (imp >= 0 ? 'b-ok' : 'b-warn') + '">' + esc(impText) + ' MAE</span>' +
    '</div>' +
    '<div class="kpi-hdr"><span>' + t('ml_obs_progress') + '</span><span class="tnum">' + obs + ' / 200</span></div>' +
    '<div class="kpi-bar"><div class="kpi-bar-fill" style="width:' + obsPct + '%"></div></div>' +
    (hasVal
      ? '<div class="ml-mae-compare">' +
          '<div class="ml-bar-row"><span>' + t('ml_bpr_mae') + '</span><div class="ml-bar-track"><div class="ml-bar-fill-bpr" style="width:' + bprW + '%"></div></div><b class="ml-mae-val">' + bprMae.toFixed(1) + 's</b></div>' +
          '<div class="ml-bar-row"><span>' + t('ml_gbdt_mae') + '</span><div class="ml-bar-track"><div class="ml-bar-fill-gbdt" style="width:' + gbdtW + '%"></div></div><b class="ml-mae-val">' + gbdtMae.toFixed(1) + 's</b></div>' +
        '</div>'
      : '<div style="font-size:11px;color:var(--dim)">' + (m.feature_count || 19) + ' features · ' + obs + ' obs</div>');
  el.style.display = 'block';
}

function flyToEdge(edgeId) {
  const corr = state.trafficCorridors.find(c => c.edge_id === edgeId);
  if (!corr || !corr.path || !corr.path.length || !map) return;
  const pt = corr.path[Math.floor(corr.path.length / 2)];
  setCameraMode('FREE_ORBIT');
  try {
    map.flyTo({ center: [Number(pt[0]), Number(pt[1])], zoom: 15.8, pitch: 52, duration: 850 });
  } catch (_) {}
  if (isMobileViewport()) setMobileSheetCollapsed(true);
}

function renderTrafficSummary() {
  const box = document.getElementById('trafficSummaryBox');
  if (!box) return;
  const edges = Object.values(state.trafficEdgeState || {});
  if (!edges.length) {
    box.innerHTML = '<div style="color:var(--dim);font-size:11px">' + t('traffic_no_data') + '</div>';
    return;
  }
  const congested = edges.filter(e => Number(e.carga_interpolada) >= 50).length;
  const incidents = edges.filter(e => Boolean(e.incident_active)).length;
  const top = edges
    .slice()
    .sort((a, b) => (Number(b.carga_interpolada) || 0) - (Number(a.carga_interpolada) || 0))
    .slice(0, 6);

  box.innerHTML =
    '<div class="kpi-hdr"><span>' + t('traffic_net_hdr') + '</span></div>' +
    '<div class="kpi-grid">' +
      '<div class="kpi-tile"><span>' + t('traffic_edges_lbl') + '</span><b>' + edges.length + '</b></div>' +
      '<div class="kpi-tile"><span>' + t('traffic_cong_lbl') + '</span><b style="color:' + (congested > 0 ? 'var(--warn)' : 'var(--ok)') + '">' + congested + '</b></div>' +
      '<div class="kpi-tile"><span>' + t('traffic_inc_lbl') + '</span><b style="color:' + (incidents > 0 ? 'var(--bad)' : 'var(--ok)') + '">' + incidents + '</b></div>' +
    '</div>' +
    '<div class="kpi-sec">' +
      '<div class="kpi-hdr"><span>' + t('traffic_top_hdr') + '</span></div>' +
      top.map(e => {
        const load = Math.round(Number(e.carga_interpolada) || 0);
        const cls = load >= 75 ? 'b-bad' : (load >= 50 ? 'b-warn' : 'b-ok');
        const inc = e.incident_active ? ' · ⚠' : '';
        return '<div class="corridor-row" data-edge-id="' + escAttr(e.edge_id) + '">' +
          '<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + esc(e.edge_id) + inc + '</span>' +
          '<span class="badge corridor-load ' + cls + '">' + load + '%</span>' +
        '</div>';
      }).join('') +
    '</div>';
}

function toggleTrafficLayer() {
  state.showTrafficLayer = !state.showTrafficLayer;
  const chk = document.getElementById('layerTraffic');
  if (chk) chk.checked = state.showTrafficLayer;
  const btn = document.getElementById('btn-traffic-layer');
  if (btn) btn.className = state.showTrafficLayer ? 'sm' : 'sm sec';
  renderDeckLayers();
}

async function sendTestWhatsApp() {
  const msgEl = document.getElementById('waStatusMsg');
  const btn = document.getElementById('testWaBtn');
  if (btn) btn.disabled = true;
  if (msgEl) msgEl.innerHTML = '<div class="msg ok">' + t('wa_sending') + '</div>';
  try {
    const res = await fetch('/api/v1/alerts/test-whatsapp', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ line_id: '1', stop_id: '72' })
    });
    const data = await res.json();
    if (res.ok && data.ok) {
      if (msgEl) msgEl.innerHTML = '<div class="msg ok">' + t('wa_ok') + '</div>';
      setTimeout(fetchTwinState, 1200);
    } else {
      if (msgEl) msgEl.innerHTML = '<div class="msg err">' + t('wa_err') + esc(data.error || res.status) + '</div>';
    }
  } catch (e) {
    if (msgEl) msgEl.innerHTML = '<div class="msg err">' + t('wa_err') + esc(String(e)) + '</div>';
  } finally {
    setAssistantBusy(false);
  }
}

function appendChatMessage(role, text, actionText, isPending) {
  const log = document.getElementById('aiChatLog');
  if (!log) return null;
  const msg = document.createElement('div');
  msg.className = 'ai-msg ' + role + (isPending ? ' pending' : '');
  const meta = document.createElement('div');
  meta.className = 'ai-msg-meta';
  meta.textContent = role === 'user' ? t('ai_you_label') : t('ai_bot_label');
  const body = document.createElement('div');
  body.textContent = text;
  msg.appendChild(meta);
  msg.appendChild(body);
  const cleanAction = String(actionText || '').trim();
  if (cleanAction && !/^(null|none|n\/a|undefined)$/i.test(cleanAction)) {
    const act = document.createElement('div');
    act.className = 'ai-msg-action';
    act.textContent = '→ ' + cleanAction;
    msg.appendChild(act);
  }
  log.appendChild(msg);
  log.scrollTop = log.scrollHeight;
  return msg;
}

function initAssistantChat(forceReset) {
  const log = document.getElementById('aiChatLog');
  if (!log) return;
  if (forceReset) log.innerHTML = '';
  if (log.children.length === 0) {
    appendChatMessage('assistant', t('ai_welcome_msg'), '', false);
  }
}

function applyAIEnabledUI(enabled) {
  state.aiEnabled = !!enabled;
  const banner = document.getElementById('aiDisabledBanner');
  if (banner) banner.style.display = state.aiEnabled ? 'none' : 'block';
  const toggleBtn = document.getElementById('aiToggleBtn');
  if (toggleBtn) {
    if (isPublicReadonly()) {
      toggleBtn.style.display = 'none';
    } else {
      toggleBtn.style.display = 'inline-flex';
      toggleBtn.textContent = state.aiEnabled ? t('ai_toggle_on') : t('ai_toggle_off');
      toggleBtn.classList.toggle('ai-toggle-on', state.aiEnabled);
      toggleBtn.classList.toggle('ai-toggle-off', !state.aiEnabled);
    }
  }
  setAssistantBusy(state.aiQueryInFlight);
}

async function fetchAIStatus() {
  try {
    const res = await fetch('/api/v1/assistant/status');
    if (!res.ok) return;
    const data = await res.json();
    if (typeof data.ai_enabled === 'boolean') {
      applyAIEnabledUI(data.ai_enabled);
    }
  } catch (_) {}
}

async function toggleAIEnabled() {
  if (isPublicReadonly() || state.aiQueryInFlight) return;
  const next = !state.aiEnabled;
  try {
    const res = await fetch('/api/v1/assistant/status', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ enabled: next })
    });
    const data = await res.json();
    if (res.ok && typeof data.ai_enabled === 'boolean') {
      applyAIEnabledUI(data.ai_enabled);
    }
  } catch (_) {}
}

function setAssistantBusy(busy) {
  state.aiQueryInFlight = !!busy;
  const disabled = !!busy || !state.aiEnabled;
  const input = document.getElementById('aiQueryInput');
  const btn = document.getElementById('aiQueryBtn');
  const clearBtn = document.getElementById('aiClearBtn');
  if (btn) btn.disabled = disabled;
  if (input) input.disabled = disabled;
  if (clearBtn) clearBtn.disabled = !!busy;
  document.querySelectorAll('.ai-sugg-chip').forEach(chip => {
    chip.disabled = disabled;
  });
  if (!busy && state.aiEnabled && input) input.focus();
}

async function sendAssistantQuery(overrideQuestion) {
  if (state.aiQueryInFlight || !state.aiEnabled) return;
  const input = document.getElementById('aiQueryInput');
  const raw = typeof overrideQuestion === 'string' ? overrideQuestion : (input ? input.value : '');
  const question = String(raw || '').trim();
  if (!question) {
    appendChatMessage('error', t('ai_query_empty'), '', false);
    return;
  }
  setAssistantBusy(true);
  if (input && typeof overrideQuestion !== 'string') input.value = '';
  appendChatMessage('user', question, '', false);
  const pendingEl = appendChatMessage('assistant', t('ai_query_sending'), '', true);
  try {
    const res = await fetch('/api/v1/assistant/query', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        line_id: state.selectedLineId || '',
        stop_id: state.selectedStopId || '',
        question
      })
    });
    const rawText = await res.text();
    let data = null;
    try {
      data = rawText ? JSON.parse(rawText) : null;
    } catch (_) {
      data = null;
    }
    if (pendingEl) pendingEl.remove();
    if (res.ok && data && data.ok && data.reply) {
      appendChatMessage('assistant', data.reply.answer_es || '', data.reply.recommended_action || '', false);
    } else if (data && data.ai_disabled) {
      applyAIEnabledUI(false);
      appendChatMessage('error', data.error || t('ai_disabled_banner'), '', false);
    } else if (data && data.error) {
      appendChatMessage('error', data.error, '', false);
    } else if (res.status === 504 || res.status === 502 || res.status === 408) {
      appendChatMessage('error', state.lang === 'en'
        ? ('The assistant timed out (HTTP ' + res.status + '). Please try again in a few seconds.')
        : ('El asistente tardó demasiado en responder (HTTP ' + res.status + '). Inténtalo de nuevo en unos segundos.'), '', false);
    } else {
      appendChatMessage('error', 'HTTP ' + res.status, '', false);
    }
  } catch (e) {
    if (pendingEl) pendingEl.remove();
    appendChatMessage('error', String(e), '', false);
  } finally {
    setAssistantBusy(false);
  }
}

function formatETA(sec) {
  const s = Math.max(0, Number(sec) || 0);
  if (s < 60) return s + 's';
  const m = Math.floor(s / 60);
  const rem = s % 60;
  return m + 'm ' + (rem < 10 ? '0' : '') + rem + 's';
}

function esc(s) {
  return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;' }[c]));
}

function escAttr(s) {
  return String(s == null ? '' : s).replace(/[^a-zA-Z0-9_:\-]/g, '');
}

// Smooth motion: each bus glides from where it is drawn to its newest reported
// position over roughly the time between reports. Only real positions are used
// as targets, so the map trails the data by at most one report interval.
const MOTION_FRAME_MS = 100;
const MOTION_MIN_MS = 3000;
const MOTION_MAX_MS = 25000;
const MOTION_SNAP_METERS = 220;

function motionPosition(m, now) {
  const t = m.duration > 0 ? Math.min(1, Math.max(0, (now - m.start) / m.duration)) : 1;
  return {
    latitude: m.fromLat + (m.toLat - m.fromLat) * t,
    longitude: m.fromLon + (m.toLon - m.fromLon) * t
  };
}

function planVehicleMotion(vehicles, now) {
  const next = new Map();
  for (const v of vehicles) {
    const lat = Number(v.latitude);
    const lon = Number(v.longitude);
    const reported = Number(v.bearing_deg) || 0;
    let m = state.motion.get(v.vehicle_id);
    if (!m) {
      m = { fromLat: lat, fromLon: lon, toLat: lat, toLon: lon, start: now, duration: 0, fixAt: now, bearing: reported };
    } else if (lat !== m.toLat || lon !== m.toLon) {
      const cur = motionPosition(m, now);
      const north = (lat - cur.latitude) * 111320;
      const east = (lon - cur.longitude) * 111320 * Math.cos((lat * Math.PI) / 180);
      const meters = Math.hypot(north, east);
      const dtSec = Math.max(0.5, (now - m.fixAt) / 1000);
      const snap = meters > MOTION_SNAP_METERS || (meters / dtSec) > 36;
      m.duration = snap ? 0 : Math.min(MOTION_MAX_MS, Math.max(MOTION_MIN_MS, now - m.fixAt));
      m.fromLat = snap ? lat : cur.latitude;
      m.fromLon = snap ? lon : cur.longitude;
      m.toLat = lat;
      m.toLon = lon;
      m.start = now;
      m.fixAt = now;
      // Live EMT positions carry no heading, so derive it from the movement.
      if (reported) m.bearing = reported;
      else if (meters > 3) m.bearing = ((Math.atan2(east, north) * 180) / Math.PI + 360) % 360;
    } else if (reported) {
      m.bearing = reported;
    }
    Object.assign(v, motionPosition(m, now));
    v.bearing_deg = m.bearing;
    next.set(v.vehicle_id, m);
  }
  state.motion = next;
}

function stepClientInterpolation() {
  const now = Date.now();
  let moved = false;
  for (const v of state.vehicles) {
    const m = state.motion.get(v.vehicle_id);
    if (!m || m.duration <= 0 || now - m.start > m.duration + MOTION_FRAME_MS) continue;
    Object.assign(v, motionPosition(m, now));
    moved = true;
  }
  if (moved) {
    renderVehicleFrame();
  }
}

window.__MADRID_TWIN_DEBUG__ = {
  getState: () => {
    let zoom = 0, pitch = 0, bearing = 0, center = [-3.6931, 40.4193];
    if (map) {
      try {
        zoom = map.getZoom();
        pitch = map.getPitch();
        bearing = map.getBearing();
        const c = map.getCenter();
        center = [c.lng, c.lat];
      } catch (_) {}
    }
    return {
      cameraMode: state.cameraMode,
      followedVehicleId: state.followedVehicleId,
      telemetryMode: state.telemetryMode,
      ledgerBacked: state.ledgerBacked,
      binduSQLOK: state.binduSQLOK,
      vehicleCount: state.vehicles.length,
      buildingCount: (state.buildings && state.buildings.features) ? state.buildings.features.length : 0,
      lineFilter: Array.from(state.lineFilter),
      savedStopsCount: state.savedStops.length,
      lang: state.lang,
      zoom,
      pitch,
      bearing,
      center
    };
  },
  followVehicle: (id) => followVehicle(id),
  followFirstVehicle: () => followSelectedOrFirst(),
  simulateDwellState: (s) => simulateDwellState(s),
  applyVehicleState: (p) => applyVehicleState(p),
  refreshTwinState: () => fetchTwinState(),
  setCameraMode: (m) => setCameraMode(m),
  flyToStop: (id) => flyToStop(id),
  setLineFilter: (arr) => presetLineFilter(Array.isArray(arr) ? arr : []),
  applyTwinState: (p) => applyTwinState(p),
  getVehicles: () => state.vehicles,
  getFollowedVehicleStats: () => state.followedVehicleStats,
  getSavedStops: () => state.savedStops,
  getMap: () => map,
  get map() { return map; }
};

function isMobileViewport() {
  return window.innerWidth <= 900;
}

function setMobileSheetCollapsed(collapsed) {
  document.body.classList.toggle('mobile-sheet-collapsed', !!collapsed);
  if (collapsed) {
    document.querySelectorAll('.mobile-tab-btn[data-tab-target]').forEach(btn => {
      btn.classList.remove('active');
    });
  }
  const toggleBtn = document.getElementById('mobileSheetToggle');
  if (toggleBtn) {
    const key = collapsed ? 'sheet_show' : 'sheet_hide';
    toggleBtn.setAttribute('data-i18n', key);
    toggleBtn.textContent = t(key);
  }
}

function setMobileTab(tabName, expandSheet = true) {
  document.querySelectorAll('.panel[data-mobile-tab]').forEach(panel => {
    panel.classList.toggle('mobile-active', panel.getAttribute('data-mobile-tab') === tabName);
  });
  document.querySelectorAll('.mobile-tab-btn[data-tab-target]').forEach(btn => {
    btn.classList.toggle('active', btn.getAttribute('data-tab-target') === tabName);
  });
  if (expandSheet) {
    setMobileSheetCollapsed(false);
  }
}

function bindUIEvents() {
  const byId = (id) => document.getElementById(id);
  byId('btn-follow-bus')?.addEventListener('click', () => followSelectedOrFirst());
  byId('btn-overview')?.addEventListener('click', () => resetMadridOverview());
  byId('btn-north-zone')?.addEventListener('click', () => flyToNorthZone());
  byId('btn-traffic-layer')?.addEventListener('click', () => toggleTrafficLayer());
  byId('langSel')?.addEventListener('change', (e) => setLang(e.target.value));
  byId('line-filter')?.addEventListener('input', () => renderLinesList());
  byId('chipAll')?.addEventListener('click', () => clearLineFilter());
  byId('chipCRTM')?.addEventListener('click', () => toggleCRTMFilter());
  byId('chipHub')?.addEventListener('click', () => presetLineFilter(['1', '27', 'C1', 'C2', '14', '203']));
  byId('chipNight')?.addEventListener('click', () => presetNightFilter());
  byId('chipDelayed')?.addEventListener('click', () => toggleDelayedFilter());
  byId('stopSearchInp')?.addEventListener('input', () => renderStopSearch());
  byId('testWaBtn')?.addEventListener('click', () => sendTestWhatsApp());
  byId('followHudOverviewBtn')?.addEventListener('click', () => resetMadridOverview());

  // Collapsible sidebars
  byId('toggleLeftRail')?.addEventListener('click', () => {
    const el = byId('sidebarLeft');
    if (!el) return;
    const collapsed = el.classList.toggle('collapsed');
    byId('toggleLeftRail').textContent = collapsed ? '›' : '‹';
  });
  byId('toggleRightRail')?.addEventListener('click', () => {
    const el = byId('sidebarRight');
    if (!el) return;
    const collapsed = el.classList.toggle('collapsed');
    document.body.classList.toggle('right-collapsed', collapsed);
    byId('toggleRightRail').textContent = collapsed ? '‹' : '›';
  });

  // On-screen Map Navigation Controls
  byId('navPanUp')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    map.panBy([0, -140], { duration: 240 });
  });
  byId('navPanDown')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    map.panBy([0, 140], { duration: 240 });
  });
  byId('navPanLeft')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    map.panBy([-140, 0], { duration: 240 });
  });
  byId('navPanRight')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    map.panBy([140, 0], { duration: 240 });
  });
  byId('navResetNorth')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    map.easeTo({ bearing: 0, pitch: 52, duration: 420 });
  });
  byId('navZoomIn')?.addEventListener('click', () => {
    if (map) map.zoomIn({ duration: 220 });
  });
  byId('navZoomOut')?.addEventListener('click', () => {
    if (map) map.zoomOut({ duration: 220 });
  });
  byId('navRotateLeft')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    map.easeTo({ bearing: map.getBearing() - 30, duration: 260 });
  });
  byId('navRotateRight')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    map.easeTo({ bearing: map.getBearing() + 30, duration: 260 });
  });
  byId('navTiltToggle')?.addEventListener('click', () => {
    if (!map) return;
    setCameraMode('FREE_ORBIT');
    const next = map.getPitch() > 25 ? 0 : 54;
    map.easeTo({ pitch: next, duration: 320 });
  });

  // Segmented desktop tabs
  document.querySelectorAll('[data-left-tab]').forEach(btn => {
    btn.addEventListener('click', () => setLeftTab(btn.getAttribute('data-left-tab')));
  });
  document.querySelectorAll('[data-right-tab]').forEach(btn => {
    btn.addEventListener('click', () => setRightTab(btn.getAttribute('data-right-tab')));
  });

  // Status & Layers popovers
  byId('statusPillBtn')?.addEventListener('click', (e) => {
    e.stopPropagation();
    const pop = byId('statusPopover');
    const layersPop = byId('layersPopover');
    if (layersPop) layersPop.style.display = 'none';
    if (!pop) return;
    const open = pop.style.display !== 'block';
    pop.style.display = open ? 'block' : 'none';
    byId('statusPillBtn').setAttribute('aria-expanded', open ? 'true' : 'false');
  });
  byId('btn-layers')?.addEventListener('click', (e) => {
    e.stopPropagation();
    const pop = byId('layersPopover');
    const statusPop = byId('statusPopover');
    if (statusPop) statusPop.style.display = 'none';
    if (!pop) return;
    const open = pop.style.display !== 'block';
    pop.style.display = open ? 'block' : 'none';
    byId('btn-layers').setAttribute('aria-expanded', open ? 'true' : 'false');
  });
  byId('layersCloseBtn')?.addEventListener('click', () => {
    const pop = byId('layersPopover');
    if (pop) pop.style.display = 'none';
  });
  document.addEventListener('click', (e) => {
    if (!e.target.closest('#statusPopover') && !e.target.closest('#statusPillBtn')) {
      const sp = byId('statusPopover');
      if (sp) sp.style.display = 'none';
    }
    if (!e.target.closest('#layersPopover') && !e.target.closest('#btn-layers')) {
      const lp = byId('layersPopover');
      if (lp) lp.style.display = 'none';
    }
  });

  // Layer toggles
  byId('layerCatastro')?.addEventListener('change', (e) => {
    state.showCatastroLayer = Boolean(e.target.checked);
    if (map && map.getLayer('catastro-buildings-3d')) {
      map.setLayoutProperty('catastro-buildings-3d', 'visibility', state.showCatastroLayer ? 'visible' : 'none');
    }
  });
  byId('layerTraffic')?.addEventListener('change', (e) => {
    state.showTrafficLayer = Boolean(e.target.checked);
    const btn = byId('btn-traffic-layer');
    if (btn) btn.className = state.showTrafficLayer ? 'sm' : 'sm sec';
    renderDeckLayers();
  });
  byId('layerRoutes')?.addEventListener('change', (e) => {
    state.showRoutesLayer = Boolean(e.target.checked);
    renderDeckLayers();
  });
  byId('layerStops')?.addEventListener('change', (e) => {
    state.showStopsLayer = Boolean(e.target.checked);
    renderDeckLayers();
  });
  byId('layerBuses')?.addEventListener('change', (e) => {
    state.showBusesLayer = Boolean(e.target.checked);
    renderDeckLayers();
  });

  // Alert filter chips & traffic corridor click
  document.querySelectorAll('[data-alert-filter]').forEach(chip => {
    chip.addEventListener('click', () => {
      state.alertFilter = chip.getAttribute('data-alert-filter') || 'all';
      document.querySelectorAll('[data-alert-filter]').forEach(c => {
        c.classList.toggle('active', c === chip);
      });
      renderAlerts();
    });
  });
  byId('trafficSummaryBox')?.addEventListener('click', (e) => {
    const row = e.target.closest('.corridor-row[data-edge-id]');
    if (row) flyToEdge(row.getAttribute('data-edge-id'));
  });

  byId('linesList')?.addEventListener('change', (e) => {
    const inp = e.target.closest('input[data-line-key]');
    if (inp) toggleLineFilter(inp.getAttribute('data-line-key'));
  });
  byId('stopSearchResults')?.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-action="toggle-save-stop"]');
    if (btn) toggleSaveStop(btn.getAttribute('data-stop-id'));
  });
  byId('selectedStopBox')?.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-action="toggle-save-stop"]');
    if (btn) toggleSaveStop(btn.getAttribute('data-stop-id'));
  });
  byId('savedStopsList')?.addEventListener('click', (e) => {
    const flyBtn = e.target.closest('button[data-action="fly-to-stop"]');
    if (flyBtn) {
      flyToStop(flyBtn.getAttribute('data-stop-id'));
      return;
    }
    const saveBtn = e.target.closest('button[data-action="toggle-save-stop"]');
    if (saveBtn) toggleSaveStop(saveBtn.getAttribute('data-stop-id'));
  });
  byId('alertsList')?.addEventListener('click', (e) => {
    const locBtn = e.target.closest('button[data-action="locate-alert"]');
    if (locBtn) {
      e.stopPropagation();
      const idx = Number(locBtn.getAttribute('data-alert-idx'));
      if (!Number.isNaN(idx)) flyToAlertZone(state.renderedAlerts[idx]);
      return;
    }
    const card = e.target.closest('.alert-item[data-alert-idx]');
    if (card) {
      const idx = Number(card.getAttribute('data-alert-idx'));
      if (!Number.isNaN(idx)) openAlertModal(idx);
    }
  });
  byId('alertsList')?.addEventListener('keydown', (e) => {
    if (e.key !== 'Enter' && e.key !== ' ') return;
    if (e.target.closest('button[data-action="locate-alert"]')) return;
    const card = e.target.closest('.alert-item[data-alert-idx]');
    if (card) {
      e.preventDefault();
      const idx = Number(card.getAttribute('data-alert-idx'));
      if (!Number.isNaN(idx)) openAlertModal(idx);
    }
  });
  byId('alertModalClose')?.addEventListener('click', () => closeAlertModal());
  byId('alertModalCloseBtn')?.addEventListener('click', () => closeAlertModal());
  byId('alertModal')?.addEventListener('click', (e) => {
    if (e.target && e.target.id === 'alertModal') closeAlertModal();
  });
  byId('alertModalFlyBtn')?.addEventListener('click', () => {
    const item = state.activeAlertModalItem;
    closeAlertModal();
    if (item) flyToAlertZone(item);
  });
  byId('alertModalFollowBtn')?.addEventListener('click', (e) => {
    const busId = e.currentTarget?.dataset?.busId;
    closeAlertModal();
    if (busId) {
      followVehicle(busId);
      if (isMobileViewport()) setMobileSheetCollapsed(true);
    }
  });
  byId('aiQueryBtn')?.addEventListener('click', () => sendAssistantQuery());
  byId('aiToggleBtn')?.addEventListener('click', () => toggleAIEnabled());
  byId('aiClearBtn')?.addEventListener('click', () => {
    if (!state.aiQueryInFlight) initAssistantChat(true);
  });
  document.querySelectorAll('.ai-sugg-chip').forEach(chip => {
    chip.addEventListener('click', () => sendAssistantQuery(chip.textContent || ''));
  });
  byId('aiQueryInput')?.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      sendAssistantQuery();
    }
  });
  byId('btn-tour')?.addEventListener('click', () => openTour(0));
  byId('tourCloseBtn')?.addEventListener('click', () => closeTour(false));
  byId('tourPrevBtn')?.addEventListener('click', prevTourStep);
  byId('tourNextBtn')?.addEventListener('click', nextTourStep);
  byId('tourModal')?.addEventListener('click', (e) => {
    if (e.target && e.target.id === 'tourModal') closeTour(false);
  });
  document.addEventListener('keydown', (e) => {
    const tourOpen = byId('tourModal') && byId('tourModal').style.display !== 'none';
    if (tourOpen) {
      if (e.key === 'Escape') closeTour(false);
      else if (e.key === 'ArrowRight') nextTourStep();
      else if (e.key === 'ArrowLeft') prevTourStep();
      return;
    }
    if (e.key === 'Escape' && state.activeAlertModalItem) {
      closeAlertModal();
    }
  });
  byId('mobileTabs')?.addEventListener('click', (e) => {
    const tabBtn = e.target.closest('button[data-tab-target]');
    if (tabBtn) {
      const target = tabBtn.getAttribute('data-tab-target');
      const isAlreadyActive = tabBtn.classList.contains('active') && !document.body.classList.contains('mobile-sheet-collapsed');
      if (isAlreadyActive) {
        setMobileSheetCollapsed(true);
      } else {
        setMobileTab(target, true);
      }
      return;
    }
    if (e.target.closest('#mobileSheetToggle')) {
      setMobileSheetCollapsed(!document.body.classList.contains('mobile-sheet-collapsed'));
    }
  });
}

document.addEventListener('DOMContentLoaded', () => {
  bindUIEvents();
  setLang('es');
  if (isMobileViewport()) {
    setMobileSheetCollapsed(true);
  }
  initMap();
  fetchNetwork();
  fetchTrafficCorridors();
  fetchTrafficState();
  fetchMLMetrics();
  fetchBinduStats();
  fetchAIStatus();
  fetchSavedStops().then(() => fetchTwinState());
  fetchBuildingsForViewport();
  setInterval(fetchTwinState, 3000);
  setInterval(fetchTrafficState, 15000);
  setInterval(fetchMLMetrics, 30000);
  setInterval(fetchBinduStats, 10000);
  setInterval(stepClientInterpolation, MOTION_FRAME_MS);
  if (localStorage.getItem('madridbus_tour_dismissed') !== '1') {
    setTimeout(() => openTour(0), 900);
  }
});

const TOUR_STEPS = [
  {
    target: '.controls',
    tab: null,
    gif: '/static/tour/step1_map.gif',
    es: {
      title: '1. Mapa 3D y Controles de Cámara',
      body: 'Explora Madrid en 3D con los edificios del Catastro y los autobuses en movimiento. Usa "Seguir Bus", "Vista Madrid", "Zona Norte" o "Capas" para alternar el 3D, tráfico y paradas.',
      tip: 'Consejo: haz clic directamente sobre cualquier autobús 3D del mapa para seleccionarlo.'
    },
    en: {
      title: '1. 3D Map & Camera Controls',
      body: 'Explore 3D Madrid with Catastro buildings and moving buses. Use "Follow Bus", "Madrid Overview", "North Zone", or "Layers" to toggle 3D, traffic, and stops.',
      tip: 'Tip: click any 3D bus on the map to select and inspect it.'
    }
  },
  {
    target: '#statusPillBtn',
    tab: null,
    gif: '/static/tour/step2_status.gif',
    es: {
      title: '2. Estado en Vivo del Gemelo',
      body: 'Esta píldora muestra cuántos buses hay activos y en 3D. Al pulsarla verás si la telemetría está conectada en tiempo real al ledger Bindu o en modo respaldo GTFS.',
      tip: 'Consejo: el punto verde parpadeante indica refresco continuo cada pocos segundos.'
    },
    en: {
      title: '2. Live Twin Status',
      body: 'This pill shows active and 3D bus counts. Click it to check whether telemetry is live on the Bindu ledger or running on GTFS schedule fallback.',
      tip: 'Tip: the pulsing dot indicates continuous live polling.'
    }
  },
  {
    target: '.sidebar',
    tab: 'bus',
    gif: '/static/tour/step3_bus.gif',
    es: {
      title: '3. Pestaña Bus: Telemetría 3D',
      body: 'Aquí ves el detalle del autobús seleccionado: línea, destino, secuencia de paradas y botón para seguir su recorrido en cámara 3D.',
      tip: 'Consejo: cambia de pestaña arriba o en la barra inferior en móvil.'
    },
    en: {
      title: '3. Bus Tab: 3D Telemetry',
      body: 'View the selected bus details: line, destination, stop sequence, and a button to follow it with the 3D camera.',
      tip: 'Tip: switch tabs at the top or via the bottom bar on mobile.'
    }
  },
  {
    target: '.sidebar',
    tab: 'lines',
    gif: '/static/tour/step4_lines.gif',
    es: {
      title: '4. Líneas y Paradas Guardadas',
      body: 'En "Líneas" filtra por número o municipio (EMT, Interurbanos, Búhos) para trazar su ruta. En "Paradas" busca cualquier parada por código o nombre y guárdala en favoritos.',
      tip: 'Consejo: al pulsar una parada guardada verás las próximas llegadas estimadas.'
    },
    en: {
      title: '4. Lines & Saved Stops',
      body: 'In "Lines" filter by number or town (EMT, Interurban, Night Owls) to trace routes. In "Stops" search any stop by code or name and save favorites.',
      tip: 'Tip: click any saved stop to inspect upcoming arrivals.'
    }
  },
  {
    target: '.sidebar',
    tab: 'traffic',
    gif: '/static/tour/step5_traffic.gif',
    es: {
      title: '5. Tráfico BPR y Alertas ML',
      body: 'En "Tráfico" consulta los corredores más congestionados y métricas del modelo predictivo. En "Alertas" revisa retrasos predichos e incidencias de servicio en tiempo real.',
      tip: 'Consejo: pulsa cualquier alerta para volar en el mapa hasta la zona afectada.'
    },
    en: {
      title: '5. BPR Traffic & ML Alerts',
      body: 'In "Traffic" monitor the most congested corridors and ML metrics. In "Alerts" review predicted delays and live service incidents.',
      tip: 'Tip: click any alert to fly the 3D map to the affected area.'
    }
  },
  {
    target: '.sidebar',
    tab: 'assistant',
    gif: '/static/tour/step6_assistant.gif',
    es: {
      title: '6. Asistente IA Operativo',
      body: 'Pregunta en lenguaje natural por líneas, paradas, tiempos de trayecto entre paradas o retrasos activos. Responde usando el catálogo GTFS y las alertas en tiempo real.',
      tip: 'Ejemplo: "¿Cuánto tiempo tardo desde Plaza Castilla a Atocha en el 27?"'
    },
    en: {
      title: '6. Operational AI Assistant',
      body: 'Ask in natural language about bus lines, stops, travel times between stops, or active delays using live GTFS and service alerts.',
      tip: 'Example: "Are there active delays right now?"'
    }
  }
];

let tourStepIdx = 0;

function clearTourHighlight() {
  document.querySelectorAll('.tour-highlight').forEach(el => el.classList.remove('tour-highlight'));
}

function renderTourStep() {
  const modal = document.getElementById('tourModal');
  if (!modal) return;
  const step = TOUR_STEPS[tourStepIdx] || TOUR_STEPS[0];
  const lang = state.lang === 'en' ? 'en' : 'es';
  const copy = step[lang] || step.es;

  if (step.tab && typeof setMobileTab === 'function') {
    setMobileTab(step.tab, true);
  }
  clearTourHighlight();
  if (step.target) {
    const el = document.querySelector(step.target);
    if (el) el.classList.add('tour-highlight');
  }

  const badge = document.getElementById('tourStepBadge');
  if (badge) badge.textContent = `${tourStepIdx + 1} / ${TOUR_STEPS.length}`;
  const titleEl = document.getElementById('tourTitle');
  if (titleEl) titleEl.textContent = copy.title;
  const mediaEl = document.getElementById('tourMedia');
  const gifEl = document.getElementById('tourGif');
  if (mediaEl && gifEl) {
    if (step.gif) {
      gifEl.src = step.gif;
      gifEl.alt = copy.title;
      mediaEl.style.display = 'block';
    } else {
      mediaEl.style.display = 'none';
    }
  }
  const bodyEl = document.getElementById('tourBody');
  if (bodyEl) bodyEl.textContent = copy.body;
  const tipEl = document.getElementById('tourTip');
  if (tipEl) tipEl.textContent = copy.tip;

  const prevBtn = document.getElementById('tourPrevBtn');
  if (prevBtn) prevBtn.disabled = tourStepIdx === 0;
  const nextBtn = document.getElementById('tourNextBtn');
  if (nextBtn) {
    nextBtn.textContent = tourStepIdx >= TOUR_STEPS.length - 1 ? t('tour_done') : t('tour_next');
  }
}

function openTour(startIdx) {
  const modal = document.getElementById('tourModal');
  if (!modal) return;
  tourStepIdx = typeof startIdx === 'number' ? Math.max(0, Math.min(startIdx, TOUR_STEPS.length - 1)) : 0;
  const chk = document.getElementById('tourDontShowChk');
  if (chk) chk.checked = localStorage.getItem('madridbus_tour_dismissed') === '1';
  modal.style.display = 'flex';
  renderTourStep();
}

function closeTour(completed) {
  const modal = document.getElementById('tourModal');
  if (modal) modal.style.display = 'none';
  clearTourHighlight();
  const chk = document.getElementById('tourDontShowChk');
  if (completed || (chk && chk.checked)) {
    localStorage.setItem('madridbus_tour_dismissed', '1');
  }
}

function nextTourStep() {
  if (tourStepIdx >= TOUR_STEPS.length - 1) {
    closeTour(true);
    return;
  }
  tourStepIdx++;
  renderTourStep();
}

function prevTourStep() {
  if (tourStepIdx <= 0) return;
  tourStepIdx--;
  renderTourStep();
}
