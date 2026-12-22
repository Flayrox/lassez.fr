package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

var (
	xStatusURLRe = regexp.MustCompile(`(?i)^https?://(?:www\.|mobile\.)?(?:x|twitter)\.com/([A-Za-z0-9_]+)/status/(\d+)`)
	inlineURLRe  = regexp.MustCompile(`https?://[^\s<>"'\)\]]+`)
)

// parseXStatusURL extrait (handle, statusID, true) depuis un lien x.com ou twitter.com.
func parseXStatusURL(raw string) (handle, statusID string, ok bool) {
	m := xStatusURLRe.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) < 3 {
		return "", "", false
	}
	return m[1], m[2], true
}

func isIgnoredSocialHost(host string) bool {
	h := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(host), "www."))
	switch h {
	case "x.com", "mobile.x.com", "twitter.com", "mobile.twitter.com",
		"pic.twitter.com", "pic.x.com", "pbs.twimg.com", "video.twimg.com":
		return true
	}
	return false
}

// extractExternalURLsFromText extrait les URLs externes candidates d'un tweet (en ignorant
// les liens internes X/Twitter/médias).
func extractExternalURLsFromText(text string) []string {
	matches := inlineURLRe.FindAllString(text, -1)
	seen := map[string]bool{}
	var out []string
	for _, m := range matches {
		u := strings.TrimRight(strings.TrimSpace(m), ".,;:!?)")
		if u == "" || seen[u] {
			continue
		}
		parsed, err := url.Parse(u)
		if err != nil || parsed.Host == "" {
			continue
		}
		if isIgnoredSocialHost(parsed.Host) {
			continue
		}
		seen[u] = true
		out = append(out, u)
		if len(out) >= 3 {
			break
		}
	}
	return out
}

// resolveRedirectURL suit une redirection courte (t.co) avec un client protégé SSRF.
func resolveRedirectURL(ctx context.Context, httpClient *http.Client, rawURL string) string {
	u := strings.TrimSpace(rawURL)
	parsed, err := url.Parse(u)
	if err != nil {
		return u
	}
	if !strings.EqualFold(parsed.Host, "t.co") {
		return u
	}
	rCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(rCtx, http.MethodGet, u, nil)
	if err != nil {
		return u
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/2.0; +https://lassez.fr)")
	resp, err := httpClient.Do(req)
	if err != nil {
		return u
	}
	finalURL := resp.Request.URL.String()
	_ = resp.Body.Close()
	if fp, err := url.Parse(finalURL); err == nil && !isIgnoredSocialHost(fp.Host) {
		return finalURL
	}
	return ""
}

type fxTweetPayload struct {
	Code  int `json:"code"`
	Tweet struct {
		Text   string `json:"text"`
		Author struct {
			Name       string `json:"name"`
			ScreenName string `json:"screen_name"`
		} `json:"author"`
		Quote *struct {
			Text   string `json:"text"`
			Author struct {
				Name       string `json:"name"`
				ScreenName string `json:"screen_name"`
			} `json:"author"`
		} `json:"quote"`
		Media struct {
			Photos []struct {
				URL string `json:"url"`
			} `json:"photos"`
			Videos []struct {
				URL          string `json:"url"`
				ThumbnailURL string `json:"thumbnail_url"`
			} `json:"videos"`
		} `json:"media"`
	} `json:"tweet"`
}

func parseFXTweetJSON(raw []byte) (title, content string, mediaURLs []string, videoURL string, err error) {
	var p fxTweetPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", "", nil, "", err
	}
	if strings.TrimSpace(p.Tweet.Text) == "" && (p.Tweet.Quote == nil || strings.TrimSpace(p.Tweet.Quote.Text) == "") {
		return "", "", nil, "", fmt.Errorf("tweet vide ou inaccessible")
	}
	authorLabel := strings.TrimSpace(p.Tweet.Author.ScreenName)
	if authorLabel == "" {
		authorLabel = strings.TrimSpace(p.Tweet.Author.Name)
	}
	title = truncateRunes(strings.ReplaceAll(strings.TrimSpace(p.Tweet.Text), "\n", " "), 120)
	if title == "" && p.Tweet.Quote != nil {
		title = truncateRunes(strings.ReplaceAll(strings.TrimSpace(p.Tweet.Quote.Text), "\n", " "), 120)
	}
	var sb strings.Builder
	if authorLabel != "" {
		sb.WriteString("Post de @" + authorLabel + " :\n")
	}
	sb.WriteString(strings.TrimSpace(p.Tweet.Text))
	if p.Tweet.Quote != nil && strings.TrimSpace(p.Tweet.Quote.Text) != "" {
		qa := strings.TrimSpace(p.Tweet.Quote.Author.ScreenName)
		if qa == "" {
			qa = strings.TrimSpace(p.Tweet.Quote.Author.Name)
		}
		sb.WriteString("\n\nTweet cité")
		if qa != "" {
			sb.WriteString(" (@" + qa + ")")
		}
		sb.WriteString(" :\n" + strings.TrimSpace(p.Tweet.Quote.Text))
	}
	for _, v := range p.Tweet.Media.Videos {
		if u := strings.TrimSpace(v.URL); u != "" {
			mediaURLs = append(mediaURLs, u)
			if videoURL == "" {
				videoURL = u
			}
		}
		if u := strings.TrimSpace(v.ThumbnailURL); u != "" {
			mediaURLs = append(mediaURLs, u)
		}
	}
	for _, ph := range p.Tweet.Media.Photos {
		if u := strings.TrimSpace(ph.URL); u != "" {
			mediaURLs = append(mediaURLs, u)
		}
	}
	return title, sb.String(), mediaURLs, videoURL, nil
}

