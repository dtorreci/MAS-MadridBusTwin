package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var DelayMLFeatureNames = []string{
	"bpr_delay_sec",
	"route_t0_sec",
	"mean_carga",
	"p90_carga",
	"max_carga",
	"ring_carga",
	"delta_carga_15m",
	"bus_lane_coverage",
	"informo_incident_pct",
	"has_emt_alert",
	"emt_alert_impact",
	"emt_alert_active_now",
	"emt_alert_lines_norm",
	"emt_alert_stop_match",
	"hour_sin",
	"hour_cos",
	"is_weekend",
	"route_avg_dwell_sec",
	"daily_avg_dwell_sec",
}

// MLModelMetricsReport captures hold-out validation metrics comparing BPR-only vs. GBDT.
type MLModelMetricsReport struct {
	ModelVersion          string  `json:"model_version"`
	FeatureCount          int     `json:"feature_count"`
	TreeCount             int     `json:"tree_count"`
	TrainingPhase         string  `json:"training_phase"`
	RealObservationsCount int     `json:"real_observations_count"`
	ValidationSamples     int     `json:"validation_samples"`
	BPROnlyMAESec         float64 `json:"bpr_only_mae_sec"`
	BPROnlyRMSESec        float64 `json:"bpr_only_rmse_sec"`
	GBDTMAESec            float64 `json:"gbdt_mae_sec"`
	GBDTRMSESec           float64 `json:"gbdt_rmse_sec"`
	MAEImprovementPct     float64 `json:"mae_improvement_pct"`
	DwellFeatureEnabled   bool    `json:"dwell_feature_enabled"`
	TrainedAtUTC          string  `json:"trained_at_utc"`
}

const (
	DefaultTrainEstimators = 35
	DefaultTrainMaxDepth   = 4
	DefaultTrainLR         = 0.08
	DefaultMinSamplesLeaf  = 12
	DefaultSubsampleFrac   = 0.85
	MinRealObsForPureReal  = 200
	BootstrapSampleCount   = 1400
)

type mlSample struct {
	X [NumDelayFeatures]float64
	Y float64
}

// TrainAndSaveDelayMLModel trains a pure-Go GBDT residual model from real observations
// (blended with a domain-calibrated Madrid prior when real observations < 200) and
// atomically writes it to modelPath.
func TrainAndSaveDelayMLModel(obsPath, modelPath string, now time.Time) (*DelayMLModel, error) {
	realSamples, err := loadRealObservationSamples(obsPath)
	if err != nil {
		return nil, err
	}
	numReal := len(realSamples)

	trainingPhase := "prior_only"
	if numReal >= MinRealObsForPureReal {
		trainingPhase = "pure_real"
	} else if numReal > 0 {
		trainingPhase = "hybrid"
	}

	var trainSamples []mlSample
	var valSamples []mlSample
	mode := "bootstrap-prior-v1"

	if numReal >= MinRealObsForAutoTrain {
		// Temporal hold-out: reserve the most recent 20% of real observations for validation (no leakage).
		valStart := int(float64(numReal) * 0.80)
		if numReal-valStart < 10 {
			valStart = numReal - 10
		}
		realTrain := realSamples[:valStart]
		valSamples = realSamples[valStart:]

		if numReal < MinRealObsForPureReal {
			mode = "bootstrap-prior-v1"
			trainSamples = generateBootstrapSamples(BootstrapSampleCount, 42)
			for _, s := range realTrain {
				trainSamples = append(trainSamples, s, s)
			}
		} else {
			mode = fmt.Sprintf("real-obs-%d", numReal)
			trainSamples = realTrain
			if len(trainSamples) > 12000 {
				trainSamples = trainSamples[len(trainSamples)-12000:]
			}
		}
	} else {
		if numReal > 0 {
			mode = "bootstrap-prior-v1"
		}
		all := generateBootstrapSamples(BootstrapSampleCount, 42)
		for _, s := range realSamples {
			all = append(all, s, s)
		}
		rng := rand.New(rand.NewSource(42))
		perm := rng.Perm(len(all))
		split := int(float64(len(all)) * 0.80)
		trainSamples = make([]mlSample, split)
		for i := 0; i < split; i++ {
			trainSamples[i] = all[perm[i]]
		}
		valSamples = make([]mlSample, len(all)-split)
		for i := split; i < len(all); i++ {
			valSamples[i-split] = all[perm[i]]
		}
	}

	model, err := trainGBDTModel(trainSamples, valSamples, numReal, trainingPhase, mode, now)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(modelPath) != "" {
		if err := saveDelayMLModelAtomic(modelPath, model); err != nil {
			return nil, err
		}
	}
	return model, nil
}

