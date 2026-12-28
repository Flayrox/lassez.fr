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
		{"UN VISITEUR NON INVITÉ PROCHE DU RN, RÉVÈLE MEDIAPART", "UN VISITEUR NON INVITÉ PROCHE DU RN"},
		{"Scrutin avancé, rapporte Le Monde", "Scrutin avancé"},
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

	escaped := `🔴 ALERTE INFO !\n\n💊 SANTÉ : TITRE.\n\nCorps échappé.`
	if g := normalizeDraftLayout("ALERTE", escaped); g != "🔴 ALERTE INFO !\n\n💊 SANTÉ : TITRE.\n\nCorps échappé." {
		t.Fatalf("escaped newlines should be unescaped: %q", g)
	}

	flash := "🚨 🇫🇷 FLASH | Une phrase courte et directe."
	if g := normalizeDraftLayout("FLASH", flash); g != flash {
		t.Fatalf("FLASH should be unchanged: %q", g)
	}
}

func TestViolatesAgencyVoice(t *testing.T) {
	bad := []string{
		"🚨 🇫🇷 FLASH | Selon l'Élysée, la date est avancée.",
		"D'après Mediapart, une marche arrive dimanche.",
		"🚨 🇫🇷 FLASH | Une marche de 800 km arrive dimanche, selon Mediapart.",
		"🚨 🇫🇷 FLASH | Le scrutin est avancé, selon plusieurs médias dont Le Monde.",
		"🚨 🇫🇷 FLASH | L'annonce rapportée par Le Monde et Libération change la date.",
		"🚨 🇫🇷 FLASH | Un communiqué publié le 23 décembre et relayé par L'Humanité annonce un soutien.",
		"🚨 🇫🇷 FLASH | Mediapart révèle que l'homme venu sans invitation est proche du RN.",
		"🚨 🇫🇷 FLASH | RTL et Actu17 révèlent qu'un gendarme a été remis en liberté.",
		"🚨 🇫🇷 FLASH | Selon le HuffPost, un patron pro-Lisnard a justifié des soins à 150 €.",
		"🚨 🇫🇷 FLASH | D'après le Journal officiel, une nouvelle taxe arrive en janvier.",
		"🔴 ALERTE INFO !\n\nTITRE\n\nD'après un entretien publié dans L'Humanité, le médicament est déremboursé.",
		"La mesure frappe les malades.\n\nDe son côté, le laboratoire AstraZeneca invoque des coûts.",
		// Trous repérés dans les brouillons de prod (rounds 4 et 5) :
		"🔴 ALERTE INFO !\n\nBURKINA FASO : 30 CIVILS TUÉS\n\nD'après des sources locales citées par La Croix, au moins 30 civils ont été tués.",
		"🚨 🇫🇷 FLASH | Au moins 30 civils ont été tués, rapportent des sources locales à La Croix.",
		"🚨 🇫🇷 FLASH | 31 % des Français se disputent à Noël. D'après l'Ifop, la politique fracture les familles.",
		"🔴 ALERTE INFO !\n\nBURKINA FASO : 30 CIVILS TUÉS\n\nSelon la presse, le massacre précède le sommet de l'AES.",
		"🚨 🇫🇷 FLASH | Un entrepreneur a défendu sa réforme sur BFMTV, a-t-on appris.",
		"🚨 🇫🇷 FLASH | Le patron a reconnu les faits auprès de Mediapart.",
		"🚨 🇫🇷 FLASH | Le ministre a déclaré à l'AFP que la réforme passera en janvier.",
		"🚨 🇫🇷 FLASH | La décision a été confirmée par Le Monde.",
		"🚨 🇫🇷 FLASH | Les faits, cités par La Croix, remontent à lundi.",
	}
	for _, b := range bad {
		if r := violatesAgencyVoice(b); r == "" {
			t.Fatalf("expected agency violation for %q", b)
		}
	}
	good := []string{
		"🚨 🇫🇷 FLASH | Macron avance la présidentielle aux 11 et 25 avril pour esquiver le 1er-Mai.",
		"🚨 🇫🇷 FLASH | Une marche de 800 km de Marseille à Trappes honore Pengo Bossio Wangi.",
		// Noms communs : ne doivent pas déclencher le garde-fou.
		"🚨 🇫🇷 FLASH | Ce scandale choque le monde entier et le monde paysan, loin de l'humanité.",
		"🚨 🇫🇷 FLASH | Le député a défendu son point de vue face à la commission.",
		"🚨 🇫🇷 FLASH | « Selon moi, ils mentent », lance la députée en séance.",
	}
	for _, g := range good {
		if r := violatesAgencyVoice(g); r != "" {
			t.Fatalf("unexpected agency violation %q for clean text %q", r, g)
		}
	}
}

func TestViolatesJournalese(t *testing.T) {
	bad := []string{
		"🚨 🇫🇷 FLASH | Coup de semonce dans les services publics.",
		"Lecornu mégote sur les salaires.",
		"Une eurodéputée LR perd son bouclier face à la justice.",
		"La cour d'appel annule son non-lieu.",
		"La base lâche la ligne de son parti.",
	}
	for _, b := range bad {
		if r := violatesJournalese(b); r == "" {
			t.Fatalf("expected journalese violation for %q", b)
		}
	}
	good := []string{
		"🚨 🇫🇷 FLASH | Les fonctionnaires (profs, soignants, agents des mairies) ont voté pour leurs syndicats : la CGT reste 1re.",
		"🚨 🇫🇷 FLASH | Une eurodéputée LR est de nouveau poursuivie en justice pour un tweet homophobe.",
	}
	for _, g := range good {
		if r := violatesJournalese(g); r != "" {
			t.Fatalf("unexpected journalese violation %q for %q", r, g)
		}
	}
}

