package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVisitorTelemetryAndLoopbackProtection(t *testing.T) {
	gw := &GatewayServer{PublicReadOnly: true}
	h := gw.Handler()

	// 1. Simulated Cloudflare visitor hits GET /
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:54321"
	req.Header.Set("CF-Connecting-IP", "203.0.113.42")
	req.Header.Set("CF-IPCountry", "ES")
	req.Header.Set("User-Agent", "Mozilla/5.0 TestBrowser")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", rec.Code)
	}

	// 2. Proxied request to /api/v1/visitors MUST be blocked (403)
	reqProxied := httptest.NewRequest(http.MethodGet, "/api/v1/visitors", nil)
	reqProxied.RemoteAddr = "127.0.0.1:54322"
	reqProxied.Header.Set("CF-Connecting-IP", "203.0.113.42")
	recProxied := httptest.NewRecorder()
	h.ServeHTTP(recProxied, reqProxied)
	if recProxied.Code != http.StatusForbidden {
		t.Fatalf("proxied GET /api/v1/visitors = %d, want 403", recProxied.Code)
	}

	// 3. Direct loopback request to /api/v1/visitors succeeds
	reqLocal := httptest.NewRequest(http.MethodGet, "/api/v1/visitors", nil)
	reqLocal.RemoteAddr = "127.0.0.1:54323"
	recLocal := httptest.NewRecorder()
	h.ServeHTTP(recLocal, reqLocal)
	if recLocal.Code != http.StatusOK {
		t.Fatalf("local GET /api/v1/visitors = %d, want 200", recLocal.Code)
	}

	var payload struct {
		OK            bool            `json:"ok"`
		PageViews     int64           `json:"page_views"`
		UniqueTotal   int             `json:"unique_visitors_total"`
		Active5m      int             `json:"active_visitors_5m"`
		ActiveClients []VisitorClient `json:"active_clients"`
	}
	if err := json.Unmarshal(recLocal.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode visitors: %v", err)
	}
	if !payload.OK || payload.PageViews != 1 || payload.UniqueTotal != 1 || payload.Active5m != 1 {
		t.Fatalf("unexpected visitor metrics: %+v", payload)
	}
	if len(payload.ActiveClients) != 1 || payload.ActiveClients[0].IP != "203.0.113.42" || payload.ActiveClients[0].Country != "ES" {
		t.Fatalf("unexpected active client: %+v", payload.ActiveClients)
	}
}