// FetchLinkContext extrait le texte complet (en suivant automatiquement tout lien d'article
// contenu dans un tweet et en analysant les clips vidéo .mp4 via Hydrogen/Helium)
// d'un lien X/Twitter ou d'un article web envoyé dans #desk-contexte.
func FetchLinkContext(ctx context.Context, keyPool []NamedAPIKey, rawURL string, resolver *config.Resolver) (title, content string, mediaURLs []string, err error) {
	u := strings.TrimSpace(rawURL)
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return "", "", nil, fmt.Errorf("URL http(s) invalide")
	}
	if _, err := url.ParseRequestURI(u); err != nil {
		return "", "", nil, err
	}

	httpClient := &http.Client{
		Timeout:       15 * time.Second,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}

	if handle, statusID, ok := parseXStatusURL(u); ok {
		apiURL := fmt.Sprintf("https://api.fxtwitter.com/%s/status/%s", url.PathEscape(handle), url.PathEscape(statusID))
		reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, apiURL, nil)
		if err != nil {
			return "", "", nil, err
		}
		req.Header.Set("User-Agent", "LAssezBot/2.0 (+https://lassez.fr)")
		resp, err := httpClient.Do(req)
		if err != nil {
			return "", "", nil, err
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return "", "", nil, fmt.Errorf("fxtwitter HTTP %d", resp.StatusCode)
		}
		var videoURL string
		title, content, mediaURLs, videoURL, err = parseFXTweetJSON(body)
		if err != nil {
			return "", "", nil, err
		}
		// Suivi automatique du premier lien externe présent dans le tweet ou son tweet cité.
		for _, candidate := range extractExternalURLsFromText(content) {
			resolved := resolveRedirectURL(ctx, httpClient, candidate)
			if resolved == "" {
				continue
			}
			fullText, fErr := fetchFullContent(ctx, resolved)
			if fErr == nil && len(strings.TrimSpace(fullText)) >= 120 {
				content += "\n\n[ARTICLE LIÉ : " + resolved + "]\n" + truncateRunes(strings.TrimSpace(fullText), 4500)
				lines := strings.SplitN(strings.TrimSpace(fullText), "\n", 2)
				if firstLine := strings.TrimSpace(lines[0]); len(firstLine) >= 12 {
					title = truncateRunes(firstLine, 140)
				}
				if htmlStr, hErr := fetchSmallHTML(ctx, httpClient, resolved); hErr == nil {
					if og := extractOGImageURL(htmlStr); og != "" {
						mediaURLs = append([]string{og}, mediaURLs...)
					}
				}
				break
			}
		}
		// Analyse multimodale prioritaire sur le clip vidéo (Hydrogen -> Helium).
		if videoURL != "" && len(keyPool) > 0 {
			if caption, vErr := AnalyzeMediaURL(ctx, keyPool, videoURL, content, resolver); vErr == nil && strings.TrimSpace(caption) != "" {
				content += "\n\n[ANALYSE VIDÉO]\n" + caption
			}
		} else if len(mediaURLs) > 0 && len(keyPool) > 0 && !isVideoMediaURL(mediaURLs[0]) {
			if caption, vErr := AnalyzeMediaURL(ctx, keyPool, mediaURLs[0], content, resolver); vErr == nil && strings.TrimSpace(caption) != "" {
				content += "\n\n[ANALYSE IMAGE]\n" + caption
			}
		}
		return title, content, mediaURLs, nil
	}

	// Article web classique
	fullText, fErr := fetchFullContent(ctx, u)
	if fErr != nil {
		return "", "", nil, fErr
	}
	if htmlStr, hErr := fetchSmallHTML(ctx, httpClient, u); hErr == nil {
		if og := extractOGImageURL(htmlStr); og != "" {
			mediaURLs = append(mediaURLs, og)
		}
	}
	lines := strings.SplitN(strings.TrimSpace(fullText), "\n", 2)
	title = truncateRunes(strings.TrimSpace(lines[0]), 140)
	return title, truncateRunes(fullText, 4500), mediaURLs, nil
}

// LinkAngle représente un angle éditorial fort et autonome extrait d'un lien/entretien.
type LinkAngle struct {
	Title    string `json:"title"`
	Angle    string `json:"angle"`
	Taxonomy string `json:"taxonomy"`
	Geo      string `json:"geo"`
	Summary  string `json:"summary"`
}

