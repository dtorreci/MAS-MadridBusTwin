package main

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	DefaultServiceAlertsProtoURL = "https://openapi.emtmadrid.es/v1/bus/servicealerts/proto"
	DefaultEMTArrivesBaseURL     = "https://openapi.emtmadrid.es/v2/transport/busemtmad/stops"
)

// ServiceAlert represents a decoded GTFS-RT alert entity.
type ServiceAlert struct {
	EntityID    string
	LineIDs     []string
	StopIDs     []string
	Cause       int
	Effect      int
	Title       string
	Description string
	URL         string
	ActiveStart uint64
	ActiveEnd   uint64
}

// FetchAndDecodeServiceAlerts downloads the keyless GTFS-RT servicealerts protobuf
// feed and decodes it using pure Go stdlib encoding/binary wire-format parsing.
func FetchAndDecodeServiceAlerts(ctx context.Context, client *http.Client, feedURL string) ([]ServiceAlert, error) {
	if strings.TrimSpace(feedURL) == "" {
		feedURL = DefaultServiceAlertsProtoURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MAS-MadridBusTwin-Bindu-BPR/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("servicealerts HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	return DecodeServiceAlertsProto(raw)
}

// DecodeServiceAlertsProto decodes a GTFS-RT FeedMessage binary buffer using pure
// Go stdlib protobuf wire decoding (no external protobuf library).
func DecodeServiceAlertsProto(data []byte) ([]ServiceAlert, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var alerts []ServiceAlert
	pos := 0
	for pos < len(data) {
		fieldNum, wireType, nextPos, err := readProtoTag(data, pos)
		if err != nil {
			return nil, fmt.Errorf("FeedMessage tag at %d: %w", pos, err)
		}
		pos = nextPos
		switch {
		case fieldNum == 2 && wireType == 2: // repeated FeedEntity entity
			sub, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return nil, fmt.Errorf("FeedEntity at %d: %w", pos, err)
			}
			pos = nPos
			if sa, ok, err := decodeFeedEntity(sub); err == nil && ok {
				alerts = append(alerts, sa)
			} else if err != nil {
				return nil, err
			}
		default:
			nPos, err := skipProtoField(data, pos, wireType)
			if err != nil {
				return nil, fmt.Errorf("FeedMessage skip field %d at %d: %w", fieldNum, pos, err)
			}
			pos = nPos
		}
	}
	return alerts, nil
}

func decodeFeedEntity(data []byte) (ServiceAlert, bool, error) {
	var (
		entityID  string
		isDeleted bool
		hasAlert  bool
		sa        ServiceAlert
	)
	pos := 0
	for pos < len(data) {
		fieldNum, wireType, nextPos, err := readProtoTag(data, pos)
		if err != nil {
			return ServiceAlert{}, false, err
		}
		pos = nextPos
		switch {
		case fieldNum == 1 && wireType == 2: // id
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return ServiceAlert{}, false, err
			}
			pos = nPos
			entityID = ensureUTF8(b)
		case fieldNum == 2 && wireType == 0: // is_deleted
			v, nPos, err := readProtoVarint(data, pos)
			if err != nil {
				return ServiceAlert{}, false, err
			}
			pos = nPos
			isDeleted = v != 0
		case fieldNum == 5 && wireType == 2: // alert
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return ServiceAlert{}, false, err
			}
			pos = nPos
			decoded, err := decodeAlert(b)
			if err != nil {
				return ServiceAlert{}, false, err
			}
			sa = decoded
			hasAlert = true
		default:
			nPos, err := skipProtoField(data, pos, wireType)
			if err != nil {
				return ServiceAlert{}, false, err
			}
			pos = nPos
		}
	}
	if isDeleted || !hasAlert {
		return ServiceAlert{}, false, nil
	}
	sa.EntityID = entityID
	return sa, true, nil
}

