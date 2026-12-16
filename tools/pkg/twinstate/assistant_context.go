package twinstate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	reLineKeyword = regexp.MustCompile(`(?i)\b(?:l[ií]nea|line|bus|autob[uú]s|el|la|del|al|en\s+el|en\s+la)\s+([a-z]{0,2}\d{1,3}[a-z]?)\b`)
	reStopCode    = regexp.MustCompile(`\b(\d{3,5})\b`)
	reTokenWord   = regexp.MustCompile(`[a-z0-9]+`)
)

var spanishStopwords = map[string]bool{
	"de": true, "del": true, "la": true, "el": true, "los": true, "las": true,
	"a": true, "en": true, "por": true, "para": true, "hasta": true, "desde": true,
	"al": true, "y": true, "o": true, "con": true, "un": true, "una": true,
	"cuanto": true, "tiempo": true, "tardo": true, "tardare": true, "tarda": true,
	"llega": true, "llegar": true, "va": true, "esta": true, "como": true,
	"linea": true, "bus": true, "autobus": true, "parada": true, "ir": true,
	"cerca": true, "cercano": true, "cercana": true, "proximo": true, "proxima": true,
	"junto": true, "alrededor": true, "zona": true, "quiero": true, "puedo": true,
	"necesito": true, "voy": true, "lleva": true, "llevar": true, "coger": true,
	"cojo": true, "tomar": true, "tomo": true, "subir": true, "bajar": true,
	"supermercado": true, "tienda": true, "sitio": true, "lugar": true,
	"mercadona": true, "carrefour": true, "lidl": true, "alcampo": true,
	"calle": true, "avda": true, "avenida": true,
}

var genericUrbanTokens = map[string]bool{
	"plaza": true, "glorieta": true, "puerta": true, "parque": true,
	"metro": true, "estacion": true, "paseo": true,
}

func normalizeSpanishText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	replacer := strings.NewReplacer(
		"á", "a", "à", "a", "ä", "a", "â", "a",
		"é", "e", "è", "e", "ë", "e", "ê", "e",
		"í", "i", "ì", "i", "ï", "i", "î", "i",
		"ó", "o", "ò", "o", "ö", "o", "ô", "o",
		"ú", "u", "ù", "u", "ü", "u", "û", "u",
		"ñ", "n",
	)
	s = replacer.Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

func significantTokens(s string) []string {
	norm := normalizeSpanishText(s)
	raw := reTokenWord.FindAllString(norm, -1)
	out := make([]string, 0, len(raw))
	for _, tok := range raw {
		if len(tok) <= 1 || spanishStopwords[tok] {
			continue
		}
		out = append(out, tok)
	}
	return out
}

func splitOriginDestClauses(normQ string) (orig string, dest string, ok bool) {
	if i := strings.Index(normQ, "desde "); i >= 0 {
		rest := normQ[i+len("desde "):]
		if j := strings.Index(rest, " hasta "); j > 0 {
			return strings.TrimSpace(rest[:j]), strings.TrimSpace(rest[j+len(" hasta "):]), true
		}
		if j := strings.Index(rest, " a "); j > 0 {
			return strings.TrimSpace(rest[:j]), strings.TrimSpace(rest[j+len(" a "):]), true
		}
	}
	if i := strings.Index(normQ, " de "); i >= 0 {
		rest := normQ[i+len(" de "):]
		if j := strings.Index(rest, " a "); j > 0 {
			return strings.TrimSpace(rest[:j]), strings.TrimSpace(rest[j+len(" a "):]), true
		}
		if j := strings.Index(rest, " hasta "); j > 0 {
			return strings.TrimSpace(rest[:j]), strings.TrimSpace(rest[j+len(" hasta "):]), true
		}
	}
	return "", "", false
}

func matchScoreTokens(clauseTokens []string, stopName string) int {
	if len(clauseTokens) == 0 {
		return 0
	}
	stopToks := significantTokens(stopName)
	if len(stopToks) == 0 {
		return 0
	}
	stopSet := make(map[string]bool, len(stopToks))
	for _, t := range stopToks {
		stopSet[t] = true
	}
	matches := 0
	nonGenericMatches := 0
	score := 0
	for _, ct := range clauseTokens {
		if stopSet[ct] {
			matches++
			if genericUrbanTokens[ct] {
				score += 2
			} else {
				nonGenericMatches++
				score += 10
			}
		}
	}
	if matches == 0 {
		return 0
	}
	hasNonGenericClause := false
	for _, ct := range clauseTokens {
		if !genericUrbanTokens[ct] {
			hasNonGenericClause = true
			break
		}
	}
	if hasNonGenericClause && nonGenericMatches == 0 {
		return 0
	}
	// Favor full coverage of the stop's significant tokens.
	if matches == len(stopToks) {
		score += 5
	}
	return score
}