func loadRealObservationSamples(obsPath string) ([]mlSample, error) {
	if strings.TrimSpace(obsPath) == "" {
		return nil, nil
	}
	f, err := os.Open(filepath.Clean(obsPath))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var out []mlSample
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var rec MLObservationRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			continue
		}
		if rec.ObsVersion < CurrentObsVersion {
			continue
		}
		if rec.Features.RouteT0Sec <= 0 || math.IsNaN(rec.Features.RouteT0Sec) {
			continue
		}
		res := float64(rec.ResidualSec)
		if res < -600 {
			res = -600
		}
		if res > 1800 {
			res = 1800
		}
		rate := res / rec.Features.RouteT0Sec
		if rate < -0.5 {
			rate = -0.5
		}
		if rate > 2.0 {
			rate = 2.0
		}
		if rec.Features.RouteAvgDwellSec <= 0 || math.IsNaN(rec.Features.RouteAvgDwellSec) {
			rec.Features.RouteAvgDwellSec = DefaultDwellSec
		}
		if rec.Features.DailyAvgDwellSec <= 0 || math.IsNaN(rec.Features.DailyAvgDwellSec) {
			rec.Features.DailyAvgDwellSec = DefaultDwellSec
		}
		out = append(out, mlSample{
			X: rec.Features.Vector(),
			Y: rate,
		})
	}
	return out, sc.Err()
}

