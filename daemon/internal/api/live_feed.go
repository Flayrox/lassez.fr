package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// LiveFeedItem représente un signal éditorial assaini exposé publiquement
// sur GET /api/site/live-feed (sans raw_data, prompts, scores ni erreurs).
type LiveFeedItem struct {
	ID          string   `json:"id"`
	Headline    string   `json:"headline"`
	Body        string   `json:"body"`
	Taxonomy    string   `json:"taxonomy"`
	Geo         string   `json:"geo"`
	Tags        []string `json:"tags"`
	ImageURL    string   `json:"imageUrl,omitempty"`
	SourceCount int      `json:"sourceCount"`
	PublishedAt string   `json:"publishedAt"`
	Status      string   `json:"status"`
}

func isValidPublicImageURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" {
		return false
	}
	lower := strings.ToLower(u)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	parsed, err := url.ParseRequestURI(u)
	if err != nil {
		return false
	}
	return parsed.Host != ""
}

func formatPublishedAt(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return s
}

func toLiveFeedItem(sig store.Signal) (LiveFeedItem, bool) {
	var draft struct {
		Headline  string   `json:"headline"`
		Body      string   `json:"body"`
		Taxonomie string   `json:"taxonomie"`
		Taxonomy  string   `json:"taxonomy"`
		Geo       string   `json:"geo"`
		Tags      []string `json:"tags"`
		ImageURL  string   `json:"image_url"`
		ImageURL2 string   `json:"imageUrl"`
	}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draft)
	}

	var rawMeta struct {
		ClusterTitle string            `json:"clusterTitle"`
		Articles     []json.RawMessage `json:"articles"`
	}
	if len(sig.RawData) > 0 {
		_ = json.Unmarshal(sig.RawData, &rawMeta)
	}

	headline := strings.TrimSpace(draft.Headline)
	if headline == "" {
		headline = strings.TrimSpace(rawMeta.ClusterTitle)
	}
	if headline == "" {
		return LiveFeedItem{}, false
	}

	body := strings.TrimSpace(draft.Body)

	taxonomy := strings.TrimSpace(draft.Taxonomie)
	if taxonomy == "" {
		taxonomy = strings.TrimSpace(draft.Taxonomy)
	}
	if taxonomy == "" {
		taxonomy = strings.TrimSpace(sig.Taxonomy)
	}
	if taxonomy == "" {
		taxonomy = "FLASH"
	}
	taxonomy = strings.ToUpper(taxonomy)

	geo := strings.TrimSpace(draft.Geo)
	if geo == "" {
		geo = strings.TrimSpace(sig.Geo)
	}
	if geo == "" {
		geo = "france"
	}

	tags := make([]string, 0)
	if len(draft.Tags) > 0 {
		for _, t := range draft.Tags {
			if c := strings.TrimSpace(t); c != "" {
				tags = append(tags, c)
			}
		}
	} else if len(sig.Tags) > 0 {
		var sigTags []string
		if err := json.Unmarshal(sig.Tags, &sigTags); err == nil {
			for _, t := range sigTags {
				if c := strings.TrimSpace(t); c != "" {
					tags = append(tags, c)
				}
			}
		}
	}

	imageURL := ""
	for _, cand := range []string{sig.ImageURL, draft.ImageURL, draft.ImageURL2} {
		if isValidPublicImageURL(cand) {
			imageURL = strings.TrimSpace(cand)
			break
		}
	}

	sourceCount := len(rawMeta.Articles)
	if sourceCount < 1 {
		sourceCount = 1
	}

	return LiveFeedItem{
		ID:          string(sig.ID),
		Headline:    headline,
		Body:        body,
		Taxonomy:    taxonomy,
		Geo:         geo,
		Tags:        tags,
		ImageURL:    imageURL,
		SourceCount: sourceCount,
		PublishedAt: formatPublishedAt(sig.CreatedAt),
		Status:      strings.ToUpper(strings.TrimSpace(sig.Status)),
	}, true
}

// GET /api/site/live-feed — flux public lecture seule des derniers signaux
// (DRAFTED, QUEUED, PUBLISHED, PENDING), sans aucune donnée interne sensible.
func (srv *Server) getLiveFeed(w http.ResponseWriter, r *http.Request) {
	limit := 12
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	if limit < 1 {
		limit = 1
	} else if limit > 40 {
		limit = 40
	}

	items := make([]LiveFeedItem, 0, limit)
	if srv.Client == nil {
		w.Header().Set("Cache-Control", "public, max-age=15")
		writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": 0})
		return
	}

	statuses := []string{"DRAFTED", "QUEUED", "PUBLISHED", "PENDING"}
	seen := make(map[store.ID]struct{}, 64)
	collected := make([]store.Signal, 0, 64)
	for _, st := range statuses {
		sigs, err := srv.Client.GetSignalsByStatus(st)
		if err != nil {
			continue
		}
		for _, sig := range sigs {
			if _, ok := seen[sig.ID]; ok {
				continue
			}
			seen[sig.ID] = struct{}{}
			collected = append(collected, sig)
		}
	}

	// Tri du plus récent au plus ancien (ID numérique décroissant, puis createdAt).
	sort.SliceStable(collected, func(i, j int) bool {
		idI, errI := strconv.ParseInt(string(collected[i].ID), 10, 64)
		idJ, errJ := strconv.ParseInt(string(collected[j].ID), 10, 64)
		if errI == nil && errJ == nil && idI != idJ {
			return idI > idJ
		}
		return collected[i].CreatedAt > collected[j].CreatedAt
	})

	for _, sig := range collected {
		if len(items) >= limit {
			break
		}
		if item, ok := toLiveFeedItem(sig); ok {
			items = append(items, item)
		}
	}

	w.Header().Set("Cache-Control", "public, max-age=15")
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
	})
}
