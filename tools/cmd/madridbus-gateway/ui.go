package main

import (
	"embed"
	"net/http"
	"strings"
)

//go:embed static/*
var staticAssetsFS embed.FS

func renderViewerHTML(publicReadOnly bool) string {
	if !publicReadOnly {
		return strings.Replace(viewerHTML, "<body>", `<body data-public-readonly="false">`, 1)
	}
	html := strings.Replace(viewerHTML, "<body>", `<body data-public-readonly="true">`, 1)
	html = strings.Replace(html, `<span class="badge b-warn">[Phone-here]</span>`, `<span class="badge b-acc">READ-ONLY</span>`, 1)
	html = strings.Replace(html, `<h2 data-i18n="alerts_hdr"></h2>`, `<h2 data-i18n="alerts_hdr_public"></h2>`, 1)
	const waBlock = `        <div class="wa-action-row">
          <button id="testWaBtn" class="warn" style="width:100%" data-i18n="test_wa_btn"></button>
        </div>
        <div id="waStatusMsg"></div>`
	html = strings.Replace(html, waBlock, "", 1)
	return html
}

func staticFileHandler() http.Handler {
	fs := http.FileServer(http.FS(staticAssetsFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/app.js") || strings.HasSuffix(r.URL.Path, "/app.css") {
			w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		}
		fs.ServeHTTP(w, r)
	})
}

