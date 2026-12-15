package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"madridbus-tools/pkg/twinstate"
)

const (
	defaultCRTMArrivesURL    = "https://www.crtm.es/widgets/api/GetStopsTimes.php"
	defaultEMTArrivesBaseURL = "https://openapi.emtmadrid.es/v2/transport/busemtmad/stops"
	stopArrivesCacheTTL      = 25 * time.Second
)

type cachedStopArrivals struct {
	FetchedAt time.Time
	Response  stopArrivesResponse
}

type stopArrivesResponse struct {
	OK       bool                    `json:"ok"`
	StopID   string                  `json:"stop_id"`
	StopCode string                  `json:"stop_code,omitempty"`
	StopName string                  `json:"stop_name"`
	Network  string                  `json:"network"`
	Source   string                  `json:"source"`
	Cached   bool                    `json:"cached,omitempty"`
	Lines    []string                `json:"lines,omitempty"`
	Arrivals []twinstate.StopArrival `json:"arrivals"`
}

func (g *GatewayServer) getHTTPClient() *http.Client {
	if g.httpClient != nil {
		return g.httpClient
	}
	return &http.Client{Timeout: 8 * time.Second}
}

func (g *GatewayServer) handleStopArrives(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	stopID := sanitizeShort(r.URL.Query().Get("stop_id"), 48)
	if stopID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "stop_id query parameter is required"})
		return
	}

	g.stopArrMu.Lock()
	if g.stopArrCache != nil {
		if entry, ok := g.stopArrCache[stopID]; ok && time.Since(entry.FetchedAt) < stopArrivesCacheTTL {
			resp := entry.Response
			resp.Cached = true
			g.stopArrMu.Unlock()
			writeJSON(w, http.StatusOK, resp)
			return
		}
	}
	g.stopArrMu.Unlock()

	var stopName, stopCode, network string
	var stopLines []string
	if g.Artifacts != nil {
		if st, ok := g.Artifacts.LookupStop(stopID); ok {
			stopName = st.StopName
			stopCode = st.StopCode
			network = st.Network
			stopLines = st.Lines
		}
	}
	isCRTM := strings.HasPrefix(stopID, "crtm_") || strings.EqualFold(network, "CRTM")
	if network == "" {
		if isCRTM {
			network = "CRTM"
		} else {
			network = "EMT"
		}
	}
	if stopName == "" {
		stopName = "Parada " + stopID
	}

	var arrivals []twinstate.StopArrival
	source := "GTFS_SCHEDULE_TWIN"

	if isCRTM {
		if live, ok := g.fetchCRTMLiveArrivals(stopID, stopCode, stopName); ok && len(live) > 0 {
			arrivals = live
			source = "LIVE_CRTM"
		}
	} else {
		// 1) Check fresh EMT_LIVE arrivals in Bindu ledger first
		if g.Backend != nil {
			if rows, err := g.Backend.QuerySQL(BuildLatestArrivalsSQL()); err == nil {
				for _, a := range decodeArrivalsRows(rows) {
					if a.StopID == stopID && strings.Contains(strings.ToUpper(a.TelemetrySource), "EMT_LIVE") {
						arrivals = append(arrivals, a)
					}
				}
				if len(arrivals) > 0 {
					source = "LIVE_EMT_LEDGER"
				}
			}
		}
		// 2) On-demand EMT OpenAPI v2 query if Bindu has an EMTSessionToken (or test override)
		if len(arrivals) == 0 {
			if live, ok := g.fetchEMTLiveArrivals(stopID, stopName); ok && len(live) > 0 {
				arrivals = live
				source = "LIVE_EMT"
			}
		}
	}

	// 3) Graceful GTFS schedule fallback (works 24h including Búhos and offline mode)
	if len(arrivals) == 0 && g.Artifacts != nil {
		arrivals = g.Artifacts.UpcomingStopArrivals(twinstate.MadridNow(), stopID, 12)
		source = "GTFS_SCHEDULE_TWIN"
	}
	if arrivals == nil {
		arrivals = []twinstate.StopArrival{}
	}

	resp := stopArrivesResponse{
		OK:       true,
		StopID:   stopID,
		StopCode: stopCode,
		StopName: stopName,
		Network:  network,
		Source:   source,
		Lines:    stopLines,
		Arrivals: arrivals,
	}

	g.stopArrMu.Lock()
	if g.stopArrCache == nil {
		g.stopArrCache = make(map[string]cachedStopArrivals)
	}
	// Keep cache bounded
	if len(g.stopArrCache) > 256 {
		g.stopArrCache = make(map[string]cachedStopArrivals)
	}
	g.stopArrCache[stopID] = cachedStopArrivals{
		FetchedAt: time.Now(),
		Response:  resp,
	}
	g.stopArrMu.Unlock()

	writeJSON(w, http.StatusOK, resp)
}

