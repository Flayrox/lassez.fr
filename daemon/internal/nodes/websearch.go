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
		"cnews.fr":            true,
		"lejdd.fr":            true,
		"valeursactuelles.com": true,
		"europe1.fr":          true,
		"bvoltaire.fr":        true,
		"fdesouche.com":       true,
		"frontieresmedia.fr":  true,
		"google.com":          true,
		"msn.com":             true,
		"bing.com":            true,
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

// EnrichWithWebResearch interroge en priorité Bing News RSS (vraies URLs éditeurs
// directes → lecture intégrale gratuite des articles sans paywall), puis bascule
// sur Google News RSS si Bing ne renvoie aucun résultat.
func EnrichWithWebResearch(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, sourceMaterial string, resolver *config.Resolver) string {
	queries := generateWebSearchQueries(ctx, keyPool, clusterTitle, sourceMaterial, resolver)
	if len(queries) == 0 {
		return ""
	}
	client := &http.Client{
		Timeout:       webSearchReqTimeout,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	block := fetchAndFormatBingNewsWithClient(ctx, client, bingNewsRSSBase, queries)
	if strings.TrimSpace(block) != "" {
		return block
	}
	return fetchAndFormatGoogleNewsWithClient(ctx, client, googleNewsRSSBase, queries)
}

func hasProtestOrPoliceKeywords(text string) bool {
	low := strings.ToLower(text)
	for _, kw := range []string{"manifestation", "manif", "interpellation", "préfecture", "prefecture", "police", "crs", "grève", "greve", "cortège", "cortege", "violences policières", "violences policieres"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

func hasAttackOrThreatKeywords(text string) bool {
	low := strings.ToLower(text)
	for _, kw := range []string{"attentat", "attaque", "terrorisme", "complot", "menace", "cible", "siège", "siege", "agression", "assassinat", "meurtre"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

func generateWebSearchQueries(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, sourceMaterial string, resolver *config.Resolver) []string {
	fallback := fallbackSearchQueries(clusterTitle)
	if len(keyPool) == 0 {
		return fallback
	}

	extraGuidelines := ""
	extraNum := 3
	headSample := clusterTitle + " " + truncateRunes(sourceMaterial, 400)
	if hasProtestOrPoliceKeywords(headSample) {
		extraGuidelines += fmt.Sprintf("\n%d. OBLIGATOIRE (sujet mobilisation/police) : ajoute une requête dédiée aux comptages et rapports indépendants (syndicats organisateurs LDH Amnesty comptage).", extraNum)
		extraNum++
	}
	if hasAttackOrThreatKeywords(headSample) {
		extraGuidelines += fmt.Sprintf("\n%d. OBLIGATOIRE (sujet attentat/menace/attaque) : ajoute une requête dédiée au profil idéologique ou politique des suspects (extrême droite ultradroite néonazi profil suspects) et aux anciens projets d'attentat ou menaces visant la même cible.", extraNum)
	}

	user := fmt.Sprintf(
		"Génère 2 à 3 requêtes courtes en français (4 à 8 mots chacune) pour rechercher sur l'actualité :\n"+
			"1. Les réactions officielles (ministre, gouvernement, police, parti concerné) et d'autres sources médias sur le fait du jour.\n"+
			"2. Uniquement des précédents de MÊME NATURE visant la même cible ou le même dossier (ex : anciens projets d'attentat ou menaces contre le même parti) — jamais des polémiques génériques sans rapport sur un ministre.%s\n\n"+
			"Sujet : %s\nExtrait : %s\n\n"+
			"Réponds UNIQUEMENT par un tableau JSON de 2 ou 3 chaînes, sans commentaire.",
		extraGuidelines, strings.TrimSpace(clusterTitle), truncateRunes(sourceMaterial, 700),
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
	out := []string{
		clean,
		clean + " précédent",
	}
	if hasProtestOrPoliceKeywords(clusterTitle) {
		out = append(out, clean+" syndicats organisateurs LDH Amnesty comptage")
	}
	if hasAttackOrThreatKeywords(clusterTitle) && len(out) < 3 {
		out = append(out, clean+" extrême droite ultradroite profil suspects")
	}
	return out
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
	var sb strings.Builder
	sb.WriteString("\n\n=== RECHERCHE WEB MULTI-SOURCES & ANTÉCÉDENTS ===\n")
	for _, it := range fullTexts {
		datePart := it.PubDate
		if datePart == "" {
			datePart = "récent"
		}
		trust := classifyDomainTrust(it.Link)
		sb.WriteString(fmt.Sprintf("\n=== ARTICLE COMPLET RÉCUPÉRÉ (%s | %s | confiance=%s) ===\nTitre : %s\n%s\n", it.Source, datePart, trust, it.Title, it.FullText))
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
			trust := classifyDomainTrust(it.Link)
			if it.Snippet != "" {
				sb.WriteString(fmt.Sprintf("- [%s | %s | confiance=%s] %s — %s\n", datePart, it.Source, trust, it.Title, it.Snippet))
			} else {
				sb.WriteString(fmt.Sprintf("- [%s | %s | confiance=%s] %s\n", datePart, it.Source, trust, it.Title))
			}
		}
	}
	writeGroup("Actualité & réactions officielles :", actu)
	writeGroup("Antécédents & contexte historique :", prev)
	return sb.String()
}
