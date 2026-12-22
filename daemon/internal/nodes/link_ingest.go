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
)

// parseXStatusURL extrait (handle, statusID, true) depuis un lien x.com ou twitter.com.
func parseXStatusURL(raw string) (handle, statusID string, ok bool) {
	m := xStatusURLRe.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) < 3 {
		return "", "", false
	}
	return m[1], m[2], true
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

// FetchLinkContext extrait le texte complet (et analyse les clips vidéo .mp4 via
// Hydrogen/Helium) d'un lien X/Twitter ou d'un article web envoyé dans #desk-contexte.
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
	return title, truncateRunes(fullText, 4000), mediaURLs, nil
}
