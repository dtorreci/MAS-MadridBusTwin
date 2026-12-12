const I18N = {
  es: {
    follow_btn: 'Seguir Bus',
    overview_btn: 'Vista Madrid',
    traffic_btn: 'Tráfico BPR',
    followed_bus_hdr: 'Telemetría Bus 3D',
    no_bus_selected: 'Haz clic en un bus 3D o pulsa "Seguir Bus".',
    lines_hdr: 'Líneas EMT Madrid',
    line_search_ph: 'Buscar línea (ej. 1, 27, C1, N1)...',
    chip_all: 'Todas',
    chip_hubs: 'Troncales',
    chip_night: 'Búhos (N*)',
    saved_stops_hdr: 'Paradas Guardadas',
    stop_search_ph: 'Buscar cualquier parada EMT (ej. 72, Cibeles, Sol)...',
    alerts_hdr: 'Alertas & WhatsApp',
    alerts_hdr_public: 'Alertas de Servicio EMT',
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
    sheet_hide: 'Mapa',
    sheet_show: 'Panel'
  },
  en: {
    follow_btn: 'Follow Bus',
    overview_btn: 'Madrid Overview',
    traffic_btn: 'BPR Traffic',
    followed_bus_hdr: '3D Bus Telemetry',
    no_bus_selected: 'Click a 3D bus or press "Follow Bus".',
    lines_hdr: 'EMT Madrid Lines',
    line_search_ph: 'Filter lines (e.g. 1, 27, C1, N1)...',
    chip_all: 'All Lines',
    chip_hubs: 'Core Hubs',
    chip_night: 'Night Owls',
    saved_stops_hdr: 'Saved Stops',
    stop_search_ph: 'Search any EMT stop (e.g. 72, Cibeles, Sol)...',
    alerts_hdr: 'Alerts & WhatsApp',
    alerts_hdr_public: 'EMT Service Alerts',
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
    analytics_avg_dwell: 'Avg Dwell',
    analytics_max_dwell: 'Max Dwell',
    analytics_day_routes: 'Past Trips',
    analytics_day_stops: 'Day Stops',
    analytics_day_avg: 'Day Avg',
    analytics_no_past: 'No completed trips yet today',
    analytics_live_badge: 'LIVE MEASURED (EMT)',
    analytics_gtfs_badge: 'GTFS SCHEDULE EST.',
    analytics_loading: 'Loading route analytics...',
    tab_bus: 'Bus',
    tab_lines: 'Lines',
    tab_stops: 'Stops',
    tab_alerts: 'Alerts',
    sheet_hide: 'Map',
    sheet_show: 'Panel'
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
  arrivals: [],
  alerts: [],
  trafficCorridors: [],
  trafficEdgeState: {},
  trafficPredictions: [],
  trafficAlerts: [],
  mlMetrics: null,
  showTrafficLayer: true,
  savedStops: [],
  buildings: { type: 'FeatureCollection', features: [] },
  telemetryMode: 'GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS',
  ledgerBacked: false,
  binduSQLOK: false,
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
  renderBadges();
  renderFollowedBusCard();
  renderSavedStops();
  renderAlerts();
}

function setCameraMode(mode) {
  if (mode !== 'FOLLOW_CRUISE' && mode !== 'STOP_OVERVIEW' && mode !== 'FREE_ORBIT') return;
  state.cameraMode = mode;
  renderBadges();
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
  const cntEl = document.getElementById('countsBadge');
  if (cntEl) {
    const bCount = (state.buildings && state.buildings.features) ? state.buildings.features.length : 0;
    cntEl.textContent = state.vehicles.length + ' buses · ' + bCount + ' 3D';
  }
}

function ensureCatastroLayer() {
  if (!map || !map.isStyleLoaded()) return;
  try {
    if (!map.getSource('catastro-buildings')) {
      map.addSource('catastro-buildings', {
        type: 'geojson',
        data: state.buildings
      });
    }
    if (!map.getLayer('catastro-buildings-3d')) {
      map.addLayer({
        id: 'catastro-buildings-3d',
        type: 'fill-extrusion',
        source: 'catastro-buildings',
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

function switchToFallbackStyle() {
  if (!map || state.fallbackStyleApplied) return;
  state.fallbackStyleApplied = true;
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

  map.on('error', () => {
    switchToFallbackStyle();
  });

  map.on('styleimagemissing', (e) => {
    try {
      if (e && e.id && !map.hasImage(e.id)) {
        map.addImage(e.id, { width: 1, height: 1, data: new Uint8Array(4) });
      }
    } catch (_) {}
  });

  map.on('style.load', () => {
    ensureCatastroLayer();
  });

  map.on('load', () => {
    ensureCatastroLayer();
    initDeckOverlay();
    scheduleBuildingsFetch();
  });

  // Fallback timer if external liberty style takes too long
  setTimeout(() => {
    if (map && !map.isStyleLoaded() && !state.fallbackStyleApplied) {
      switchToFallbackStyle();
    }
  }, 4000);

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
  if (!deckOverlay || typeof deck === 'undefined') return;
  try {
    const filteredVehicles = getFilteredVehicles();
    const shapeEntries = Object.entries(state.shapes || {}).slice(0, 80).map(([id, path]) => ({ id, path }));
    const savedSet = new Set(state.savedStops.map(s => String(s.stop_id)));
    const visibleStops = state.stops.slice(0, 1200);

    const layers = [
      new deck.PathLayer({
        id: 'osm-traffic-corridors',
        data: state.showTrafficLayer ? state.trafficCorridors : [],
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
        }
      }),
      new deck.PathLayer({
        id: 'emt-routes',
        data: shapeEntries,
        getPath: d => d.path,
        getColor: [56, 189, 248, 70],
        getWidth: 2.5,
        widthMinPixels: 1.5
      }),
      new deck.ScatterplotLayer({
        id: 'emt-stops',
        data: visibleStops,
        pickable: true,
        getPosition: d => [Number(d.lon || d.stop_lon), Number(d.lat || d.stop_lat)],
        getRadius: d => savedSet.has(String(d.stop_id)) ? 14 : 6,
        radiusMinPixels: 3,
        radiusMaxPixels: 9,
        getFillColor: d => savedSet.has(String(d.stop_id)) ? [245, 158, 11, 240] : [148, 163, 184, 150],
        onClick: info => {
          if (info && info.object) flyToStopObj(info.object);
        }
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
            if (info && info.object) flyToStopObj(info.object);
          }
        }));
      }
    }

    layers.push(
      new deck.PolygonLayer({
        id: 'emt-buses-3d',
        data: filteredVehicles,
        extruded: true,
        wireframe: true,
        pickable: true,
        getPolygon: busFootprintPolygon,
        getElevation: d => d.vehicle_id === state.followedVehicleId ? 4.4 : 3.4,
        getFillColor: d => hexToRgba(d.route_color || '#38bdf8', d.vehicle_id === state.followedVehicleId ? 255 : 225),
        getLineColor: d => d.vehicle_id === state.followedVehicleId ? [255, 255, 255, 255] : [15, 23, 42, 210],
        lineWidthMinPixels: 1,
        onClick: info => {
          if (info && info.object) followVehicle(info.object.vehicle_id);
        }
      })
    );
    deckOverlay.setProps({ layers });
  } catch (_) {}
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
      updateCameraForFollowedBus(bus);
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

function updateCameraForFollowedBus(bus) {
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
        duration: 850
      });
    } else {
      map.easeTo({
        center: [Number(bus.longitude), Number(bus.latitude)],
        zoom: 17.5,
        pitch: 60,
        bearing: Number(bus.bearing_deg) || 0,
        duration: 850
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
    pill.textContent = bus.dwell_state || 'MOVING';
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
  const routes = state.routes.filter(r => {
    if (!q) return true;
    return String(r.line_label).toLowerCase().includes(q) ||
      String(r.line_id).toLowerCase().includes(q) ||
      String(r.route_long_name || '').toLowerCase().includes(q);
  });
  if (cntEl) cntEl.textContent = String(state.routes.length);
  if (!listEl) return;
  listEl.innerHTML = routes.slice(0, 260).map(r => {
    const key = String(r.line_label || r.line_id).toUpperCase();
    const checked = state.lineFilter.has(key) ? 'checked' : '';
    const color = r.route_color || (r.is_night_owl ? '#6366f1' : '#0ea5e9');
    return '<label class="line-row">' +
      '<input type="checkbox" ' + checked + ' data-line-key="' + escAttr(key) + '" style="width:auto">' +
      '<span class="line-pill" style="background:' + esc(color) + '">' + esc(r.line_label || r.line_id) + '</span>' +
      '<span style="flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">' + esc(r.route_long_name || r.line_id) + '</span>' +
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
  updateLineChipsUI();
  renderLinesList();
  fetchNetwork();
  fetchTwinState();
}

function presetLineFilter(arr) {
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

function updateLineChipsUI() {
  const all = document.getElementById('chipAll');
  if (all) all.className = 'chip' + (state.lineFilter.size === 0 ? ' active' : '');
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

function renderAlerts() {
  const box = document.getElementById('alertsList');
  if (!box) return;
  const bprItems = (state.trafficAlerts || []).slice(0, 6).map(al => {
    const conf = Number(al.ml_confidence) > 0 ? ' · ML ' + Math.round(Number(al.ml_confidence) * 100) + '%' : '';
    const cat = al.alert_category && al.alert_category !== 'NONE' ? ' [' + esc(al.alert_category) + ']' : '';
    const detail = al.prediction_explanation || al.summary || (al.bus_id + ' -> ' + al.target_stop_id);
    return '<div class="alert-item">' +
      '<b>[ML ' + esc(al.alert_level || 'DELAY') + '] L' + esc(al.line_id || '') + '</b>' + cat + ' · +' + Math.round((Number(al.predicted_delay_sec) || 0) / 60) + ' min' + conf +
      '<div style="color:var(--dim)">' + esc(detail) + '</div>' +
    '</div>';
  });
  const predItems = (state.trafficPredictions || []).filter(p => Number(p.predicted_delay_sec) >= 180).slice(0, 4).map(p => {
    const conf = Number(p.ml_confidence) > 0 ? ' · ML ' + Math.round(Number(p.ml_confidence) * 100) + '%' : '';
    const cat = p.alert_category && p.alert_category !== 'NONE' ? ' · ' + esc(p.alert_category) : '';
    const expl = p.prediction_explanation ? '<div style="color:var(--dim)">' + esc(p.prediction_explanation) + '</div>' : '';
    return '<div class="alert-item">' +
      '<b>[ML ETA] L' + esc(p.line_label || p.line_id || '') + '</b> · ' + esc(p.target_stop_name || p.target_stop_id || '') + ' (+' + Math.round(Number(p.predicted_delay_sec) / 60) + 'm' + conf + ')' +
      '<div style="color:var(--dim)">Bus ' + esc(p.bus_id || '') + ' · Carril bus ' + Math.round((Number(p.bus_lane_coverage_pct) || 0) * 100) + '%' + cat + '</div>' +
      expl +
    '</div>';
  });
  const emtItems = (state.alerts || []).slice(0, 8).map(al =>
    '<div class="alert-item">' +
      '<b>[' + esc(al.severity || 'INFO') + '] ' + esc(al.line_id || '') + '</b> · ' + esc(al.title || al.alert_type || '') +
      '<div style="color:var(--dim)">' + esc(al.description || '') + '</div>' +
    '</div>'
  );
  const combined = bprItems.concat(predItems, emtItems);
  if (!combined.length) {
    box.innerHTML = '<div style="color:var(--dim);font-size:11px">' + t('no_alerts') + '</div>';
    return;
  }
  box.innerHTML = combined.join('');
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
    const btn = document.getElementById('btn-traffic-layer');
    if (btn) {
      const n = Object.keys(edgeMap).length;
      btn.textContent = t('traffic_btn') + (n > 0 ? ' (' + n + ')' : '');
    }
    renderDeckLayers();
    renderAlerts();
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
  } catch (_) {}
}

function renderMLMetrics() {
  const el = document.getElementById('mlMetricsBadge');
  if (!el) return;
  const m = state.mlMetrics;
  if (!m) {
    el.style.display = 'none';
    return;
  }
  const phaseLabel = m.training_phase === 'pure_real' ? 'real' : (m.training_phase === 'hybrid' ? 'hybrid' : 'prior');
  const bprMae = Number(m.bpr_only_mae_sec || 0).toFixed(1);
  const gbdtMae = Number(m.gbdt_mae_sec || 0).toFixed(1);
  const imp = Number(m.mae_improvement_pct || 0);
  const impText = (imp >= 0 ? '+' : '') + imp.toFixed(1) + '%';
  const metricsText = Number(m.validation_samples || 0) > 0
    ? ('BPR ' + bprMae + 's vs GBDT ' + gbdtMae + 's (' + impText + ')')
    : ((m.feature_count || 19) + 'f · ' + (m.real_observations_count || 0) + ' obs');
  el.innerHTML = '<span class="ml-phase">ML ' + esc(phaseLabel) + '</span><span>' + esc(metricsText) + '</span>';
  el.style.display = 'flex';
}

function toggleTrafficLayer() {
  state.showTrafficLayer = !state.showTrafficLayer;
  const btn = document.getElementById('btn-traffic-layer');
  if (btn) btn.className = state.showTrafficLayer ? '' : 'sec';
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
    if (btn) btn.disabled = false;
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

// Smooth client-side dead-reckoning step between server polls
function stepClientInterpolation() {
  if (!state.vehicles.length) return;
  let moved = false;
  const dt = 0.5; // seconds per step
  for (const v of state.vehicles) {
    if (v.dwell_state === 'DWELLING_AT_STOP' || !v.speed_kmh || v.speed_kmh <= 0) continue;
    const mps = (v.speed_kmh * 1000) / 3600;
    const dist = mps * dt;
    const theta = ((v.bearing_deg || 0) * Math.PI) / 180;
    const dLat = (dist * Math.cos(theta)) / 111320;
    const dLon = (dist * Math.sin(theta)) / (111320 * Math.cos((v.latitude * Math.PI) / 180));
    v.latitude += dLat;
    v.longitude += dLon;
    moved = true;
  }
  if (moved) {
    renderDeckLayers();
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
  byId('btn-traffic-layer')?.addEventListener('click', () => toggleTrafficLayer());
  byId('langSel')?.addEventListener('change', (e) => setLang(e.target.value));
  byId('line-filter')?.addEventListener('input', () => renderLinesList());
  byId('chipAll')?.addEventListener('click', () => clearLineFilter());
  byId('chipHub')?.addEventListener('click', () => presetLineFilter(['1', '27', 'C1', 'C2', '14', '203']));
  byId('chipNight')?.addEventListener('click', () => presetNightFilter());
  byId('stopSearchInp')?.addEventListener('input', () => renderStopSearch());
  byId('testWaBtn')?.addEventListener('click', () => sendTestWhatsApp());

  byId('linesList')?.addEventListener('change', (e) => {
    const inp = e.target.closest('input[data-line-key]');
    if (inp) toggleLineFilter(inp.getAttribute('data-line-key'));
  });
  byId('stopSearchResults')?.addEventListener('click', (e) => {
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
  fetchSavedStops().then(() => fetchTwinState());
  fetchBuildingsForViewport();
  setInterval(fetchTwinState, 5000);
  setInterval(fetchTrafficState, 15000);
  setInterval(fetchMLMetrics, 30000);
  setInterval(stepClientInterpolation, 500);
});