var unsupportedPOIKeywords = map[string]bool{
	"mercadona": true, "carrefour": true, "lidl": true, "alcampo": true,
	"supermercado": true, "hipermercado": true, "tienda": true, "tiendas": true,
	"zara": true, "primark": true, "elcorteingles": true, "ikea": true,
	"farmacia": true, "restaurante": true, "restaurantes": true, "cafeteria": true,
	"bar": true, "bares": true, "hotel": true, "hostal": true, "peluqueria": true,
	"gimnasio": true, "banco": true, "cajero": true, "starbucks": true,
	"mcdonalds": true, "burger": true, "comercios": true, "comercio": true,
}

// IsUnsupportedPOIQuery reports whether the question asks for commercial POIs
// (supermarkets, shops, restaurants, opening hours, etc.) that are outside the
// GTFS + real-time transit scope of the assistant.
func IsUnsupportedPOIQuery(question string) bool {
	norm := normalizeSpanishText(question)
	if strings.Contains(norm, "centro comercial") || strings.Contains(norm, "horario comercial") || strings.Contains(norm, "horario de apertura") {
		return true
	}
	for _, tok := range reTokenWord.FindAllString(norm, -1) {
		if unsupportedPOIKeywords[tok] {
			return true
		}
	}
	return false
}

// BuildAssistantContext extracts GTFS route, stop, scheduled travel-time, and upcoming
// arrival facts relevant to the user's question so the semantic AI assistant can answer
// concrete EMT Madrid queries accurately.
func (s *ArtifactStore) BuildAssistantContext(now time.Time, question, explicitLineID, explicitStopID string) (resolvedLineID string, contextHint string) {
	if s == nil {
		return explicitLineID, ""
	}
	s.maybeRefresh()

	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.gtfs == nil {
		return explicitLineID, ""
	}

	route, hasRoute := s.resolveRouteLocked(question, explicitLineID)
	var parts []string

	if hasRoute {
		resolvedLineID = route.LineLabel
		if resolvedLineID == "" {
			resolvedLineID = route.LineID
		}
		parts = append(parts, fmt.Sprintf("Línea %s (%s, %d paradas)", resolvedLineID, route.RouteLongName, route.StopsCount))

		trips := s.tripsByLine[route.LineID]
		if len(trips) == 0 && route.LineLabel != "" {
			trips = s.tripsByLine[route.LineLabel]
		}

		// Try origin -> destination travel time estimation from GTFS stop_times.
		if segSummary := s.estimateLineSegmentLocked(now, route, trips, question); segSummary != "" {
			parts = append(parts, segSummary)
		}
	} else if directLineID, directSummary := s.findDirectRoutesLocked(now, question); directSummary != "" {
		resolvedLineID = directLineID
		parts = append(parts, directSummary)
	}

	// Check explicit stop ID or a 3-5 digit stop code mentioned in the question.
	stopID := strings.TrimSpace(explicitStopID)
	if stopID == "" {
		for _, m := range reStopCode.FindAllStringSubmatch(question, -1) {
			if len(m) > 1 {
				if _, ok := s.stopByID[m[1]]; ok {
					stopID = m[1]
					break
				}
			}
		}
	}
	if stopID != "" {
		if st, ok := s.stopByID[stopID]; ok {
			parts = append(parts, fmt.Sprintf("Parada %s (%s), líneas: %s", st.StopID, st.StopName, strings.Join(st.Lines, ", ")))
			arrivals := s.upcomingStopArrivalsLocked(now, stopID, 5)
			if len(arrivals) > 0 {
				arrStrs := make([]string, 0, len(arrivals))
				for _, a := range arrivals {
					minWait := (a.EstimateArriveSec + 30) / 60
					arrStrs = append(arrStrs, fmt.Sprintf("L%s (%s) en %d min", a.LineLabel, a.Destination, minWait))
				}
				parts = append(parts, "Próximas llegadas programadas GTFS: "+strings.Join(arrStrs, "; "))
			}
		}
	}

	return resolvedLineID, strings.Join(parts, ". ")
}

type directRouteCandidate struct {
	route     RouteInfo
	trip      TripInfo
	origIdx   int
	destIdx   int
	score     int
	durMin    int
	distKM    float64
	isNight   bool
	timeDelta int
}

