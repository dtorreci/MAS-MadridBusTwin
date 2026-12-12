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
	const waBlock = `    <div style="display:flex;gap:6px;margin-bottom:6px">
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
<link rel="stylesheet" href="/static/app.css?v=1.3.3">
</head>
<body>
<div id="map"></div>

<header class="topbar">
  <div class="brand">
    <h1>MAS-MadridBusTwin <span style="color:var(--acc);font-weight:600">3D</span></h1>
    <span id="telemetryBadge" class="badge b-acc">GTFS_SCHEDULE_TWIN + LIVE_SERVICE_ALERTS</span>
    <span id="ledgerBadge" class="badge b-warn">SCHEDULE FALLBACK</span>
    <span id="cameraModeBadge" class="badge b-ok">FREE_ORBIT</span>
    <span id="countsBadge" class="badge">0 buses · 0 3D</span>
  </div>
  <div class="controls">
    <button id="btn-follow-bus" data-action="follow-bus" data-i18n="follow_btn"></button>
    <button id="btn-overview" class="sec" data-i18n="overview_btn"></button>
    <button id="btn-traffic-layer" class="sec" data-i18n="traffic_btn"></button>
    <select id="langSel" aria-label="Language">
      <option value="es">ES</option>
      <option value="en">EN</option>
    </select>
  </div>
</header>

<aside class="sidebar-left">
  <section class="panel mobile-active" data-mobile-tab="bus" style="flex:0 0 auto">
    <div class="panel-hdr">
      <h2 data-i18n="followed_bus_hdr"></h2>
      <span id="busDwellBadge" class="badge">--</span>
    </div>
    <div id="busDetailBox" class="bus-card">
      <div style="color:var(--dim)" data-i18n="no_bus_selected"></div>
    </div>
  </section>

  <section class="panel" data-mobile-tab="lines" style="flex:1 1 auto">
    <div class="panel-hdr">
      <h2 data-i18n="lines_hdr"></h2>
      <span id="linesCountBadge" class="badge">0</span>
    </div>
    <input id="line-filter" data-testid="line-filter" placeholder="">
    <div class="line-chips">
      <span class="chip line-chip active" id="chipAll" data-i18n="chip_all"></span>
      <span class="chip line-chip" id="chipHub" data-line-id="1" data-i18n="chip_hubs"></span>
      <span class="chip line-chip" id="chipNight" data-i18n="chip_night"></span>
    </div>
    <div id="linesList" class="scroll"></div>
  </section>
</aside>

<aside class="sidebar-right">
  <section class="panel" data-mobile-tab="stops" style="flex:1 1 0;min-height:0">
    <div class="panel-hdr">
      <h2 data-i18n="saved_stops_hdr"></h2>
      <span id="savedCountBadge" class="badge b-acc">0</span>
    </div>
    <input id="stopSearchInp" placeholder="">
    <div id="stopSearchResults" class="search-res" style="display:none"></div>
    <div id="savedStopsList" class="scroll" style="margin-top:8px"></div>
  </section>

  <section class="panel" data-mobile-tab="alerts" style="flex:1 1 0;min-height:0">
    <div class="panel-hdr">
      <h2 data-i18n="alerts_hdr"></h2>
      <span class="badge b-warn">[Phone-here]</span>
    </div>
    <div style="display:flex;gap:6px;margin-bottom:6px">
      <button id="testWaBtn" class="warn" style="width:100%" data-i18n="test_wa_btn"></button>
    </div>
    <div id="waStatusMsg"></div>
    <div id="mlMetricsBadge" class="ml-metrics-bar" style="display:none"></div>
    <div id="alertsList" class="scroll"></div>
  </section>
</aside>

<div class="attrib">© OpenStreetMap contributors · OpenFreeMap · D. G. del Catastro (28900-MADRID) · EMT Madrid</div>

<nav id="mobileTabs" class="mobile-tabs" aria-label="Paneles">
  <button type="button" class="mobile-tab-btn active" data-tab-target="bus" data-i18n="tab_bus"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="lines" data-i18n="tab_lines"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="stops" data-i18n="tab_stops"></button>
  <button type="button" class="mobile-tab-btn" data-tab-target="alerts" data-i18n="tab_alerts"></button>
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

<script src="/static/maplibre-gl.js" integrity="sha384-SYKAG6cglRMN0RVvhNeBY0r3FYKNOJtznwA0v7B5Vp9tr31xAHsZC0DqkQ/pZDmj" crossorigin="anonymous"></script>
<script src="/static/deck.gl.min.js" integrity="sha384-Vr15y1r5cZ83amAjUB8zTA39xVjYBmxu/q5yF+gyhKdcf73hnNmOA1FkvIZGqLmX" crossorigin="anonymous"></script>
<script src="/static/app.js?v=1.3.3"></script>
</body>
</html>
`
