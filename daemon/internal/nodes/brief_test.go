package nodes

import (
	"strings"
	"testing"
)

func TestParseFactualBriefAndFormat(t *testing.T) {
	raw := "```json\n" + `{
		"fait_principal": "Deux suspects mis en examen visant le siège de LFI.",
		"profil_ideologique_auteurs": "Extrême droite / ultradroite non nommée par le ministère qui parle de « nihilisme violent » et de « jeunes hommes ».",
		"reponses_officielles": "Le parquet antiterroriste affirme que LFI n'était pas spécifiquement visée ; le ministre n'avait pas prévenu les élus.",
		"precedents_directs": [],
		"citations_exactes": ["« C'est stupéfiant » (Éric Coquerel, LCI)"],
		"source_principale": "RFI",
		"matiere_suffisante": true
	}` + "\n```"

	b, err := parseFactualBrief(raw)
	if err != nil {
		t.Fatalf("parseFactualBrief error: %v", err)
	}
	if !b.MatiereSuffisante || b.SourcePrincipale != "RFI" || len(b.PrecedentsDirects) != 0 || !strings.Contains(b.ProfilIdeologiqueAuteurs, "Extrême droite") {
		t.Fatalf("unexpected brief: %+v", b)
	}

	out := FormatFactualBrief(b)
	if !strings.Contains(out, "=== DOSSIER FACTUEL VÉRIFIÉ ===") {
		t.Fatalf("missing header: %s", out)
	}
	if !strings.Contains(out, "Profil idéologique / qualification des auteurs : Extrême droite") {
		t.Fatalf("missing ideological profile line: %s", out)
	}
	if !strings.Contains(out, "Source principale unique à créditer (max 1 dans tout le post) : RFI") {
		t.Fatalf("missing single source line: %s", out)
	}
	if strings.Contains(out, "Précédents directs") {
		t.Fatalf("empty precedents section should be omitted: %s", out)
	}
}
