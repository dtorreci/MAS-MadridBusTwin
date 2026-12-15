package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleStopArrives_CRTMAndCache(t *testing.T) {
	hits := 0
	crtmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if got := r.URL.Query().Get("codStop"); got != "8_06762" {
			t.Fatalf("expected codStop=8_06762, got %q", got)
		}
		_, _ = w.Write([]byte(`{
			"stopTimes": {
				"actualDate": "2026-12-15T15:00:00+01:00",
				"stop": {"codStop": "8_06762", "name": "AV.ESPAÑA-AYUNTAMIENTO"},
				"times": {
					"Time": [
						{"line": {"codLine": "8__154__", "shortDescription": "154"}, "direction": 1, "destination": "MADRID (CHAMARTIN)", "time": "2026-12-15T15:06:30+01:00"},
						{"line": {"codLine": "8__5____", "shortDescription": "5"}, "direction": 2, "destination": "SAN SEBASTIAN REYES", "minutes": 3}
					]
				}
			}
		}`))
	}))
	defer crtmSrv.Close()

	gw := &GatewayServer{
		crtmArrivesURL: crtmSrv.URL,
	}

	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/stops/arrives?stop_id=crtm_par_8_06762", nil)
	rec1 := httptest.NewRecorder()
	gw.Handler().ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec1.Code, rec1.Body.String())
	}

	var res1 stopArrivesResponse
	if err := json.Unmarshal(rec1.Body.Bytes(), &res1); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !res1.OK || res1.Network != "CRTM" || res1.Source != "LIVE_CRTM" || len(res1.Arrivals) != 2 {
		t.Fatalf("unexpected response: %+v", res1)
	}
	if res1.Arrivals[0].LineLabel != "5" || res1.Arrivals[0].EstimateArriveSec != 180 {
		t.Fatalf("expected sorted first arrival line 5 at 180s, got %+v", res1.Arrivals[0])
	}
	if res1.Arrivals[1].LineLabel != "154" || res1.Arrivals[1].EstimateArriveSec != 390 {
		t.Fatalf("expected second arrival line 154 at 390s, got %+v", res1.Arrivals[1])
	}

	// Second request within TTL should hit cache
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/stops/arrives?stop_id=crtm_par_8_06762", nil)
	rec2 := httptest.NewRecorder()
	gw.Handler().ServeHTTP(rec2, req2)
	var res2 stopArrivesResponse
	_ = json.Unmarshal(rec2.Body.Bytes(), &res2)
	if !res2.Cached || hits != 1 {
		t.Fatalf("expected cached=true and hits=1, got cached=%v hits=%d", res2.Cached, hits)
	}
}

func TestHandleStopArrives_EMTLive(t *testing.T) {
	emtSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/72/arrives/all/" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
			"code": "00",
			"data": [{
				"StopInfo": [{"stopName": "Cibeles - Ayuntamiento"}],
				"Arrive": [
					{"line": "27", "destination": "PLAZA CASTILLA", "estimateArrive": 240, "DistanceBus": 650, "bus": "4512"},
					{"line": "14", "destination": "AV. PIO XII", "estimateArrive": -1, "DistanceBus": -5, "bus": "4108"}
				]
			}]
		}`))
	}))
	defer emtSrv.Close()

	gw := &GatewayServer{
		emtArrivesBaseURL: emtSrv.URL,
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/stops/arrives?stop_id=72", nil)
	rec := httptest.NewRecorder()
	gw.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var res stopArrivesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !res.OK || res.Network != "EMT" || res.Source != "LIVE_EMT" || len(res.Arrivals) != 2 {
		t.Fatalf("unexpected EMT response: %+v", res)
	}
	if res.Arrivals[0].LineID != "014" || res.Arrivals[0].EstimateArriveSec != 0 || res.Arrivals[0].DistanceBusM != 0 {
		t.Fatalf("expected clamped negative sentinels on line 014, got %+v", res.Arrivals[0])
	}
}
