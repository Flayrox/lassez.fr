package nodes

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

const (
	googleNewsRSSBase   = "https://news.google.com/rss/search"
	maxWebSearchItems   = 8
	webSearchReqTimeout = 6 * time.Second
)

var (
	htmlTagRe     = regexp.MustCompile(`<[^>]+>`)
	multiSpaceRe  = regexp.MustCompile(`\s+`)
	queryNoiseRe  = regexp.MustCompile(`(?i)^(en\s+direct\s*[:–—-]\s*|live\s*[:–—-]\s*|direct\s*[:–—-]\s*)`)
	nonWordTrimRe = regexp.MustCompile(`^[^\p{L}\p{N}]+|[^\p{L}\p{N}]+$`)
)

type webSearchItem struct {
	Angle   string // "actu" | "precedent"
	Query   string
	Title   string
	Link    string
	Source  string
	PubDate string
	Snippet string
}

type gnewsRSS struct {
	Channel struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			PubDate     string `xml:"pubDate"`
			Description string `xml:"description"`
			Source      string `xml:"source"`
		} `xml:"item"`
	} `xml:"channel"`
}

// EnrichWithWebResearch interroge gratuitement Google News RSS à partir de 2-3
// requêtes générées par gemini-3.5-flash-lite (réactions officielles + antécédents)
// afin de fournir un contexte multi-sources solide au rédacteur sans grounding payant.
func EnrichWithWebResearch(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, sourceMaterial string, resolver *config.Resolver) string {
	queries := generateWebSearchQueries(ctx, keyPool, clusterTitle, sourceMaterial, resolver)
	if len(queries) == 0 {
		return ""
	}
	return fetchAndFormatGoogleNews(ctx, googleNewsRSSBase, queries)
}

func generateWebSearchQueries(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, sourceMaterial string, resolver *config.Resolver) []string {
	fallback := fallbackSearchQueries(clusterTitle)
	if len(keyPool) == 0 {
		return fallback
	}

	user := fmt.Sprintf(
		"Génère 2 à 3 requêtes courtes en français (4 à 8 mots chacune) pour rechercher sur Google Actualités :\n"+
			"1. Les réactions officielles (ministre, gouvernement, police, parti concerné) et d'autres sources médias sur le fait du jour.\n"+
			"2. Uniquement des précédents de MÊME NATURE visant la même cible ou le même dossier (ex : anciens projets d'attentat ou menaces contre le même parti) — jamais des polémiques génériques sans rapport sur un ministre.\n\n"+
			"Sujet : %s\nExtrait : %s\n\n"+
			"Réponds UNIQUEMENT par un tableau JSON de 2 ou 3 chaînes, sans commentaire.",
		strings.TrimSpace(clusterTitle), truncateRunes(sourceMaterial, 700),
	)

	maxTries := len(keyPool)
	if maxTries > 3 {
		maxTries = 3
	}
	for i := 0; i < maxTries; i++ {
		if ctx.Err() != nil {
			break
		}
		key, ok := ReserveModelSlot(keyPool, "gemini-3.5-flash-lite")
		if !ok {
			break
		}
		callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		globalQuota.limiterForKey(key.Index, "gemini-3.5-flash-lite").Wait()
		raw, err := callGemini(callCtx, geminiParams{
			apiKey:            key.Key,
			model:             "gemini-3.5-flash-lite",
			system:            "Tu es un documentaliste de presse française. Tu produis uniquement des requêtes de recherche concises et factuelles.",
			user:              user,
			temperature:       0.2,
			topP:              0.8,
			maxTokens:         256,
			thinkingBudget:    0,
			search:            false,
			noInlineFallbacks: true,
			responseSchema: map[string]any{
				"type":  "ARRAY",
				"items": map[string]any{"type": "STRING"},
			},
			vertex: VertexAIConfig(resolver),
		})
		cancel()
		if err != nil {
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(key.Index, "gemini-3.5-flash-lite", err)
			} else {
				globalQuota.releaseKey(key.Index, "gemini-3.5-flash-lite")
			}
			continue
		}
		parsed := parseQueryListJSON(raw)
		if len(parsed) > 0 {
			return parsed
		}
	}
	return fallback
}

