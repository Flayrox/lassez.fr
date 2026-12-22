package nodes

import (
	"strings"
	"testing"
)

func TestParseDeskBrainOutputSanitizesDashes(t *testing.T) {
	raw := "```json\n" + `{
		"observations": [
			{"title": "Changement de ton — Le Parisien", "content": "Un cadrage inhabituel — aucune photo hostile cette fois.", "confidence": 0.78}
		],
		"new_watch_tasks": [
			{"title": "Reprise programme LFI", "search_query": "programme LFI étranger viral", "rationale": "Vérifier l'ampleur internationale — suites sur 48h.", "ttl_hours": 48}
		],
		"persona_profile_update": "Analyste direct — ton factuel — orienté souveraineté."
	}` + "\n```"

	rep, err := parseDeskBrainOutput(raw)
	if err != nil {
		t.Fatalf("parseDeskBrainOutput error: %v", err)
	}
	if len(rep.Observations) != 1 || len(rep.NewWatchTasks) != 1 {
		t.Fatalf("unexpected report counts: %+v", rep)
	}
	if strings.ContainsRune(rep.Observations[0].Title, '—') || strings.ContainsRune(rep.Observations[0].Content, '—') {
		t.Fatalf("expected long dashes stripped from observations: %+v", rep.Observations[0])
	}
	if strings.ContainsRune(rep.PersonaProfileUpdate, '—') {
		t.Fatalf("expected long dashes stripped from profile: %q", rep.PersonaProfileUpdate)
	}
}

func TestDeskLeadNormalizationAndSourceExtraction(t *testing.T) {
	if got := normalizeDeskLeadTaxonomy("SOCIETE"); got != "FLASH" {
		t.Fatalf("expected unknown taxonomy SOCIETE -> FLASH, got %q", got)
	}
	if got := normalizeDeskLeadTaxonomy("alerte"); got != "ALERTE" {
		t.Fatalf("expected alerte -> ALERTE, got %q", got)
	}
	if got := normalizeDeskLeadGeo("fr"); got != "france" {
		t.Fatalf("expected fr -> france, got %q", got)
	}
	if got := normalizeDeskLeadGeo("monde"); got != "international" {
		t.Fatalf("expected monde -> international, got %q", got)
	}
	if got := extractDeskLeadSource("X retire les likes", "Relayé massivement par @AlertesInfos et @ImpactMediaFR"); got != "@AlertesInfos" {
		t.Fatalf("expected @AlertesInfos extracted, got %q", got)
	}
	if got := extractDeskLeadSource("X retire les likes", "Buzz Google Trends FR"); got != "" {
		t.Fatalf("expected empty source when no @handle present, got %q", got)
	}
}
