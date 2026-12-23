package nodes

import (
	"strings"
	"testing"
)

func TestStripMarkdownFences(t *testing.T) {
	in := "```json\n{\"headline\":\"ok\",\"body\":\"test\"}\n```"
	want := `{"headline":"ok","body":"test"}`
	if got := stripMarkdownFences(in); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSanitizeAITics(t *testing.T) {
	in := "🚨 ALERTE — Le ministre se tait – aucune explication — face aux faits."
	got := sanitizeAITics(in)
	if strings.ContainsRune(got, '—') || strings.ContainsRune(got, '–') {
		t.Fatalf("long dash still present: %q", got)
	}
	want := "🚨 ALERTE, Le ministre se tait, aucune explication, face aux faits."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	multiline := "🔴 ALERTE INFO !\n\nUn projet sérieux — mais un silence total — au ministère.\nDeuxième ligne intacte."
	mgot := sanitizeAITics(multiline)
	if !strings.Contains(mgot, "\n\n") || strings.ContainsRune(mgot, '—') {
		t.Fatalf("multiline corrupted or dash left: %q", mgot)
	}
}

func TestStripTrailingSelonOutlet(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"UN SANS-ABRI TUÉ PAR LA VOITURE DU GARDE DU CORPS DE MACRON, SELON RTL", "UN SANS-ABRI TUÉ PAR LA VOITURE DU GARDE DU CORPS DE MACRON"},
		{"Projet d'attentat déjoué - selon Sud Ouest", "Projet d'attentat déjoué"},
		{"Réforme des retraites | d'après Le Monde", "Réforme des retraites"},
		{"Égalité salariale : deux poids, deux mesures", "Égalité salariale : deux poids, deux mesures"},
	}
	for _, tc := range cases {
		if got := stripTrailingSelonOutlet(tc.in); got != tc.want {
			t.Fatalf("stripTrailingSelonOutlet(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestBuildEditorialUserPrompt(t *testing.T) {
	got := buildEditorialUserPrompt("EN DIRECT – Projet test, selon RTL", "FLASH", "France", "", "\n\nContenu brut", "", nil)
	if !strings.Contains(got, "Sujet : Projet test") || !strings.Contains(got, "Contenu brut") {
		t.Fatalf("missing or uncleaned subject: %q", got)
	}
	if strings.Contains(strings.ToLower(got), "en direct") || strings.Contains(strings.ToLower(got), "selon rtl") {
		t.Fatalf("live prefix or selon outlet should be stripped from subject: %q", got)
	}
	if !strings.Contains(got, "FORMAT FLASH") {
		t.Fatalf("missing format hint: %q", got)
	}
	if strings.Contains(got, "CONSIGNE FINALE (IMPÉRATIVE)") {
		t.Fatalf("bloated negative rule wall should be gone: %q", got)
	}
	if !strings.Contains(got, "Selon X") {
		t.Fatalf("anti-Selon X instruction should be present: %q", got)
	}
}

func TestNormalizeDraftLayout(t *testing.T) {
	collapsed := "🔴 ALERTE INFO ! 🇨🇺 CUBA : LES ÉTATS-UNIS DÉPLOIENT LEURS MARINES AUX ABORDS DE GUANTÁNAMO. Le Commandement Sud américain a confirmé le 22 décembre des manœuvres."
	got := normalizeDraftLayout("ALERTE", collapsed)
	want := "🔴 ALERTE INFO !\n\n🇨🇺 CUBA : LES ÉTATS-UNIS DÉPLOIENT LEURS MARINES AUX ABORDS DE GUANTÁNAMO.\n\nLe Commandement Sud américain a confirmé le 22 décembre des manœuvres."
	if got != want {
		t.Fatalf("normalizeDraftLayout collapsed:\ngot:  %q\nwant: %q", got, want)
	}

	already := "🔴 ALERTE INFO !\n\n🇨🇺 CUBA : TITRE.\n\nCorps déjà propre."
	if g := normalizeDraftLayout("ALERTE", already); g != already {
		t.Fatalf("already formatted ALERTE should be unchanged: %q", g)
	}

	flash := "🚨 🇫🇷 FLASH | Une phrase courte et directe."
	if g := normalizeDraftLayout("FLASH", flash); g != flash {
		t.Fatalf("FLASH should be unchanged: %q", g)
	}
}
