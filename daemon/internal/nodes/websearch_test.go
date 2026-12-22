package nodes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseGoogleNewsRSSAndHTMLStrip(t *testing.T) {
	sampleXML := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel>
  <title>Google Actualités</title>
  <item>
    <title>Projet d'attentat : la réaction du ministre - Le Monde</title>
    <pubDate>Tue, 22 Dec 2026 09:15:00 GMT</pubDate>
    <source>Le Monde</source>
    <description>&lt;a href="https://example.com"&gt;Des précisions attendues&lt;/a&gt; après les &lt;b&gt;arrestations&lt;/b&gt;.</description>
  </item>
</channel></rss>`

	items, err := parseGoogleNewsRSS([]byte(sampleXML), "attentat LFI", "actu")
	if err != nil {
		t.Fatalf("parseGoogleNewsRSS error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Source != "Le Monde" || items[0].PubDate != "2026-12-22" {
		t.Fatalf("unexpected metadata: %+v", items[0])
	}
	if strings.Contains(items[0].Snippet, "<") || !strings.Contains(items[0].Snippet, "arrestations") {
		t.Fatalf("HTML not stripped cleanly: %q", items[0].Snippet)
	}
}

func TestExtractBingRealURLAndParse(t *testing.T) {
	raw := "http://www.bing.com/news/apiclick.aspx?ref=FexRss&amp;url=https%3A%2F%2Fwww.rfi.fr%2Ffr%2Ffrance%2F20261221-attentat-lfi&amp;c=123"
	got := extractBingRealURL(raw)
	if got != "https://www.rfi.fr/fr/france/20261221-attentat-lfi" {
		t.Fatalf("unexpected real URL: %q", got)
	}

	bingXML := `<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:News="http://www.bing.com/news/search"><channel>
  <item>
    <title>Attentat déjoué : LFI exige des comptes</title>
    <link>http://www.bing.com/news/apiclick.aspx?url=https%3A%2F%2Fwww.rfi.fr%2Ffr%2Ffrance%2Ftest</link>
    <description>Réaction officielle attendue après les révélations.</description>
    <pubDate>Mon, 21 Dec 2026 15:00:00 GMT</pubDate>
    <News:Source>RFI</News:Source>
  </item>
</channel></rss>`

	items, err := parseBingNewsRSS([]byte(bingXML), "attentat LFI", "actu")
	if err != nil {
		t.Fatalf("parseBingNewsRSS error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Source != "RFI" || items[0].Link != "https://www.rfi.fr/fr/france/test" {
		t.Fatalf("unexpected bing item: %+v", items[0])
	}
}

func TestDomainOpenScorePrioritizesOpenOutlets(t *testing.T) {
	if domainOpenScore("https://www.rfi.fr/fr/article") <= domainOpenScore("https://www.lemonde.fr/politique/art") {
		t.Fatalf("expected rfi.fr prioritized over lemonde.fr")
	}
	if domainOpenScore("https://news.google.com/rss/articles/CBMi") >= 0 {
		t.Fatalf("expected news.google.com rejected for full-text scraping")
	}
	if domainOpenScore("https://www.msn.com/fr-fr/actualite") >= 0 {
		t.Fatalf("expected msn.com rejected for full-text scraping")
	}
}

func TestDedupeAndFormatWebSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if strings.Contains(q, "précédent") {
			_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel>
			<item><title>Même sujet repris - Autre Média</title><pubDate>Tue, 22 Dec 2026 08:00:00 GMT</pubDate><source>Autre Média</source><description>Doublon</description></item>
			<item><title>En 2024, un précédent projet déjà révélé - Mediapart</title><pubDate>Thu, 14 Mar 2024 10:00:00 GMT</pubDate><source>Mediapart</source><description>Un silence ministériel déjà critiqué.</description></item>
			</channel></rss>`))
			return
		}
		_, _ = w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel>
		<item><title>Même sujet repris - Le Parisien</title><pubDate>Tue, 22 Dec 2026 09:00:00 GMT</pubDate><source>Le Parisien</source><description>Réaction officielle attendue.</description></item>
		</channel></rss>`))
	}))
	defer srv.Close()

	block := fetchAndFormatGoogleNewsWithClient(context.Background(), srv.Client(), srv.URL, []string{"sujet LFI", "sujet LFI précédent"})
	if !strings.Contains(block, "=== RECHERCHE WEB MULTI-SOURCES & ANTÉCÉDENTS ===") {
		t.Fatalf("missing header in block: %s", block)
	}
	if !strings.Contains(block, "Actualité & réactions officielles :") || !strings.Contains(block, "Antécédents & contexte historique :") {
		t.Fatalf("missing grouped sections: %s", block)
	}
	if strings.Count(block, "Même sujet repris") != 1 {
		t.Fatalf("expected deduplication across media suffixes, got:\n%s", block)
	}
	if !strings.Contains(block, "2024-03-14 | Mediapart") {
		t.Fatalf("missing precedent item: %s", block)
	}
}

func TestFallbackSearchQueries(t *testing.T) {
	qs := fallbackSearchQueries("EN DIRECT – Projet d’attentat contre LFI : Mélenchon interpelle Nuñez")
	if len(qs) != 3 {
		t.Fatalf("expected 3 fallback queries for attack topic, got %d (%v)", len(qs), qs)
	}
	if strings.HasPrefix(strings.ToLower(qs[0]), "en direct") {
		t.Fatalf("expected EN DIRECT prefix stripped, got %q", qs[0])
	}
	if !strings.HasSuffix(qs[1], "précédent") {
		t.Fatalf("expected second query to look for precedents, got %q", qs[1])
	}
	if !strings.Contains(qs[2], "extrême droite ultradroite profil suspects") {
		t.Fatalf("expected third query to search suspects ideological profile, got %q", qs[2])
	}
}

func TestParseQueryListJSON(t *testing.T) {
	got := parseQueryListJSON("[\"projet attentat LFI Nuñez\", \"attentat LFI précédent 2024\"]")
	if len(got) != 2 || got[0] != "projet attentat LFI Nuñez" {
		t.Fatalf("unexpected parsed queries: %v", got)
	}
}

func TestClassifySearchAngle(t *testing.T) {
	if got := classifySearchAngle("réaction ministre intérieur Nuñez LFI", 1, 3); got != "actu" {
		t.Fatalf("reaction query must stay 'actu', got %q", got)
	}
	if got := classifySearchAngle("projet attentat LFI précédent 2024", 2, 3); got != "precedent" {
		t.Fatalf("precedent query must be 'precedent', got %q", got)
	}
}

func TestTrustTiersAndQuarantine(t *testing.T) {
	if domainOpenScore("https://www.humanite.fr/politique/test") <= domainOpenScore("https://www.20minutes.fr/politique/test") {
		t.Fatalf("expected tier 1 (humanite.fr) > tier 2 (20minutes.fr)")
	}
	if domainOpenScore("https://www.20minutes.fr/politique/test") <= domainOpenScore("https://www.bfmtv.com/politique/test") {
		t.Fatalf("expected tier 2 (20minutes.fr) > tier 3 (bfmtv.com)")
	}
	for _, bad := range []string{"https://www.cnews.fr/france/x", "https://www.lejdd.fr/politique/x", "https://www.valeursactuelles.com/x", "https://www.europe1.fr/x"} {
		if domainOpenScore(bad) >= 0 {
			t.Fatalf("expected %s quarantined (<0), got %d", bad, domainOpenScore(bad))
		}
		if classifyDomainTrust(bad) != "faible" {
			t.Fatalf("expected %s trust='faible', got %q", bad, classifyDomainTrust(bad))
		}
	}
	if classifyDomainTrust("https://basta.media/article") != "haute" {
		t.Fatalf("expected basta.media trust='haute'")
	}
}

func TestProtestFallbackQueryAddsIndependentCounters(t *testing.T) {
	qs := fallbackSearchQueries("Manifestation à Paris : la préfecture annonce 100 interpellations")
	if len(qs) != 3 || !strings.Contains(qs[2], "LDH Amnesty") {
		t.Fatalf("expected protest counter-sourcing query, got %v", qs)
	}
}

func TestHasAttackOrThreatKeywords(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{"Projet d'attentat déjoué contre le siège de LFI", true},
		{"Menaces de mort et complot terroriste", true},
		{"Enquête sur une agression visant un élu", true},
		{"Vote du budget des transports en Île-de-France", false},
	}
	for _, tc := range cases {
		if got := hasAttackOrThreatKeywords(tc.text); got != tc.want {
			t.Fatalf("hasAttackOrThreatKeywords(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}
