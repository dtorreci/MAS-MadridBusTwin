package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultVehicleStatsPath = "/home/dtorreci/solutions/MAS-MadridBusTwin/data/artifacts/vehicle_daily_stats.json"
	DefaultDwellSec         = 20.0
	dwellReloadCheckMin     = 15 * time.Second
)

// LineDwellStats holds aggregated observed stop dwell times for a bus line.
type LineDwellStats struct {
	RouteAvgDwellSec float64
	DailyAvgDwellSec float64
	HasObs           bool
}

type vehicleStatsArtifact struct {
	Vehicles map[string]vehicleStatsEntry `json:"vehicles"`
}

type vehicleStatsEntry struct {
	LineID                  string  `json:"line_id"`
	LineLabel               string  `json:"line_label"`
	CurrentRouteStopsDone   int     `json:"current_route_stops_done"`
	CurrentRouteAvgDwellSec float64 `json:"current_route_avg_dwell_sec"`
	DayStopsTotal           int     `json:"day_stops_total"`
	DayAvgDwellSec          float64 `json:"day_avg_dwell_sec"`
}

// DwellStatsCache periodically reloads vehicle_daily_stats.json by mtime
// without blocking inference, and aggregates per-line dwell averages.
type DwellStatsCache struct {
	mu          sync.RWMutex
	path        string
	lastModTime time.Time
	lastCheckAt time.Time
	byLine      map[string]LineDwellStats
}

func NewDwellStatsCache(path string) *DwellStatsCache {
	return &DwellStatsCache{
		path:   strings.TrimSpace(path),
		byLine: make(map[string]LineDwellStats),
	}
}

func normalizeLineKey(s string) string {
	trimmed := strings.ToUpper(strings.TrimSpace(s))
	if trimmed == "" {
		return ""
	}
	noZero := strings.TrimLeft(trimmed, "0")
	if noZero == "" {
		return "0"
	}
	return noZero
}

func sanitizeDwellSec(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return DefaultDwellSec
	}
	if v > 600.0 {
		return 600.0
	}
	return math.Round(v*10) / 10
}

// MaybeReload checks file mtime at most once per dwellReloadCheckMin and updates the cache.
func (c *DwellStatsCache) MaybeReload(now time.Time) {
	if c == nil || c.path == "" {
		return
	}
	c.mu.RLock()
	lastCheck := c.lastCheckAt
	lastMod := c.lastModTime
	c.mu.RUnlock()

	if !lastCheck.IsZero() && now.Sub(lastCheck) < dwellReloadCheckMin {
		return
	}

	st, err := os.Stat(filepath.Clean(c.path))
	if err != nil {
		c.mu.Lock()
		c.lastCheckAt = now
		c.mu.Unlock()
		return
	}
	if !lastMod.IsZero() && !st.ModTime().After(lastMod) {
		c.mu.Lock()
		c.lastCheckAt = now
		c.mu.Unlock()
		return
	}

	raw, err := os.ReadFile(filepath.Clean(c.path))
	if err != nil {
		c.mu.Lock()
		c.lastCheckAt = now
		c.mu.Unlock()
		return
	}
	var art vehicleStatsArtifact
	if err := json.Unmarshal(raw, &art); err != nil {
		c.mu.Lock()
		c.lastCheckAt = now
		c.mu.Unlock()
		return
	}

	type acc struct {
		routeSum float64
		routeN   int
		daySum   float64
		dayN     int
	}
	agg := make(map[string]*acc)
	for _, v := range art.Vehicles {
		keys := make([]string, 0, 2)
		if k := normalizeLineKey(v.LineID); k != "" {
			keys = append(keys, k)
		}
		if k := normalizeLineKey(v.LineLabel); k != "" && (len(keys) == 0 || k != keys[0]) {
			keys = append(keys, k)
		}
		if len(keys) == 0 {
			continue
		}
		for _, k := range keys {
			a := agg[k]
			if a == nil {
				a = &acc{}
				agg[k] = a
			}
			if v.CurrentRouteStopsDone > 0 && v.CurrentRouteAvgDwellSec > 0 && !math.IsNaN(v.CurrentRouteAvgDwellSec) {
				a.routeSum += v.CurrentRouteAvgDwellSec
				a.routeN++
			}
			if v.DayStopsTotal > 0 && v.DayAvgDwellSec > 0 && !math.IsNaN(v.DayAvgDwellSec) {
				a.daySum += v.DayAvgDwellSec
				a.dayN++
			}
		}
	}

	next := make(map[string]LineDwellStats, len(agg))
	for k, a := range agg {
		if a.routeN == 0 && a.dayN == 0 {
			continue
		}
		var routeAvg, dayAvg float64
		if a.routeN > 0 {
			routeAvg = sanitizeDwellSec(a.routeSum / float64(a.routeN))
		}
		if a.dayN > 0 {
			dayAvg = sanitizeDwellSec(a.daySum / float64(a.dayN))
		}
		if routeAvg <= 0 {
			routeAvg = dayAvg
		}
		if dayAvg <= 0 {
			dayAvg = routeAvg
		}
		next[k] = LineDwellStats{
			RouteAvgDwellSec: routeAvg,
			DailyAvgDwellSec: dayAvg,
			HasObs:           true,
		}
	}

	c.mu.Lock()
	c.byLine = next
	c.lastModTime = st.ModTime()
	c.lastCheckAt = now
	c.mu.Unlock()
}

// Lookup returns (routeAvgDwellSec, dailyAvgDwellSec, hasObs) with safe deterministic fallback.
func (c *DwellStatsCache) Lookup(lineID, lineLabel string) (float64, float64, bool) {
	if c == nil {
		return DefaultDwellSec, DefaultDwellSec, false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, raw := range []string{lineID, lineLabel} {
		if k := normalizeLineKey(raw); k != "" {
			if st, ok := c.byLine[k]; ok && st.HasObs {
				return sanitizeDwellSec(st.RouteAvgDwellSec), sanitizeDwellSec(st.DailyAvgDwellSec), true
			}
		}
	}
	return DefaultDwellSec, DefaultDwellSec, false
}
