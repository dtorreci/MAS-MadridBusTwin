package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	DefaultMLModelPath = "/home/dtorreci/solutions/MAS-MadridBusTwin/data/artifacts/traffic/delay_ml_model.json"
	DefaultMLObsPath   = "/home/dtorreci/solutions/MAS-MadridBusTwin/data/artifacts/traffic/ml_observations.jsonl"
	MaxMLObsBytes      = 32 * 1024 * 1024 // 32 MB cap before rotation
	NumDelayFeatures   = 19
)

// DelayMLFeatures holds the fused Traffic + EMT Alert + Temporal + Dwell feature vector.
// Order must match FeatureNames in delay_ml_model.json.
type DelayMLFeatures struct {
	BPRDelaySec        float64 `json:"bpr_delay_sec"`
	RouteT0Sec         float64 `json:"route_t0_sec"`
	MeanCarga          float64 `json:"mean_carga"`
	P90Carga           float64 `json:"p90_carga"`
	MaxCarga           float64 `json:"max_carga"`
	RingCarga          float64 `json:"ring_carga"`
	DeltaCarga15m      float64 `json:"delta_carga_15m"`
	BusLaneCoverage    float64 `json:"bus_lane_coverage"`
	InformoIncidentPct float64 `json:"informo_incident_pct"`
	HasEMTAlert        float64 `json:"has_emt_alert"`
	EMTAlertImpact     float64 `json:"emt_alert_impact"`
	EMTAlertActiveNow  float64 `json:"emt_alert_active_now"`
	EMTAlertLinesNorm  float64 `json:"emt_alert_lines_norm"`
	EMTAlertStopMatch  float64 `json:"emt_alert_stop_match"`
	HourSin            float64 `json:"hour_sin"`
	HourCos            float64 `json:"hour_cos"`
	IsWeekend          float64 `json:"is_weekend"`
	RouteAvgDwellSec   float64 `json:"route_avg_dwell_sec"`
	DailyAvgDwellSec   float64 `json:"daily_avg_dwell_sec"`
}

func (f DelayMLFeatures) Vector() [NumDelayFeatures]float64 {
	return [NumDelayFeatures]float64{
		f.BPRDelaySec,
		f.RouteT0Sec,
		f.MeanCarga,
		f.P90Carga,
		f.MaxCarga,
		f.RingCarga,
		f.DeltaCarga15m,
		f.BusLaneCoverage,
		f.InformoIncidentPct,
		f.HasEMTAlert,
		f.EMTAlertImpact,
		f.EMTAlertActiveNow,
		f.EMTAlertLinesNorm,
		f.EMTAlertStopMatch,
		f.HourSin,
		f.HourCos,
		f.IsWeekend,
		f.RouteAvgDwellSec,
		f.DailyAvgDwellSec,
	}
}

type GBDTNode struct {
	FeatureIdx int     `json:"f"`
	Threshold  float64 `json:"t"`
	Left       int     `json:"l"`
	Right      int     `json:"r"`
	Value      float64 `json:"v"`
}

type GBDTTree struct {
	Nodes []GBDTNode `json:"nodes"`
}

type DelayMLModel struct {
	ModelVersion   string                `json:"model_version"`
	TrainedAt      string                `json:"trained_at"`
	NumSamples     int                   `json:"num_samples"`
	NumRealSamples int                   `json:"num_real_samples"`
	ValMAESec      float64               `json:"val_mae_sec,omitempty"`
	FeatureNames   []string              `json:"feature_names"`
	BaseScore      float64               `json:"base_score"`
	LearningRate   float64               `json:"learning_rate"`
	ResidualStdSec float64               `json:"residual_std_sec"`
	LastMetrics    *MLModelMetricsReport `json:"last_metrics,omitempty"`
	Trees          []GBDTTree            `json:"trees"`
}

type MLPredictionOutput struct {
	PredictedDelaySec    int
	PredictedDelayP90Sec int
	ResidualSec          int
	Confidence           float64
	ModelVersion         string
	Explanation          string
}