func generateBootstrapSamples(n int, seed int64) []mlSample {
	rng := rand.New(rand.NewSource(seed))
	out := make([]mlSample, 0, n)

	for i := 0; i < n; i++ {
		routeT0 := 600.0 + rng.Float64()*1800.0
		// Production features (graph_engine.go) emit carga in [0, 100] and delta_carga_15m in [-100, 100].
		meanCarga := round1(math.Max(0, math.Min(100, 15.0+rng.Float64()*80.0)))
		p90Carga := round1(math.Max(0, math.Min(100, meanCarga+rng.Float64()*25.0)))
		maxCarga := round1(math.Max(0, math.Min(100, p90Carga+rng.Float64()*18.0)))
		ringCarga := round1(math.Max(0, math.Min(100, meanCarga*(0.65+0.55*rng.Float64())+rng.NormFloat64()*6.0)))
		deltaCarga := round2(math.Max(-30.0, math.Min(40.0, rng.NormFloat64()*8.0)))
		busLane := clamp01(rng.Float64() * 0.85)
		informoInc := 0.0
		if rng.Float64() < 0.25 {
			informoInc = rng.Float64() * 0.35
		}

		hasAlert := 0.0
		alertImpact := 0.0
		alertActive := 0.0
		alertLines := 0.0
		stopMatch := 0.0
		if rng.Float64() < 0.48 {
			hasAlert = 1.0
			impacts := []float64{0.35, 0.55, 0.72, 0.85, 0.92}
			alertImpact = impacts[rng.Intn(len(impacts))]
			if rng.Float64() < 0.82 {
				alertActive = 1.0
			}
			alertLines = clamp01(0.05 + rng.Float64()*0.55)
			if rng.Float64() < 0.42 {
				stopMatch = 1.0
			}
		}

		hour := rng.Float64() * 24.0
		hourSin := math.Sin(2.0 * math.Pi * hour / 24.0)
		hourCos := math.Cos(2.0 * math.Pi * hour / 24.0)
		isWeekend := 0.0
		if rng.Float64() < 2.0/7.0 {
			isWeekend = 1.0
		}

		bprDelay := routeT0 * 0.35 * math.Pow(meanCarga/100.0, 2.2) * (1.0 - 0.55*busLane)
		if informoInc > 0.05 {
			bprDelay += 110.0 * informoInc
		}

		peakFactor := 1.0 + 0.25*math.Max(0, math.Sin(2.0*math.Pi*(hour-7.0)/12.0))
		if isWeekend > 0 {
			peakFactor *= 0.85
		}

		// Observed stop dwell times (higher during peak hours, slightly lower on weekends)
		routeAvgDwell := 18.0 + rng.Float64()*20.0 + 22.0*math.Max(0, peakFactor-1.0)*4.0
		if isWeekend > 0 {
			routeAvgDwell *= 0.85
		}
		if rng.Float64() < 0.15 {
			routeAvgDwell += 25.0 + rng.Float64()*40.0
		}
		routeAvgDwell = math.Round(math.Max(8.0, math.Min(180.0, routeAvgDwell))*10) / 10
		dailyAvgDwell := math.Round(math.Max(8.0, math.Min(180.0, routeAvgDwell*(0.85+0.25*rng.Float64())+rng.NormFloat64()*4.0))*10) / 10

		residual := 0.0
		if hasAlert > 0 {
			activeMult := 0.25
			if alertActive > 0 {
				activeMult = 1.0
			}
			spillover := 1.0 + 0.55*(ringCarga/100.0) + 0.35*math.Max(0, deltaCarga/100.0)
			stopMult := 1.0
			if stopMatch > 0 {
				stopMult = 1.35
			}
			laneShield := 1.0 - 0.30*busLane
			residual += (120.0 + 480.0*alertImpact*spillover) * activeMult * stopMult * laneShield
			if informoInc > 0 && alertActive > 0 {
				residual += 140.0 * alertImpact
			}
		}
		if deltaCarga > 8.0 {
			residual += 2.6 * (deltaCarga - 8.0)
		}
		if ringCarga > 72.0 {
			residual += 1.8 * (ringCarga - 72.0)
		}
		if routeAvgDwell > 25.0 {
			residual += (routeAvgDwell - 25.0) * 1.8
		}
		residual *= peakFactor
		residual += rng.NormFloat64() * 38.0
		if residual < -180 {
			residual = -180
		}
		if residual > 1500 {
			residual = 1500
		}

		feat := DelayMLFeatures{
			BPRDelaySec:        bprDelay,
			RouteT0Sec:         routeT0,
			MeanCarga:          meanCarga,
			P90Carga:           p90Carga,
			MaxCarga:           maxCarga,
			RingCarga:          ringCarga,
			DeltaCarga15m:      deltaCarga,
			BusLaneCoverage:    busLane,
			InformoIncidentPct: informoInc,
			HasEMTAlert:        hasAlert,
			EMTAlertImpact:     alertImpact,
			EMTAlertActiveNow:  alertActive,
			EMTAlertLinesNorm:  alertLines,
			EMTAlertStopMatch:  stopMatch,
			HourSin:            hourSin,
			HourCos:            hourCos,
			IsWeekend:          isWeekend,
			RouteAvgDwellSec:   routeAvgDwell,
			DailyAvgDwellSec:   dailyAvgDwell,
		}
		out = append(out, mlSample{X: feat.Vector(), Y: residual / math.Max(1.0, routeT0)})
	}
	return out
}

