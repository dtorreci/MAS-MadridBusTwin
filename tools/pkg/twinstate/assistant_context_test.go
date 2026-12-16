package twinstate

import (
	"testing"
	"time"
)

func TestBuildAssistantContext_Line27OriginDest(t *testing.T) {
	store := NewArtifactStore(t.TempDir())
	cat := &GTFSCatalog{
		Routes: []RouteInfo{
			{
				LineID:        "A",
				LineLabel:     "A",
				RouteLongName: "Moncloa - Campus Somosaguas",
				StopsCount:    20,
			},
			{
				LineID:        "027",
				LineLabel:     "27",
				RouteLongName: "Glorieta de Embajadores - Plaza de Castilla",
				StopsCount:    53,
			},
		},
		Stops: []StopInfo{
			{StopID: "5602", StopName: "Plaza Castilla", Lines: []string{"27"}},
			{StopID: "73", StopName: "Cibeles", Lines: []string{"27"}},
			{StopID: "81", StopName: "Prado - Atocha", Lines: []string{"27"}},
			{StopID: "86", StopName: "Embajadores", Lines: []string{"27"}},
		},
		Trips: []TripInfo{
			{
				TripID:      "FE0270011",
				LineID:      "027",
				LineLabel:   "27",
				DirectionID: 1,
				Headsign:    "Embajadores",
				StopTimes: []StopTimeInfo{
					{StopID: "5602", ArrivalSec: 36000, DepartureSec: 36000, ShapeDistTraveled: 0},
					{StopID: "73", ArrivalSec: 37200, DepartureSec: 37200, ShapeDistTraveled: 5366},
					{StopID: "81", ArrivalSec: 38047, DepartureSec: 38047, ShapeDistTraveled: 6572},
					{StopID: "86", ArrivalSec: 38400, DepartureSec: 38400, ShapeDistTraveled: 7664},
				},
			},
		},
	}
	store.installGTFSCatalog(cat, time.Now())

	now := time.Date(2026, 12, 16, 9, 55, 0, 0, time.Local)
	lineID, ctx := store.BuildAssistantContext(now, "¿cuanto tiempo tardare en el 27 desde Plaza de Castilla hasta Atocha?", "", "")
	if lineID != "27" {
		t.Fatalf("expected resolved lineID=27, got %q", lineID)
	}
	if ctx == "" {
		t.Fatal("expected non-empty context")
	}
	for _, want := range []string{"Línea 27", "Plaza Castilla (parada 5602)", "Prado - Atocha (parada 81)", "~34 min", "6.6 km"} {
		if !containsStr(ctx, want) {
			t.Fatalf("expected %q in context %q", want, ctx)
		}
	}

	offLine, offCtx := store.BuildAssistantContext(now, "comprame un vestido en el zara", "", "")
	if offLine != "" || offCtx != "" {
		t.Fatalf("expected empty context for off-topic query, got line=%q ctx=%q", offLine, offCtx)
	}
}

func TestBuildAssistantContext_DirectRouteWithoutLine(t *testing.T) {
	store := NewArtifactStore(t.TempDir())
	cat := &GTFSCatalog{
		Routes: []RouteInfo{
			{
				LineID:        "A",
				LineLabel:     "A",
				RouteLongName: "Moncloa - Campus Somosaguas",
				StopsCount:    20,
			},
			{
				LineID:        "027",
				LineLabel:     "27",
				RouteLongName: "Glorieta de Embajadores - Plaza de Castilla",
				StopsCount:    53,
			},
		},
		Stops: []StopInfo{
			{StopID: "28", StopName: "Juzgados Plaza Castilla", Lines: []string{"27", "147"}},
			{StopID: "38", StopName: "Castellana - Rafael Salgado", Lines: []string{"27", "147"}},
			{StopID: "41", StopName: "Lima - Santiago Bernabéu", Lines: []string{"27", "147"}},
		},
		Trips: []TripInfo{
			{
				TripID:      "FE0270012",
				LineID:      "027",
				LineLabel:   "27",
				DirectionID: 1,
				Headsign:    "Embajadores",
				StopTimes: []StopTimeInfo{
					{StopID: "28", ArrivalSec: 36000, DepartureSec: 36000, ShapeDistTraveled: 0},
					{StopID: "38", ArrivalSec: 36240, DepartureSec: 36240, ShapeDistTraveled: 1150},
					{StopID: "41", ArrivalSec: 36360, DepartureSec: 36360, ShapeDistTraveled: 1500},
				},
			},
		},
	}
	store.installGTFSCatalog(cat, time.Now())

	now := time.Date(2026, 12, 16, 9, 55, 0, 0, time.Local)
	lineID, ctx := store.BuildAssistantContext(now, "Como puedo ir bus desde plaza de castilla a un mercadona cerca de la plaza lima", "", "")
	if lineID != "27" {
		t.Fatalf("expected resolved lineID=27, got %q (ctx=%q)", lineID, ctx)
	}
	for _, want := range []string{"Línea directa recomendada 27", "Juzgados Plaza Castilla (parada 28)", "Lima - Santiago Bernabéu (parada 41)", "~6 min"} {
		if !containsStr(ctx, want) {
			t.Fatalf("expected %q in context %q", want, ctx)
		}
	}

	if !IsUnsupportedPOIQuery("Como puedo ir bus desde plaza de castilla a un mercadona cerca de la plaza lima") {
		t.Fatal("expected IsUnsupportedPOIQuery=true for mercadona query")
	}
	if IsUnsupportedPOIQuery("Como puedo ir en bus desde plaza de castilla hasta plaza lima") {
		t.Fatal("expected IsUnsupportedPOIQuery=false for pure bus stop/zone query")
	}
}

func containsStr(haystack, needle string) bool {
	return len(needle) == 0 || (len(haystack) >= len(needle) && indexStr(haystack, needle) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