func (s *ArtifactStore) findDirectRoutesLocked(now time.Time, question string) (string, string) {
	normQ := normalizeSpanishText(question)
	origClause, destClause, hasPair := splitOriginDestClauses(normQ)
	if !hasPair {
		return "", ""
	}
	origToks := significantTokens(origClause)
	destToks := significantTokens(destClause)
	if len(origToks) == 0 || len(destToks) == 0 {
		return "", ""
	}

	isNightNow := now.Hour() < 6 || now.Hour() >= 23
	nowSec := now.Hour()*3600 + now.Minute()*60 + now.Second()
	var candidates []directRouteCandidate

	for _, route := range s.gtfs.Routes {
		trips := s.tripsByLine[route.LineID]
		if len(trips) == 0 && route.LineLabel != "" {
			trips = s.tripsByLine[route.LineLabel]
		}
		if len(trips) == 0 {
			continue
		}

		// Pick one representative active trip per direction/headsign (or fallback if calendar inactive).
		bestPerDir := make(map[string]directRouteCandidate)
		for pass := 0; pass < 2; pass++ {
			for _, tr := range trips {
				if len(tr.StopTimes) < 2 {
					continue
				}
				if pass == 0 && !isServiceActive(s.gtfs.Services, tr.ServiceID, now) {
					continue
				}
				dirKey := fmt.Sprintf("%d|%s", tr.DirectionID, tr.Headsign)
				if pass == 1 {
					if _, already := bestPerDir[dirKey]; already {
						continue
					}
				}
				oIdx, oScore := -1, 0
				for i, st := range tr.StopTimes {
					if sc := matchScoreTokens(origToks, st.StopName); sc > oScore {
						oScore = sc
						oIdx = i
					}
				}
				if oIdx < 0 {
					continue
				}
				dIdx, dScore := -1, 0
				for j := oIdx + 1; j < len(tr.StopTimes); j++ {
					if sc := matchScoreTokens(destToks, tr.StopTimes[j].StopName); sc > dScore {
						dScore = sc
						dIdx = j
					}
				}
				if dIdx <= oIdx {
					continue
				}
				origST := tr.StopTimes[oIdx]
				destST := tr.StopTimes[dIdx]
				durSec := destST.ArrivalSec - origST.DepartureSec
				if durSec <= 0 {
					durSec = destST.ArrivalSec - origST.ArrivalSec
				}
				durMin := (durSec + 30) / 60
				if durMin < 1 {
					durMin = 1
				}
				distKM := 0.0
				if destST.ShapeDistTraveled > origST.ShapeDistTraveled {
					distKM = (destST.ShapeDistTraveled - origST.ShapeDistTraveled) / 1000.0
				}
				timeDelta := origST.DepartureSec - nowSec
				if timeDelta < 0 {
					timeDelta = -timeDelta + 86400
				}
				cand := directRouteCandidate{
					route:     route,
					trip:      tr,
					origIdx:   oIdx,
					destIdx:   dIdx,
					score:     oScore + dScore,
					durMin:    durMin,
					distKM:    distKM,
					isNight:   strings.HasPrefix(strings.ToUpper(route.LineLabel), "N"),
					timeDelta: timeDelta,
				}
				prev, ok := bestPerDir[dirKey]
				if !ok || cand.score > prev.score || (cand.score == prev.score && cand.timeDelta < prev.timeDelta) {
					bestPerDir[dirKey] = cand
				}
			}
			if len(bestPerDir) > 0 {
				break
			}
		}

		for _, c := range bestPerDir {
			candidates = append(candidates, c)
		}
	}

	if len(candidates) == 0 {
		return "", ""
	}

	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if !isNightNow && a.isNight != b.isNight {
			return !a.isNight
		}
		if a.score != b.score {
			return a.score > b.score
		}
		if a.durMin != b.durMin {
			return a.durMin < b.durMin
		}
		aStops := a.destIdx - a.origIdx
		bStops := b.destIdx - b.origIdx
		if aStops != bStops {
			return aStops < bStops
		}
		return a.route.LineLabel < b.route.LineLabel
	})

	top := candidates[0]
	topLine := top.route.LineLabel
	if topLine == "" {
		topLine = top.route.LineID
	}
	origST := top.trip.StopTimes[top.origIdx]
	destST := top.trip.StopTimes[top.destIdx]
	numStops := top.destIdx - top.origIdx

	primary := fmt.Sprintf("Línea directa recomendada %s (%s): sentido %s, subir en %s (parada %s) y bajar en %s (parada %s), %d paradas",
		topLine, top.route.RouteLongName, top.trip.Headsign, origST.StopName, origST.StopID, destST.StopName, destST.StopID, numStops)
	if top.distKM > 0.1 {
		primary += fmt.Sprintf(", %.1f km", top.distKM)
	}
	primary += fmt.Sprintf(", tiempo programado GTFS: ~%d min", top.durMin)

	arrs := s.upcomingStopArrivalsLocked(now, origST.StopID, 6)
	var nextTimes []string
	for _, a := range arrs {
		if strings.EqualFold(a.LineLabel, topLine) || strings.EqualFold(a.LineID, top.route.LineID) {
			nextTimes = append(nextTimes, fmt.Sprintf("%d min", (a.EstimateArriveSec+30)/60))
			if len(nextTimes) >= 2 {
				break
			}
		}
	}
	if len(nextTimes) > 0 {
		primary += fmt.Sprintf(" (próximos pasos programados en %s: %s)", origST.StopID, strings.Join(nextTimes, ", "))
	}

	var alts []string
	seenAltLine := map[string]bool{topLine: true}
	for _, c := range candidates[1:] {
		lbl := c.route.LineLabel
		if lbl == "" {
			lbl = c.route.LineID
		}
		if seenAltLine[lbl] || (!isNightNow && c.isNight) {
			continue
		}
		seenAltLine[lbl] = true
		oST := c.trip.StopTimes[c.origIdx]
		dST := c.trip.StopTimes[c.destIdx]
		alts = append(alts, fmt.Sprintf("Línea %s (subir en %s [%s] → %s [%s], %d paradas, ~%d min)",
			lbl, oST.StopName, oST.StopID, dST.StopName, dST.StopID, c.destIdx-c.origIdx, c.durMin))
		if len(alts) >= 2 {
			break
		}
	}
	if len(alts) > 0 {
		primary += ". Otras opciones directas: " + strings.Join(alts, "; ")
	}
	return topLine, primary
}

