package nodes

import (
	"strings"
	"testing"
)

func TestBuildQuoteAnalysisPrompt(t *testing.T) {
	got := buildQuoteAnalysisPrompt(
		"Mistral AI : l'État garantit 114,5 M€ de dette privée",
		"En cas de défaut, l'argent public couvrira les banques via Bpifrance.",
		"angle Michaël Zemmour, garantie sans capital, syndrome Doliprane",
		"france",
	)
	for _, want := range []string{"Mistral AI", "Bpifrance", "Michaël Zemmour", "Doliprane", "Ne re-raconte pas la news"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in prompt: %s", want, got)
		}
	}
}

func TestParseQuoteDraftSanitizes(t *testing.T) {
	raw := "```json\n" + `{
		"headline": "Garantie publique sans capital — le piège, selon RTL",
		"body": "L'État porte le risque — sans entrer au capital – ni droit de veto.",
		"tags": [" Mistral ", "", "Économie"]
	}` + "\n```"

	q, err := parseQuoteDraft(raw)
	if err != nil {
		t.Fatalf("parseQuoteDraft error: %v", err)
	}
	if strings.ContainsRune(q.Headline, '—') || strings.Contains(strings.ToLower(q.Headline), "selon rtl") {
		t.Fatalf("headline not sanitized: %q", q.Headline)
	}
	if strings.ContainsRune(q.Body, '—') || strings.ContainsRune(q.Body, '–') {
		t.Fatalf("body still has long dash: %q", q.Body)
	}
	if len(q.Tags) != 2 || q.Tags[0] != "Mistral" || q.Tags[1] != "Économie" {
		t.Fatalf("unexpected tags: %+v", q.Tags)
	}
}