func decodeAlert(data []byte) (ServiceAlert, error) {
	var sa ServiceAlert
	lineSeen := make(map[string]bool)
	stopSeen := make(map[string]bool)

	pos := 0
	for pos < len(data) {
		fieldNum, wireType, nextPos, err := readProtoTag(data, pos)
		if err != nil {
			return sa, err
		}
		pos = nextPos
		switch {
		case fieldNum == 1 && wireType == 2: // active_period (TimeRange)
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return sa, err
			}
			pos = nPos
			st, en, err := decodeTimeRange(b)
			if err != nil {
				return sa, err
			}
			if sa.ActiveStart == 0 || (st > 0 && st < sa.ActiveStart) {
				sa.ActiveStart = st
			}
			if en > sa.ActiveEnd {
				sa.ActiveEnd = en
			}
		case fieldNum == 5 && wireType == 2: // informed_entity (EntitySelector)
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return sa, err
			}
			pos = nPos
			routeID, stopID, err := decodeEntitySelector(b)
			if err != nil {
				return sa, err
			}
			if routeID != "" && !lineSeen[routeID] {
				lineSeen[routeID] = true
				sa.LineIDs = append(sa.LineIDs, routeID)
			}
			if stopID != "" && !stopSeen[stopID] {
				stopSeen[stopID] = true
				sa.StopIDs = append(sa.StopIDs, stopID)
			}
		case fieldNum == 6 && wireType == 0: // cause
			v, nPos, err := readProtoVarint(data, pos)
			if err != nil {
				return sa, err
			}
			pos = nPos
			sa.Cause = int(v)
		case fieldNum == 7 && wireType == 0: // effect
			v, nPos, err := readProtoVarint(data, pos)
			if err != nil {
				return sa, err
			}
			pos = nPos
			sa.Effect = int(v)
		case fieldNum == 8 && wireType == 2: // url (TranslatedString)
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return sa, err
			}
			pos = nPos
			if s, err := decodeTranslatedString(b); err == nil && s != "" {
				sa.URL = s
			}
		case fieldNum == 10 && wireType == 2: // header_text
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return sa, err
			}
			pos = nPos
			if s, err := decodeTranslatedString(b); err == nil && s != "" {
				sa.Title = s
			}
		case fieldNum == 11 && wireType == 2: // description_text
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return sa, err
			}
			pos = nPos
			if s, err := decodeTranslatedString(b); err == nil && s != "" {
				sa.Description = s
			}
		default:
			nPos, err := skipProtoField(data, pos, wireType)
			if err != nil {
				return sa, err
			}
			pos = nPos
		}
	}
	return sa, nil
}

func decodeTimeRange(data []byte) (start, end uint64, err error) {
	pos := 0
	for pos < len(data) {
		fieldNum, wireType, nextPos, err := readProtoTag(data, pos)
		if err != nil {
			return 0, 0, err
		}
		pos = nextPos
		switch {
		case fieldNum == 1 && wireType == 0:
			start, pos, err = readProtoVarint(data, pos)
			if err != nil {
				return 0, 0, err
			}
		case fieldNum == 2 && wireType == 0:
			end, pos, err = readProtoVarint(data, pos)
			if err != nil {
				return 0, 0, err
			}
		default:
			pos, err = skipProtoField(data, pos, wireType)
			if err != nil {
				return 0, 0, err
			}
		}
	}
	return start, end, nil
}

func decodeEntitySelector(data []byte) (routeID, stopID string, err error) {
	pos := 0
	for pos < len(data) {
		fieldNum, wireType, nextPos, err := readProtoTag(data, pos)
		if err != nil {
			return "", "", err
		}
		pos = nextPos
		switch {
		case fieldNum == 2 && wireType == 2: // route_id
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return "", "", err
			}
			pos = nPos
			routeID = strings.TrimSpace(ensureUTF8(b))
		case fieldNum == 5 && wireType == 2: // stop_id
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return "", "", err
			}
			pos = nPos
			stopID = strings.TrimSpace(ensureUTF8(b))
		default:
			pos, err = skipProtoField(data, pos, wireType)
			if err != nil {
				return "", "", err
			}
		}
	}
	return routeID, stopID, nil
}