func (s *ArtifactStore) resolveRouteLocked(question, explicitLineID string) (RouteInfo, bool) {
	if k := strings.TrimSpace(explicitLineID); k != "" {
		if r, ok := s.routeByID[k]; ok {
			return r, true
		}
		if r, ok := s.routeByID[strings.ToUpper(k)]; ok {
			return r, true
		}
	}

	for _, m := range reLineKeyword.FindAllStringSubmatch(question, -1) {
		if len(m) > 1 {
			cand := strings.ToUpper(strings.TrimSpace(m[1]))
			if r, ok := s.routeByID[cand]; ok {
				return r, true
			}
			candNoZero := strings.TrimLeft(cand, "0")
			if candNoZero != "" {
				if r, ok := s.routeByID[candNoZero]; ok {
					return r, true
				}
			}
		}
	}

	// Fallback: check standalone tokens like "N1", "C1", "27" against known routes.
	// Skip stopwords and 1-letter tokens (e.g. "a", "y", "o", "e") so Spanish prepositions
	// never falsely match EMT letter routes like "A" or "E"; those require reLineKeyword ("línea A").
	for _, tok := range reTokenWord.FindAllString(normalizeSpanishText(question), -1) {
		if len(tok) <= 1 || spanishStopwords[tok] {
			continue
		}
		cand := strings.ToUpper(tok)
		if len(cand) > 4 {
			continue
		}
		if r, ok := s.routeByID[cand]; ok {
			return r, true
		}
	}
	return RouteInfo{}, false
}

