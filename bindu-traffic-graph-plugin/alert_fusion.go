package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ParsedTransitAlert represents a structured EMT service alert (manifestación,
// acto religioso, corte de calle, evento, etc.) extracted from TransitAlertEvent.
type ParsedTransitAlert struct {
	AlertID        string
	LineID         string
	AlertType      string
	Severity       string
	Title          string
	Description    string
	Category       string
	ImpactScore    float64
	AffectedLines  map[string]bool
	LocationTokens []string
	HasWindow      bool
	StartMinOfDay  int
	EndMinOfDay    int
	ReceivedAt     time.Time
	ExpiresAt      time.Time
}

// AlertMatchResult summarizes how active EMT alerts affect a specific route.
type AlertMatchResult struct {
	HasAlert           bool
	BestCategory       string
	AlertImpactScore   float64
	AlertActiveNow     bool
	AffectedLinesCount int
	MatchedStopPct     float64
	MatchedAlertIDs    []string
	MatchedStreets     []string
	AlertSummary       string
}

var (
	reLineTokens = regexp.MustCompile(`(?i)\b(?:l[ií]neas?|l)\s+([0-9a-zA-Z,\s]+?)(?:\s+(?:de\s+emt|tendr[áa]n|sufrir[áa]n|por|\.))`)
	reSingleLine = regexp.MustCompile(`(?i)\b([0-9]{1,3}|[cenm][0-9]{1,2}|s[0-9]{1,2}|se[0-9]*)\b`)
	reTimeWindow = regexp.MustCompile(`(?i)de\s+(\d{1,2}):(\d{2})\s+(?:horas\s+)?(?:del\s+d[ií]a\s+\d+\s+)?a\s+(\d{1,2}):(\d{2})`)
	reStreetPrep = regexp.MustCompile(`(?i)\b(?:en|por|calle|c/|avda\.?|avenida|paseo|p[º°]|plaza|pza\.?|glorieta|gta\.?|ronda|zona|distritos?)\s+([a-záéíóúüñ0-9\s]{3,40}?)(?:,|\.|\s+y\s+|\s+por\s+|\s+seg[úu]n|\s+con\s+|$)`)
)

// NormalizeText lowercases and strips diacritics for robust Spanish street/keyword matching.
func NormalizeText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'ä', 'â':
			b.WriteRune('a')
		case 'é', 'è', 'ë', 'ê':
			b.WriteRune('e')
		case 'í', 'ì', 'ï', 'î':
			b.WriteRune('i')
		case 'ó', 'ò', 'ö', 'ô':
			b.WriteRune('o')
		case 'ú', 'ù', 'ü', 'û':
			b.WriteRune('u')
		case 'ñ':
			b.WriteRune('n')
		default:
			if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
				b.WriteRune(r)
			} else {
				b.WriteRune(' ')
			}
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func classifyAlertCategory(normText, alertType string) (string, float64) {
	switch {
	case strings.Contains(normText, "manifestacion") || strings.Contains(normText, "concentracion") || strings.Contains(normText, "huelga"):
		return "manifestacion", 1.00
	case strings.Contains(normText, "acto religioso") || strings.Contains(normText, "procesion") || strings.Contains(normText, "romeria") || strings.Contains(normText, "cabalgata") || strings.Contains(normText, "semana santa"):
		return "acto_religioso", 0.90
	case strings.Contains(normText, "corte") || strings.Contains(normText, "obras") || strings.Contains(normText, "restricciones de trafico") || strings.Contains(normText, "asfaltado"):
		return "corte_obras", 0.85
	case strings.Contains(normText, "evento deportivo") || strings.Contains(normText, "maraton") || strings.Contains(normText, "carrera") || strings.Contains(normText, "partido") || strings.Contains(normText, "vuelta ciclista"):
		return "evento_deportivo", 0.80
	case strings.Contains(normText, "evento sociocultural") || strings.Contains(normText, "rodaje") || strings.Contains(normText, "feria") || strings.Contains(normText, "concierto"):
		return "evento_sociocultural", 0.70
	case alertType == "INCIDENT" || strings.Contains(normText, "accidente") || strings.Contains(normText, "averia"):
		return "incidente", 0.75
	case alertType == "DEVIATION":
		return "desvio", 0.65
	default:
		return "otro", 0.40
	}
}

