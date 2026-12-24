package nodes

import (
	"strings"
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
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

func TestFilterRecentRadarItems(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	items := []store.PersonaMemoryEntry{
		{ID: 1, Source: "discord_bot", Content: "img ok", CreatedAt: now.Add(-1 * time.Hour).Format(time.RFC3339)},
		{ID: 2, Source: "x_radar", Content: "old tweet", PublishedAt: now.Add(-72 * time.Hour).Format(time.RFC3339)},
		{ID: 3, Source: "x_radar", Content: "fresh tweet", PublishedAt: now.Add(-6 * time.Hour).Format(time.RFC3339)},
	}
	got := filterRecentRadarItems(items, now)
	if len(got) != 1 || got[0].ID != 3 {
		t.Fatalf("expected only fresh non-discord_bot entry #3, got %+v", got)
	}
}

func TestMatchRecentSignal(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	recent := []store.StudioSignal{
		{ID: 351, Status: "PUBLISHED", SourceTitle: "LDH : Marine Le Pen attaque, les adhésions explosent", CreatedAt: now.Add(-40 * time.Hour).Format(time.RFC3339)},
		{ID: 344, Status: "PUBLISHED", SourceTitle: "Élysée : un gendarme de la sécurité de Macron tue un sans-abri à Versailles", CreatedAt: now.Add(-36 * time.Hour).Format(time.RFC3339)},
		{ID: 378, Status: "PUBLISHED", SourceTitle: "Sortie sur le lissage brésilien d'un soutien de David Lisnard sur BFMTV", CreatedAt: now.Add(-6 * time.Hour).Format(time.RFC3339)},
		{ID: 200, Status: "ARCHIVED", SourceTitle: "Un sujet archivé identique", CreatedAt: now.Add(-2 * time.Hour).Format(time.RFC3339)},
	}

	if id, _, ok := matchRecentSignal(DeskInformalLead{Title: "Marine Le Pen attaque la Ligue des droits de l'Homme, les adhésions bondissent", SearchQuery: "Marine Le Pen LDH adhésions"}, recent, now); !ok || id != 351 {
		t.Fatalf("expected LDH duplicate match #351, got id=%d ok=%v", id, ok)
	}
	if id, _, ok := matchRecentSignal(DeskInformalLead{Title: "Accident mortel impliquant un garde du corps de Macron à Versailles", SearchQuery: "gendarme sécurité Macron Versailles"}, recent, now); !ok || id != 344 {
		t.Fatalf("expected Versailles duplicate match #344, got id=%d ok=%v", id, ok)
	}
	if id, _, ok := matchRecentSignal(DeskInformalLead{Title: "Soutien de David Lisnard lissage brésilien BFMTV", SearchQuery: "Lisnard lissage brésilien"}, recent, now); !ok || id != 378 {
		t.Fatalf("expected Lisnard duplicate match #378, got id=%d ok=%v", id, ok)
	}
	if id, _, ok := matchRecentSignal(DeskInformalLead{Title: "Grève SNCF pour les salaires", SearchQuery: "grève SNCF décembre 2026"}, recent, now); ok {
		t.Fatalf("unexpected match #%d for unrelated topic", id)
	}
}