func (s *ArtifactStore) estimateLineSegmentLocked(now time.Time, route RouteInfo, trips []TripInfo, question string) string {
	if len(trips) == 0 {
		return ""
	}
	normQ := normalizeSpanishText(question)
	origClause, destClause, hasPair := splitOriginDestClauses(normQ)
	if !hasPair {
		return ""
	}
	origToks := significantTokens(origClause)
	destToks := significantTokens(destClause)
	if len(origToks) == 0 || len(destToks) == 0 {
		return ""
	}

	nowSec := now.Hour()*3600 + now.Minute()*60 + now.Second()
	bestScore := 0
	var bestTrip TripInfo
	bestOrigIdx, bestDestIdx := -1, -1
	bestTimeDelta := 1 << 30

	// Prefer one representative trip per direction first, and pick one closest to current time.
	for _, tr := range trips {
		if len(tr.StopTimes) < 2 {
			continue
		}
		if !isServiceActive(s.gtfs.Services, tr.ServiceID, now) {
			continue
		}
		oIdx, oScore := -1, 0
		for i, st := range tr.StopTimes {
			sc := matchScoreTokens(origToks, st.StopName)
			if sc > oScore {
				oScore = sc
				oIdx = i
			}
		}
		if oIdx < 0 {
			continue
		}
		dIdx, dScore := -1, 0
		for j := oIdx + 1; j < len(tr.StopTimes); j++ {
			sc := matchScoreTokens(destToks, tr.StopTimes[j].StopName)
			if sc > dScore {
				dScore = sc
				dIdx = j
			}
		}
		if dIdx <= oIdx {
			continue
		}
		totalScore := oScore + dScore
		depSec := tr.StopTimes[oIdx].DepartureSec
		timeDelta := depSec - nowSec
		if timeDelta < 0 {
			timeDelta = -timeDelta + 86400
		}
		if totalScore > bestScore || (totalScore == bestScore && timeDelta < bestTimeDelta) {
			bestScore = totalScore
			bestTrip = tr
			bestOrigIdx = oIdx
			bestDestIdx = dIdx
			bestTimeDelta = timeDelta
		}
	}

	// Fallback if calendar filtering skipped all trips.
	if bestOrigIdx < 0 {
		for _, tr := range trips {
			if len(tr.StopTimes) < 2 {
				continue
			}
			oIdx, oScore := -1, 0
			for i, st := range tr.StopTimes {
				if sc := matchScoreTokens(origToks, st.StopName); sc > oScore {
					oScore = sc
					oIdx = i
				}
			}
			if oIdx < 0 {
				continue
			}
			dIdx, dScore := -1, 0
			for j := oIdx + 1; j < len(tr.StopTimes); j++ {
				if sc := matchScoreTokens(destToks, tr.StopTimes[j].StopName); sc > dScore {
					dScore = sc
					dIdx = j
				}
			}
			if dIdx > oIdx && oScore+dScore > bestScore {
				bestScore = oScore + dScore
				bestTrip = tr
				bestOrigIdx = oIdx
				bestDestIdx = dIdx
			}
		}
	}

	if bestOrigIdx < 0 || bestDestIdx <= bestOrigIdx {
		return ""
	}

	origST := bestTrip.StopTimes[bestOrigIdx]
	destST := bestTrip.StopTimes[bestDestIdx]
	durSec := destST.ArrivalSec - origST.DepartureSec
	if durSec <= 0 {
		durSec = destST.ArrivalSec - origST.ArrivalSec
	}
	durMin := (durSec + 30) / 60
	if durMin < 1 {
		durMin = 1
	}
	numStops := bestDestIdx - bestOrigIdx
	distKM := 0.0
	if destST.ShapeDistTraveled > origST.ShapeDistTraveled {
		distKM = (destST.ShapeDistTraveled - origST.ShapeDistTraveled) / 1000.0
	}

	out := fmt.Sprintf("Trayecto estimado sentido %s: de %s (parada %s) a %s (parada %s), %d paradas",
		bestTrip.Headsign, origST.StopName, origST.StopID, destST.StopName, destST.StopID, numStops)
	if distKM > 0.1 {
		out += fmt.Sprintf(", %.1f km", distKM)
	}
	out += fmt.Sprintf(", tiempo programado GTFS: ~%d min", durMin)

	// Add next scheduled arrivals at origin stop for this line if available.
	arrs := s.upcomingStopArrivalsLocked(now, origST.StopID, 6)
	var nextTimes []string
	for _, a := range arrs {
		if strings.EqualFold(a.LineLabel, route.LineLabel) || strings.EqualFold(a.LineID, route.LineID) {
			nextTimes = append(nextTimes, fmt.Sprintf("%d min", (a.EstimateArriveSec+30)/60))
			if len(nextTimes) >= 2 {
				break
			}
		}
	}
	if len(nextTimes) > 0 {
		out += fmt.Sprintf(" (próximos pasos programados en %s: %s)", origST.StopID, strings.Join(nextTimes, ", "))
	}
	return out
}

func (s *ArtifactStore) upcomingStopArrivalsLocked(now time.Time, stopID string, limit int) []StopArrival {
	if s.gtfs == nil || stopID == "" {
		return nil
	}
	if limit <= 0 {
		limit = 5
	}
	nowSec := now.Hour()*3600 + now.Minute()*60 + now.Second()
	out := make([]StopArrival, 0, limit)
	for _, tr := range s.gtfs.Trips {
		if !isServiceActive(s.gtfs.Services, tr.ServiceID, now) {
			continue
		}
		for _, st := range tr.StopTimes {
			if st.StopID != stopID {
				continue
			}
			eta := st.ArrivalSec - nowSec
			if eta < 0 || eta > 5400 {
				continue
			}
			out = append(out, StopArrival{
				StopID:            stopID,
				LineID:            tr.LineID,
				LineLabel:         tr.LineLabel,
				Destination:       tr.Headsign,
				EstimateArriveSec: eta,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].EstimateArriveSec < out[j].EstimateArriveSec
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
