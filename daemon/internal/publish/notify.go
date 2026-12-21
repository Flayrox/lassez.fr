package publish

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	// DefaultIndexNowEndpoint is the shared IndexNow submission endpoint.
	DefaultIndexNowEndpoint = "https://api.indexnow.org/indexnow"
	// DefaultWebSubHubURL is the default Google PubSubHubbub / WebSub hub.
	DefaultWebSubHubURL = "https://pubsubhubbub.appspot.com/"
	// DefaultWebSubFeedURL is the default RSS feed URL announced via WebSub.
	DefaultWebSubFeedURL = "https://lassez.fr/rss.xml"

	defaultNotifyTimeout = 10 * time.Second
)

// NotifyHTTPClient is the HTTP client used by NotifySearchEcosystem.
// Tests can swap it out if custom transport behavior is needed.
var NotifyHTTPClient = &http.Client{Timeout: defaultNotifyTimeout}

// NotifyConfig configures a single IndexNow + WebSub notification pass.
type NotifyConfig struct {
	IndexNowKey      string
	IndexNowEndpoint string
	WebSubEnabled    bool
	WebSubHubURL     string
	WebSubFeedURL    string
	HTTPClient       *http.Client
}

type indexNowPayload struct {
	Host        string   `json:"host"`
	Key         string   `json:"key"`
	KeyLocation string   `json:"keyLocation"`
	URLList     []string `json:"urlList"`
}

// loadNotifyConfigFromEnv reads IndexNow and WebSub settings from env vars.
func loadNotifyConfigFromEnv() NotifyConfig {
	key := strings.TrimSpace(os.Getenv("INDEXNOW_KEY"))
	endpoint := strings.TrimSpace(os.Getenv("INDEXNOW_ENDPOINT"))
	if endpoint == "" {
		endpoint = DefaultIndexNowEndpoint
	}

	webSubEnv := strings.TrimSpace(os.Getenv("WEBSUB_ENABLED"))
	webSubEnabled := strings.EqualFold(webSubEnv, "true") || (webSubEnv == "" && len(key) >= 8)

	hubURL := strings.TrimSpace(os.Getenv("WEBSUB_HUB_URL"))
	if hubURL == "" {
		hubURL = DefaultWebSubHubURL
	}
	feedURL := strings.TrimSpace(os.Getenv("WEBSUB_FEED_URL"))
	if feedURL == "" {
		feedURL = DefaultWebSubFeedURL
	}

	return NotifyConfig{
		IndexNowKey:      key,
		IndexNowEndpoint: endpoint,
		WebSubEnabled:    webSubEnabled,
		WebSubHubURL:     hubURL,
		WebSubFeedURL:    feedURL,
		HTTPClient:       NotifyHTTPClient,
	}
}

// NotifySearchEcosystem notifies IndexNow and WebSub hubs about newly published
// URLs using environment configuration. It never returns an error or panics.
func NotifySearchEcosystem(ctx context.Context, urls []string) {
	NotifySearchEcosystemWithConfig(ctx, loadNotifyConfigFromEnv(), urls)
}

// NotifySearchEcosystemWithConfig notifies IndexNow and WebSub hubs with an
// explicit configuration. It never returns an error or panics.
func NotifySearchEcosystemWithConfig(ctx context.Context, cfg NotifyConfig, urls []string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[notify] ⚠️ Panic intercepté : %v", r)
		}
	}()

	if ctx == nil {
		ctx = context.Background()
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultNotifyTimeout}
	}

	cleanURLs := filterHTTPURLs(urls)
	key := strings.TrimSpace(cfg.IndexNowKey)

	if len(key) >= 8 && len(cleanURLs) > 0 {
		endpoint := strings.TrimSpace(cfg.IndexNowEndpoint)
		if endpoint == "" {
			endpoint = DefaultIndexNowEndpoint
		}
		notifyIndexNow(ctx, httpClient, endpoint, key, cleanURLs)
	}

	if cfg.WebSubEnabled {
		hubURL := strings.TrimSpace(cfg.WebSubHubURL)
		if hubURL == "" {
			hubURL = DefaultWebSubHubURL
		}
		feedURL := strings.TrimSpace(cfg.WebSubFeedURL)
		if feedURL == "" {
			feedURL = DefaultWebSubFeedURL
		}
		notifyWebSub(ctx, httpClient, hubURL, feedURL)
	}
}

// filterHTTPURLs trims, validates (http/https with non-empty host), and
// deduplicates URLs while preserving order.
func filterHTTPURLs(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, entry := range raw {
		s := strings.TrimSpace(entry)
		if s == "" {
			continue
		}
		u, err := url.Parse(s)
		if err != nil {
			continue
		}
		scheme := strings.ToLower(u.Scheme)
		if (scheme != "http" && scheme != "https") || u.Host == "" {
			continue
		}
		normalized := u.String()
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	return out
}

func notifyIndexNow(ctx context.Context, client *http.Client, endpoint, key string, urls []string) {
	first, err := url.Parse(urls[0])
	if err != nil || first.Host == "" {
		log.Printf("[notify] ⚠️ IndexNow: URL initiale invalide")
		return
	}
	host := first.Host
	payload := indexNowPayload{
		Host:        host,
		Key:         key,
		KeyLocation: fmt.Sprintf("https://%s/%s.txt", host, key),
		URLList:     urls,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[notify] ⚠️ IndexNow: erreur encodage JSON : %v", err)
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, defaultNotifyTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		log.Printf("[notify] ⚠️ IndexNow: erreur requête : %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[notify] ⚠️ IndexNow: échec réseau")
		return
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		log.Printf("[notify] ⚠️ IndexNow: statut HTTP inattendu %d", resp.StatusCode)
	}
}

func notifyWebSub(ctx context.Context, client *http.Client, hubURL, feedURL string) {
	form := url.Values{}
	form.Set("hub.mode", "publish")
	form.Set("hub.url", feedURL)

	reqCtx, cancel := context.WithTimeout(ctx, defaultNotifyTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, hubURL, strings.NewReader(form.Encode()))
	if err != nil {
		log.Printf("[notify] ⚠️ WebSub: erreur requête : %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[notify] ⚠️ WebSub: échec réseau : %v", err)
		return
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("[notify] ⚠️ WebSub: statut HTTP inattendu %d", resp.StatusCode)
	}
}
