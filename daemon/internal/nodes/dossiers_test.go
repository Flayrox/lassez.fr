package nodes

import (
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

	gotUnrelated := []string{
		"Fermeture définitive du BHV : la déléguée CGT demande des comptes",
		"Crise de l'eau à Mayotte : reprise des travaux",
		"Lycéen éborgné par un tir de LBD à Tours",
		"À Gaza, l'armée israélienne tue 11 personnes",
	}
	for _, txt := range gotUnrelated {
		if out := loadMatchingDossiers(txt, dir); out != "" {
			t.Fatalf("expected 0 tokens / empty dossier for %q, got len=%d", txt, len(out))
		}
	}
}