func fallbackSearchQueries(clusterTitle string) []string {
	clean := cleanSearchQuery(clusterTitle)
	if clean == "" {
		return nil
	}
	words := strings.Fields(clean)
	if len(words) > 9 {
		clean = strings.Join(words[:9], " ")
	}
	return []string{
		clean,
		clean + " précédent",
	}
}

func cleanSearchQuery(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = queryNoiseRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "«", " ")
	s = strings.ReplaceAll(s, "»", " ")
	s = strings.ReplaceAll(s, `"`, " ")
	s = multiSpaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(nonWordTrimRe.ReplaceAllString(s, ""))
}

func parseQueryListJSON(raw string) []string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	var arr []string
	// Decode lazily without importing encoding/json extra helper? Actually json is in package via other files; use xml? Better to parse cleanly.
	start := strings.IndexByte(s, '[')
	end := strings.LastIndexByte(s, ']')
	if start >= 0 && end > start {
		s = s[start : end+1]
	}
	for _, part := range extractJSONStrings(s) {
		q := cleanSearchQuery(part)
		if len([]rune(q)) >= 4 {
			arr = append(arr, q)
			if len(arr) >= 3 {
				break
			}
		}
	}
	return arr
}

var jsonQuotedStrRe = regexp.MustCompile(`"((?:\\.|[^"\\])*)"`)

