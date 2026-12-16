package main

import (
	"crypto/sha256"
	"encoding/hex"
	"hash/fnv"
	"math/bits"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	defaultAssistantCacheTTL        = 3 * time.Minute
	defaultAssistantCacheMaxEntries = 256
	defaultAssistantCacheMaxHamming = 12
	defaultAssistantCacheMinJaccard = 0.65
)

var cacheStopwords = map[string]bool{
	"a": true, "al": true, "con": true, "como": true, "cual": true, "cuando": true,
	"cuanto": true, "de": true, "del": true, "donde": true, "el": true, "en": true,
	"es": true, "esta": true, "estan": true, "hay": true, "la": true, "las": true,
	"le": true, "lo": true, "los": true, "me": true, "mi": true, "o": true,
	"para": true, "por": true, "que": true, "se": true, "si": true, "su": true,
	"te": true, "un": true, "una": true, "unos": true, "unas": true, "y": true,
	"ahora": true, "mismo": true, "momento": true, "favor": true, "porfavor": true,
	"puedo": true, "quiero": true, "saber": true, "dime": true, "bus": true,
	"autobus": true, "autobuses": true, "desde": true, "hasta": true,
	"tardo": true, "tarda": true, "tardare": true, "tardar": true,
}

type AssistantCacheEntry struct {
	ExactHash     string
	SimHash       uint64
	Tokens        []string
	NumericTokens []string
	LineID        string
	StopID        string
	AlertEpoch    string
	Reply         map[string]any
	CreatedAt     time.Time
}

type AssistantCacheLookup struct {
	Hit         bool
	Mode        string
	ExactHash   string
	SimHash     uint64
	HammingDist int
	Jaccard     float64
	Reply       map[string]any
	AgeSec      int
}

// AssistantCache caches assistant responses using a two-level hash:
//   1) Exact SHA-256 over normalized question + line_id + stop_id.
//   2) 64-bit SimHash + Jaccard verification for near-duplicate queries
//      with strict entity matching (line_id, stop_id, numeric tokens, alert epoch).
type AssistantCache struct {
	mu         sync.RWMutex
	ttl        time.Duration
	maxEntries int
	maxHamming int
	minJaccard float64
	entries    map[string]AssistantCacheEntry
}

func NewAssistantCache(ttl time.Duration, maxEntries int) *AssistantCache {
	if ttl <= 0 {
		ttl = defaultAssistantCacheTTL
	}
	if maxEntries <= 0 {
		maxEntries = defaultAssistantCacheMaxEntries
	}
	return &AssistantCache{
		ttl:        ttl,
		maxEntries: maxEntries,
		maxHamming: defaultAssistantCacheMaxHamming,
		minJaccard: defaultAssistantCacheMinJaccard,
		entries:    make(map[string]AssistantCacheEntry, 64),
	}
}

