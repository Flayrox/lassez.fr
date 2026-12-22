package nodes

import (
	"strings"
	"testing"
)

func TestParseGDELTInternationalBuzz(t *testing.T) {
	raw := []byte(`{"articles":[
		{"title":"French election plan goes viral","domain":"www.theguardian.com","language":"English"},
		{"title":"El programa de LFI arrasa en redes","domain":"elpais.com","language":"Spanish"},
		{"title":"Même média doublon","domain":"theguardian.com","language":"English"},
		{"title":"Article français ignoré","domain":"www.lemonde.fr","language":"French"}
	]}`)

	count, samples := parseGDELTInternationalBuzz(raw)
	if count != 2 {
		t.Fatalf("expected 2 distinct non-FR domains, got %d (%v)", count, samples)
	}
	joined := strings.Join(samples, " | ")
	if !strings.Contains(joined, "theguardian.com") || !strings.Contains(joined, "elpais.com") {
		t.Fatalf("expected foreign outlets in samples, got %q", joined)
	}
}
