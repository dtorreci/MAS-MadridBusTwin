package main

import (
	"testing"
	"time"
)

func TestAICircuitBreakerLifecycle(t *testing.T) {
	cb := NewAICircuitBreaker(2, 3*time.Minute, 2)
	t0 := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)

	// Concurrency cap: 2 allowed, 3rd rejected as busy.
	r1, _ := cb.Acquire(t0)
	r2, _ := cb.Acquire(t0)
	r3, retryBusy := cb.Acquire(t0)
	if r1 != AcquireAllowed || r2 != AcquireAllowed {
		t.Fatalf("expected first 2 acquires allowed, got %v, %v", r1, r2)
	}
	if r3 != AcquireRejectedBusy || retryBusy <= 0 {
		t.Fatalf("expected 3rd acquire busy, got %v (retry=%d)", r3, retryBusy)
	}

	// Two consecutive failures trip the circuit open.
	cb.RecordFailure(t0.Add(10*time.Second), false, "timeout")
	if snap := cb.Snapshot(t0.Add(10 * time.Second)); snap["state"] != string(CircuitClosed) {
		t.Fatalf("expected closed after 1 failure, got %v", snap["state"])
	}
	cb.RecordFailure(t0.Add(20*time.Second), false, "timeout")
	if snap := cb.Snapshot(t0.Add(20 * time.Second)); snap["state"] != string(CircuitOpen) {
		t.Fatalf("expected open after 2 failures, got %v", snap["state"])
	}

	// While open, requests are rejected with remaining retry seconds.
	rOpen, rem := cb.Acquire(t0.Add(30 * time.Second))
	if rOpen != AcquireRejectedOpen || rem <= 0 {
		t.Fatalf("expected open rejection, got %v (rem=%d)", rOpen, rem)
	}

	// After openDuration, one probe is allowed (half-open); concurrent ones are rejected.
	tProbe := t0.Add(20*time.Second + 3*time.Minute + time.Second)
	rProbe, _ := cb.Acquire(tProbe)
	rConcurrent, _ := cb.Acquire(tProbe)
	if rProbe != AcquireAllowedProbe {
		t.Fatalf("expected probe allowed, got %v", rProbe)
	}
	if rConcurrent != AcquireRejectedOpen {
		t.Fatalf("expected concurrent request rejected during probe, got %v", rConcurrent)
	}

	// Probe failure re-opens immediately.
	cb.RecordFailure(tProbe.Add(5*time.Second), true, "still down")
	if snap := cb.Snapshot(tProbe.Add(5 * time.Second)); snap["state"] != string(CircuitOpen) {
		t.Fatalf("expected re-open after probe failure, got %v", snap["state"])
	}

	// Next probe succeeds -> circuit closes.
	tRecover := tProbe.Add(5*time.Second + 3*time.Minute + time.Second)
	rProbe2, _ := cb.Acquire(tRecover)
	if rProbe2 != AcquireAllowedProbe {
		t.Fatalf("expected 2nd probe allowed, got %v", rProbe2)
	}
	cb.RecordSuccess(true)
	snap := cb.Snapshot(tRecover.Add(time.Second))
	if snap["state"] != string(CircuitClosed) || snap["consecutive_failures"] != 0 {
		t.Fatalf("expected closed & reset after probe success, got %+v", snap)
	}
}
