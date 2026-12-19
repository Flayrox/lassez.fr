package nodes

import (
	"math"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestEncodeDecodeFloat32AndCosine(t *testing.T) {
	orig := normalizeL2([]float32{3, 4, 0, 0})
	blob := EncodeFloat32(orig)
	decoded := DecodeFloat32(blob)

	if len(decoded) != len(orig) {
		t.Fatalf("len mismatch: got %d want %d", len(decoded), len(orig))
	}
	sim := CosineSimilarity(orig, decoded)
	if math.Abs(sim-1.0) > 1e-6 {
		t.Fatalf("expected self similarity 1.0, got %f", sim)
	}

	ortho := normalizeL2([]float32{0, 0, 1, 0})
	if got := CosineSimilarity(orig, ortho); math.Abs(got) > 1e-6 {
		t.Fatalf("expected orthogonal similarity 0.0, got %f", got)
	}
}

func TestTokenSimilarityAndRankTopMemory(t *testing.T) {
	a := "Trains de nuit : la hausse des péages ferroviaires bloque la relance"
	b := "Relance des trains de nuit freinée par la hausse des péages"
	c := "Résultats du championnat national de natation à Marseille"

	simAB := TokenSimilarity(a, b)
	simAC := TokenSimilarity(a, c)
	if simAB <= 0.5 || simAC >= simAB {
		t.Fatalf("unexpected token sims: simAB=%f simAC=%f", simAB, simAC)
	}

	entries := []store.MemoryVectorEntry{
		{MemoryEntry: store.MemoryEntry{ID: 1, Headline: c, Body: "Sport nautique"}},
		{MemoryEntry: store.MemoryEntry{ID: 2, Headline: b, Body: "SNCF Réseau et tarifs"}},
	}
	top := RankTopMemory(nil, a, entries, 1)
	if len(top) != 1 || top[0].Entry.ID != 2 {
		t.Fatalf("expected memory ID 2 first, got %+v", top)
	}
}
