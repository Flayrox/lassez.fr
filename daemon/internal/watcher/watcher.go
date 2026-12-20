package watcher

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// FeedResult résume la vérification conditionnelle d'un flux RSS/Atom.
type FeedResult struct {
	NotModified  bool
	ETag         string
	LastModified string
	Articles     []nodes.IngestedArticle
}

var defaultClient = &http.Client{Timeout: 12 * time.Second}

// FetchFeedConditional effectue une requête HTTP conditionnelle (If-None-Match /
// If-Modified-Since) : renvoie NotModified=true sur HTTP 304 sans parser le XML.
func FetchFeedConditional(ctx context.Context, client *store.Client, src store.Source, httpClient *http.Client) (*FeedResult, error) {
	if httpClient == nil {
		httpClient = defaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "LAssez-Watcher/2.0 (+https://lassez.fr)")

	var prevETag, prevLM string
	if client != nil {
		if h, err := client.GetSeenURLHeader(src.URL); err == nil && h != nil {
			prevETag = h.ETag
			prevLM = h.LastModified
		}
	}
	if prevETag != "" {
		req.Header.Set("If-None-Match", prevETag)
	}
	if prevLM != "" {
		req.Header.Set("If-Modified-Since", prevLM)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return &FeedResult{
			NotModified:  true,
			ETag:         prevETag,
			LastModified: prevLM,
		}, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d sur %s", resp.StatusCode, src.URL)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return nil, err
	}

	etag := strings.TrimSpace(resp.Header.Get("ETag"))
	lastMod := strings.TrimSpace(resp.Header.Get("Last-Modified"))
	sum := sha256.Sum256(body)
	hash := hex.EncodeToString(sum[:])

	if client != nil {
		_ = client.UpsertSeenURLWithHeaders(src.URL, hash, etag, lastMod)
	}

	parser := gofeed.NewParser()
	feed, err := parser.ParseString(string(body))
	if err != nil {
		return nil, err
	}

	var articles []nodes.IngestedArticle
	for _, item := range feed.Items {
		if item.Link == "" || item.Title == "" {
			continue
		}
		pub := time.Now().UTC()
		if item.PublishedParsed != nil {
			pub = *item.PublishedParsed
		}
		content := strings.TrimSpace(item.Description)
		if content == "" {
			content = strings.TrimSpace(item.Content)
		}
		itemSum := sha256.Sum256([]byte(item.Title + "\n" + content))
		itemHash := hex.EncodeToString(itemSum[:])

		isUpdate := false
		if client != nil {
			if seen, err := client.GetSeenURLHeader(item.Link); err == nil && seen != nil {
				if seen.ContentHash == itemHash {
					continue
				}
				if seen.ContentHash != "" {
					isUpdate = true
				}
			}
			_ = client.UpsertSeenURLWithHeaders(item.Link, itemHash, "", "")
		}

		articles = append(articles, nodes.IngestedArticle{
			Title:             strings.TrimSpace(item.Title),
			URL:               strings.TrimSpace(item.Link),
			Content:           content,
			PubDate:           pub,
			SourceName:        src.SourceName,
			SourceBias:        src.SourceBias,
			TrustScore:        src.TrustScore,
			AllowSourceImages: src.AllowSourceImages,
			IsUpdate:          isUpdate,
			ContentHash:       itemHash,
		})
	}

	return &FeedResult{
		NotModified:  false,
		ETag:         etag,
		LastModified: lastMod,
		Articles:     articles,
	}, nil
}

// IntervalForTrust adapte la fréquence de sondage au niveau de priorité de la source.
func IntervalForTrust(trustScore int) time.Duration {
	switch {
	case trustScore >= 9:
		return 20 * time.Second
	case trustScore >= 7:
		return 60 * time.Second
	default:
		return 180 * time.Second
	}
}