func resolveCRTMWidgetStopCode(stopID, stopCode string) string {
	raw := strings.TrimPrefix(strings.TrimSpace(stopID), "crtm_")
	raw = strings.TrimPrefix(raw, "par_")
	if strings.Contains(raw, "_") {
		return raw
	}
	if c := strings.TrimSpace(stopCode); c != "" {
		if strings.Contains(c, "_") {
			return c
		}
		return "8_" + c
	}
	if raw != "" {
		return "8_" + raw
	}
	return ""
}

func (g *GatewayServer) fetchCRTMLiveArrivals(stopID, stopCode, stopName string) ([]twinstate.StopArrival, bool) {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("MADRIDBUS_CRTM_LIVE_STOPS")), "false") {
		return nil, false
	}
	codStop := resolveCRTMWidgetStopCode(stopID, stopCode)
	if codStop == "" {
		return nil, false
	}
	base := strings.TrimSpace(g.crtmArrivesURL)
	if base == "" {
		base = defaultCRTMArrivesURL
	}
	u := fmt.Sprintf("%s?codStop=%s&type=1&orderBy=2&stopTimesByIti=3", base, url.QueryEscape(codStop))
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("User-Agent", "MAS-MadridBusTwin/1.3 (on-demand-stop-viewer)")
	resp, err := g.getHTTPClient().Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return nil, false
	}
	return parseCRTMLiveResponse(body, stopID, stopName, twinstate.MadridNow())
}

type crtmTimeItem struct {
	Line struct {
		CodLine          string `json:"codLine"`
		ShortDescription string `json:"shortDescription"`
	} `json:"line"`
	Direction   int    `json:"direction"`
	Destination string `json:"destination"`
	Time        string `json:"time"`
	StopTime    string `json:"stopTime"`
	PassTime    string `json:"passTime"`
	Minutes     *int   `json:"minutes"`
}