func decodeTranslatedString(data []byte) (string, error) {
	var bestText string
	var bestLang string
	pos := 0
	for pos < len(data) {
		fieldNum, wireType, nextPos, err := readProtoTag(data, pos)
		if err != nil {
			return "", err
		}
		pos = nextPos
		if fieldNum == 1 && wireType == 2 {
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return "", err
			}
			pos = nPos
			txt, lang, err := decodeTranslation(b)
			if err != nil {
				return "", err
			}
			if txt != "" {
				if bestText == "" || (strings.HasPrefix(strings.ToLower(lang), "es") && !strings.HasPrefix(strings.ToLower(bestLang), "es")) {
					bestText = txt
					bestLang = lang
				}
			}
		} else {
			pos, err = skipProtoField(data, pos, wireType)
			if err != nil {
				return "", err
			}
		}
	}
	return strings.TrimSpace(bestText), nil
}

func decodeTranslation(data []byte) (text, lang string, err error) {
	pos := 0
	for pos < len(data) {
		fieldNum, wireType, nextPos, err := readProtoTag(data, pos)
		if err != nil {
			return "", "", err
		}
		pos = nextPos
		switch {
		case fieldNum == 1 && wireType == 2:
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return "", "", err
			}
			pos = nPos
			text = ensureUTF8(b)
		case fieldNum == 2 && wireType == 2:
			b, nPos, err := readProtoBytes(data, pos)
			if err != nil {
				return "", "", err
			}
			pos = nPos
			lang = ensureUTF8(b)
		default:
			pos, err = skipProtoField(data, pos, wireType)
			if err != nil {
				return "", "", err
			}
		}
	}
	return text, lang, nil
}

func readProtoTag(data []byte, pos int) (fieldNum int, wireType int, nextPos int, err error) {
	v, nPos, err := readProtoVarint(data, pos)
	if err != nil {
		return 0, 0, pos, err
	}
	if v == 0 {
		return 0, 0, pos, fmt.Errorf("invalid protobuf tag 0")
	}
	return int(v >> 3), int(v & 0x7), nPos, nil
}

func readProtoVarint(data []byte, pos int) (uint64, int, error) {
	if pos >= len(data) {
		return 0, pos, io.ErrUnexpectedEOF
	}
	v, n := binary.Uvarint(data[pos:])
	if n <= 0 {
		return 0, pos, fmt.Errorf("malformed varint at %d", pos)
	}
	return v, pos + n, nil
}

func readProtoBytes(data []byte, pos int) ([]byte, int, error) {
	ln, nPos, err := readProtoVarint(data, pos)
	if err != nil {
		return nil, pos, err
	}
	end := nPos + int(ln)
	if end < nPos || end > len(data) {
		return nil, pos, io.ErrUnexpectedEOF
	}
	return data[nPos:end], end, nil
}

func skipProtoField(data []byte, pos int, wireType int) (int, error) {
	switch wireType {
	case 0: // Varint
		_, nPos, err := readProtoVarint(data, pos)
		return nPos, err
	case 1: // 64-bit
		if pos+8 > len(data) {
			return pos, io.ErrUnexpectedEOF
		}
		return pos + 8, nil
	case 2: // Length-delimited
		_, nPos, err := readProtoBytes(data, pos)
		return nPos, err
	case 5: // 32-bit
		if pos+4 > len(data) {
			return pos, io.ErrUnexpectedEOF
		}
		return pos + 4, nil
	default:
		return pos, fmt.Errorf("unsupported protobuf wire type %d", wireType)
	}
}

func ensureUTF8(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	var sb strings.Builder
	sb.Grow(len(b))
	for _, c := range b {
		sb.WriteRune(rune(c))
	}
	return sb.String()
}

