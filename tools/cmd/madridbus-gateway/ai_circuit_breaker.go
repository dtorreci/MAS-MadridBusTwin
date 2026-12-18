package main

import (
	"log"
	"sync"
	"time"
)

// CircuitState represents the state of the Ollama/Bindu AI circuit breaker.
type CircuitState string

const (
	CircuitClosed   CircuitState = "closed"
	CircuitOpen     CircuitState = "open"
	CircuitHalfOpen CircuitState = "half_open"
)

// AcquireResult indicates why an AI query was allowed or rejected.
type AcquireResult int

const (
	AcquireAllowed AcquireResult = iota
	AcquireAllowedProbe
	AcquireRejectedOpen
	AcquireRejectedBusy
)

const (
	defaultCBFailureThreshold = 2
	defaultCBOpenDuration     = 3 * time.Minute
	defaultCBMaxInFlight      = 2
)

// AICircuitBreaker protects Ollama/Bindu semantic reactors from saturation by
// capping concurrent live queries and opening temporarily after consecutive failures.
type AICircuitBreaker struct {
	mu               sync.Mutex
	failureThreshold int
	openDuration     time.Duration
	maxInFlight      int

	state               CircuitState
	consecutiveFailures int
	inFlight            int
	probeInFlight       bool
	openUntil           time.Time
	lastFailureAt       time.Time
	lastFailureReason   string
	tripsTotal          int
}

// NewAICircuitBreaker creates a circuit breaker with the given thresholds.
func NewAICircuitBreaker(failureThreshold int, openDuration time.Duration, maxInFlight int) *AICircuitBreaker {
	if failureThreshold <= 0 {
		failureThreshold = defaultCBFailureThreshold
	}
	if openDuration <= 0 {
		openDuration = defaultCBOpenDuration
	}
	if maxInFlight <= 0 {
		maxInFlight = defaultCBMaxInFlight
	}
	return &AICircuitBreaker{
		failureThreshold: failureThreshold,
		openDuration:     openDuration,
		maxInFlight:      maxInFlight,
		state:            CircuitClosed,
	}
}

func (g *GatewayServer) aiCircuitBreaker() *AICircuitBreaker {
	g.cbOnce.Do(func() {
		g.aiBreaker = NewAICircuitBreaker(defaultCBFailureThreshold, defaultCBOpenDuration, defaultCBMaxInFlight)
	})
	return g.aiBreaker
}

// Acquire checks whether a live AI query may proceed at time now.
// Returns the decision and, when rejected due to an open circuit, the seconds until retry.
func (cb *AICircuitBreaker) Acquire(now time.Time) (AcquireResult, int) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitOpen:
		if now.Before(cb.openUntil) {
			rem := int(cb.openUntil.Sub(now).Seconds()) + 1
			if rem < 1 {
				rem = 1
			}
			return AcquireRejectedOpen, rem
		}
		cb.state = CircuitHalfOpen
		cb.probeInFlight = true
		cb.inFlight++
		log.Printf("[AI-CB] circuit HALF-OPEN: allowing single probe")
		return AcquireAllowedProbe, 0

	case CircuitHalfOpen:
		if cb.probeInFlight || cb.inFlight >= 1 {
			return AcquireRejectedOpen, 5
		}
		cb.probeInFlight = true
		cb.inFlight++
		return AcquireAllowedProbe, 0

	default: // CircuitClosed
		if cb.inFlight >= cb.maxInFlight {
			return AcquireRejectedBusy, 5
		}
		cb.inFlight++
		return AcquireAllowed, 0
	}
}

// RecordSuccess marks a live AI query as succeeded, closing the circuit if it was half-open.
func (cb *AICircuitBreaker) RecordSuccess(isProbe bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.inFlight > 0 {
		cb.inFlight--
	}
	if isProbe {
		cb.probeInFlight = false
	}
	prev := cb.state
	cb.consecutiveFailures = 0
	cb.state = CircuitClosed
	cb.openUntil = time.Time{}
	if prev != CircuitClosed {
		log.Printf("[AI-CB] circuit CLOSED (recovered)")
	}
}

// RecordFailure marks a live AI query as failed, opening the circuit when thresholds are met.
func (cb *AICircuitBreaker) RecordFailure(now time.Time, isProbe bool, reason string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.inFlight > 0 {
		cb.inFlight--
	}
	if isProbe {
		cb.probeInFlight = false
	}
	cb.consecutiveFailures++
	cb.lastFailureAt = now
	cb.lastFailureReason = reason

	if cb.state == CircuitHalfOpen || cb.consecutiveFailures >= cb.failureThreshold {
		cb.state = CircuitOpen
		cb.openUntil = now.Add(cb.openDuration)
		cb.tripsTotal++
		log.Printf("[AI-CB] circuit OPEN for %s (failures=%d trips=%d reason=%q)",
			cb.openDuration, cb.consecutiveFailures, cb.tripsTotal, reason)
	}
}

// Snapshot returns a JSON-serializable view of the circuit breaker state.
func (cb *AICircuitBreaker) Snapshot(now time.Time) map[string]any {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	retryAfter := 0
	if cb.state == CircuitOpen && now.Before(cb.openUntil) {
		retryAfter = int(cb.openUntil.Sub(now).Seconds()) + 1
	}
	out := map[string]any{
		"state":                string(cb.state),
		"consecutive_failures": cb.consecutiveFailures,
		"failure_threshold":    cb.failureThreshold,
		"in_flight":            cb.inFlight,
		"max_in_flight":        cb.maxInFlight,
		"trips_total":          cb.tripsTotal,
		"retry_after_seconds":  retryAfter,
	}
	if !cb.openUntil.IsZero() && cb.state == CircuitOpen {
		out["open_until"] = cb.openUntil.UTC().Format(time.RFC3339)
	}
	if cb.lastFailureReason != "" {
		out["last_failure_reason"] = cb.lastFailureReason
	}
	return out
}
