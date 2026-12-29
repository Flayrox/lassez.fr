package nodes

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const (
	mediaSelectModel       = "gemini-3.5-flash-lite"
	mediaSelectMaxCands    = 5
	mediaSelectMaxThumb    = 1536 << 10 // 1.5 Mo max par vignette envoyée à Flash Lite
	mediaSelectHTTPTimeout = 10 * time.Second
)

var (
	// mediaSelectModels fixe la cascade vision gratuite : Flash Lite en priorité
	// (500 RPD/clé), puis escalade automatique vers 3.8 Flash / Helium / Hydrogen
	// en cas de 503, 429 ou JSON invalide.
	mediaSelectModels = []string{
		mediaSelectModel,
		"gemini-3.8-flash",
		"gemini-helium",
		"gemini-4-hydrogen",
	}
	mediaSelectRESTBase   = geminiRESTBase
	mediaSelectRetryDelay = 400 * time.Millisecond
)

// MediaSelection représente l'illustration choisie et la liste complète
// des candidates propres (utilisée par les boutons Discord 🔄 Autre image).
type MediaSelection struct {
	URL        string   `json:"image_url"`
	Candidates []string `json:"image_candidates"`
	Reason     string   `json:"reason,omitempty"`
}

var (
	ogImageRe     = regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)\s*=\s*["'](?:og:image|twitter:image)["'][^>]+content\s*=\s*["']([^"']+)["']`)
	ogImageAltRe  = regexp.MustCompile(`(?is)<meta[^>]+content\s*=\s*["']([^"']+)["'][^>]+(?:property|name)\s*=\s*["'](?:og:image|twitter:image)["']`)
	bingMurlRe    = regexp.MustCompile(`(?i)&quot;murl&quot;:&quot;(https?://[^&]+?)&quot;`)
	bingMurlRawRe = regexp.MustCompile(`(?i)"murl"\s*:\s*"(https?://[^"]+)"`)

	watermarkKeywords = []string{
		"gettyimages", "getty", "shutterstock", "alamy", "istockphoto", "istock",
		"123rf", "dreamstime", "depositphotos", "abacapress", "sipa.com", "afpforum",
		"stockcake", "vecteezy", "freepik", "adobestock", "ftcdn.net",
	}

	// Domaines stock / lifestyle génériques peu pertinents pour l'actualité politique.
	lowQualityImageHosts = []string{
		"ftcdn.net", "journaldesfemmes.fr", "doctissimo.fr", "linternaute.com",
		"aufeminin.com", "topsante.com", "santeplusmag.com", "wikiberal.org",
	}

	stalePressYearRe = regexp.MustCompile(`/20(?:1[0-9]|2[0-3])/(?:0[1-9]|1[0-2])(?:/|$)`)

	// Domaines médias en quarantaine (extrême droite / désinformation) exclus aussi pour les photos.
	quarantinedImageHosts = []string{
		"valeursactuelles.com", "cnews.fr", "lejdd.fr", "bvoltaire.fr",
		"fdesouche.com", "frontieresmedia.fr", "europe1.fr",
	}
)

// isCleanCandidateImageURL rejette watermarks, SVG/ICO, logos évidents et domaines bannis.
func isCleanCandidateImageURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" {
		return false
	}
	lower := strings.ToLower(u)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	parsed, err := url.Parse(u)
	if err != nil || parsed.Host == "" {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	for _, b := range bannedDomains {
		if host == b || strings.HasSuffix(host, "."+b) {
			return false
		}
	}
	for _, q := range quarantinedImageHosts {
		if host == q || strings.HasSuffix(host, "."+q) {
			return false
		}
	}
	for _, lq := range lowQualityImageHosts {
		if host == lq || strings.HasSuffix(host, "."+lq) {
			return false
		}
	}
	for _, wm := range watermarkKeywords {
		if strings.Contains(lower, wm) {
			return false
		}
	}
	pathLower := strings.ToLower(parsed.Path)
	if stalePressYearRe.MatchString(pathLower) {
		return false
	}
	for _, badExt := range []string{".svg", ".ico", ".bmp"} {
		if strings.HasSuffix(pathLower, badExt) {
			return false
		}
	}
	for _, badToken := range []string{"/logo", "favicon", "avatar", "emoji", "sprite", "1x1", "placeholder"} {
		if strings.Contains(pathLower, badToken) {
			return false
		}
	}
	return true
}

