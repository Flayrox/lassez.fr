// Package nodes contains the pipeline nodes. Node 1 (ingestion) pulls
// configured RSS feeds and returns the new articles.
package nodes

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// IngestedArticle is a freshly ingested article, ready for deduplication.
// JSON tags mirror the TS IngestedArticle so raw_data stays compatible.
type IngestedArticle struct {
	Title             string    `json:"title"`
	URL               string    `json:"url"`
	Content           string    `json:"content"`
	PubDate           time.Time `json:"pubDate"`
	SourceName        string    `json:"source_name"`
	SourceBias        string    `json:"source_bias"`
	TrustScore        int       `json:"trust_score"`
	AllowSourceImages bool      `json:"allowSourceImages"`
	IsUpdate          bool      `json:"is_update,omitempty"`
	ContentHash       string    `json:"content_hash,omitempty"`
}

type sourceToProcess struct {
	URL               string
	Type              string
	SourceName        string
	SourceBias        string
	TrustScore        int
	AllowSourceImages bool
}

// RunIngestion is Node 1 of the pipeline. It pulls the configured RSS
// sources (ingestion.sources.rss from config.yaml) over a time
// window and returns the new, unseen articles.
func RunIngestion(client *store.Client, resolver *config.Resolver) ([]IngestedArticle, error) {
	timeWindowHours := 12.0
	if v := resolver.GetEffectiveParam("ingestion", "rss_lookback_hours", float64(12)); v != nil {
		timeWindowHours = toFloat64(v, 12)
	}

	log.Printf("[Node 1: Ingestion] 🌐 Démarrage de l'aspiration (fenêtre: %.0fh)", timeWindowHours)

	settings, err := client.GetSettings()
	if err != nil {
		return nil, err
	}

	var sources []sourceToProcess

	// 1. Sources permanentes (collection sources).
	dbSources, err := client.GetActiveSources()
	if err != nil {
		log.Printf("[Node 1] ❌ Lecture des sources: %v", err)
	}
	for _, s := range dbSources {
		sources = append(sources, sourceToProcess{
			URL:               s.URL,
			Type:              s.Type,
			SourceName:        s.SourceName,
			SourceBias:        s.SourceBias,
			TrustScore:        s.TrustScore,
			AllowSourceImages: s.AllowSourceImages,
		})
	}

	// 2. Flux RSS supplémentaires depuis la config (rss_feeds).
	for _, feedURL := range parseStringArray(settings["rss_feeds"]) {
		if containsSource(sources, feedURL) {
			continue
		}
		host := feedURL
		if u, err := url.Parse(feedURL); err == nil {
			host = u.Hostname()
		}
		sources = append(sources, sourceToProcess{
			URL:               feedURL,
			Type:              "RSS",
			SourceName:        host,
			SourceBias:        "Indépendant",
			TrustScore:        8,
			AllowSourceImages: true,
		})
	}

	if len(sources) == 0 {
		log.Printf("[Node 1: Ingestion] ⚠️ Aucune source configurée.")
		return nil, nil
	}

	cutoff := time.Now().Add(-time.Duration(timeWindowHours) * time.Hour)

	// Purge des URL observées de plus de 7 jours.
	_ = client.PurgeSeenURLs(time.Now().Add(-7 * 24 * time.Hour))

	// Map enrichie des URLs déjà vues avec leur hash
	seenMap, err := client.GetSeenURLsMap()
	if err != nil {
		seenMap = make(map[string]store.SeenURLInfo)
	}

	// gofeed uses http.DefaultClient (no timeout) by default: a dead feed
	// would hang the ingestion node. Give the parser its own timed client
	// with a browser-like User-Agent (see newRSSClient).
	parser := gofeed.NewParser()
	parser.Client = newRSSClient()

	var (
		mu          sync.Mutex
		articles    []IngestedArticle
		updatedSeen []store.SeenURLInfo
		wg          sync.WaitGroup
		sem         = make(chan struct{}, 5)
	)

	for _, src := range sources {
		wg.Add(1)
		sem <- struct{}{}
		go func(src sourceToProcess) {
			defer wg.Done()
			defer func() { <-sem }()

			feed, err := parser.ParseURL(src.URL)
			if err != nil {
				log.Printf("[Node 1] ❌ Erreur d'aspiration %s (%s): %v", src.SourceName, src.URL, err)
				_ = client.RecordSourceHealth(src.URL, src.Type, src.SourceName, false, "ERR", err.Error())
				return
			}
			// Santé : le flux répond, la source est saine (0 échec consécutif).
			_ = client.RecordSourceHealth(src.URL, src.Type, src.SourceName, true, "OK", "")

			for _, item := range feed.Items {
				if item.Link == "" || item.Title == "" {
					continue
				}
				pub := item.PublishedParsed
				if pub == nil {
					now := time.Now()
					pub = &now
				}
				if pub.Before(cutoff) {
					continue
				}

				snip := snippet(item)
				title := strings.TrimSpace(item.Title)
				hashBytes := sha256.Sum256([]byte(title + "\n" + snip))
				currentHash := hex.EncodeToString(hashBytes[:])

				mu.Lock()
				seenInfo, alreadySeen := seenMap[item.Link]
				isNew := !alreadySeen
				isUpdate := alreadySeen && seenInfo.ContentHash != "" && seenInfo.ContentHash != currentHash

				if isNew || isUpdate {
					seenMap[item.Link] = store.SeenURLInfo{
						URL:         item.Link,
						ContentHash: currentHash,
					}
					updatedSeen = append(updatedSeen, store.SeenURLInfo{
						URL:         item.Link,
						ContentHash: currentHash,
					})
					articles = append(articles, IngestedArticle{
						Title:             title,
						URL:               item.Link,
						Content:           snip,
						PubDate:           *pub,
						SourceName:        src.SourceName,
						SourceBias:        src.SourceBias,
						TrustScore:        src.TrustScore,
						AllowSourceImages: src.AllowSourceImages,
						IsUpdate:          isUpdate,
						ContentHash:       currentHash,
					})
				}
				mu.Unlock()
			}
		}(src)
	}
	wg.Wait()

	if len(updatedSeen) > 0 {
		if err := client.UpsertSeenURLs(updatedSeen); err != nil {
			log.Printf("[Node 1] ❌ Enregistrement des URL vues: %v", err)
		}
	}

	log.Printf("[Node 1: Ingestion] ✅ Aspiration terminée: %d articles (dont mises à jour).", len(articles))
	return articles, nil
}