func normalizeCacheQuestion(s string) string {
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
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlnum := (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
		if isAlnum {
			b.WriteByte(c)
			prevSpace = false
		} else if !prevSpace {
			b.WriteByte(' ')
			prevSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}

func extractCacheFeatures(normQ string) (tokens []string, numTokens []string, simHash uint64) {
	raw := strings.Fields(normQ)
	tokSet := make(map[string]bool, len(raw))
	numSet := make(map[string]bool, 4)
	ordered := make([]string, 0, len(raw))

	for _, w := range raw {
		hasDigit := false
		for i := 0; i < len(w); i++ {
			if w[i] >= '0' && w[i] <= '9' {
				hasDigit = true
				break
			}
		}
		if hasDigit {
			numSet[w] = true
		}
		if cacheStopwords[w] {
			continue
		}
		if !tokSet[w] {
			tokSet[w] = true
			tokens = append(tokens, w)
		}
		ordered = append(ordered, w)
	}
	sort.Strings(tokens)
	for k := range numSet {
		numTokens = append(numTokens, k)
	}
	sort.Strings(numTokens)

	// Build 64-bit SimHash over significant unigrams (weight 2) and adjacent bigrams (weight 1).
	var weights [64]int
	addFeature := func(feat string, w int) {
		h := fnv.New64a()
		_, _ = h.Write([]byte(feat))
		hv := h.Sum64()
		for bit := 0; bit < 64; bit++ {
			if (hv>>uint(bit))&1 == 1 {
				weights[bit] += w
			} else {
				weights[bit] -= w
			}
		}
	}
	for _, tok := range ordered {
		addFeature("u:"+tok, 2)
	}
	for i := 0; i+1 < len(ordered); i++ {
		addFeature("b:"+ordered[i]+"_"+ordered[i+1], 1)
	}
	for bit := 0; bit < 64; bit++ {
		if weights[bit] > 0 {
			simHash |= uint64(1) << uint(bit)
		}
	}
	return tokens, numTokens, simHash
}

func computeExactQueryHash(normQ, lineID, stopID string) string {
	sum := sha256.Sum256([]byte(normQ + "|" + strings.ToUpper(strings.TrimSpace(lineID)) + "|" + strings.TrimSpace(stopID)))
	return hex.EncodeToString(sum[:])
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func jaccardSimilarity(a, b []string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 1.0
	}
	if len(a) == 0 || len(b) == 0 {
		return 0.0
	}
	i, j, inter := 0, 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			inter++
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0.0
	}
	return float64(inter) / float64(union)
}

func cloneReplyMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func (c *AssistantCache) Lookup(now time.Time, question, lineID, stopID, alertEpoch string) AssistantCacheLookup {
	normQ := normalizeCacheQuestion(question)
	if normQ == "" {
		return AssistantCacheLookup{}
	}
	normLine := strings.ToUpper(strings.TrimSpace(lineID))
	normStop := strings.TrimSpace(stopID)
	exactHash := computeExactQueryHash(normQ, normLine, normStop)
	tokens, numTokens, simHash := extractCacheFeatures(normQ)

	c.mu.RLock()
	defer c.mu.RUnlock()

	if e, ok := c.entries[exactHash]; ok {
		age := now.Sub(e.CreatedAt)
		if age >= 0 && age <= c.ttl && e.AlertEpoch == alertEpoch {
			return AssistantCacheLookup{
				Hit:         true,
				Mode:        "exact",
				ExactHash:   exactHash,
				SimHash:     simHash,
				HammingDist: 0,
				Jaccard:     1.0,
				Reply:       cloneReplyMap(e.Reply),
				AgeSec:      int(age.Seconds()),
			}
		}
	}

	if len(tokens) == 0 {
		return AssistantCacheLookup{ExactHash: exactHash, SimHash: simHash}
	}

	var bestEntry *AssistantCacheEntry
	bestHamming := c.maxHamming + 1
	bestJaccard := 0.0

	for key := range c.entries {
		e := c.entries[key]
		age := now.Sub(e.CreatedAt)
		if age < 0 || age > c.ttl || e.AlertEpoch != alertEpoch {
			continue
		}
		if e.LineID != normLine || e.StopID != normStop {
			continue
		}
		if !equalStringSlices(e.NumericTokens, numTokens) {
			continue
		}
		ham := bits.OnesCount64(simHash ^ e.SimHash)
		if ham > c.maxHamming {
			continue
		}
		jac := jaccardSimilarity(tokens, e.Tokens)
		if jac < c.minJaccard {
			continue
		}
		if bestEntry == nil || ham < bestHamming || (ham == bestHamming && jac > bestJaccard) || (ham == bestHamming && jac == bestJaccard && e.CreatedAt.After(bestEntry.CreatedAt)) {
			cp := e
			bestEntry = &cp
			bestHamming = ham
			bestJaccard = jac
		}
	}

	if bestEntry != nil {
		return AssistantCacheLookup{
			Hit:         true,
			Mode:        "simhash",
			ExactHash:   bestEntry.ExactHash,
			SimHash:     simHash,
			HammingDist: bestHamming,
			Jaccard:     bestJaccard,
			Reply:       cloneReplyMap(bestEntry.Reply),
			AgeSec:      int(now.Sub(bestEntry.CreatedAt).Seconds()),
		}
	}

	return AssistantCacheLookup{ExactHash: exactHash, SimHash: simHash}
}

func (c *AssistantCache) Store(now time.Time, question, lineID, stopID, alertEpoch string, reply map[string]any) {
	if reply == nil {
		return
	}
	ans, _ := reply["answer_es"].(string)
	ans = strings.TrimSpace(ans)
	if ans == "" || strings.HasPrefix(ans, "No hay suficiente informacion") {
		return
	}
	normQ := normalizeCacheQuestion(question)
	if normQ == "" {
		return
	}
	normLine := strings.ToUpper(strings.TrimSpace(lineID))
	normStop := strings.TrimSpace(stopID)
	exactHash := computeExactQueryHash(normQ, normLine, normStop)
	tokens, numTokens, simHash := extractCacheFeatures(normQ)

	c.mu.Lock()
	defer c.mu.Unlock()

	for k, e := range c.entries {
		if now.Sub(e.CreatedAt) > c.ttl {
			delete(c.entries, k)
		}
	}
	if len(c.entries) >= c.maxEntries {
		var oldestKey string
		var oldestTime time.Time
		for k, e := range c.entries {
			if oldestKey == "" || e.CreatedAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = e.CreatedAt
			}
		}
		if oldestKey != "" {
			delete(c.entries, oldestKey)
		}
	}

	c.entries[exactHash] = AssistantCacheEntry{
		ExactHash:     exactHash,
		SimHash:       simHash,
		Tokens:        tokens,
		NumericTokens: numTokens,
		LineID:        normLine,
		StopID:        normStop,
		AlertEpoch:    alertEpoch,
		Reply:         cloneReplyMap(reply),
		CreatedAt:     now,
	}
}
