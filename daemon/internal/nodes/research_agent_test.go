package nodes

import (
	"strings"
	"testing"
)

func TestParseResearchPlanJSON(t *testing.T) {
	raw := "```json\n" + `{
		"queries": [
			{"query": "Frontières condamnation racisme Erik Tegnér", "axis": "passif"},
			{"query": "projet attentat LFI déjà appris presse", "axis": "precedent"},
			{"query": "cap clair Glucksmann meme", "axis": "web_culture"},
			{"query": "réactions droite gauche calendrier présidentielle 2027", "axis": "reactions"},
			{"query": "x", "axis": "chiffres"},
			{"query": "Arrêts maladie chiffres Sécu Lecornu", "axis": "unknown_axis"}
		],
		"wiki_entities": ["Frontières (média)", "Erik Tegnér", "Troisième ignorée"]
	}` + "\n```"

	plan, err := parseResearchPlanJSON(raw)
	if err != nil {
		t.Fatalf("parseResearchPlanJSON failed: %v", err)
	}
	if len(plan.Queries) != 5 {
		t.Fatalf("expected 5 filtered queries, got %d: %+v", len(plan.Queries), plan.Queries)
	}
	if plan.Queries[0].Axis != "passif" || plan.Queries[2].Axis != "web_culture" || plan.Queries[3].Axis != "reactions" || plan.Queries[4].Axis != "chiffres" {
		t.Fatalf("unexpected axes: %+v", plan.Queries)
	}
	if len(plan.WikiEntities) != 2 {
		t.Fatalf("expected 2 capped wiki entities, got %v", plan.WikiEntities)
	}
}

func TestParseWikiHelpersAndFormatting(t *testing.T) {
	searchJSON := `{"query":{"search":[{"title":"Frontières (média)"}]}}`
	if got := parseWikiTopTitle([]byte(searchJSON)); got != "Frontières (média)" {
		t.Fatalf("unexpected wiki title: %q", got)
	}
	extractJSON := `{"query":{"pages":{"123":{"title":"Frontières (média)","extract":"Média d'extrême droite français dirigé par Erik Tegnér."}}}}`
	title, ex := parseWikiExtract([]byte(extractJSON))
	if title != "Frontières (média)" || !strings.Contains(ex, "Erik Tegnér") {
		t.Fatalf("unexpected wiki extract: %q %q", title, ex)
	}

	block := formatResearchAgentBlock(
		[]webSearchItem{
			{Angle: "reactions", PubDate: "2026-12-24", Title: "Arthaud demande si l'exécutif a peur du 1er-Mai", Snippet: "La gauche dénonce un coup de force."},
			{Angle: "passif", PubDate: "2026-06-12", Title: "Condamnation d'Erik Tegnér", Snippet: "Six mois avec sursis."},
			{Angle: "precedent", PubDate: "2025-04-01", Title: "Précédent projet visant LFI", Snippet: "Appris dans la presse."},
		},
		[]string{"- [Wikipédia] Frontières (média) : Média d'extrême droite."},
	)
	for _, want := range []string{"RÉACTIONS DES CAMPS", "PASSIF / CONDAMNATIONS", "PRÉCÉDENTS & RÉCURRENCES", "REPÈRES WIKIPÉDIA FR", "Erik Tegnér"} {
		if !strings.Contains(block, want) {
			t.Fatalf("missing %q in block:\n%s", want, block)
		}
	}
}

func TestGeminiPaidAPIKeyIsolationAndBlock(t *testing.T) {
	t.Setenv("GEMINI_PAID_API_KEY", "test-paid-only-key")
	t.Setenv("GEMINI_API_KEY_1", "test-free-key-1")
	if got := GeminiPaidAPIKey(); got != "test-paid-only-key" {
		t.Fatalf("unexpected paid key: %q", got)
	}
	pool := GeminiAPIKeyPool(nil, "editor")
	for _, entry := range pool {
		if entry.Key == "test-paid-only-key" {
			t.Fatalf("paid key must stay isolated from free pool!")
		}
	}
	blk := formatGoogleGroundedBlock("FAITS : verdict 7 juillet 2026.")
	if !strings.Contains(blk, "GOOGLE SEARCH") || !strings.Contains(blk, "7 juillet 2026") {
		t.Fatalf("unexpected grounded block: %q", blk)
	}
}