func extractJSONStrings(s string) []string {
	matches := jsonQuotedStrRe.FindAllStringSubmatch(s, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		v := strings.ReplaceAll(m[1], `\"`, `"`)
		v = strings.ReplaceAll(v, `\\`, `\`)
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func classifySearchAngle(query string, idx, total int) string {
	ql := strings.ToLower(query)
	for _, kw := range []string{"précédent", "precedent", "ancien", "historique", "histoire", "déjà", "deja", "passé", "passe", "affaires", "antécédent", "antecedent"} {
		if strings.Contains(ql, kw) {
			return "precedent"
		}
	}
	if total >= 2 && idx == total-1 && strings.Contains(ql, "202") {
		return "precedent"
	}
	return "actu"
}

func fetchAndFormatGoogleNews(ctx context.Context, baseURL string, queries []string) string {
	client := &http.Client{
		Timeout:       webSearchReqTimeout,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	return fetchAndFormatGoogleNewsWithClient(ctx, client, baseURL, queries)
}

func fetchAndFormatGoogleNewsWithClient(ctx context.Context, client *http.Client, baseURL string, queries []string) string {
	if len(queries) == 0 {
		return ""
	}
	results := make([][]webSearchItem, len(queries))
	var wg sync.WaitGroup
	for i, q := range queries {
		angle := classifySearchAngle(q, i, len(queries))
		wg.Add(1)
		go func(idx int, query, ang string) {
			defer wg.Done()
			items, err := fetchGoogleNewsRSS(ctx, client, baseURL, query, ang)
			if err != nil {
				log.Printf("[Node 4] ⚠️ Recherche Google News (%q) indisponible : %v", query, err)
				return
			}
			results[idx] = items
		}(i, q, angle)
	}
	wg.Wait()

	merged := dedupeWebSearchItems(results, maxWebSearchItems)
	enrichItemsWithFullText(ctx, merged, 2)
	return formatWebSearchBlock(merged)
}

func enrichItemsWithFullText(ctx context.Context, items []webSearchItem, maxFetch int) {
	fetched := 0
	for i := range items {
		if fetched >= maxFetch || ctx.Err() != nil {
			break
		}
		link := strings.TrimSpace(items[i].Link)
		if link == "" || !strings.HasPrefix(link, "http") {
			continue
		}
		if len([]rune(items[i].Snippet)) >= 300 {
			continue
		}
		fCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		full, err := fetchFullContent(fCtx, link)
		cancel()
		if err != nil || len([]rune(full)) < 300 {
			continue
		}
		items[i].Snippet = truncateRunes(full, 800)
		fetched++
	}
}

func fetchGoogleNewsRSS(ctx context.Context, client *http.Client, baseURL, query, angle string) ([]webSearchItem, error) {
	u := fmt.Sprintf("%s?q=%s&hl=fr&gl=FR&ceid=FR:fr", baseURL, url.QueryEscape(query))
	reqCtx, cancel := context.WithTimeout(ctx, webSearchReqTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/2.0; +https://lassez.fr)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return nil, err
	}
	return parseGoogleNewsRSS(body, query, angle)
}

func parseGoogleNewsRSS(xmlBytes []byte, query, angle string) ([]webSearchItem, error) {
	var feed gnewsRSS
	if err := xml.Unmarshal(xmlBytes, &feed); err != nil {
		return nil, err
	}
	out := make([]webSearchItem, 0, len(feed.Channel.Items))
	for _, it := range feed.Channel.Items {
		title := cleanTextField(it.Title)
		if title == "" {
			continue
		}
		src := cleanTextField(it.Source)
		if src == "" {
			src = "Presse"
		}
		snippet := stripHTMLTags(it.Description)
		// Google News répète souvent exactement le titre + source dans <description>.
		if snippet == title || strings.HasPrefix(snippet, title) && len([]rune(snippet)) < len([]rune(title))+len([]rune(src))+12 {
			snippet = ""
		}
		dateStr := formatRSSDateShort(it.PubDate)
		out = append(out, webSearchItem{
			Angle:   angle,
			Query:   query,
			Title:   title,
			Link:    strings.TrimSpace(it.Link),
			Source:  src,
			PubDate: dateStr,
			Snippet: truncateRunes(snippet, 260),
		})
	}
	return out, nil
}

func dedupeWebSearchItems(groups [][]webSearchItem, limit int) []webSearchItem {
	seen := map[string]bool{}
	out := make([]webSearchItem, 0, limit)
	// Round-robin sur les groupes pour équilibrer actualité / réactions et antécédents.
	maxLen := 0
	for _, g := range groups {
		if len(g) > maxLen {
			maxLen = len(g)
		}
	}
	for i := 0; i < maxLen && len(out) < limit; i++ {
		for _, g := range groups {
			if i >= len(g) || len(out) >= limit {
				continue
			}
			it := g[i]
			key := normalizeSearchTitle(it.Title)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, it)
		}
	}
	return out
}

func normalizeSearchTitle(title string) string {
	t := strings.ToLower(strings.TrimSpace(title))
	// Retire le suffixe « - NomDuMédia » ajouté par Google News.
	if idx := strings.LastIndex(t, " - "); idx > 12 {
		t = strings.TrimSpace(t[:idx])
	}
	return multiSpaceRe.ReplaceAllString(t, " ")
}

func stripHTMLTags(s string) string {
	s = html.UnescapeString(s)
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(s, " "))
}

func cleanTextField(s string) string {
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(s, " "))
}

func formatRSSDateShort(pubDate string) string {
	pubDate = strings.TrimSpace(pubDate)
	if pubDate == "" {
		return ""
	}
	for _, layout := range []string{time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822} {
		if t, err := time.Parse(layout, pubDate); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return truncateRunes(pubDate, 16)
}

func formatWebSearchBlock(items []webSearchItem) string {
	if len(items) == 0 {
		return ""
	}
	var actu, prev []webSearchItem
	for _, it := range items {
		if it.Angle == "precedent" {
			prev = append(prev, it)
		} else {
			actu = append(actu, it)
		}
	}
	var sb strings.Builder
	sb.WriteString("\n\n=== RECHERCHE WEB MULTI-SOURCES & ANTÉCÉDENTS (Google News) ===\n")
	writeGroup := func(label string, list []webSearchItem) {
		if len(list) == 0 {
			return
		}
		sb.WriteString(label)
		sb.WriteString("\n")
		for _, it := range list {
			datePart := it.PubDate
			if datePart == "" {
				datePart = "récent"
			}
			if it.Snippet != "" {
				sb.WriteString(fmt.Sprintf("- [%s | %s] %s — %s\n", datePart, it.Source, it.Title, it.Snippet))
			} else {
				sb.WriteString(fmt.Sprintf("- [%s | %s] %s\n", datePart, it.Source, it.Title))
			}
		}
	}
	writeGroup("Actualité & réactions officielles :", actu)
	writeGroup("Antécédents & contexte historique :", prev)
	return sb.String()
}
