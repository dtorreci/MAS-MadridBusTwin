package main

import (
	"log"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// VisitorClient summarizes a unique client IP observed by madridbus-gateway.
type VisitorClient struct {
	IP               string `json:"ip"`
	Country          string `json:"country,omitempty"`
	UserAgent        string `json:"user_agent,omitempty"`
	FirstSeen        string `json:"first_seen"`
	LastSeen         string `json:"last_seen"`
	LastPath         string `json:"last_path"`
	Requests         int64  `json:"requests"`
	PageViews        int64  `json:"page_views"`
	AssistantQueries int64  `json:"assistant_queries"`

	lastSeenTime time.Time
}

// VisitorEvent records a notable page view or assistant query.
type VisitorEvent struct {
	Time      string `json:"time"`
	IP        string `json:"ip"`
	Country   string `json:"country,omitempty"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	UserAgent string `json:"user_agent,omitempty"`
}

// VisitorTracker keeps bounded in-memory visitor & request telemetry.
type VisitorTracker struct {
	mu               sync.Mutex
	startedAt        time.Time
	totalRequests    int64
	pageViews        int64
	assistantQueries int64
	clients          map[string]*VisitorClient
	recent           []VisitorEvent
}

func newVisitorTracker() *VisitorTracker {
	return &VisitorTracker{
		startedAt: time.Now().UTC(),
		clients:   make(map[string]*VisitorClient),
		recent:    make([]VisitorEvent, 0, 50),
	}
}

func (g *GatewayServer) ensureVisitors() *VisitorTracker {
	g.visOnce.Do(func() {
		g.visitors = newVisitorTracker()
	})
	return g.visitors
}

func extractClientIPAndCountry(r *http.Request) (ip string, country string) {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		ip = cf
	} else if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if idx := strings.IndexByte(xff, ','); idx >= 0 {
			ip = strings.TrimSpace(xff[:idx])
		} else {
			ip = xff
		}
	} else if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		ip = xri
	} else {
		host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
		if err == nil && host != "" {
			ip = host
		} else {
			ip = strings.TrimSpace(r.RemoteAddr)
		}
	}
	if ip == "" {
		ip = "unknown"
	}
	country = strings.TrimSpace(r.Header.Get("CF-IPCountry"))
	if country == "" {
		if parsed := net.ParseIP(ip); parsed != nil && parsed.IsLoopback() {
			country = "LOCAL"
		}
	}
	return ip, country
}

func isDirectLoopback(r *http.Request) bool {
	if strings.TrimSpace(r.Header.Get("CF-Connecting-IP")) != "" ||
		strings.TrimSpace(r.Header.Get("X-Forwarded-For")) != "" ||
		strings.TrimSpace(r.Header.Get("X-Real-IP")) != "" {
		return false
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	parsed := net.ParseIP(host)
	return parsed != nil && parsed.IsLoopback()
}

func summarizeUA(ua string) string {
	ua = strings.TrimSpace(ua)
	if len(ua) > 120 {
		ua = ua[:120] + "..."
	}
	return ua
}

func (vt *VisitorTracker) record(r *http.Request) {
	path := r.URL.Path
	if path == "/api/v1/visitors" || path == "/healthz" {
		return
	}
	now := time.Now().UTC()
	nowISO := now.Format(time.RFC3339)
	ip, country := extractClientIPAndCountry(r)
	ua := summarizeUA(r.UserAgent())
	isPage := r.Method == http.MethodGet && path == "/"
	isAssistant := r.Method == http.MethodPost && path == "/api/v1/assistant/query"

	vt.mu.Lock()
	vt.totalRequests++
	if isPage {
		vt.pageViews++
	}
	if isAssistant {
		vt.assistantQueries++
	}

	c, exists := vt.clients[ip]
	shouldLog := false
	if !exists {
		if len(vt.clients) >= 2000 {
			var oldestIP string
			var oldestTime time.Time
			for k, v := range vt.clients {
				if oldestIP == "" || v.lastSeenTime.Before(oldestTime) {
					oldestIP = k
					oldestTime = v.lastSeenTime
				}
			}
			if oldestIP != "" {
				delete(vt.clients, oldestIP)
			}
		}
		c = &VisitorClient{
			IP:        ip,
			Country:   country,
			UserAgent: ua,
			FirstSeen: nowISO,
		}
		vt.clients[ip] = c
		shouldLog = true
	} else if now.Sub(c.lastSeenTime) > 15*time.Minute {
		shouldLog = true
	}

	c.LastSeen = nowISO
	c.LastPath = path
	c.lastSeenTime = now
	if country != "" {
		c.Country = country
	}
	if ua != "" {
		c.UserAgent = ua
	}
	c.Requests++
	if isPage {
		c.PageViews++
		shouldLog = true
	}
	if isAssistant {
		c.AssistantQueries++
		shouldLog = true
	}

	if isPage || isAssistant {
		ev := VisitorEvent{
			Time:      nowISO,
			IP:        ip,
			Country:   country,
			Method:    r.Method,
			Path:      path,
			UserAgent: ua,
		}
		vt.recent = append(vt.recent, ev)
		if len(vt.recent) > 50 {
			vt.recent = vt.recent[len(vt.recent)-50:]
		}
	}
	vt.mu.Unlock()

	if shouldLog {
		log.Printf("[VISITOR] ip=%s country=%s method=%s path=%s ua=%q", ip, country, r.Method, path, ua)
	}
}

func (vt *VisitorTracker) snapshot(now time.Time) map[string]any {
	vt.mu.Lock()
	defer vt.mu.Unlock()

	active5m := make([]VisitorClient, 0)
	allClients := make([]VisitorClient, 0, len(vt.clients))
	cutoff := now.Add(-5 * time.Minute)
	for _, c := range vt.clients {
		allClients = append(allClients, *c)
		if !c.lastSeenTime.Before(cutoff) {
			active5m = append(active5m, *c)
		}
	}
	sort.Slice(active5m, func(i, j int) bool {
		return active5m[i].lastSeenTime.After(active5m[j].lastSeenTime)
	})
	sort.Slice(allClients, func(i, j int) bool {
		return allClients[i].lastSeenTime.After(allClients[j].lastSeenTime)
	})
	if len(allClients) > 100 {
		allClients = allClients[:100]
	}

	recentCopy := make([]VisitorEvent, len(vt.recent))
	for i := range vt.recent {
		recentCopy[i] = vt.recent[len(vt.recent)-1-i]
	}

	return map[string]any{
		"started_at":            vt.startedAt.Format(time.RFC3339),
		"total_requests":        vt.totalRequests,
		"page_views":            vt.pageViews,
		"assistant_queries":     vt.assistantQueries,
		"unique_visitors_total": len(vt.clients),
		"active_visitors_5m":    len(active5m),
		"active_clients":        active5m,
		"recent_clients":        allClients,
		"recent_events":         recentCopy,
	}
}

func (g *GatewayServer) wrapAccessTelemetry(next http.Handler) http.Handler {
	vt := g.ensureVisitors()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vt.record(r)
		next.ServeHTTP(w, r)
	})
}

func (g *GatewayServer) handleVisitors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	if !isDirectLoopback(r) {
		writeJSON(w, http.StatusForbidden, map[string]any{"ok": false, "error": "local loopback access only"})
		return
	}
	vt := g.ensureVisitors()
	snap := vt.snapshot(time.Now().UTC())
	snap["ok"] = true
	writeJSON(w, http.StatusOK, snap)
}