func TestViolatesLengthBudget(t *testing.T) {
	if got := violatesLengthBudget("FLASH", strings.Repeat("a", 650)); got != "" {
		t.Fatalf("650-char FLASH should pass: %q", got)
	}
	if got := violatesLengthBudget("FLASH", strings.Repeat("a", 710)); got != "" {
		t.Fatalf("710-char FLASH should pass soft cap: %q", got)
	}
	if got := violatesLengthBudget("FLASH", strings.Repeat("a", 740)); got == "" {
		t.Fatalf("740-char FLASH should be flagged")
	}
	if got := violatesLengthBudget("ALERTE", strings.Repeat("a", 820)); got != "" {
		t.Fatalf("820-char ALERTE should pass: %q", got)
	}
	if got := violatesLengthBudget("ALERTE", strings.Repeat("a", 890)); got != "" {
		t.Fatalf("890-char ALERTE should pass soft cap: %q", got)
	}
	if got := violatesLengthBudget("ALERTE", strings.Repeat("a", 930)); got == "" {
		t.Fatalf("930-char ALERTE should be flagged")
	}
	if got := violatesLengthBudget("DECRYPTAGE", strings.Repeat("a", 1500)); got != "" {
		t.Fatalf("DECRYPTAGE should be untouched: %q", got)
	}
}

func TestViolatesBoomerCliche(t *testing.T) {
	bad := []string{
		"Belle leçon de morale de la droite.",
		"Difficile d'acheter des cadeaux avec des poches vides.",
		"On les disait scotchés à leurs écrans.",
		"Les masques tombent à l'Assemblée.",
		"L'impunité a de beaux jours devant elle.",
	}
	for _, b := range bad {
		if r := violatesBoomerCliche(b); r == "" {
			t.Fatalf("expected cliche flag for %q", b)
		}
	}
	good := []string{
		"Avec une telle brochette de soutiens, le casting fait peur.",
		"Un climat marqué par la baisse du pouvoir d'achat et la paupérisation.",
	}
	for _, g := range good {
		if r := violatesBoomerCliche(g); r != "" {
			t.Fatalf("unexpected cliche flag %q for %q", r, g)
		}
	}
}

func TestShouldAcceptRewriteRejectsRemainingAgency(t *testing.T) {
	orig := draftResult{
		Headline: "TITRE",
		Body:     "🚨 🇫🇷 FLASH | Selon Le Monde, " + strings.Repeat("blabla ", 100),
	}
	stillBad := draftResult{
		Headline: "TITRE",
		Body:     "🚨 🇫🇷 FLASH | D'après L'Humanité, version plus courte mais toujours agence.",
	}
	if shouldAcceptRewrite(orig, stillBad, "ouverture Selon/D'après", "trop long", "") {
		t.Fatalf("rewrite still violating agency voice must NOT be accepted just because it is shorter")
	}
	clean := draftResult{
		Headline: "TITRE",
		Body:     "🚨 🇫🇷 FLASH | Le gouvernement gèle 10,9 milliards de crédits quatre jours après le 49.3. (L'Humanité)",
	}
	if !shouldAcceptRewrite(orig, clean, "ouverture Selon/D'après", "trop long", "") {
		t.Fatalf("clean rewrite should be accepted")
	}
}

func TestEnsureFormatPrefix(t *testing.T) {
	if got := ensureFormatPrefix("FLASH", "france", "Macron recule."); got != "🚨 🇫🇷 FLASH | Macron recule." {
		t.Fatalf("unexpected france FLASH prefix: %q", got)
	}
	if got := ensureFormatPrefix("FLASH", "international", "Trump menace Cuba."); got != "🚨 🌍 FLASH | Trump menace Cuba." {
		t.Fatalf("unexpected intl FLASH prefix: %q", got)
	}
	already := "🚨 🇫🇷🗳️ FLASH | Macron avance la date."
	if got := ensureFormatPrefix("FLASH", "france", already); got != already {
		t.Fatalf("already prefixed FLASH modified: %q", got)
	}
	alerte := "🔴 ALERTE INFO !\n\nTITRE."
	if got := ensureFormatPrefix("ALERTE", "france", alerte); got != alerte {
		t.Fatalf("ALERTE should be untouched: %q", got)
	}
}

func TestViolatesAgencyVoiceCatchesIncise(t *testing.T) {
	bad := []string{
		"🚨 🇫🇷 FLASH | À l'approche de 2027, la politique fracture les familles, rapporte Mediapart : 69 % des Français sont touchés.",
		"🚨 🇫🇷 FLASH | Le ministre a bloqué le dossier, révèle Le Monde, malgré l'alerte des médecins.",
		"🚨 🇫🇷 FLASH | Le ministre a bloqué le dossier, explique Le Point, malgré l'alerte.",
		"🚨 🇫🇷 FLASH | Une mesure passéiste, affirme France Inter : les jeunes y perdent.",
	}
	for _, s := range bad {
		if r := violatesAgencyVoice(s); r == "" {
			t.Fatalf("expected agency incise violation for %q", s)
		}
	}
}

func TestNormalizeDraftLayoutUnescapesFlashNewlines(t *testing.T) {
	in := `🚨 🇫🇷 FLASH | Premier paragraphe.\n\nDeuxième paragraphe.`
	got := normalizeDraftLayout("FLASH", in)
	want := "🚨 🇫🇷 FLASH | Premier paragraphe.\n\nDeuxième paragraphe."
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
