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
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

const (
	bingNewsRSSBase     = "https://www.bing.com/news/search"
	googleNewsRSSBase   = "https://news.google.com/rss/search"
	maxWebSearchItems   = 8
	maxFullTextFetches  = 3
	maxItemFullTextRune = 2500
	webSearchReqTimeout = 6 * time.Second
)

var (
	htmlTagRe     = regexp.MustCompile(`<[^>]+>`)
	multiSpaceRe  = regexp.MustCompile(`\s+`)
	queryNoiseRe  = regexp.MustCompile(`(?i)^(en\s+direct\s*[:–—-]\s*|live\s*[:–—-]\s*|direct\s*[:–—-]\s*)`)
	nonWordTrimRe = regexp.MustCompile(`^[^\p{L}\p{N}]+|[^\p{L}\p{N}]+$`)
	newsSourceRe  = regexp.MustCompile(`(?i)<News:Source>([^<]+)</News:Source>`)

	// Tier 1 (score 20, confiance=haute) : indépendants / gauche / service public.
	tier1TrustDomains = map[string]bool{
		"humanite.fr":     true,
		"basta.media":     true,
		"streetpress.com": true,
		"mediapart.fr":    true,
		"politis.fr":      true,
		"blast-info.fr":   true,
		"vert.eco":        true,
		"bonpote.com":     true,
		"rfi.fr":          true,
		"franceinfo.fr":   true,
		"francetvinfo.fr": true,
		"france24.com":    true,
		"radiofrance.fr":  true,
		"publicsenat.fr":  true,
		"lcp.fr":          true,
	}

	// Tier 2 (score 10, confiance=moyenne) : presse généraliste ouverte.
	tier2OpenDomains = map[string]bool{
		"huffingtonpost.fr": true,
		"20minutes.fr":      true,
		"ouest-france.fr":   true,
		"laprovence.com":    true,
		"imazpress.com":     true,
		"sudouest.fr":       true,
		"ladepeche.fr":      true,
		"rts.ch":            true,
		"rtbf.be":           true,
		"euronews.com":      true,
		"aa.com.tr":         true,
	}

	// Tier 3 (score 3, confiance=moyenne) : médias commerciaux TV/radio.
	tier3CommercialDomains = map[string]bool{
		"bfmtv.com":  true,
		"tf1info.fr": true,
		"rtl.fr":     true,
	}

	// Quarantaine (score -10, confiance=faible) : jamais scrapés en plein texte.
	quarantinedDomains = map[string]bool{
		"cnews.fr":             true,
		"lejdd.fr":             true,
		"valeursactuelles.com": true,
		"europe1.fr":           true,
		"bvoltaire.fr":         true,
		"fdesouche.com":        true,
		"frontieresmedia.fr":   true,
		"google.com":           true,
		"msn.com":              true,
		"bing.com":             true,
	}

	paywalledFrenchDomains = map[string]bool{
		"lemonde.fr":    true,
		"liberation.fr": true,
		"lefigaro.fr":   true,
		"leparisien.fr": true,
		"la-croix.com":  true,
		"nouvelobs.com": true,
		"lexpress.fr":   true,
		"lepoint.fr":    true,
		"lopinion.fr":   true,
		"lesechos.fr":   true,
	}
)

