package main

import (
	"testing"
	"time"
)

func TestAssistantCache_ExactAndSimHash(t *testing.T) {
	c := NewAssistantCache(3*time.Minute, 16)
	now := time.Date(2026, 12, 16, 11, 10, 0, 0, time.UTC)

	replyDelays := map[string]any{
		"answer_es":          "No hay retrasos activos en este momento.",
		"recommended_action": "",
	}
	c.Store(now, "¿Hay retrasos activos ahora?", "", "", "epoch-1", replyDelays)

	// 1. Exact hit ignoring case/accents/punctuation.
	res := c.Lookup(now.Add(20*time.Second), "hay retrasos activos ahora", "", "", "epoch-1")
	if !res.Hit || res.Mode != "exact" {
		t.Fatalf("expected exact cache hit, got %+v", res)
	}

	// 2. SimHash proximity hit for near-duplicate phrasing.
	resSim := c.Lookup(now.Add(30*time.Second), "¿Hay retrasos activos en este momento?", "", "", "epoch-1")
	if !resSim.Hit || resSim.Mode != "simhash" {
		t.Fatalf("expected simhash hit, got %+v", resSim)
	}

	// 3. Alert epoch change invalidates cached response.
	resEpoch := c.Lookup(now.Add(30*time.Second), "hay retrasos activos ahora", "", "", "epoch-2")
	if resEpoch.Hit {
		t.Fatalf("expected miss on alert epoch change, got %+v", resEpoch)
	}

	// 4. TTL expiry invalidates cached response.
	resTTL := c.Lookup(now.Add(4*time.Minute), "hay retrasos activos ahora", "", "", "epoch-1")
	if resTTL.Hit {
		t.Fatalf("expected miss after TTL expiry, got %+v", resTTL)
	}
}

func TestAssistantCache_EntityGuardPreventsCrossLineOrDestCollisions(t *testing.T) {
	c := NewAssistantCache(3*time.Minute, 16)
	now := time.Date(2026, 12, 16, 11, 10, 0, 0, time.UTC)

	c.Store(now, "¿cuanto tiempo tardo desde Plaza Castilla a Atocha en el 27?", "27", "", "epoch-1", map[string]any{
		"answer_es":          "El trayecto en el 27 tarda unos 34 minutos.",
		"recommended_action": "",
	})

	// Near-duplicate phrasing with same line and origin/dest -> simhash hit.
	okSim := c.Lookup(now.Add(10*time.Second), "cuanto tiempo tarda el 27 de plaza de castilla hasta atocha", "27", "", "epoch-1")
	if !okSim.Hit {
		t.Fatalf("expected simhash hit for same line/origin/dest, got %+v", okSim)
	}

	// Different line -> MUST miss.
	diffLine := c.Lookup(now.Add(10*time.Second), "cuanto tiempo tarda el 147 de plaza de castilla hasta atocha", "147", "", "epoch-1")
	if diffLine.Hit {
		t.Fatalf("expected miss for different line 147, got %+v", diffLine)
	}

	// Different destination -> MUST miss.
	diffDest := c.Lookup(now.Add(10*time.Second), "cuanto tiempo tarda el 27 de plaza de castilla hasta cibeles", "27", "", "epoch-1")
	if diffDest.Hit {
		t.Fatalf("expected miss for different destination cibeles, got %+v", diffDest)
	}
}