// ServiceAlertToPayload maps a decoded GTFS-RT ServiceAlert into a TransitAlertEvent
// payload. notify_whatsapp is false by default unless severity == "CRITICAL".
func ServiceAlertToPayload(sa ServiceAlert, nowISO string) map[string]any {
	lineID := "ALL"
	if len(sa.LineIDs) > 0 && sa.LineIDs[0] != "" {
		lineID = sa.LineIDs[0]
	}
	stopID := "CITY"
	if len(sa.StopIDs) > 0 && sa.StopIDs[0] != "" {
		stopID = sa.StopIDs[0]
	}

	severity := "INFO"
	alertType := "SERVICE_ALERT"
	switch sa.Effect {
	case 1: // NO_SERVICE
		severity = "WARNING"
		alertType = "INCIDENT"
	case 3: // SIGNIFICANT_DELAYS
		severity = "WARNING"
		alertType = "DELAY"
	case 4, 6, 9: // DETOUR, MODIFIED_SERVICE, STOP_MOVED
		severity = "WARNING"
		alertType = "DEVIATION"
	case 2: // REDUCED_SERVICE
		severity = "INFO"
		alertType = "SERVICE_ALERT"
	}

	title := strings.TrimSpace(sa.Title)
	if title == "" {
		title = fmt.Sprintf("EMT Service Alert (%s)", lineID)
	}
	desc := strings.TrimSpace(sa.Description)
	if len(sa.LineIDs) > 1 {
		lineList := strings.Join(sa.LineIDs, ", ")
		if len(lineList) > 120 {
			lineList = lineList[:120] + "..."
		}
		if desc == "" {
			desc = "Affected lines: " + lineList
		}
	}
	if len([]rune(desc)) > 600 {
		desc = string([]rune(desc)[:600]) + "..."
	}
	if desc == "" {
		desc = title
	}

	alertID := strings.TrimSpace(sa.EntityID)
	if alertID == "" {
		h := sha1.Sum([]byte(lineID + "|" + stopID + "|" + title))
		alertID = "emt-sa-" + hex.EncodeToString(h[:6])
	}

	// notify_whatsapp defaults to false unless CRITICAL
	notifyWA := severity == "CRITICAL"

	return map[string]any{
		"alert_id":        alertID,
		"line_id":         lineID,
		"stop_id":         stopID,
		"severity":        severity,
		"alert_type":      alertType,
		"title":           title,
		"description":     desc,
		"notify_whatsapp": notifyWA,
		"created_at":      nowISO,
	}
}

// EMTSessionCache caches a valid MobilityLabs accessToken received via EMTSessionToken.
type EMTSessionCache struct {
	mu          sync.RWMutex
	accessToken string
	expiresAt   time.Time
	authStatus  string
	stopIDsCSV  string
	checkedAt   string
}

// Update stores an EMTSessionToken event payload in memory when auth_status == "OK".
func (c *EMTSessionCache) Update(pl map[string]any) {
	status := strings.TrimSpace(strField(pl, "auth_status"))
	token := strings.TrimSpace(strField(pl, "access_token"))
	expiresSec := int(floatField(pl, "expires_in_sec", 3600))
	if expiresSec <= 0 {
		expiresSec = 3600
	}
	stopsCSV := strings.TrimSpace(strField(pl, "stop_ids_csv"))
	checkedAt := strings.TrimSpace(strField(pl, "checked_at"))

	c.mu.Lock()
	defer c.mu.Unlock()
	c.authStatus = status
	c.checkedAt = checkedAt
	if stopsCSV != "" {
		c.stopIDsCSV = stopsCSV
	}
	if strings.EqualFold(status, "OK") && token != "" {
		c.accessToken = token
		c.expiresAt = time.Now().UTC().Add(time.Duration(expiresSec) * time.Second)
	} else {
		c.accessToken = ""
		c.expiresAt = time.Time{}
	}
}

// ValidToken returns the cached MobilityLabs accessToken if present and unexpired.
func (c *EMTSessionCache) ValidToken() (token string, stopIDsCSV string, ok bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.accessToken != "" && time.Now().UTC().Before(c.expiresAt.Add(-30*time.Second)) {
		return c.accessToken, c.stopIDsCSV, true
	}
	return "", c.stopIDsCSV, false
}