func LoadDelayMLModel(path string) (*DelayMLModel, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var m DelayMLModel
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	if len(m.Trees) == 0 {
		return nil, fmt.Errorf("delay_ml_model has 0 trees")
	}
	if len(m.FeatureNames) != len(DelayMLFeatureNames) {
		return nil, fmt.Errorf("delay_ml_model schema mismatch: got %d features, expected %d", len(m.FeatureNames), len(DelayMLFeatureNames))
	}
	if !strings.HasPrefix(m.ModelVersion, "gbdt-madrid-v3-") {
		return nil, fmt.Errorf("delay_ml_model version %q requires migration to gbdt-madrid-v3", m.ModelVersion)
	}
	if m.LearningRate <= 0 {
		m.LearningRate = 0.1
	}
	if m.ResidualStdSec <= 0 {
		m.ResidualStdSec = 120.0
	}
	return &m, nil
}

func (m *DelayMLModel) evalTree(t GBDTTree, vec [NumDelayFeatures]float64) float64 {
	if len(t.Nodes) == 0 {
		return 0
	}
	idx := 0
	for steps := 0; steps < len(t.Nodes); steps++ {
		n := t.Nodes[idx]
		if n.Left < 0 || n.Right < 0 || n.FeatureIdx < 0 || n.FeatureIdx >= len(vec) {
			return n.Value
		}
		if vec[n.FeatureIdx] <= n.Threshold {
			idx = n.Left
		} else {
			idx = n.Right
		}
		if idx < 0 || idx >= len(t.Nodes) {
			return n.Value
		}
	}
	return 0
}

// PredictDelay computes the ML-calibrated delay in seconds, P90 upper bound,
// confidence [0.35..0.98], and a concise Spanish explanation of the main drivers.
func PredictDelay(m *DelayMLModel, f DelayMLFeatures, alertMatch AlertMatchResult) MLPredictionOutput {
	var residual float64
	var version string
	stdSec := 140.0

	if m != nil && len(m.Trees) > 0 {
		vec := f.Vector()
		rate := m.BaseScore
		for _, tr := range m.Trees {
			rate += m.LearningRate * m.evalTree(tr, vec)
		}
		residual = rate * math.Max(1.0, f.RouteT0Sec)
		version = m.ModelVersion
		stdSec = m.ResidualStdSec
	} else {
		// Physics + Alert fallback prior when no trained JSON artifact is loaded yet
		version = "physics-alert-prior-v1"
		if f.HasEMTAlert > 0 {
			activeMult := 0.45
			if f.EMTAlertActiveNow > 0 {
				activeMult = 1.0
			}
			// Manifestaciones / actos religiosos / cortes cause non-linear detour penalties
			// especially when parallel ring streets are also congested and bus lane coverage is low.
			detourFactor := 1.0 + 0.55*(f.RingCarga/100.0) + 0.35*(1.0-f.BusLaneCoverage)
			residual += activeMult * f.EMTAlertImpact * detourFactor * (240.0 + 0.25*f.RouteT0Sec)
		}
		if f.DeltaCarga15m > 5.0 {
			residual += f.DeltaCarga15m * 4.5
		}
	}

	predSec := int(math.Round(f.BPRDelaySec + residual))
	if predSec < 0 {
		predSec = 0
	}
	p90Sec := int(math.Round(float64(predSec) + 1.28*stdSec))
	if p90Sec < predSec {
		p90Sec = predSec
	}

	// Confidence rises with sensor coverage / active alert corroboration and lower residual std
	conf := 0.88 - math.Min(0.40, stdSec/600.0)
	if alertMatch.HasAlert && alertMatch.AlertActiveNow && f.MeanCarga >= 50 {
		conf = math.Min(0.96, conf+0.08)
	}
	if f.MeanCarga == 0 && !alertMatch.HasAlert {
		conf = math.Max(0.40, conf-0.20)
	}

	return MLPredictionOutput{
		PredictedDelaySec:    predSec,
		PredictedDelayP90Sec: p90Sec,
		ResidualSec:          int(math.Round(residual)),
		Confidence:           round2(conf),
		ModelVersion:         version,
		Explanation:          BuildPredictionExplanation(f, alertMatch),
	}
}

