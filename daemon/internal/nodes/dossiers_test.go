package nodes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMatchingDossiersCubaOnly(t *testing.T) {
	dir := filepath.Join("..", "..", "config", "dossiers")

	gotCuba := loadMatchingDossiers("Trump bombarde La Havane : 8e agression militaire contre Cuba", dir)
	if !strings.Contains(gotCuba, "FICHES DE FOND") || !strings.Contains(gotCuba, "14380") || !strings.Contains(gotCuba, "BioCubaFarma") {
		t.Fatalf("expected Cuba dossier to match Cuba headline, got len=%d", len(gotCuba))
	}

	gotBHV := loadMatchingDossiers("Fermeture définitive du BHV : la déléguée CGT demande des comptes", dir)
	if gotBHV != "" {
		t.Fatalf("expected 0 tokens / empty dossier for BHV, got len=%d", len(gotBHV))
	}
}

func TestAllDossiersValidAndTargeted(t *testing.T) {
	dir := filepath.Join("..", "..", "config", "dossiers")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) < 7 {
		t.Fatalf("expected at least 7 dossiers, got %d", len(entries))
	}
	for _, ent := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, ent.Name()))
		if err != nil {
			t.Fatalf("ReadFile %s: %v", ent.Name(), err)
		}
		dos := parseDossierMarkdown(ent.Name(), string(raw))
		if len(dos.keywords) == 0 || dos.body == "" {
			t.Fatalf("invalid dossier %s: keywords=%d body=%d", ent.Name(), len(dos.keywords), len(dos.body))
		}
		if strings.ContainsRune(dos.body, '—') {
			t.Fatalf("dossier %s contains forbidden em-dash", ent.Name())
		}
		if strings.Contains(strings.ToLower(dos.body), "austérité") {
			t.Fatalf("dossier %s contains banned word austérité", ent.Name())
		}
	}

	cases := []struct {
		headline string
		expect   string
	}{
		{"À Gaza, l'armée israélienne tue 11 personnes dont un enfant de 12 ans", "Palestine"},
		{"Escalade autour de Téhéran et du détroit d'Ormuz", "Iran"},
		{"Un an après l'enlèvement de Maduro à Caracas au Venezuela", "Amérique latine"},
		{"David Lisnard propose de supprimer l'AME sur CNews", "Extrême droite"},
		{"Lycéen éborgné par un tir de LBD à Tours", "Répression policière"},
		{"L'Angola condamne les bombardements américains", "Afrique, Françafrique"},
	}
	for _, tc := range cases {
		got := loadMatchingDossiers(tc.headline, dir)
		if !strings.Contains(got, tc.expect) {
			t.Fatalf("headline %q should match %q, got len=%d", tc.headline, tc.expect, len(got))
		}
	}

	// Le dossier Iran et le dossier Palestine ne doivent pas fuiter sur un sujet purement français.
	if got := loadMatchingDossiers("Budget 2027 : bataille sur les retraites et les salaires", dir); got != "" {
		t.Fatalf("expected no dossier for pure French budget headline, got %q", truncateRunes(got, 120))
	}
}