// ParseTransitAlertPayload converts a raw TransitAlertEvent payload map into a structured ParsedTransitAlert.
func ParseTransitAlertPayload(payload map[string]any, now time.Time) (ParsedTransitAlert, bool) {
	str := func(k string) string {
		if v, ok := payload[k]; ok && v != nil {
			if s, ok := v.(string); ok {
				return strings.TrimSpace(s)
			}
		}
		return ""
	}

	title := str("title")
	desc := str("description")
	lineID := str("line_id")
	alertType := str("alert_type")
	if title == "" && desc == "" {
		return ParsedTransitAlert{}, false
	}

	// Skip purely synthetic delay echoes so we don't double-count our own delay alerts.
	if alertType == "DELAY" && strings.HasPrefix(str("alert_id"), "delay-") {
		return ParsedTransitAlert{}, false
	}

	combined := title + " " + desc
	norm := NormalizeText(combined)
	cat, impact := classifyAlertCategory(norm, alertType)

	affected := make(map[string]bool)
	if lineID != "" && !strings.EqualFold(lineID, "ALL") {
		affected[strings.ToUpper(strings.TrimLeft(lineID, "0"))] = true
		affected[strings.ToUpper(lineID)] = true
	}
	for _, m := range reLineTokens.FindAllStringSubmatch(combined, -1) {
		if len(m) < 2 {
			continue
		}
		for _, tok := range reSingleLine.FindAllString(m[1], -1) {
			up := strings.ToUpper(tok)
			if up == "Y" || up == "DE" || up == "EMT" {
				continue
			}
			affected[up] = true
			affected[strings.TrimLeft(up, "0")] = true
		}
	}

	// Extract street/zone tokens
	seenLoc := make(map[string]bool)
	var locTokens []string
	addLoc := func(raw string) {
		n := NormalizeText(raw)
		if len(n) < 4 {
			return
		}
		// Skip generic stopwords
		if n == "madrid" || n == "centro" || n == "zona" || n == "itinerario" || n == "trafico" {
			return
		}
		if !seenLoc[n] {
			seenLoc[n] = true
			locTokens = append(locTokens, n)
		}
	}
	for _, m := range reStreetPrep.FindAllStringSubmatch(combined, -1) {
		if len(m) >= 2 {
			for _, part := range strings.Split(m[1], ",") {
				addLoc(part)
			}
		}
	}

	var hasWin bool
	var startMin, endMin int
	if wm := reTimeWindow.FindStringSubmatch(combined); len(wm) == 5 {
		sh, _ := strconv.Atoi(wm[1])
		sm, _ := strconv.Atoi(wm[2])
		eh, _ := strconv.Atoi(wm[3])
		em, _ := strconv.Atoi(wm[4])
		if sh >= 0 && sh <= 23 && eh >= 0 && eh <= 23 {
			hasWin = true
			startMin = sh*60 + sm
			endMin = eh*60 + em
		}
	}

	return ParsedTransitAlert{
		AlertID:        str("alert_id"),
		LineID:         lineID,
		AlertType:      alertType,
		Severity:       str("severity"),
		Title:          title,
		Description:    desc,
		Category:       cat,
		ImpactScore:    impact,
		AffectedLines:  affected,
		LocationTokens: locTokens,
		HasWindow:      hasWin,
		StartMinOfDay:  startMin,
		EndMinOfDay:    endMin,
		ReceivedAt:     now,
		ExpiresAt:      now.Add(6 * time.Hour),
	}, true
}

// IsActiveAt checks whether the alert's time window is active (including 30-min pre-window ramp-up).
func (a ParsedTransitAlert) IsActiveAt(t time.Time) bool {
	if !a.HasWindow {
		return true
	}
	loc, err := time.LoadLocation("Europe/Madrid")
	if err == nil {
		t = t.In(loc)
	}
	cur := t.Hour()*60 + t.Minute()
	start := a.StartMinOfDay - 30
	if a.EndMinOfDay >= a.StartMinOfDay {
		return cur >= start && cur <= a.EndMinOfDay
	}
	// Overnight window (e.g., 23:00 to 03:00)
	return cur >= start || cur <= a.EndMinOfDay
}

// MatchRouteAlerts correlates active EMT service alerts with a specific GTFS route and its stops.
func MatchRouteAlerts(route RouteSequence, alerts []ParsedTransitAlert, now time.Time) AlertMatchResult {
	var res AlertMatchResult
	if len(alerts) == 0 {
		return res
	}

	lineNorm := strings.ToUpper(strings.TrimLeft(route.LineID, "0"))
	labelNorm := strings.ToUpper(strings.TrimLeft(route.LineLabel, "0"))

	// Pre-normalize stop names for spatial/toponymic matching
	normStops := make([]string, len(route.Stops))
	for i, s := range route.Stops {
		normStops[i] = NormalizeText(s.StopName)
	}

	seenAlerts := make(map[string]bool)
	seenStreets := make(map[string]bool)
	matchedStops := make(map[int]bool)

	for _, al := range alerts {
		if !al.ExpiresAt.IsZero() && now.After(al.ExpiresAt) {
			continue
		}
		lineHit := al.AffectedLines[lineNorm] || al.AffectedLines[labelNorm] ||
			al.AffectedLines[strings.ToUpper(route.LineID)] || al.AffectedLines[strings.ToUpper(route.LineLabel)]

		var streetHits []string
		for _, tok := range al.LocationTokens {
			for i, sn := range normStops {
				if sn != "" && strings.Contains(sn, tok) {
					matchedStops[i] = true
					if !seenStreets[tok] {
						seenStreets[tok] = true
						streetHits = append(streetHits, tok)
					}
				}
			}
		}

		if !lineHit && len(streetHits) == 0 {
			continue
		}

		res.HasAlert = true
		activeNow := al.IsActiveAt(now)
		if activeNow {
			res.AlertActiveNow = true
		}
		effImpact := al.ImpactScore
		if !activeNow {
			effImpact *= 0.45 // Pre-alert / scheduled future impact
		}
		if len(streetHits) > 0 {
			effImpact = minFloat(1.0, effImpact+0.10)
		}
		if effImpact > res.AlertImpactScore {
			res.AlertImpactScore = effImpact
			res.BestCategory = al.Category
			res.AlertSummary = al.Title
		}
		if len(al.AffectedLines) > res.AffectedLinesCount {
			res.AffectedLinesCount = len(al.AffectedLines)
		}
		if al.AlertID != "" && !seenAlerts[al.AlertID] {
			seenAlerts[al.AlertID] = true
			res.MatchedAlertIDs = append(res.MatchedAlertIDs, al.AlertID)
		}
		res.MatchedStreets = append(res.MatchedStreets, streetHits...)
	}

	if len(route.Stops) > 0 && len(matchedStops) > 0 {
		res.MatchedStopPct = round2(float64(len(matchedStops)) / float64(len(route.Stops)))
	}
	return res
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