func BuildPredictionExplanation(f DelayMLFeatures, am AlertMatchResult) string {
	var parts []string
	if am.HasAlert {
		catLabel := map[string]string{
			"manifestacion":        "Manifestación",
			"acto_religioso":       "Acto religioso",
			"corte_obras":          "Corte/Obras",
			"evento_deportivo":     "Evento deportivo",
			"evento_sociocultural": "Evento sociocultural",
			"incidente":            "Incidencia viaria",
			"desvio":               "Desvío EMT",
		}[am.BestCategory]
		if catLabel == "" {
			catLabel = "Alerta EMT"
		}
		if len(am.MatchedStreets) > 0 {
			maxS := len(am.MatchedStreets)
			if maxS > 2 {
				maxS = 2
			}
			catLabel += " (" + strings.Join(am.MatchedStreets[:maxS], ", ") + ")"
		}
		if !am.AlertActiveNow {
			catLabel += " [próxima]"
		}
		parts = append(parts, catLabel)
	}
	if f.InformoIncidentPct > 0 {
		parts = append(parts, "Incidencia Informo en vía")
	}
	if f.MeanCarga >= 55 {
		parts = append(parts, fmt.Sprintf("Carga tráfico %.0f%%", f.MeanCarga))
	}
	if f.RingCarga >= 60 && am.HasAlert {
		parts = append(parts, fmt.Sprintf("Desvíos paralelos %.0f%%", f.RingCarga))
	}
	if f.BusLaneCoverage < 0.35 && f.MeanCarga >= 50 {
		parts = append(parts, fmt.Sprintf("Sin carril bus (%.0f%%)", f.BusLaneCoverage*100))
	}
	if f.RouteAvgDwellSec >= 45.0 {
		parts = append(parts, fmt.Sprintf("Dwell alto (%.0fs)", f.RouteAvgDwellSec))
	}
	if len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("Tráfico base %.0f%%", f.MeanCarga))
	}
	return strings.Join(parts, " + ")
}

func percentile90(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := make([]float64, len(vals))
	copy(cp, vals)
	sort.Float64s(cp)
	idx := int(math.Ceil(0.90*float64(len(cp)))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

// CurrentObsVersion is incremented whenever observation labeling semantics change,
// ensuring legacy observations on disk are ignored during retraining.
const CurrentObsVersion = 3

// MLObservationRecord stores a labeled feature vector for continuous offline/periodic retraining.
type MLObservationRecord struct {
	ObsVersion       int             `json:"obs_version,omitempty"`
	Timestamp        string          `json:"timestamp"`
	LineID           string          `json:"line_id"`
	StopID           string          `json:"stop_id"`
	Features         DelayMLFeatures `json:"features"`
	BPRDelaySec      int             `json:"bpr_delay_sec"`
	ObservedDelaySec int             `json:"observed_delay_sec"`
	ResidualSec      int             `json:"residual_sec"`
}

// MLObservationLogger appends labeled observations to a bounded JSONL file.
type MLObservationLogger struct {
	mu    sync.Mutex
	path  string
	count int
	initd bool
}

func NewMLObservationLogger(path string) *MLObservationLogger {
	return &MLObservationLogger{path: path}
}

func (l *MLObservationLogger) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

func (l *MLObservationLogger) ensureCountLocked() int {
	if l.initd {
		return l.count
	}
	l.initd = true
	if strings.TrimSpace(l.path) == "" {
		return 0
	}
	f, err := os.Open(filepath.Clean(l.path))
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	n := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var hdr struct {
			ObsVersion int `json:"obs_version"`
		}
		if err := json.Unmarshal([]byte(line), &hdr); err == nil && hdr.ObsVersion >= CurrentObsVersion {
			n++
		}
	}
	l.count = n
	return l.count
}

func (l *MLObservationLogger) Count() int {
	if l == nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.ensureCountLocked()
}

func (l *MLObservationLogger) Append(rec MLObservationRecord) error {
	if l == nil || strings.TrimSpace(l.path) == "" {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.ensureCountLocked()

	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	if st, err := os.Stat(l.path); err == nil && st.Size() >= MaxMLObsBytes {
		_ = rotateObservationFile(l.path)
		l.initd = false
		l.ensureCountLocked()
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if rec.ObsVersion == 0 {
		rec.ObsVersion = CurrentObsVersion
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err = f.Write(append(b, '\n')); err != nil {
		return err
	}
	if rec.ObsVersion >= CurrentObsVersion {
		l.count++
	}
	return nil
}

func rotateObservationFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	_ = f.Close()
	if len(lines) > 20000 {
		lines = lines[len(lines)-20000:]
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
