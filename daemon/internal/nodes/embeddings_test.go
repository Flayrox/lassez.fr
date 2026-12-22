package nodes

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestCleanForEmbeddingAndUpdateCentroidL2(t *testing.T) {
	dirty := "<p>Grève&nbsp;à la <b>SNCF</b> : https://example.com/art?utm_source=rss&utm_medium=feed  </p>\u200b The post Grève appeared first on Media."
	cleaned := cleanForEmbedding(dirty)
	if strings.Contains(cleaned, "<p>") || strings.Contains(cleaned, "https://") || strings.Contains(cleaned, "utm_source") || strings.Contains(cleaned, "appeared first") {
		t.Fatalf("cleanForEmbedding left noise: %q", cleaned)
	}
	if !strings.Contains(cleaned, "Grève à la SNCF") {
		t.Fatalf("cleanForEmbedding stripped content: %q", cleaned)
	}

	c0 := normalizeL2([]float32{1, 0, 0})
	c1 := UpdateCentroidL2(c0, []float32{0, 1, 0}, 1)
	normSq := float64(c1[0]*c1[0] + c1[1]*c1[1] + c1[2]*c1[2])
	if math.Abs(normSq-1.0) > 1e-5 {
		t.Fatalf("centroid not L2-normalized: norm^2=%f", normSq)
	}
	if math.Abs(float64(c1[0]-c1[1])) > 1e-5 {
		t.Fatalf("expected balanced 1:1 centroid, got %+v", c1)
	}
}

func TestComputeEmbeddingPoolTaskTypeAndRotation(t *testing.T) {
	var seenTaskType string
	var seenKeys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("x-goog-api-key")
		seenKeys = append(seenKeys, key)
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		seenTaskType, _ = payload["taskType"].(string)
		if key == "emb-1" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"message":"per minute rate limit"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"embedding":{"values":[3,4,0]}}`))
	}))
	defer srv.Close()

	prev := EmbeddingEndpointBase
	EmbeddingEndpointBase = srv.URL
	defer func() { EmbeddingEndpointBase = prev }()

	vec, err := ComputeEmbeddingPool(context.Background(), []NamedAPIKey{
		{Index: 81, Key: "emb-1"},
		{Index: 82, Key: "emb-2"},
	}, "<b>Titre test</b> https://tracking.example/x?utm_campaign=1")
	if err != nil {
		t.Fatalf("ComputeEmbeddingPool failed: %v", err)
	}
	if seenTaskType != "CLUSTERING" {
		t.Fatalf("expected taskType=CLUSTERING, got %q", seenTaskType)
	}
	if len(seenKeys) != 2 || seenKeys[0] != "emb-1" || seenKeys[1] != "emb-2" {
		t.Fatalf("expected key rotation emb-1 -> emb-2, got %v", seenKeys)
	}
	if len(vec) != 3 || math.Abs(float64(vec[0])-0.6) > 1e-5 || math.Abs(float64(vec[1])-0.8) > 1e-5 {
		t.Fatalf("unexpected normalized vector: %+v", vec)
	}
}

func TestRankTopMemoryDenseThreshold(t *testing.T) {
	query := normalizeL2([]float32{1, 0, 0, 0})
	// ~0.55 cosine similarity (politique générique sans lien direct) -> filtré
	unrelated := normalizeL2([]float32{0.55, 0.835, 0, 0})
	// ~0.85 cosine similarity (même dossier) -> conservé
	related := normalizeL2([]float32{0.85, 0.527, 0, 0})

	entries := []store.MemoryVectorEntry{
		{MemoryEntry: store.MemoryEntry{ID: 10, Headline: "Manifestations et 662 interpellations"}, Embedding: EncodeFloat32(unrelated)},
		{MemoryEntry: store.MemoryEntry{ID: 20, Headline: "Projet d'attentat précédent visant LFI"}, Embedding: EncodeFloat32(related)},
	}
	top := RankTopMemory(query, "attentat LFI", entries, 3)
	if len(top) != 1 || top[0].Entry.ID != 20 {
		t.Fatalf("expected only dense match >= 0.72 (ID 20), got %+v", top)
	}
}