// FetchLiveEMTStopArrivals queries MobilityLabs OpenAPI v2 stop arrivals for stopID
// using a valid cached accessToken and maps results to BusStopArrival + BusVehicleTwin.
func FetchLiveEMTStopArrivals(
	ctx context.Context,
	client *http.Client,
	baseURL string,
	accessToken string,
	stopID string,
	stopNameHint string,
	catalog *GTFSCatalog,
) ([]StopArrivalPayload, []VehicleTwinPayload, error) {
	if strings.TrimSpace(accessToken) == "" || strings.TrimSpace(stopID) == "" {
		return nil, nil, nil
	}
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultEMTArrivesBaseURL
	}
	url := fmt.Sprintf("%s/%s/arrives/all/", strings.TrimRight(baseURL, "/"), stopID)
	reqBody := map[string]any{
		"cultureInfo":                        "ES",
		"Text_StopRequired_YN":               "Y",
		"Text_EstimationsRequired_YN":        "Y",
		"Text_IncidencesRequired_YN":         "N",
		"DateTime_Referenced_Incidencies_YYYYMMDD": MadridNow().Format("20060102"),
	}
	rawReq, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(rawReq))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("accessToken", accessToken)
	req.Header.Set("User-Agent", "MAS-MadridBusTwin-Bindu-BPR/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("emt arrives HTTP %d", resp.StatusCode)
	}

	var apiResp struct {
		Code string `json:"code"`
		Data []struct {
			Arrive []struct {
				Line           string `json:"line"`
				Stop           string `json:"stop"`
				IsHead         string `json:"isHead"`
				Destination    string `json:"destination"`
				EstimateArrive int    `json:"estimateArrive"`
				DistanceBus    int    `json:"DistanceBus"`
				Bus            int    `json:"bus"`
				Geometry       struct {
					Coordinates []float64 `json:"coordinates"`
				} `json:"geometry"`
			} `json:"Arrive"`
			StopInfo []struct {
				StopName    string `json:"stopName"`
				Direction   string `json:"Direction"`
				Description string `json:"Description"`
			} `json:"StopInfo"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&apiResp); err != nil {
		return nil, nil, err
	}
	if apiResp.Code != "" && apiResp.Code != "00" {
		return nil, nil, fmt.Errorf("emt api code %s", apiResp.Code)
	}

	nowISO := time.Now().UTC().Format(time.RFC3339)
	stopName := stopNameHint
	if catalog != nil {
		if si, ok := catalog.stopByID[stopID]; ok && si.StopName != "" {
			stopName = si.StopName
		}
	}
	if len(apiResp.Data) > 0 && len(apiResp.Data[0].StopInfo) > 0 {
		si := apiResp.Data[0].StopInfo[0]
		if n := strings.TrimSpace(si.StopName); n != "" {
			stopName = n
		} else if d := strings.TrimSpace(si.Description); d != "" {
			stopName = d
		} else if stopName == "" {
			if dir := strings.TrimSpace(si.Direction); dir != "" {
				stopName = dir
			}
		}
	}
	if stopName == "" {
		stopName = "Stop " + stopID
	}

	bestArr := make(map[string]StopArrivalPayload)
	var vehicles []VehicleTwinPayload

	for _, block := range apiResp.Data {
		for _, a := range block.Arrive {
			lineLabel := strings.TrimSpace(a.Line)
			if lineLabel == "" {
				continue
			}
			lineID, resolvedLabel := resolveCatalogLineID(catalog, lineLabel)
			if resolvedLabel != "" {
				lineLabel = resolvedLabel
			}
			vehID := fmt.Sprintf("emt-live-%s-%d", lineLabel, a.Bus)
			if a.Bus <= 0 {
				vehID = fmt.Sprintf("emt-live-%s-s%s", lineLabel, stopID)
			}
			estSec := a.EstimateArrive
			isSentinel := a.EstimateArrive < 0 || a.DistanceBus < 0
			if estSec < 0 {
				estSec = 0
			}
			distM := a.DistanceBus
			if distM < 0 {
				distM = 0
			}
			arr := StopArrivalPayload{
				StopID:            stopID,
				StopName:          stopName,
				LineID:            lineID,
				LineLabel:         lineLabel,
				Destination:       strings.TrimSpace(a.Destination),
				EstimateArriveSec: estSec,
				DistanceBusM:      distM,
				VehicleID:         vehID,
				TelemetrySource:   "LIVE_EMT_API",
				IsSentinel:        isSentinel,
				UpdatedAt:         nowISO,
			}
			if prev, exists := bestArr[lineID]; !exists || arr.EstimateArriveSec < prev.EstimateArriveSec {
				bestArr[lineID] = arr
			}

			if len(a.Geometry.Coordinates) == 2 {
				lon := a.Geometry.Coordinates[0]
				lat := a.Geometry.Coordinates[1]
				if lat != 0 && lon != 0 && lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180 {
					dwell := "MOVING"
					spd := 28.0
					if distM > 0 && estSec > 0 && !isSentinel {
						estKMH := (float64(distM) / float64(estSec)) * 3.6
						if estKMH < 24.0 {
							estKMH = 24.0
						} else if estKMH > 52.0 {
							estKMH = 52.0
						}
						spd = math.Round(estKMH*10) / 10
					}
					if a.DistanceBus >= 0 && a.DistanceBus <= 35 && estSec <= 25 {
						dwell = "DWELLING_AT_STOP"
						spd = 0.0
					}
					vehicles = append(vehicles, VehicleTwinPayload{
						VehicleID:       vehID,
						LineID:          lineID,
						LineLabel:       lineLabel,
						Direction:       0,
						Headsign:        strings.TrimSpace(a.Destination),
						Latitude:        roundCoord(lat),
						Longitude:       roundCoord(lon),
						BearingDeg:      0,
						SpeedKMH:        spd,
						DwellState:      dwell,
						CurrentStopID:   stopID,
						CurrentStopName: stopName,
						NextStopID:      stopID,
						NextStopName:    stopName,
						ETANextStopSec:  estSec,
						TelemetrySource: "LIVE_EMT_API",
						UpdatedAt:         nowISO,
					})
				}
			}
		}
	}

	arrivals := make([]StopArrivalPayload, 0, len(bestArr))
	for _, arr := range bestArr {
		arrivals = append(arrivals, arr)
	}
	return arrivals, vehicles, nil
}

func resolveCatalogLineID(catalog *GTFSCatalog, rawLine string) (lineID string, lineLabel string) {
	clean := strings.TrimSpace(rawLine)
	if clean == "" || catalog == nil {
		return clean, clean
	}
	if r, ok := catalog.routeByID[clean]; ok {
		return r.LineID, r.LineLabel
	}
	upper := strings.ToUpper(clean)
	if r, ok := catalog.routeByID[upper]; ok {
		return r.LineID, r.LineLabel
	}
	// Try 3-digit zero-padded GTFS route_id (e.g., "1" -> "001", "37" -> "037")
	if _, err := strconv.Atoi(clean); err == nil && len(clean) < 3 {
		padded := fmt.Sprintf("%03s", clean)
		if r, ok := catalog.routeByID[padded]; ok {
			return r.LineID, r.LineLabel
		}
	}
	for _, r := range catalog.Routes {
		if strings.EqualFold(r.LineLabel, clean) || strings.EqualFold(r.LineID, clean) {
			return r.LineID, r.LineLabel
		}
	}
	return clean, clean
}

func strField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func boolField(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch b := v.(type) {
	case bool:
		return b
	case string:
		if parsed, err := strconv.ParseBool(strings.TrimSpace(b)); err == nil {
			return parsed
		}
	}
	return def
}

func floatField(m map[string]any, key string, def float64) float64 {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		if f, err := n.Float64(); err == nil {
			return f
		}
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(n), 64); err == nil {
			return f
		}
	}
	return def
}
