package nodes

import (
	"strings"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestRankTopCorrectionsDenseAndLexical(t *testing.T) {
	q := normalizeL2([]float32{1, 0, 0, 0})
	list := []store.EditorialCorrection{
		{
			ID:             1,
			BeforeHeadline: "Mélenchon met la pression sur Nuñez",
			AfterHeadline:  "Projet d'attentat contre LFI : un mois de silence de l'État",
			Reason:         "Ne jamais reprendre un titre qui diabolise LFI",
			Embedding:      EncodeFloat32(normalizeL2([]float32{0.92, 0.39, 0, 0})),
		},
		{
			ID:             2,
			BeforeHeadline: "Grève SNCF en retard",
			AfterHeadline:  "SNCF : les cheminots mobilisés",
			Embedding:      EncodeFloat32(normalizeL2([]float32{0.1, 0.99, 0, 0})),
		},
		// 0.83 : sous le seuil 0.84, ne doit pas remonter (bruit type vieille
		// correction générale sur un sujet sans rapport).
		{
			ID:             3,
			BeforeHeadline: "Attaque contre la LDH",
			Reason:         "Angle dénonciateur",
			Embedding:      EncodeFloat32(normalizeL2([]float32{0.83, 0.5578, 0, 0})),
		},
	}

	got := RankTopCorrections(q, "", list, 2)
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("expected only dense match ID=1, got %+v", got)
	}

	// Lexical fallback when embeddings are absent
	lexList := []store.EditorialCorrection{
		{ID: 10, BeforeHeadline: "Projet d'attentat contre LFI : Mélenchon met la pression", AfterHeadline: "Projet d'attentat contre LFI : silence de l'État", Reason: "anti-diabolisation LFI"},
		{ID: 11, BeforeHeadline: "Météo en Bretagne", AfterHeadline: "Pluie à Rennes"},
	}
	lexGot := RankTopCorrections(nil, "Projet d'attentat visant LFI et réaction de Mélenchon", lexList, 2)
	if len(lexGot) != 1 || lexGot[0].ID != 10 {
		t.Fatalf("expected lexical match ID=10, got %+v", lexGot)
	}

	block := FormatCorrectionsBlock(got)
	for _, want := range []string{"CORRECTIONS PASSÉES DE LA RÉDACTION", "Mélenchon met la pression", "Projet d'attentat contre LFI", "diabolise LFI"} {
		if !strings.Contains(block, want) {
			t.Fatalf("missing %q in formatted block: %s", want, block)
		}
	}

	reasonOnly := FormatCorrectionsBlock([]store.EditorialCorrection{
		{ID: 11, BeforeHeadline: "PRÉSIDENTIELLE 2027", Reason: "Jamais commencer par Selon l'Élysée."},
	})
	if !strings.Contains(reasonOnly, "Sur « PRÉSIDENTIELLE 2027 » : Jamais commencer par Selon l'Élysée.") {
		t.Fatalf("reason-only correction dropped: %q", reasonOnly)
	}

	// Retour avec titre inchangé (pas de nouveau titre) : pas de faux « Avant -> Après ».
	sameHeadline := FormatCorrectionsBlock([]store.EditorialCorrection{
		{ID: 13, BeforeHeadline: "PANTIN : DEUX BÉBÉS DÉFENESTRÉS", AfterHeadline: "PANTIN : DEUX BÉBÉS DÉFENESTRÉS", Reason: "Parle des chiffres récents des féminicides."},
	})
	if strings.Contains(sameHeadline, "Avant") {
		t.Fatalf("unchanged headline must not print Avant/Après: %q", sameHeadline)
	}
	if !strings.Contains(sameHeadline, "Sur « PANTIN : DEUX BÉBÉS DÉFENESTRÉS » : Parle des chiffres récents des féminicides.") {
		t.Fatalf("unchanged-headline reason dropped: %q", sameHeadline)
	}
}

func TestIsVisualFeedbackCorrection(t *testing.T) {
	visual := store.EditorialCorrection{
		BeforeHeadline: "CUBA : TRUMP MENACE L'ÎLE", AfterHeadline: "CUBA : TRUMP MENACE L'ÎLE",
		BeforeBody: "corps", AfterBody: "corps",
		Reason: "Image un peu bof, il faut une image de Cuba.",
	}
	if !isVisualFeedbackCorrection(visual) {
		t.Fatalf("expected visual-only image feedback to be detected")
	}
	editorial := store.EditorialCorrection{
		BeforeHeadline: "CUBA : TRUMP MENACE L'ÎLE", AfterHeadline: "CUBA : TRUMP MENACE L'ÎLE",
		Reason: "Parle des chiffres récents des féminicides.",
	}
	if isVisualFeedbackCorrection(editorial) {
		t.Fatalf("writing feedback must not be treated as visual-only")
	}
	newTitle := store.EditorialCorrection{
		BeforeHeadline: "Ancien titre", AfterHeadline: "Nouveau titre",
		Reason: "Image bof",
	}
	if isVisualFeedbackCorrection(newTitle) {
		t.Fatalf("feedback with a new headline must not be treated as visual-only")
	}
}