// SourceTestArticle — un article renvoyé par le test isolé d'un flux.
type SourceTestArticle struct {
	Title       string `json:"title"`
	Link        string `json:"link"`
	PublishedAt string `json:"publishedAt"`
	Snippet     string `json:"snippet"`
}

// SourceTestResult — résultat du test isolé d'un flux (bouton « tester »).
type SourceTestResult struct {
	URL      string              `json:"url"` // URL réellement interrogée (après normalisation)
	Title    string              `json:"title"`
	Articles []SourceTestArticle `json:"articles"`
	Skipped  int                 `json:"skipped"` // items sans titre ou lien exploitable
	FetchMs  int64               `json:"fetchMs"`
}

// TestSource — « tester ce flux » du studio : parse une URL RSS avec le même
// client timed que l'ingestion et renvoie les derniers articles. Aucun effet
// de bord : pas de seen URLs, pas de mise à jour de santé, pas de pipeline.
func TestSource(rawURL string) (*SourceTestResult, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, fmt.Errorf("URL vide")
	}
	rawURL = strings.TrimSpace(rawURL)
	if err := isSafeExternalURL(rawURL); err != nil {
		return nil, err
	}

	start := time.Now()
	parser := gofeed.NewParser()
	parser.Client = newRSSClient()
	feed, err := parser.ParseURL(rawURL)
	if err != nil {
		return nil, err
	}

	out := &SourceTestResult{URL: rawURL, Title: feed.Title, FetchMs: time.Since(start).Milliseconds()}
	for _, item := range feed.Items {
		if item.Link == "" || item.Title == "" {
			out.Skipped++
			continue
		}
		pub := ""
		if item.PublishedParsed != nil {
			pub = item.PublishedParsed.Format(time.RFC3339)
		}
		out.Articles = append(out.Articles, SourceTestArticle{
			Title:       strings.TrimSpace(item.Title),
			Link:        item.Link,
			PublishedAt: pub,
			Snippet:     snippet(item),
		})
		if len(out.Articles) >= 15 {
			break
		}
	}
	return out, nil
}

// rssUserAgent imite un navigateur réel. Sans lui, gofeed envoie le
// User-Agent par défaut de Go ("Go-http-client/1.1"), que plusieurs flux
// (notamment humanite.fr) renvoient en 429 Too Many Requests / bloquent,
// alors qu'il fonctionnent parfaitement dans un navigateur.
const rssUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

type limitedReadCloser struct {
	io.Reader
	io.Closer
}

// rssRoundTripper injecte le User-Agent navigateur dans chaque requête du
// client gofeed et borne la réponse à 4 Mo. On clone la requête pour ne pas muter l'objet partagé.
type rssRoundTripper struct{ base http.RoundTripper }

func (rt *rssRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	r.Header.Set("User-Agent", rssUserAgent)
	resp, err := rt.base.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	if resp.Body != nil {
		resp.Body = &limitedReadCloser{
			Reader: io.LimitReader(resp.Body, maxHTTPResponseBytes),
			Closer: resp.Body,
		}
	}
	return resp, nil
}

// newRSSClient renvoie un client HTTP timed avec garde-fou SSRF, limite 4 Mo et vrai UA navigateur.
func newRSSClient() *http.Client {
	return &http.Client{
		Timeout:       30 * time.Second,
		Transport:     &rssRoundTripper{base: newSSRFTransport()},
		CheckRedirect: ssrfCheckRedirect,
	}
}

// snippet mirrors rss-parser's contentSnippet || content || title.
func snippet(item *gofeed.Item) string {
	if item.Description != "" {
		return item.Description
	}
	if item.Content != "" {
		return item.Content
	}
	return item.Title
}

func parseStringArray(v any) []string {
	s, ok := v.(string)
	if !ok || s == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return out
}

func containsSource(sources []sourceToProcess, feedURL string) bool {
	for _, s := range sources {
		if s.URL == feedURL {
			return true
		}
	}
	return false
}

func toFloat64(v any, def float64) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case json.Number:
		f, err := t.Float64()
		if err == nil {
			return f
		}
	}
	return def
}