func isVideoMediaURL(raw string) bool {
	low := strings.ToLower(strings.Split(strings.TrimSpace(raw), "?")[0])
	return strings.HasSuffix(low, ".mp4") || strings.HasSuffix(low, ".webm")
}

// extractOGImageURL extrait og:image / twitter:image d'une page HTML.
func extractOGImageURL(pageHTML string) string {
	for _, re := range []*regexp.Regexp{ogImageRe, ogImageAltRe} {
		if m := re.FindStringSubmatch(pageHTML); len(m) >= 2 {
			u := html.UnescapeString(strings.TrimSpace(m[1]))
			if isCleanCandidateImageURL(u) {
				return u
			}
		}
	}
	return ""
}

// parseWikimediaImageURLs extrait des photos Wikimedia Commons (>= 600px de large).
func parseWikimediaImageURLs(raw []byte, limit int) []string {
	var parsed struct {
		Query struct {
			Pages map[string]struct {
				Title     string `json:"title"`
				ImageInfo []struct {
					URL      string `json:"url"`
					ThumbURL string `json:"thumburl"`
					Width    int    `json:"width"`
					Height   int    `json:"height"`
					Mime     string `json:"mime"`
				} `json:"imageinfo"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil
	}
	var out []string
	for _, p := range parsed.Query.Pages {
		if len(p.ImageInfo) == 0 {
			continue
		}
		info := p.ImageInfo[0]
		mime := strings.ToLower(info.Mime)
		if !strings.HasPrefix(mime, "image/") || strings.Contains(mime, "svg") || strings.Contains(mime, "tiff") {
			continue
		}
		if info.Width > 0 && info.Width < 600 {
			continue
		}
		cand := info.ThumbURL
		if cand == "" {
			cand = info.URL
		}
		if isCleanCandidateImageURL(cand) {
			out = append(out, cand)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

// parseBingImageURLs extrait les URLs directes (murl) d'une page Bing Images.
func parseBingImageURLs(pageHTML string, limit int) []string {
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		u := strings.ReplaceAll(html.UnescapeString(strings.TrimSpace(raw)), `\/`, `/`)
		if seen[u] || !isCleanCandidateImageURL(u) {
			return
		}
		seen[u] = true
		out = append(out, u)
	}
	for _, re := range []*regexp.Regexp{bingMurlRe, bingMurlRawRe} {
		matches := re.FindAllStringSubmatch(pageHTML, limit*3)
		for _, m := range matches {
			if len(m) >= 2 {
				add(m[1])
				if len(out) >= limit {
					return out
				}
			}
		}
	}
	return out
}

// collectMediaCandidates assemble jusqu'à mediaSelectMaxCands URLs propres
// (radar @AlertesInfos/@ImpactMediaFR -> og:image -> Wikimedia -> Bing Images).
func collectMediaCandidates(ctx context.Context, client *http.Client, queries []string, articleURL string, radarMediaURLs []string) []string {
	seen := map[string]bool{}
	var cands []string
	add := func(u string) {
		u = strings.TrimSpace(u)
		if u == "" || seen[u] || len(cands) >= mediaSelectMaxCands {
			return
		}
		if !isVideoMediaURL(u) && !isCleanCandidateImageURL(u) {
			return
		}
		seen[u] = true
		cands = append(cands, u)
	}

	// 1. Clips vidéo .mp4 directs du Radar uniquement (pas de photos statiques copiées de comptes Twitter).
	for _, u := range radarMediaURLs {
		if isVideoMediaURL(u) {
			add(u)
		}
	}

	// 2. og:image de l'article source
	if strings.HasPrefix(articleURL, "http") && len(cands) < mediaSelectMaxCands {
		if body, err := fetchSmallHTML(ctx, client, articleURL); err == nil {
			if og := extractOGImageURL(body); og != "" {
				add(og)
			}
		}
	}

	// 3. Bing Images (vraies photos d'actualité / presse) sur queries[0] puis queries[1]
	for i, q := range queries {
		if i >= 2 || len(cands) >= mediaSelectMaxCands {
			break
		}
		q = strings.TrimSpace(q)
		if q == "" {
			continue
		}
		bingURL := "https://www.bing.com/images/search?q=" + url.QueryEscape(q) + "&form=HDRSC2&first=1"
		if body, err := fetchSmallHTML(ctx, client, bingURL); err == nil {
			for _, u := range parseBingImageURLs(body, mediaSelectMaxCands-len(cands)) {
				add(u)
			}
		}
	}

	// 4. Wikimedia Commons en dernier recours uniquement si moins de 2 candidates trouvées.
	if len(cands) < 2 {
		for _, q := range queries {
			if len(cands) >= mediaSelectMaxCands {
				break
			}
			q = strings.TrimSpace(q)
			if q == "" {
				continue
			}
			wikiURL := "https://commons.wikimedia.org/w/api.php?action=query&generator=search&gsrnamespace=6&gsrlimit=6&prop=imageinfo&iiprop=url|size|mime&iiurlwidth=1200&format=json&gsrsearch=" + url.QueryEscape(q)
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, wikiURL, nil)
			if err != nil {
				continue
			}
			req.Header.Set("User-Agent", "LAssezBot/2.0 (+https://lassez.fr)")
			resp, err := client.Do(req)
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				for _, u := range parseWikimediaImageURLs(data, mediaSelectMaxCands-len(cands)) {
					add(u)
				}
			}
		}
	}

	return cands
}

func fetchSmallHTML(ctx context.Context, client *http.Client, target string) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, mediaSelectHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, target, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/2.0; +https://lassez.fr)")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func downloadImageThumb(ctx context.Context, client *http.Client, target string) ([]byte, string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, mediaSelectHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, target, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/2.0; +https://lassez.fr)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	mimeType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	switch mimeType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return nil, "", fmt.Errorf("mime non supporté: %s", mimeType)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, mediaSelectMaxThumb+1))
	if err != nil {
		return nil, "", err
	}
	if len(data) < 4096 || int64(len(data)) > mediaSelectMaxThumb {
		return nil, "", fmt.Errorf("taille hors bornes (%d)", len(data))
	}
	return data, mimeType, nil
}

type mediaChoiceResp struct {
	BestIndex int    `json:"best_index"`
	Reason    string `json:"reason"`
}

func parseMediaChoiceJSON(raw string, count int) (int, string, error) {
	var parsed mediaChoiceResp
	if err := json.Unmarshal([]byte(stripMarkdownFences(raw)), &parsed); err != nil {
		return -1, "", err
	}
	if parsed.BestIndex < -1 || parsed.BestIndex >= count {
		return -1, "", fmt.Errorf("index hors bornes: %d", parsed.BestIndex)
	}
	return parsed.BestIndex, strings.TrimSpace(parsed.Reason), nil
}

// filterRecentlyUsedImages retire les URLs déjà utilisées dans les derniers signaux,
// mais garde la liste originale en repli si toutes sont déjà passées (pour ne jamais laisser sans image).
func filterRecentlyUsedImages(urls []string, recent map[string]bool) []string {
	if len(urls) == 0 || len(recent) == 0 {
		return urls
	}
	fresh := make([]string, 0, len(urls))
	for _, u := range urls {
		if !recent[strings.TrimSpace(u)] {
			fresh = append(fresh, u)
		}
	}
	if len(fresh) == 0 {
		return urls
	}
	return fresh
}

func sortBankItemsFreshFirst(items []store.MediaBankItem, recent map[string]bool) []store.MediaBankItem {
	if len(items) <= 1 || len(recent) == 0 {
		return items
	}
	fresh := make([]store.MediaBankItem, 0, len(items))
	used := make([]store.MediaBankItem, 0, len(items))
	for _, it := range items {
		if recent[strings.TrimSpace(it.PublicURL)] {
			used = append(used, it)
		} else {
			fresh = append(fresh, it)
		}
	}
	return append(fresh, used...)
}

// SelectBestMedia sélectionne une vraie photo (ou clip .mp4 du radar @AlertesInfos/@ImpactMediaFR,
// ou image de la banque locale) via 1 seul appel multimodal gemini-3.5-flash-lite.
func SelectBestMedia(ctx context.Context, keyPool []NamedAPIKey, headline, body string, queries []string, articleURL string, radarMediaURLs []string, bankItems []store.MediaBankItem, recentImageURLs map[string]bool, visualMemoryBlock string, resolver *config.Resolver) *MediaSelection {
	client := &http.Client{
		Timeout:       mediaSelectHTTPTimeout,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	cands := filterRecentlyUsedImages(collectMediaCandidates(ctx, client, queries, articleURL, radarMediaURLs), recentImageURLs)
	bankItems = sortBankItemsFreshFirst(bankItems, recentImageURLs)

	// Si un clip vidéo .mp4 direct vient du radar (@AlertesInfos/@ImpactMediaFR), on le prend directement.
	for _, u := range cands {
		if isVideoMediaURL(u) {
			return &MediaSelection{URL: u, Candidates: cands, Reason: "clip vidéo direct du radar"}
		}
	}

	// Télécharge les vignettes web + ajoute jusqu'à 2 images locales vérifiées (priorité contexte/camp).
	type thumb struct {
		url   string
		mime  string
		data  []byte
		label string
	}
	var thumbs []thumb
	seenURL := map[string]bool{}

	for i, bi := range bankItems {
		if i >= 2 || len(thumbs) >= mediaSelectMaxCands {
			break
		}
		if strings.TrimSpace(bi.PublicURL) == "" || seenURL[bi.PublicURL] {
			continue
		}
		var data []byte
		var mime string
		if bi.LocalPath != "" {
			if raw, err := os.ReadFile(bi.LocalPath); err == nil && len(raw) >= 2048 && int64(len(raw)) <= mediaSelectMaxThumb {
				ext := strings.ToLower(filepath.Ext(bi.LocalPath))
				switch ext {
				case ".jpg", ".jpeg":
					mime = "image/jpeg"
				case ".png":
					mime = "image/png"
				case ".webp":
					mime = "image/webp"
				}
				if mime != "" {
					data = raw
				}
			}
		}
		if len(data) == 0 {
			if d, m, err := downloadImageThumb(ctx, client, bi.PublicURL); err == nil {
				data, mime = d, m
			}
		}
		if len(data) == 0 {
			continue
		}
		lbl := fmt.Sprintf("[BANQUE LOCALE | %s | camp=%s", bi.Subject, bi.Camp)
		if bi.Mood != "" {
			lbl += " | mood=" + bi.Mood
		}
		if bi.ContextTags != "" {
			lbl += " | tags=" + truncateRunes(bi.ContextTags, 60)
		}
		lbl += "]"
		seenURL[bi.PublicURL] = true
		thumbs = append(thumbs, thumb{url: bi.PublicURL, mime: mime, data: data, label: lbl})
	}

	for _, u := range cands {
		if len(thumbs) >= mediaSelectMaxCands {
			break
		}
		if seenURL[u] {
			continue
		}
		data, mime, err := downloadImageThumb(ctx, client, u)
		if err != nil {
			continue
		}
		seenURL[u] = true
		thumbs = append(thumbs, thumb{url: u, mime: mime, data: data, label: "[WEB / ARTICLE]"})
	}
	if len(thumbs) == 0 {
		return nil
	}

	validURLs := make([]string, len(thumbs))
	for i, th := range thumbs {
		validURLs[i] = th.url
	}
	// Si aucune clé Gemini dispo, garde simplement la 1re candidate propre.
	if len(keyPool) == 0 {
		return &MediaSelection{URL: validURLs[0], Candidates: validURLs}
	}

	memSection := ""
	if strings.TrimSpace(visualMemoryBlock) != "" {
		memSection = "\n\n" + strings.TrimSpace(visualMemoryBlock)
	}
	parts := []any{
		map[string]any{
			"text": fmt.Sprintf(
				"Tu es le directeur photo de L'Assez, média engagé à gauche sociale et populaire. "+
					"Choisis LA meilleure image (index 0 à %d) pour illustrer ce post.\n"+
					"Charte visuelle STRICTE :\n"+
					"- COHÉRENCE DE CONTEXTE OBLIGATOIRE : si le post parle d'un événement précis (ex. un meeting de Mélenchon, un débat à l'Assemblée, une manif), choisis une photo prise dans CE MÊME contexte ou un cadre cohérent (scène de meeting, foule, pupitre), JAMAIS une photo hors-sujet (randonnée, vacances, studio déconnecté).\n"+
					"- ASYMÉTRIE ÉDITORIALE ASSUMÉE :\n"+
					"  * Pour notre camp / alliés (Mélenchon, Bompard, Panot, Guetté, Aubry, LFI, NPA, syndicats, ONG, Zohran Mamdani) : valorise ! Portraits souriants, posés, dignes, haute qualité, meeting avec salle pleine et énergie populaire. Si une image [BANQUE LOCALE] camp=ally correspond au sujet et au contexte, privilégie-la.\n"+
					"  * Pour le camp adverse (Macron, Attal, Édouard Philippe, David Lisnard, Wauquiez, Nuñez, Retailleau, Marine Le Pen, Bardella, Netanyahou, Trump) : ne prends jamais une photo flatteuse de com' officielle. Privilégie les expressions crispées, tendues, grimaçantes, fermées ou peu avantageuses ; et pour leurs meetings, privilégie absolument un plan montrant une salle vide ou clairsemée (ou une image [BANQUE LOCALE] camp=opponent taggée vide/moche).\n"+
					"- Sujet vie quotidienne / infrastructure / terrain (aéroport, hôpital, SNCF, manif, drame) : vraie photo d'ambiance réelle du lieu ou de la foule sans texte incrusté.\n"+
					"- REJETTE (best_index = -1) si toutes ont un watermark, un logo seul, un bandeau texte d'un autre média, une capture UI terne, sont floues ou hors-sujet.%s\n"+
					"Réponds UNIQUEMENT en JSON : {\"best_index\": <int>, \"reason\": \"<1 phrase>\"}.\n\n"+
					"Titre : %s\nTexte : %s",
				len(thumbs)-1, memSection, strings.TrimSpace(headline), truncateRunes(body, 280),
			),
		},
	}
	for i, th := range thumbs {
		parts = append(parts,
			map[string]any{"text": fmt.Sprintf("Image %d %s :", i, th.label)},
			map[string]any{"inlineData": map[string]any{"mimeType": th.mime, "data": base64.StdEncoding.EncodeToString(th.data)}},
		)
	}
	bestIdx, reason, _, ok := selectMediaWithFallback(ctx, keyPool, parts, len(validURLs))
	if !ok {
		log.Printf("[MediaSelect] ⚠️ Tous les modèles vision ont échoué — repli première candidate propre.")
		return &MediaSelection{URL: validURLs[0], Candidates: validURLs}
	}
	if bestIdx == -1 {
		// Second tir automatique sur les requêtes secondaires (queries[1:]) en excluant
		// les URLs déjà rejetées : évite de publier sans image quand le tir 1 tombe sur
		// des plateaux TV ou des watermarks (ex: #579, #581).
		if len(queries) > 1 && ctx.Err() == nil {
			retryCands := collectMediaCandidates(ctx, client, queries[1:], "", nil)
			var retryThumbs []thumb
			for _, u := range retryCands {
				if len(retryThumbs) >= mediaSelectMaxCands {
					break
				}
				if seenURL[u] || isVideoMediaURL(u) {
					continue
				}
				data, mime, err := downloadImageThumb(ctx, client, u)
				if err != nil {
					continue
				}
				seenURL[u] = true
				retryThumbs = append(retryThumbs, thumb{url: u, mime: mime, data: data, label: "[WEB / TIR 2]"})
			}
			if len(retryThumbs) > 0 {
				retryURLs := make([]string, len(retryThumbs))
				retryParts := []any{
					map[string]any{
						"text": fmt.Sprintf(
							"Tu es le directeur photo de L'Assez. Tir 1 rejeté (%s). "+
								"Choisis LA meilleure image propre (index 0 à %d) parmi ces nouvelles candidates issues des requêtes secondaires.%s\n"+
								"Même charte : cohérence sujet/camp, zéro watermark, zéro bandeau média concurrent, zéro logo seul, zéro image floue. Sinon best_index = -1.\n"+
								"Réponds UNIQUEMENT en JSON : {\"best_index\": <int>, \"reason\": \"<1 phrase>\"}.\n\n"+
								"Titre : %s\nTexte : %s",
							reason, len(retryThumbs)-1, memSection, strings.TrimSpace(headline), truncateRunes(body, 280),
						),
					},
				}
				for i, th := range retryThumbs {
					retryURLs[i] = th.url
					retryParts = append(retryParts,
						map[string]any{"text": fmt.Sprintf("Image %d %s :", i, th.label)},
						map[string]any{"inlineData": map[string]any{"mimeType": th.mime, "data": base64.StdEncoding.EncodeToString(th.data)}},
					)
				}
				rIdx, rReason, _, rOK := selectMediaWithFallback(ctx, keyPool, retryParts, len(retryURLs))
				if rOK && rIdx >= 0 && rIdx < len(retryURLs) {
					log.Printf("[MediaSelect] 🔁 Tir 2 réussi → index %d (%s)", rIdx, rReason)
					return &MediaSelection{URL: retryURLs[rIdx], Candidates: append(validURLs, retryURLs...), Reason: rReason}
				}
				log.Printf("[MediaSelect] ⏭️ Tir 2 également rejeté (%s).", rReason)
			}
		}
		log.Printf("[MediaSelect] ⏭️ Aucune image propre retenue (%s).", reason)
		return &MediaSelection{URL: "", Candidates: validURLs, Reason: reason}
	}
	return &MediaSelection{URL: validURLs[bestIdx], Candidates: validURLs, Reason: reason}
}

func selectMediaWithFallback(ctx context.Context, keyPool []NamedAPIKey, parts []any, numURLs int) (int, string, string, bool) {
	if len(keyPool) == 0 || numURLs <= 0 {
		return 0, "", "", false
	}
	for _, model := range mediaSelectModels {
		maxAttempts := 1
		if !isGemini4Model(model) {
			maxAttempts = 2
			if len(keyPool) < maxAttempts {
				maxAttempts = len(keyPool)
			}
		}

		genCfg := map[string]any{
			"temperature":      0.1,
			"maxOutputTokens":  256,
			"responseMimeType": "application/json",
		}
		if isGemini4Model(model) {
			genCfg["maxOutputTokens"] = 4096
			genCfg["thinkingConfig"] = map[string]any{"thinkingLevel": "low"}
		}
		payload, err := json.Marshal(map[string]any{
			"contents":         []any{map[string]any{"parts": parts}},
			"generationConfig": genCfg,
		})
		if err != nil {
			continue
		}

		triedKeys := map[int]bool{}
		for attempt := 0; attempt < maxAttempts; attempt++ {
			if ctx.Err() != nil {
				return 0, "", "", false
			}
			key, ok := globalQuota.reserveModelSlot(keyPool, model, triedKeys)
			if !ok {
				break
			}
			triedKeys[key.Index] = true

			endpoint := fmt.Sprintf("%s/models/%s:generateContent?key=%s", mediaSelectRESTBase, url.PathEscape(model), url.QueryEscape(key.Key))
			cCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
			globalQuota.limiterForKey(key.Index, model).Wait()
			req, err := http.NewRequestWithContext(cCtx, http.MethodPost, endpoint, bytes.NewReader(payload))
			if err != nil {
				cancel()
				globalQuota.releaseKey(key.Index, model)
				continue
			}
			req.Header.Set("Content-Type", "application/json")
			resp, err := geminiHTTPClient.Do(req)
			if err != nil {
				cancel()
				globalQuota.releaseKey(key.Index, model)
				log.Printf("[MediaSelect] ⚠️ %s (clé #%d) erreur réseau (%v) — essai suivant.", model, key.Index, err)
				sleepMediaSelectRetry(ctx, attempt+1 < maxAttempts)
				continue
			}
			respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
			_ = resp.Body.Close()
			cancel()

			if resp.StatusCode != http.StatusOK {
				errMsg := fmt.Errorf("media select HTTP %d: %s", resp.StatusCode, truncateRunes(string(respBytes), 120))
				if isDailyQuotaError(errMsg) || isTransientQuotaOrUnavailableError(errMsg) {
					globalQuota.recordSlotFailure(key.Index, model, errMsg)
				} else {
					globalQuota.releaseKey(key.Index, model)
				}
				log.Printf("[MediaSelect] ⚠️ %s (clé #%d) HTTP %d — nouvel essai / modèle suivant.", model, key.Index, resp.StatusCode)
				sleepMediaSelectRetry(ctx, attempt+1 < maxAttempts)
				continue
			}

			rawText := extractVisionText(respBytes)
			bestIdx, reason, parseErr := parseMediaChoiceJSON(rawText, numURLs)
			if parseErr != nil {
				log.Printf("[MediaSelect] ⚠️ %s (clé #%d) JSON invalide (%v) — essai suivant.", model, key.Index, parseErr)
				sleepMediaSelectRetry(ctx, attempt+1 < maxAttempts)
				continue
			}
			log.Printf("[MediaSelect] ✅ Sélection via %s (clé #%d) → index %d (%s)", model, key.Index, bestIdx, reason)
			return bestIdx, reason, model, true
		}
	}
	return 0, "", "", false
}

func sleepMediaSelectRetry(ctx context.Context, shouldSleep bool) {
	if !shouldSleep || mediaSelectRetryDelay <= 0 {
		return
	}
	t := time.NewTimer(mediaSelectRetryDelay)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