const viewerHTML = `<!doctype html>
<html lang="es">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<title>MAS-MadridBusTwin · 3D Digital Twin</title>
<link rel="icon" href="data:,">
<link rel="stylesheet" href="/static/maplibre-gl.css" integrity="sha384-MinO0mNliZ3vwppuPOUnGa+iq619pfMhLVUXfC4LHwSCvF9H+6P/KO4Q7qBOYV5V" crossorigin="anonymous">
<link rel="stylesheet" href="/static/app.css?v=2.0.18">
</head>
<body>
<div id="map"></div>
<div id="mapTooltip" class="map-tooltip" style="display:none"></div>

<div id="mapNavDock" class="map-nav-dock" aria-label="Controles del mapa">
  <div class="nav-dpad" role="group" aria-label="Desplazar mapa">
    <button type="button" id="navPanUp" class="nav-btn nav-up" title="Desplazar arriba (Norte)">▲</button>
    <button type="button" id="navPanLeft" class="nav-btn nav-left" title="Desplazar izquierda (Oeste)">◀</button>
    <button type="button" id="navResetNorth" class="nav-btn nav-center" title="Orientar al Norte y vista 3D">N</button>
    <button type="button" id="navPanRight" class="nav-btn nav-right" title="Desplazar derecha (Este)">▶</button>
    <button type="button" id="navPanDown" class="nav-btn nav-down" title="Desplazar abajo (Sur)">▼</button>
  </div>
  <div class="nav-actions" role="group" aria-label="Zoom, giro e inclinación">
    <button type="button" id="navZoomIn" class="nav-btn" title="Acercar (+)">+</button>
    <button type="button" id="navZoomOut" class="nav-btn" title="Alejar (−)">−</button>
    <button type="button" id="navRotateLeft" class="nav-btn" title="Girar izquierda">⟲</button>
    <button type="button" id="navRotateRight" class="nav-btn" title="Girar derecha">⟳</button>
    <button type="button" id="navTiltToggle" class="nav-btn nav-tilt" title="Alternar inclinación 2D / 3D">3D</button>
  </div>
</div>

<header class="topbar">
  <div class="brand">
    <div class="brand-title">
      <span class="brand-dot" id="livePulseDot"></span>
      <h1>MAS-MadridBusTwin <span class="brand-3d">3D</span></h1>
    </div>
    <button type="button" id="statusPillBtn" class="status-pill" aria-expanded="false" aria-controls="statusPopover">
      <span id="statusPillSummary">0 buses · 0 3D</span>
      <span class="caret">▾</span>
    </button>
    <div id="statusPopover" class="popover status-popover" style="display:none">
      <div class="popover-hdr" data-i18n="status_hdr"></div>
      <div class="status-badges-grid">
        <span id="telemetryBadge" class="badge b-acc">GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS</span>
        <span id="ledgerBadge" class="badge b-warn">SCHEDULE FALLBACK</span>
        <span id="cameraModeBadge" class="badge b-ok">FREE_ORBIT</span>
        <span id="countsBadge" class="badge">0 buses · 0 3D</span>
        <span id="binduThroughputBadge" class="badge b-acc">Bindu: -- msg/min</span>
      </div>
    </div>
  </div>
  <div class="controls">
    <button id="btn-follow-bus" data-action="follow-bus" data-i18n="follow_btn"></button>
    <button id="btn-overview" class="sec" data-i18n="overview_btn"></button>
    <button id="btn-north-zone" class="sec" data-action="north-zone" data-i18n="north_zone_btn"></button>
    <button id="btn-layers" class="sec" type="button" aria-expanded="false" aria-controls="layersPopover" data-i18n="layers_btn"></button>
    <button id="btn-tour" class="sec tour-trigger-btn" type="button" data-i18n="tour_btn"></button>
    <select id="langSel" aria-label="Language">
      <option value="es">ES</option>
      <option value="en">EN</option>
    </select>
  </div>
</header>

<div id="binduNewsTicker" class="bindu-ticker" style="display:none" aria-live="off">
  <span class="bindu-ticker-badge"><span class="bindu-ticker-dot"></span>BINDU LIVE</span>
  <div class="bindu-ticker-viewport">
    <div id="binduTickerTrack" class="bindu-ticker-track"></div>
  </div>
</div>

<div id="layersPopover" class="popover layers-popover" style="display:none">
  <div class="popover-hdr">
    <span data-i18n="layers_hdr"></span>
    <button type="button" id="layersCloseBtn" class="icon-btn" aria-label="Cerrar">×</button>
  </div>
  <label class="layer-toggle">
    <input type="checkbox" id="layerCatastro" checked>
    <span data-i18n="layer_catastro"></span>
  </label>
  <label class="layer-toggle">
    <input type="checkbox" id="layerTraffic" checked>
    <span data-i18n="layer_traffic"></span>
  </label>
  <label class="layer-toggle">
    <input type="checkbox" id="layerRoutes" checked>
    <span data-i18n="layer_routes"></span>
  </label>
  <label class="layer-toggle">
    <input type="checkbox" id="layerStops" checked>
    <span data-i18n="layer_stops"></span>
  </label>
  <label class="layer-toggle">
    <input type="checkbox" id="layerBuses" checked>
    <span data-i18n="layer_buses"></span>
  </label>
  <div class="legend-block">
    <div class="legend-title" data-i18n="legend_traffic"></div>
    <div class="legend-row">
      <span><i style="background:#10b981"></i>Bus</span>
      <span><i style="background:#22c55e"></i>&lt;25%</span>
      <span><i style="background:#eab308"></i>25-50%</span>
      <span><i style="background:#f59e0b"></i>50-75%</span>
      <span><i style="background:#ef4444"></i>75+%</span>
    </div>
  </div>
</div>

<aside id="sidebarLeft" class="sidebar-left">
  <button type="button" id="toggleLeftRail" class="rail-toggle rail-toggle-left" title="Ocultar / Mostrar panel izquierdo" aria-label="Toggle left panel">‹</button>
  <div class="drawer-shell">
    <div class="seg-tabs" role="tablist">
      <button type="button" class="seg-tab active" data-left-tab="lines" data-i18n="tab_lines"></button>
      <button type="button" class="seg-tab" data-left-tab="bus" data-i18n="tab_bus_twin"></button>
    </div>

    <section class="panel left-panel active" data-left-panel="lines" data-mobile-tab="lines">
      <div class="panel-hdr">
        <h2 data-i18n="lines_hdr"></h2>
        <span id="linesCountBadge" class="badge">0</span>
      </div>
      <input id="line-filter" data-testid="line-filter" placeholder="">
      <div class="line-chips">
        <span class="chip line-chip active" id="chipAll" data-i18n="chip_all"></span>
        <span class="chip line-chip" id="chipCRTM" data-i18n="chip_crtm"></span>
        <span class="chip line-chip" id="chipHub" data-line-id="1" data-i18n="chip_hubs"></span>
        <span class="chip line-chip" id="chipNight" data-i18n="chip_night"></span>
        <span class="chip line-chip" id="chipDelayed" data-i18n="chip_delayed"></span>
      </div>
      <div id="linesList" class="scroll"></div>
    </section>

    <section class="panel left-panel mobile-active" data-left-panel="bus" data-mobile-tab="bus">
      <div class="panel-hdr">
        <h2 data-i18n="followed_bus_hdr"></h2>
        <span id="busDwellBadge" class="badge">--</span>
      </div>
      <div id="busDetailBox" class="bus-card scroll">
        <div style="color:var(--dim)" data-i18n="no_bus_selected"></div>
      </div>
    </section>
  </div>
</aside>

<aside id="sidebarRight" class="sidebar-right">
  <button type="button" id="toggleRightRail" class="rail-toggle rail-toggle-right" title="Ocultar / Mostrar panel derecho" aria-label="Toggle right panel">›</button>
  <div class="drawer-shell">
    <div class="seg-tabs" role="tablist">
      <button type="button" class="seg-tab active" data-right-tab="stops" data-i18n="tab_stops"></button>
      <button type="button" class="seg-tab" data-right-tab="traffic" data-i18n="tab_traffic"></button>
      <button type="button" class="seg-tab" data-right-tab="alerts">
        <span data-i18n="tab_alerts"></span>
        <span id="alertsTabCount" class="tab-count" style="display:none">0</span>
      </button>
      <button type="button" class="seg-tab" data-right-tab="assistant" data-i18n="tab_assistant"></button>
    </div>

    <section class="panel right-panel active" data-right-panel="stops" data-mobile-tab="stops">
      <div class="panel-hdr">
        <h2 data-i18n="saved_stops_hdr"></h2>
        <span id="savedCountBadge" class="badge b-acc">0</span>
      </div>
      <input id="stopSearchInp" placeholder="">
      <div id="stopSearchResults" class="search-res" style="display:none"></div>
      <div id="selectedStopBox" style="margin-top:8px"></div>
      <div id="savedStopsList" class="scroll" style="margin-top:8px"></div>
    </section>

    <section class="panel right-panel" data-right-panel="traffic" data-mobile-tab="traffic">
      <div class="panel-hdr">
        <h2 data-i18n="traffic_ml_hdr"></h2>
        <button id="btn-traffic-layer" class="sm" type="button" data-i18n="traffic_btn"></button>
      </div>
      <div class="scroll">
        <div id="mlMetricsBadge" class="ml-observatory-card" style="display:none"></div>
        <div id="trafficSummaryBox" class="traffic-summary-card"></div>
        <div id="binduStatsCard" class="bindu-stats-card" style="display:none"></div>
      </div>
    </section>

    <section class="panel right-panel" data-right-panel="alerts" data-mobile-tab="alerts">
      <div class="panel-hdr">
        <h2 data-i18n="alerts_hdr"></h2>
        <span class="badge b-warn">[Phone-here]</span>
      </div>
      <div class="alert-filters">
        <span class="chip alert-filter-chip active" data-alert-filter="all" data-i18n="filter_all"></span>
        <span class="chip alert-filter-chip" data-alert-filter="ml" data-i18n="filter_ml"></span>
        <span class="chip alert-filter-chip" data-alert-filter="emt" data-i18n="filter_emt"></span>
      </div>
        <div class="wa-action-row">
          <button id="testWaBtn" class="warn" style="width:100%" data-i18n="test_wa_btn"></button>
        </div>
        <div id="waStatusMsg"></div>
      <div id="alertsList" class="scroll"></div>
    </section>

    <section class="panel right-panel" data-right-panel="assistant" data-mobile-tab="assistant">
      <div class="panel-hdr">
        <h2 data-i18n="ai_query_hdr"></h2>
        <div class="ai-hdr-actions">
          <button id="aiToggleBtn" type="button" class="sm sec" style="display:none"></button>
          <button id="aiClearBtn" type="button" class="sm sec" data-i18n="ai_clear_btn"></button>
        </div>
      </div>
      <div id="aiAssistantBox" class="ai-chat-shell">
        <div id="aiDisabledBanner" class="ai-disabled-banner" style="display:none" data-i18n="ai_disabled_banner"></div>
        <div class="ai-chat-suggestions">
          <button type="button" class="chip ai-sugg-chip" data-i18n="ai_sugg_1"></button>
          <button type="button" class="chip ai-sugg-chip" data-i18n="ai_sugg_2"></button>
          <button type="button" class="chip ai-sugg-chip" data-i18n="ai_sugg_3"></button>
        </div>
        <div id="aiChatLog" class="ai-chat-log scroll" aria-live="polite"></div>
        <div class="ai-chat-composer">
          <input id="aiQueryInput" type="text" maxlength="300" placeholder="Ej: ¿Cómo va la línea 27?" />
          <button id="aiQueryBtn" type="button" class="sm" data-i18n="ai_query_btn"></button>
        </div>
      </div>
    </section>
  </div>
</aside>

<div id="followHud" class="follow-hud" style="display:none">
  <div class="follow-hud-info">
    <span id="followHudLine" class="line-pill">--</span>
    <div>
      <div id="followHudTitle" class="follow-hud-title">--</div>
      <div id="followHudSub" class="follow-hud-sub">--</div>
    </div>
  </div>
  <div class="follow-hud-actions">
    <button type="button" id="followHudOverviewBtn" class="sm sec" data-i18n="hud_release"></button>
  </div>
</div>

<div class="attrib">© OpenStreetMap contributors · OpenFreeMap · D. G. del Catastro · EMT Madrid · Powered by <a href="https://github.com/carloarteaga/bindu-mas-docs" target="_blank" rel="noopener noreferrer" title="Documentación de Bindu MAS en GitHub"><strong>Bindu</strong> ↗</a></div>

<nav id="mobileTabs" class="mobile-tabs" aria-label="Paneles">
  <button type="button" class="mobile-tab-btn active" data-tab-target="bus" data-i18n="tab_bus"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="lines" data-i18n="tab_lines"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="stops" data-i18n="tab_stops"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="traffic" data-i18n="tab_traffic_short"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="alerts" data-i18n="tab_alerts"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="assistant" data-i18n="tab_assistant_short"></button>
  <button type="button" id="mobileSheetToggle" class="mobile-tab-btn sec" data-i18n="sheet_hide"></button>
</nav>

<div id="alertModal" class="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="alertModalTitle" style="display:none">
  <div class="modal-card">
    <div class="modal-hdr">
      <div class="modal-hdr-meta">
        <span id="alertModalBadges" class="modal-badges"></span>
        <h3 id="alertModalTitle" class="modal-title"></h3>
      </div>
      <button type="button" id="alertModalClose" class="modal-close-btn" aria-label="Cerrar">×</button>
    </div>
    <div id="alertModalBody" class="modal-body"></div>
    <div id="alertModalLocHint" class="modal-loc-hint" style="display:none"></div>
    <div class="modal-footer">
      <button type="button" id="alertModalFlyBtn" data-i18n="alert_view_map"></button>
      <button type="button" id="alertModalFollowBtn" class="sec" style="display:none" data-i18n="alert_follow_bus"></button>
      <button type="button" id="alertModalCloseBtn" class="sec" data-i18n="alert_close"></button>
    </div>
  </div>
</div>

<div id="tourModal" class="tour-overlay" role="dialog" aria-modal="true" aria-labelledby="tourTitle" style="display:none">
  <div class="tour-card">
    <div class="tour-hdr">
      <span id="tourStepBadge" class="badge b-acc">1 / 6</span>
      <button type="button" id="tourCloseBtn" class="modal-close-btn" aria-label="Cerrar">×</button>
    </div>
    <h3 id="tourTitle" class="tour-title"></h3>
    <div id="tourMedia" class="tour-media" style="display:none">
      <img id="tourGif" class="tour-gif" src="" alt="">
    </div>
    <p id="tourBody" class="tour-body"></p>
    <div id="tourTip" class="tour-tip"></div>
    <div class="tour-footer">
      <label class="tour-dontshow">
        <input type="checkbox" id="tourDontShowChk">
        <span data-i18n="tour_dont_show"></span>
      </label>
      <div class="tour-actions">
        <button type="button" id="tourPrevBtn" class="sec sm" data-i18n="tour_prev"></button>
        <button type="button" id="tourNextBtn" class="sm" data-i18n="tour_next"></button>
      </div>
    </div>
  </div>
</div>

<script src="/static/maplibre-gl.js" integrity="sha384-SYKAG6cglRMN0RVvhNeBY0r3FYKNOJtznwA0v7B5Vp9tr31xAHsZC0DqkQ/pZDmj" crossorigin="anonymous"></script>
<script src="/static/deck.gl.min.js" integrity="sha384-Vr15y1r5cZ83amAjUB8zTA39xVjYBmxu/q5yF+gyhKdcf73hnNmOA1FkvIZGqLmX" crossorigin="anonymous"></script>
<script src="/static/app.js?v=2.0.21"></script>
</body>
</html>
`
