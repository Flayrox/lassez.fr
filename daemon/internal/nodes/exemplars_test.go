package nodes

import (
	"strings"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestRankTopPositiveExamplesAndFormat(t *testing.T) {
	q := normalizeL2([]float32{1, 0, 0, 0})
	list := []store.PositiveExample{
		{
			ID:        1,
			Taxonomy:  "FLASH",
			Headline:  "Météo Bretagne",
			Body:      "Pluie sur Rennes.",
			Embedding: EncodeFloat32(normalizeL2([]float32{0.1, 0.99, 0, 0})),
		},
		{
			ID:        2,
			Taxonomy:  "FLASH",
			Headline:  "Budget : les fonctionnaires votent CGT",
			Body:      "Salaires bloqués et colère dans les urnes.",
			Embedding: EncodeFloat32(normalizeL2([]float32{0.95, 0.31, 0, 0})),
		},
		{
			ID:        3,
			Taxonomy:  "FLASH",
			Headline:  "Eurodéputée LR poursuivie",
			Body:      "Tweet homophobe contre la Marche des fiertés.",
			Embedding: EncodeFloat32(normalizeL2([]float32{0.6, 0.8, 0, 0})),
		},
	}

	got := RankTopPositiveExamples(q, "fonctionnaires salaires CGT", list, 2)
	if len(got) != 2 {
		t.Fatalf("expected 2 exemplars, got %d", len(got))
	}
	if got[0].ID != 2 {
		t.Fatalf("expected ID=2 first, got ID=%d", got[0].ID)
	}
	if got[1].ID != 3 {
		t.Fatalf("expected ID=3 second, got ID=%d", got[1].ID)
	}

	// Tie-break by ID desc when no embeddings and zero lexical overlap
	tie := []store.PositiveExample{
		{ID: 10, Taxonomy: "FLASH", Headline: "A", Body: "Alpha"},
		{ID: 20, Taxonomy: "FLASH", Headline: "B", Body: "Beta"},
	}
	tieGot := RankTopPositiveExamples(nil, "unrelated words", tie, 1)
	if len(tieGot) != 1 || tieGot[0].ID != 20 {
		t.Fatalf("expected newer ID=20 on tie, got %+v", tieGot)
	}

	if empty := FormatPositiveExamplesBlock(nil); empty != "" {
		t.Fatalf("expected empty string, got %q", empty)
	}
	block := FormatPositiveExamplesBlock(got)
	for _, want := range []string{"POSTS VALIDÉS « ⭐ MODÈLE »", "--- MODÈLE 1 ---", "Budget : les fonctionnaires votent CGT", "--- MODÈLE 2 ---"} {
		if !strings.Contains(block, want) {
			t.Fatalf("missing %q in block:\n%s", want, block)
		}
	}
}