// LinkAnglesResult contient la décision de pertinence et 0 à 3 angles retenus.
type LinkAnglesResult struct {
	WorthPosting bool        `json:"worth_posting"`
	SkipReason   string      `json:"skip_reason"`
	Angles       []LinkAngle `json:"angles"`
}

func schemaLinkAngles() map[string]any {
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"worth_posting": map[string]any{"type": "BOOLEAN"},
			"skip_reason":   map[string]any{"type": "STRING"},
			"angles": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"title":    map[string]any{"type": "STRING"},
						"angle":    map[string]any{"type": "STRING"},
						"taxonomy": map[string]any{"type": "STRING", "enum": []string{"FLASH", "ALERTE"}},
						"geo":      map[string]any{"type": "STRING", "enum": []string{"france", "international"}},
						"summary":  map[string]any{"type": "STRING"},
					},
					"required": []string{"title", "angle", "taxonomy", "geo", "summary"},
				},
			},
		},
		"required": []string{"worth_posting", "skip_reason", "angles"},
	}
}

func parseLinkAnglesJSON(raw string) (*LinkAnglesResult, error) {
	var res LinkAnglesResult
	if err := json.Unmarshal([]byte(stripMarkdownFences(raw)), &res); err != nil {
		return nil, err
	}
	res.SkipReason = strings.TrimSpace(res.SkipReason)
	if !res.WorthPosting || len(res.Angles) == 0 {
		res.WorthPosting = false
		res.Angles = nil
		return &res, nil
	}
	clean := make([]LinkAngle, 0, len(res.Angles))
	for _, a := range res.Angles {
		a.Title = strings.TrimSpace(a.Title)
		a.Angle = strings.TrimSpace(a.Angle)
		a.Summary = strings.TrimSpace(a.Summary)
		if a.Title == "" || a.Summary == "" {
			continue
		}
		a.Taxonomy = normalizeDeskLeadTaxonomy(a.Taxonomy)
		a.Geo = normalizeDeskLeadGeo(a.Geo)
		clean = append(clean, a)
		if len(clean) >= 3 {
			break
		}
	}
	if len(clean) == 0 {
		res.WorthPosting = false
		res.Angles = nil
		return &res, nil
	}
	res.Angles = clean
	return &res, nil
}

// ExtractLinkAngles filtre un lien/entretien et en extrait 0 à 3 angles distincts vraiment forts.
// Si rien n'est assez fort, WorthPosting=false avec SkipReason explicite.
func ExtractLinkAngles(ctx context.Context, keyPool []NamedAPIKey, title, content, userNote string, resolver *config.Resolver) (*LinkAnglesResult, error) {
	if len(keyPool) == 0 {
		return nil, fmt.Errorf("aucune clé Gemini disponible")
	}
	sys := "Tu es le rédacteur en chef de L'Assez, média engagé à gauche sociale et populaire (proche LFI, NPA, syndicats). " +
		"Tu décides si un lien, tweet ou long entretien mérite 0, 1, 2 ou 3 posts distincts. " +
		"Sois exigeant : s'il n'y a pas de vraie annonce, contradiction politique, chiffre fort ou révélation percutante, retourne worth_posting=false et angles=[]. " +
		"Refuse absolument tout cadrage qui diabolise la gauche ou donne l'impression que Jean-Luc Mélenchon ou LFI « fait une bêtise ». " +
		"Zéro tiret long (— ou –)."
	var ub strings.Builder
	ub.WriteString("TITRE : " + strings.TrimSpace(title) + "\n")
	if strings.TrimSpace(userNote) != "" {
		ub.WriteString("CONSIGNE DE LA RÉDACTION : " + strings.TrimSpace(userNote) + "\n")
	}
	ub.WriteString("\nCONTENU :\n" + truncateRunes(strings.TrimSpace(content), 5500))
	ub.WriteString("\n\nExtrais 0 à 3 angles forts et séparés (chacun doit pouvoir tenir seul dans un post percutant). Si tout est déjà connu, tiède ou trop vague, retourne worth_posting=false et explique en 1 phrase dans skip_reason.")

	var lastErr error
	for _, pref := range editorialPoolOrder {
		k, m, ok := ReserveSlot(keyPool, pref)
		if !ok {
			continue
		}
		cCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
		globalQuota.limiterForKey(k.Index, m).Wait()
		out, err := callGemini(cCtx, geminiParams{
			apiKey:            k.Key,
			model:             m,
			system:            sys,
			user:              ub.String(),
			temperature:       0.3,
			topP:              0.9,
			maxTokens:         1536,
			thinkingLevel:     "low",
			thinkingBudget:    1024,
			search:            false,
			noInlineFallbacks: true,
			responseSchema:    schemaLinkAngles(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err == nil && strings.TrimSpace(out) != "" {
			parsed, pErr := parseLinkAnglesJSON(out)
			if pErr == nil {
				return parsed, nil
			}
			lastErr = pErr
			continue
		}
		lastErr = err
		if err != nil {
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(k.Index, m, err)
			} else {
				globalQuota.releaseKey(k.Index, m)
			}
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("aucun slot Gemini disponible")
	}
	return nil, lastErr
}
