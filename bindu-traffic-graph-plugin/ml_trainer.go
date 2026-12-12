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
	X [17]float64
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

	var allSamples []mlSample
	mode := "real"
	if numReal < MinRealObsForPureReal {
		mode = "bootstrap-prior-v1"
		allSamples = generateBootstrapSamples(BootstrapSampleCount, 42)
		// Upweight real observations slightly so early real data already steers the trees
		for _, s := range realSamples {
			allSamples = append(allSamples, s, s)
		}
	} else {
		mode = fmt.Sprintf("real-obs-%d", numReal)
		allSamples = realSamples
		if len(allSamples) > 12000 {
			allSamples = allSamples[len(allSamples)-12000:]
		}
	}

	model, err := trainGBDTModel(allSamples, numReal, mode, now)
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
		res := float64(rec.ResidualSec)
		if res < -600 {
			res = -600
		}
		if res > 1800 {
			res = 1800
		}
		out = append(out, mlSample{
			X: rec.Features.Vector(),
			Y: res,
		})
	}
	return out, sc.Err()
}

func generateBootstrapSamples(n int, seed int64) []mlSample {
	rng := rand.New(rand.NewSource(seed))
	out := make([]mlSample, 0, n)

	for i := 0; i < n; i++ {
		routeT0 := 600.0 + rng.Float64()*1800.0
		meanCarga := clamp01(0.15 + rng.Float64()*0.80)
		p90Carga := clamp01(meanCarga + rng.Float64()*0.25)
		maxCarga := clamp01(p90Carga + rng.Float64()*0.18)
		ringCarga := clamp01(meanCarga*(0.65+0.55*rng.Float64()) + rng.NormFloat64()*0.06)
		deltaCarga := math.Max(-0.3, math.Min(0.4, rng.NormFloat64()*0.08))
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

		bprDelay := routeT0 * 0.35 * math.Pow(meanCarga, 2.2) * (1.0 - 0.55*busLane)
		if informoInc > 0.05 {
			bprDelay += 110.0 * informoInc
		}

		peakFactor := 1.0 + 0.25*math.Max(0, math.Sin(2.0*math.Pi*(hour-7.0)/12.0))
		if isWeekend > 0 {
			peakFactor *= 0.85
		}

		residual := 0.0
		if hasAlert > 0 {
			activeMult := 0.25
			if alertActive > 0 {
				activeMult = 1.0
			}
			spillover := 1.0 + 0.55*ringCarga + 0.35*math.Max(0, deltaCarga)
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
		if deltaCarga > 0.08 {
			residual += 260.0 * (deltaCarga - 0.08)
		}
		if ringCarga > 0.72 {
			residual += 180.0 * (ringCarga - 0.72)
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
		}
		out = append(out, mlSample{X: feat.Vector(), Y: residual})
	}
	return out
}

func trainGBDTModel(samples []mlSample, numReal int, mode string, now time.Time) (*DelayMLModel, error) {
	if len(samples) < 20 {
		return nil, fmt.Errorf("need at least 20 samples to train, got %d", len(samples))
	}
	rng := rand.New(rand.NewSource(42))
	perm := rng.Perm(len(samples))
	split := int(float64(len(samples)) * 0.8)
	if split < 10 {
		split = len(samples) - 1
	}

	train := make([]mlSample, split)
	for i := 0; i < split; i++ {
		train[i] = samples[perm[i]]
	}
	val := make([]mlSample, len(samples)-split)
	for i := split; i < len(samples); i++ {
		val[i-split] = samples[perm[i]]
	}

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
		subX := make([][17]float64, subN)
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

	model := &DelayMLModel{
		ModelVersion:   fmt.Sprintf("gbdt-madrid-v1-%s", mode),
		TrainedAt:      now.UTC().Format(time.RFC3339),
		NumSamples:     len(samples),
		NumRealSamples: numReal,
		FeatureNames:   append([]string(nil), DelayMLFeatureNames...),
		BaseScore:      round2(baseScore),
		LearningRate:   DefaultTrainLR,
		Trees:          trees,
	}

	// Compute validation MAE & residual std
	var sumAbsErr, sumSqErr float64
	for _, s := range val {
		p := model.BaseScore
		for _, t := range model.Trees {
			p += model.LearningRate * model.evalTree(t, s.X)
		}
		err := s.Y - p
		sumAbsErr += math.Abs(err)
		sumSqErr += err * err
	}
	valMAE := sumAbsErr / float64(len(val))
	resStd := math.Sqrt(sumSqErr / float64(len(val)))
	if resStd < 45.0 {
		resStd = 45.0
	}
	model.ValMAESec = round2(valMAE)
	model.ResidualStdSec = round2(resStd)
	return model, nil
}

func buildRegressionTree(x [][17]float64, y []float64, maxDepth, minLeaf int) GBDTTree {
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
		for f := 0; f < 17; f++ {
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