func parseCRTMLiveResponse(raw []byte, stopID, fallbackStopName string, now time.Time) ([]twinstate.StopArrival, bool) {
	var doc struct {
		StopTimes struct {
			ActualDate string `json:"actualDate"`
			Stop       struct {
				Name string `json:"name"`
			} `json:"stop"`
			Times struct {
				Time json.RawMessage `json:"Time"`
			} `json:"times"`
		} `json:"stopTimes"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, false
	}
	refNow := now
	if doc.StopTimes.ActualDate != "" {
		if t, err := time.Parse(time.RFC3339, doc.StopTimes.ActualDate); err == nil {
			refNow = t
		}
	}
	stopName := strings.TrimSpace(doc.StopTimes.Stop.Name)
	if stopName == "" {
		stopName = fallbackStopName
	}

	rawTimes := bytes.TrimSpace(doc.StopTimes.Times.Time)
	if len(rawTimes) == 0 || string(rawTimes) == "null" {
		return nil, false
	}
	var items []crtmTimeItem
	if rawTimes[0] == '[' {
		if err := json.Unmarshal(rawTimes, &items); err != nil {
			return nil, false
		}
	} else if rawTimes[0] == '{' {
		var single crtmTimeItem
		if err := json.Unmarshal(rawTimes, &single); err != nil {
			return nil, false
		}
		items = []crtmTimeItem{single}
	}

	var out []twinstate.StopArrival
	for _, it := range items {
		label := strings.TrimSpace(it.Line.ShortDescription)
		if label == "" {
			label = strings.TrimSpace(it.Line.CodLine)
		}
		if label == "" {
			continue
		}
		etaSec := 0
		if it.Minutes != nil {
			etaSec = *it.Minutes * 60
		} else {
			ts := strings.TrimSpace(it.Time)
			if ts == "" {
				ts = strings.TrimSpace(it.StopTime)
			}
			if ts == "" {
				ts = strings.TrimSpace(it.PassTime)
			}
			if t, err := time.Parse(time.RFC3339, ts); err == nil {
				etaSec = int(t.Sub(refNow).Seconds())
			}
		}
		if etaSec < 0 {
			etaSec = 0
		}
		lineID := "crtm_" + strings.TrimSpace(it.Line.CodLine)
		if lineID == "crtm_" {
			lineID = "crtm_" + label
		}
		out = append(out, twinstate.StopArrival{
			StopID:            stopID,
			StopName:          stopName,
			LineID:            lineID,
			LineLabel:         label,
			Destination:       strings.TrimSpace(it.Destination),
			EstimateArriveSec: etaSec,
			DistanceBusM:      0,
			VehicleID:         "",
			TelemetrySource:   "LIVE_CRTM",
			UpdatedAt:         refNow.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].EstimateArriveSec < out[j].EstimateArriveSec
	})
	return out, len(out) > 0
}

func (g *GatewayServer) fetchEMTLiveArrivals(stopID, stopName string) ([]twinstate.StopArrival, bool) {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("MADRIDBUS_EMT_LIVE_STOPS")), "false") {
		return nil, false
	}
	token := ""
	if g.Backend != nil {
		sqlQ := `SELECT COALESCE(json_extract(raw_json, '$.fields.access_token'), '') AS access_token
FROM v_messages
WHERE "$type" = 'EMTSessionToken'
ORDER BY "$when" DESC
LIMIT 1`
		if rows, err := g.Backend.QuerySQL(sqlQ); err == nil && len(rows) > 0 {
			token = strings.TrimSpace(fmt.Sprint(rows[0]["access_token"]))
			if token == "<nil>" {
				token = ""
			}
		}
	}
	base := strings.TrimSpace(g.emtArrivesBaseURL)
	if base == "" {
		if token == "" {
			return nil, false
		}
		base = defaultEMTArrivesBaseURL
	}

	u := fmt.Sprintf("%s/%s/arrives/all/", strings.TrimRight(base, "/"), url.PathEscape(stopID))
	today := twinstate.MadridNow().Format("20060102")
	payload, _ := json.Marshal(map[string]string{
		"cultureInfo":                          "ES",
		"Text_StopRequired_YN":                 "Y",
		"Text_EstimationsRequired_YN":          "Y",
		"Text_IncidencesRequired_YN":           "Y",
		"DateTime_Referenced_Incidences_YYYYMMDD": today,
	})
	req, err := http.NewRequest(http.MethodPost, u, bytes.NewReader(payload))
	if err != nil {
		return nil, false
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("accessToken", token)
	}
	resp, err := g.getHTTPClient().Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return nil, false
	}
	return parseEMTLiveResponse(body, stopID, stopName, twinstate.MadridNow())
}

func parseEMTLiveResponse(raw []byte, stopID, fallbackStopName string, now time.Time) ([]twinstate.StopArrival, bool) {
	var doc struct {
		Code string `json:"code"`
		Data []struct {
			Arrive []struct {
				Line           string `json:"line"`
				Destination    string `json:"destination"`
				EstimateArrive int    `json:"estimateArrive"`
				DistanceBus    int    `json:"DistanceBus"`
				Bus            any    `json:"bus"`
			} `json:"Arrive"`
			StopInfo []struct {
				StopName string `json:"stopName"`
			} `json:"StopInfo"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || len(doc.Data) == 0 {
		return nil, false
	}
	stopName := fallbackStopName
	if len(doc.Data[0].StopInfo) > 0 && strings.TrimSpace(doc.Data[0].StopInfo[0].StopName) != "" {
		stopName = strings.TrimSpace(doc.Data[0].StopInfo[0].StopName)
	}
	var out []twinstate.StopArrival
	for _, a := range doc.Data[0].Arrive {
		eta := a.EstimateArrive
		if eta < 0 {
			eta = 0
		}
		dist := a.DistanceBus
		if dist < 0 {
			dist = 0
		}
		veh := ""
		if a.Bus != nil {
			veh = strings.TrimSpace(fmt.Sprint(a.Bus))
			if veh == "<nil>" {
				veh = ""
			}
		}
		lineLabel := strings.TrimSpace(a.Line)
		lineID := lineLabel
		if n, err := strconv.Atoi(lineLabel); err == nil && n > 0 && n < 100 {
			lineID = fmt.Sprintf("%03d", n)
		}
		out = append(out, twinstate.StopArrival{
			StopID:            stopID,
			StopName:          stopName,
			LineID:            lineID,
			LineLabel:         lineLabel,
			Destination:       strings.TrimSpace(a.Destination),
			EstimateArriveSec: eta,
			DistanceBusM:      dist,
			VehicleID:         veh,
			TelemetrySource:   "LIVE_EMT",
			UpdatedAt:         now.UTC().Format(time.RFC3339),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].EstimateArriveSec < out[j].EstimateArriveSec
	})
	return out, len(out) > 0
}
