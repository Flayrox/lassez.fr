package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

const gdeltDocAPIBase = "https://api.gdeltproject.org/api/v2/doc/doc"

type gdeltDocResponse struct {
	Articles []struct {
		Title  string `json:"title"`
		Domain string `json:"domain"`
		URL    string `json:"url"`
		Lang   string `json:"language"`
	} `json:"articles"`
}

// FetchGDELTInternationalBuzz interroge gratuitement GDELT 2.0 (presse mondiale en 65 langues)
// pour mesurer si un sujet français est repris par des médias internationaux sur 48 h.
func FetchGDELTInternationalBuzz(ctx context.Context, query string) (int, []string) {
	q := strings.TrimSpace(query)
	if q == "" {
		return 0, nil
	}
	client := &http.Client{
		Timeout:       6 * time.Second,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	return fetchGDELTWithClient(ctx, client, gdeltDocAPIBase, q)
}

func fetchGDELTWithClient(ctx context.Context, client *http.Client, baseURL, query string) (int, []string) {
	u := fmt.Sprintf("%s?query=%s&mode=artlist&maxrecords=15&timespan=48h&format=json", baseURL, url.QueryEscape(query))
	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u, nil)
	if err != nil {
		return 0, nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/2.0; +https://lassez.fr)")
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return 0, nil
	}
	return parseGDELTInternationalBuzz(body)
}

func parseGDELTInternationalBuzz(raw []byte) (int, []string) {
	var parsed gdeltDocResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return 0, nil
	}
	foreignDomains := map[string]bool{}
	samples := make([]string, 0, 4)
	for _, a := range parsed.Articles {
		dom := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(a.Domain), "www."))
		if dom == "" || strings.HasSuffix(dom, ".fr") || strings.EqualFold(a.Lang, "French") {
			continue
		}
		if !foreignDomains[dom] {
			foreignDomains[dom] = true
			if len(samples) < 4 {
				title := strings.TrimSpace(a.Title)
				if title != "" {
					samples = append(samples, fmt.Sprintf("%s (%s)", truncateRunes(title, 90), dom))
				} else {
					samples = append(samples, dom)
				}
			}
		}
	}
	return len(foreignDomains), samples
}

// FetchGoogleTrendsFR récupère gratuitement les tendances de recherche Google France
// depuis l'instance RSSHub locale souveraine (silencieux si indisponible).
func FetchGoogleTrendsFR(ctx context.Context) []string {
	feedURL := trustedLocalRSSHubBase() + "/google/trends/FR"
	parser := gofeed.NewParser()
	parser.Client = &http.Client{Timeout: 8 * time.Second}
	fCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	feed, err := parser.ParseURLWithContext(feedURL, fCtx)
	if err != nil || feed == nil {
		return nil
	}
	out := make([]string, 0, 12)
	for _, it := range feed.Items {
		t := strings.TrimSpace(stripHTMLTags(it.Title))
		if t == "" {
			continue
		}
		out = append(out, truncateRunes(t, 80))
		if len(out) >= 12 {
			break
		}
	}
	return out
}