type webSearchItem struct {
	Angle    string // "actu" | "precedent"
	Query    string
	Title    string
	Link     string // vraie URL éditeur si résolue (Bing url=)
	Source   string
	PubDate  string
	Snippet  string
	FullText string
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

// EnrichWithWebResearch utilise en priorité le vrai Google Search natif via la clé
// payante dédiée (GEMINI_PAID_API_KEY) ; sinon repli transparent sur l'agent gratuit
// (Bing/Google News RSS + Wikipédia FR + plein texte).
func EnrichWithWebResearch(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, material string, resolver *config.Resolver) string {
	if paidKey := GeminiPaidAPIKey(); paidKey != "" {
		if block, err := RunGoogleGroundedResearch(ctx, paidKey, clusterTitle, material, resolver); err == nil && strings.TrimSpace(block) != "" {
			return block
		}
	}
	if len(keyPool) > 0 {
		if block := RunResearchAgent(ctx, keyPool, clusterTitle, material, resolver); strings.TrimSpace(block) != "" {
			return block
		}
	}
	queries := fallbackSearchQueries(clusterTitle)
	if len(queries) == 0 {
		return ""
	}
	client := &http.Client{
		Timeout:       webSearchReqTimeout,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	// Budgets indépendants pour que Bing/Google News ne meurent pas si l'étape IA précédente a expiré.
	bingCtx, bingCancel := context.WithTimeout(context.Background(), 8*time.Second)
	block := fetchAndFormatBingNewsWithClient(bingCtx, client, bingNewsRSSBase, queries)
	bingCancel()
	if strings.TrimSpace(block) != "" {
		return block
	}
	gnewsCtx, gnewsCancel := context.WithTimeout(context.Background(), 8*time.Second)
	gblock := fetchAndFormatGoogleNewsWithClient(gnewsCtx, client, googleNewsRSSBase, queries)
	gnewsCancel()
	return gblock
}

var trailingFrenchStopwords = map[string]bool{
	"le": true, "la": true, "les": true, "l": true, "un": true, "une": true, "des": true,
	"de": true, "du": true, "d": true, "à": true, "au": true, "aux": true,
	"en": true, "et": true, "ou": true, "pour": true, "par": true, "sur": true, "dans": true, "avec": true, "sans": true, "vers": true,
}

func fallbackSearchQueries(clusterTitle string) []string {
	clean := cleanSearchQuery(clusterTitle)
	if clean == "" {
		return nil
	}
	words := strings.Fields(clean)
	if len(words) > 9 {
		words = words[:9]
	}
	for len(words) > 2 && trailingFrenchStopwords[strings.ToLower(strings.Trim(words[len(words)-1], "'’"))] {
		words = words[:len(words)-1]
	}
	clean = strings.Join(words, " ")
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

// extractBingRealURL extrait la vraie URL éditeur depuis un lien Bing News
// (ex: http://www.bing.com/news/apiclick.aspx?...&url=https%3a%2f%2fwww.rfi.fr%2f...).
func extractBingRealURL(rawLink string) string {
	rawLink = strings.TrimSpace(html.UnescapeString(rawLink))
	if rawLink == "" {
		return ""
	}
	u, err := url.Parse(rawLink)
	if err != nil {
		return rawLink
	}
	if target := strings.TrimSpace(u.Query().Get("url")); target != "" && strings.HasPrefix(target, "http") {
		return target
	}
	return rawLink
}

func baseDomainOf(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
	parts := strings.Split(host, ".")
	if len(parts) >= 3 && (parts[len(parts)-2] == "com" || parts[len(parts)-2] == "co") {
		return strings.Join(parts[len(parts)-3:], ".")
	}
	if len(parts) >= 2 {
		return strings.Join(parts[len(parts)-2:], ".")
	}
	return host
}

func domainOpenScore(rawURL string) int {
	d := baseDomainOf(rawURL)
	if d == "" || quarantinedDomains[d] {
		return -10
	}
	if tier1TrustDomains[d] {
		return 20
	}
	if tier2OpenDomains[d] {
		return 10
	}
	if tier3CommercialDomains[d] {
		return 3
	}
	if paywalledFrenchDomains[d] {
		return 1
	}
	return 5
}

func classifyDomainTrust(rawURL string) string {
	d := baseDomainOf(rawURL)
	if quarantinedDomains[d] {
		return "faible"
	}
	if tier1TrustDomains[d] {
		return "haute"
	}
	if tier2OpenDomains[d] || tier3CommercialDomains[d] || paywalledFrenchDomains[d] {
		return "moyenne"
	}
	return "moyenne"
}

func fetchAndFormatBingNewsWithClient(ctx context.Context, client *http.Client, baseURL string, queries []string) string {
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
			items, err := fetchBingNewsRSS(ctx, client, baseURL, query, ang)
			if err != nil {
				log.Printf("[Node 4] ⚠️ Recherche Bing News (%q) indisponible : %v", query, err)
				return
			}
			results[idx] = items
		}(i, q, angle)
	}
	wg.Wait()

	merged := dedupeWebSearchItems(results, maxWebSearchItems)
	if len(merged) == 0 {
		return ""
	}
	enrichItemsWithFullText(ctx, merged, maxFullTextFetches)
	return formatWebSearchBlock(merged)
}

func fetchBingNewsRSS(ctx context.Context, client *http.Client, baseURL, query, angle string) ([]webSearchItem, error) {
	u := fmt.Sprintf("%s?q=%s&format=rss&mkt=fr-FR&setlang=fr", baseURL, url.QueryEscape(query))
	reqCtx, cancel := context.WithTimeout(ctx, webSearchReqTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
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
	return parseBingNewsRSS(body, query, angle)
}

func parseBingNewsRSS(xmlBytes []byte, query, angle string) ([]webSearchItem, error) {
	// Extrait aussi les balises <News:Source> hors namespace XML standard avant decode.
	type bingRawItem struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		PubDate     string `xml:"pubDate"`
		Description string `xml:"description"`
		Source      string `xml:"source"`
	}
	type bingRSS struct {
		Channel struct {
			Items []struct {
				bingRawItem
				InnerXML string `xml:",innerxml"`
			} `xml:"item"`
		} `xml:"channel"`
	}
	var feed bingRSS
	if err := xml.Unmarshal(xmlBytes, &feed); err != nil {
		return nil, err
	}
	out := make([]webSearchItem, 0, len(feed.Channel.Items))
	for _, it := range feed.Channel.Items {
		title := cleanTextField(it.Title)
		if title == "" {
			continue
		}
		realURL := extractBingRealURL(it.Link)
		src := cleanTextField(it.Source)
		if src == "" {
			if m := newsSourceRe.FindStringSubmatch(it.InnerXML); len(m) >= 2 {
				src = cleanTextField(m[1])
			}
		}
		if src == "" {
			if d := baseDomainOf(realURL); d != "" {
				src = d
			} else {
				src = "Presse"
			}
		}
		snippet := stripHTMLTags(it.Description)
		out = append(out, webSearchItem{
			Angle:   angle,
			Query:   query,
			Title:   title,
			Link:    realURL,
			Source:  src,
			PubDate: formatRSSDateShort(it.PubDate),
			Snippet: truncateRunes(snippet, 320),
		})
	}
	return out, nil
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
	enrichItemsWithFullText(ctx, merged, maxFullTextFetches)
	return formatWebSearchBlock(merged)
}

func enrichItemsWithFullText(ctx context.Context, items []webSearchItem, maxFetch int) {
	// Trie des indices par ouverture du domaine (RFI, Franceinfo, HuffPost... avant paywalls).
	indices := make([]int, len(items))
	for i := range items {
		indices[i] = i
	}
	sort.SliceStable(indices, func(a, b int) bool {
		return domainOpenScore(items[indices[a]].Link) > domainOpenScore(items[indices[b]].Link)
	})

	fetched := 0
	seenDomains := map[string]bool{}
	for _, idx := range indices {
		if fetched >= maxFetch || ctx.Err() != nil {
			break
		}
		link := strings.TrimSpace(items[idx].Link)
		if link == "" || !strings.HasPrefix(link, "http") {
			continue
		}
		if domainOpenScore(link) < 0 {
			continue
		}
		dom := baseDomainOf(link)
		if dom != "" && seenDomains[dom] {
			continue
		}
		fCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		full, err := fetchFullContent(fCtx, link)
		cancel()
		if err != nil || len([]rune(full)) < 350 {
			continue
		}
		if dom != "" {
			seenDomains[dom] = true
		}
		items[idx].FullText = truncateRunes(full, maxItemFullTextRune)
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
	var actu, prev, fullTexts []webSearchItem
	for _, it := range items {
		if strings.TrimSpace(it.FullText) != "" {
			fullTexts = append(fullTexts, it)
		}
		if it.Angle == "precedent" {
			prev = append(prev, it)
		} else {
			actu = append(actu, it)
		}
	}

	// Sélectionne 1 seule source principale (priorité aux articles complets les plus fiables)
	// pour éviter de nourrir le modèle avec une bibliographie de noms de médias à réciter.
	primarySource := ""
	bestScore := -1
	pickPrimary := func(list []webSearchItem) {
		for _, it := range list {
			src := strings.TrimSpace(it.Source)
			if src == "" {
				continue
			}
			score := 0
			switch classifyDomainTrust(it.Link) {
			case "haute":
				score = 3
			case "moyenne":
				score = 2
			case "faible":
				continue
			default:
				score = 1
			}
			if score > bestScore {
				bestScore = score
				primarySource = src
			}
		}
	}
	pickPrimary(fullTexts)
	if primarySource == "" {
		pickPrimary(actu)
	}
	if primarySource == "" {
		pickPrimary(prev)
	}

	var sb strings.Builder
	sb.WriteString("\n\n=== NOTES DE CONTEXTE & RECUPERATION ===\n")
	for _, it := range fullTexts {
		datePart := it.PubDate
		if datePart == "" {
			datePart = "récent"
		}
		sb.WriteString(fmt.Sprintf("\n--- Article (%s) ---\n%s\n%s\n", datePart, it.Title, it.FullText))
	}
	writeGroup := func(label string, list []webSearchItem) {
		if len(list) == 0 {
			return
		}
		sb.WriteString("\n" + label + "\n")
		for _, it := range list {
			datePart := it.PubDate
			if datePart == "" {
				datePart = "récent"
			}
			if it.Snippet != "" {
				sb.WriteString(fmt.Sprintf("- [%s] %s : %s\n", datePart, it.Title, it.Snippet))
			} else {
				sb.WriteString(fmt.Sprintf("- [%s] %s\n", datePart, it.Title))
			}
		}
	}
	writeGroup("Faits et réactions :", actu)
	writeGroup("Antécédents liés :", prev)
	if primarySource != "" {
		sb.WriteString("\nSource exclusive éventuelle (UNIQUEMENT en parenthèse finale « (Nom) » si enquête exclusive, JAMAIS dans la phrase ni dans le titre) : " + primarySource + "\n")
	}
	return sb.String()
}