func trainGBDTModel(train, val []mlSample, numReal int, trainingPhase, mode string, now time.Time) (*DelayMLModel, error) {
	if len(train) < 20 || len(val) < 1 {
		return nil, fmt.Errorf("need at least 20 train and 1 val samples, got train=%d val=%d", len(train), len(val))
	}
	rng := rand.New(rand.NewSource(42))

	var sumY float64
	for _, s := range train {
		sumY += s.Y
	}
	baseScore := sumY / float64(len(train))

	predTrain := make([]float64, len(train))
	for i := range predTrain {
		predTrain[i] = baseScore
	}

	trees := make([]GBDTTree, 0, DefaultTrainEstimators)
	subN := int(float64(len(train)) * DefaultSubsampleFrac)
	if subN < 10 {
		subN = len(train)
	}

	for est := 0; est < DefaultTrainEstimators; est++ {
		subPerm := rng.Perm(len(train))[:subN]
		subX := make([][NumDelayFeatures]float64, subN)
		subR := make([]float64, subN)
		for i, idx := range subPerm {
			subX[i] = train[idx].X
			subR[i] = train[idx].Y - predTrain[idx]
		}

		tree := buildRegressionTree(subX, subR, DefaultTrainMaxDepth, DefaultMinSamplesLeaf)
		trees = append(trees, tree)

		tmpModel := DelayMLModel{LearningRate: DefaultTrainLR}
		for i := range train {
			predTrain[i] += DefaultTrainLR * tmpModel.evalTree(tree, train[i].X)
		}
	}

	trainedAtStr := now.UTC().Format(time.RFC3339)
	model := &DelayMLModel{
		ModelVersion:   fmt.Sprintf("gbdt-madrid-v3-%s", mode),
		TrainedAt:      trainedAtStr,
		NumSamples:     len(train) + len(val),
		NumRealSamples: numReal,
		FeatureNames:   append([]string(nil), DelayMLFeatureNames...),
		BaseScore:      math.Round(baseScore*1e6) / 1e6,
		LearningRate:   DefaultTrainLR,
		Trees:          trees,
	}

	// Evaluate BPR-only vs GBDT on the exact same validation set (scaled back to seconds).
	// Note: s.Y = (observed_delay - bpr_delay) / route_t0_sec, so BPR-only error is actualSec.
	var bprAbsSum, bprSqSum float64
	var gbdtAbsSum, gbdtSqSum float64
	for _, s := range val {
		scale := math.Max(1.0, s.X[1])
		actualSec := s.Y * scale
		bprAbsSum += math.Abs(actualSec)
		bprSqSum += actualSec * actualSec

		p := model.BaseScore
		for _, t := range model.Trees {
			p += model.LearningRate * model.evalTree(t, s.X)
		}
		predSec := p * scale
		errSec := actualSec - predSec
		gbdtAbsSum += math.Abs(errSec)
		gbdtSqSum += errSec * errSec
	}
	nVal := float64(len(val))
	bprMAE := bprAbsSum / nVal
	bprRMSE := math.Sqrt(bprSqSum / nVal)
	gbdtMAE := gbdtAbsSum / nVal
	gbdtRMSE := math.Sqrt(gbdtSqSum / nVal)
	resStd := gbdtRMSE
	if resStd < 45.0 {
		resStd = 45.0
	}
	var maeImpPct float64
	if bprMAE > 1e-6 {
		maeImpPct = ((bprMAE - gbdtMAE) / bprMAE) * 100.0
	}

	model.ValMAESec = round2(gbdtMAE)
	model.ResidualStdSec = round2(resStd)
	model.LastMetrics = &MLModelMetricsReport{
		ModelVersion:          model.ModelVersion,
		FeatureCount:          len(DelayMLFeatureNames),
		TreeCount:             len(model.Trees),
		TrainingPhase:         trainingPhase,
		RealObservationsCount: numReal,
		ValidationSamples:     len(val),
		BPROnlyMAESec:         round2(bprMAE),
		BPROnlyRMSESec:        round2(bprRMSE),
		GBDTMAESec:            round2(gbdtMAE),
		GBDTRMSESec:           round2(gbdtRMSE),
		MAEImprovementPct:     round2(maeImpPct),
		DwellFeatureEnabled:   true,
		TrainedAtUTC:          trainedAtStr,
	}
	return model, nil
}

func buildRegressionTree(x [][NumDelayFeatures]float64, y []float64, maxDepth, minLeaf int) GBDTTree {
	nodes := make([]GBDTNode, 0, 31)
	indices := make([]int, len(y))
	for i := range indices {
		indices[i] = i
	}
	var build func(idxs []int, depth int) int
	build = func(idxs []int, depth int) int {
		nodeIdx := len(nodes)
		nodes = append(nodes, GBDTNode{Left: -1, Right: -1})

		var sum float64
		for _, i := range idxs {
			sum += y[i]
		}
		meanVal := sum / float64(len(idxs))

		if depth >= maxDepth || len(idxs) < 2*minLeaf {
			nodes[nodeIdx] = GBDTNode{FeatureIdx: -1, Left: -1, Right: -1, Value: round3(meanVal)}
			return nodeIdx
		}

		var totalSq float64
		for _, i := range idxs {
			d := y[i] - meanVal
			totalSq += d * d
		}
		if totalSq <= 1e-9 {
			nodes[nodeIdx] = GBDTNode{FeatureIdx: -1, Left: -1, Right: -1, Value: round3(meanVal)}
			return nodeIdx
		}

		bestGain := 0.0
		bestFeat := -1
		bestThresh := 0.0
		var bestLeft, bestRight []int

		type pair struct {
			v float64
			y float64
		}
		pairs := make([]pair, len(idxs))
		for f := 0; f < NumDelayFeatures; f++ {
			for k, idx := range idxs {
				pairs[k] = pair{v: x[idx][f], y: y[idx]}
			}
			sort.Slice(pairs, func(i, j int) bool { return pairs[i].v < pairs[j].v })

			leftSum := 0.0
			for i := 0; i < len(pairs)-1; i++ {
				leftSum += pairs[i].y
				leftN := i + 1
				rightN := len(pairs) - leftN
				if leftN < minLeaf || rightN < minLeaf {
					continue
				}
				if pairs[i].v == pairs[i+1].v {
					continue
				}
				rightSum := sum - leftSum
				// Maximizing reduction in SSE is equivalent to maximizing leftSum^2/leftN + rightSum^2/rightN - sum^2/N
				score := (leftSum*leftSum)/float64(leftN) + (rightSum*rightSum)/float64(rightN) - (sum*sum)/float64(len(pairs))
				if score > bestGain {
					bestGain = score
					bestFeat = f
					bestThresh = 0.5 * (pairs[i].v + pairs[i+1].v)
				}
			}
		}

		if bestFeat < 0 || bestGain <= 1e-6 {
			nodes[nodeIdx] = GBDTNode{FeatureIdx: -1, Left: -1, Right: -1, Value: round3(meanVal)}
			return nodeIdx
		}

		for _, idx := range idxs {
			if x[idx][bestFeat] <= bestThresh {
				bestLeft = append(bestLeft, idx)
			} else {
				bestRight = append(bestRight, idx)
			}
		}
		if len(bestLeft) < minLeaf || len(bestRight) < minLeaf {
			nodes[nodeIdx] = GBDTNode{FeatureIdx: -1, Left: -1, Right: -1, Value: round3(meanVal)}
			return nodeIdx
		}

		leftChild := build(bestLeft, depth+1)
		rightChild := build(bestRight, depth+1)
		nodes[nodeIdx] = GBDTNode{
			FeatureIdx: bestFeat,
			Threshold:  round6(bestThresh),
			Left:       leftChild,
			Right:      rightChild,
			Value:      round3(meanVal),
		}
		return nodeIdx
	}

	build(indices, 0)
	return GBDTTree{Nodes: nodes}
}

func saveDelayMLModelAtomic(modelPath string, model *DelayMLModel) error {
	clean := filepath.Clean(modelPath)
	if err := os.MkdirAll(filepath.Dir(clean), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(model, "", "  ")
	if err != nil {
		return err
	}
	tmp := clean + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, clean)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
