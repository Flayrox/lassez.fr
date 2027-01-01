package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

var searchAccentFolder = strings.NewReplacer(
	"à", "a", "á", "a", "â", "a", "ä", "a", "ã", "a", "å", "a",
	"ç", "c",
	"è", "e", "é", "e", "ê", "e", "ë", "e",
	"ì", "i", "í", "i", "î", "i", "ï", "i",
	"ñ", "n",
	"ò", "o", "ó", "o", "ô", "o", "ö", "o", "õ", "o",
	"ù", "u", "ú", "u", "û", "u", "ü", "u",
	"ý", "y", "ÿ", "y",
	"œ", "oe", "æ", "ae",
)

func foldSearchText(s string) string {
	return searchAccentFolder.Replace(strings.ToLower(strings.TrimSpace(s)))
}

func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return string(r[:max])
}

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
	ParentID    string   `json:"parentId,omitempty"`
	ParentTitle string   `json:"parentTitle,omitempty"`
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

	parentIDStr := ""
	if sig.ParentSignalID != nil && *sig.ParentSignalID > 0 {
		parentIDStr = strconv.FormatInt(*sig.ParentSignalID, 10)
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
		ParentID:    parentIDStr,
	}, true
}

func parseSignalTime(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// importanceRank calcule un rang interne de gravité/pertinence sans jamais
// exposer de score brut dans la réponse publique JSON.
func importanceRank(sig store.Signal, item LiveFeedItem) float64 {
	rank := sig.TriageScore
	if strings.EqualFold(strings.TrimSpace(item.Taxonomy), "ALERTE") {
		rank += 8
	}
	extraSources := item.SourceCount - 1
	if extraSources > 4 {
		extraSources = 4
	}
	if extraSources > 0 {
		rank += float64(extraSources) * 3
	}
	return rank
}

// GET /api/site/live-feed — flux public lecture seule des derniers signaux
// validés ou publiés (QUEUED, PUBLISHED), sans DRAFTED ni données internes.
// Paramètres : ?limit=1..60&offset=0..&sort=recent|important&type=all|alerte|flash|analyse&days=7|14|30&q=...
func (srv *Server) getLiveFeed(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 20
	if raw := strings.TrimSpace(q.Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	if limit < 1 {
		limit = 1
	} else if limit > 60 {
		limit = 60
	}

	offset := 0
	if rawOffset := strings.TrimSpace(q.Get("offset")); rawOffset != "" {
		if n, err := strconv.Atoi(rawOffset); err == nil && n > 0 {
			offset = n
		}
	}

	searchRaw := truncateRunes(strings.TrimSpace(q.Get("q")), 120)
	searchTokens := strings.Fields(foldSearchText(searchRaw))

	var anyTerms []string
	if anyRaw := truncateRunes(strings.TrimSpace(q.Get("any")), 240); anyRaw != "" {
		for _, part := range strings.Split(anyRaw, ",") {
			folded := strings.TrimSpace(foldSearchText(part))
			if folded != "" {
				anyTerms = append(anyTerms, folded)
				if len(anyTerms) >= 16 {
					break
				}
			}
		}
	}

	sortMode := strings.ToLower(strings.TrimSpace(q.Get("sort")))
	if sortMode != "important" {
		sortMode = "recent"
	}
	typeFilter := strings.ToUpper(strings.TrimSpace(q.Get("type")))
	if typeFilter != "ALERTE" && typeFilter != "FLASH" && typeFilter != "ANALYSE" {
		typeFilter = ""
	}
	days := 14
	if rawDays := strings.TrimSpace(q.Get("days")); rawDays != "" {
		if d, err := strconv.Atoi(rawDays); err == nil && (d == 7 || d == 14 || d == 30) {
			days = d
		}
	}

	cacheHeader := "public, max-age=15"
	if len(searchTokens) > 0 {
		cacheHeader = "no-store"
	}

	items := make([]LiveFeedItem, 0, limit)
	if srv.Client == nil {
		w.Header().Set("Cache-Control", cacheHeader)
		writeJSON(w, http.StatusOK, map[string]any{
			"items":   items,
			"count":   0,
			"total":   0,
			"offset":  offset,
			"limit":   limit,
			"hasMore": false,
			"sort":    sortMode,
			"type":    typeFilter,
		})
		return
	}

	statuses := []string{"QUEUED", "PUBLISHED"}
	seen := make(map[store.ID]struct{}, 64)
	type rankedItem struct {
		sig  store.Signal
		item LiveFeedItem
		rank float64
		ts   time.Time
		id   int64
	}
	candidates := make([]rankedItem, 0, 64)
	cutoff := time.Now().UTC().AddDate(0, 0, -days)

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
			item, ok := toLiveFeedItem(sig)
			if !ok {
				continue
			}
			if typeFilter != "" && !strings.EqualFold(strings.TrimSpace(item.Taxonomy), typeFilter) {
				continue
			}
			ts, hasTS := parseSignalTime(item.PublishedAt)
			if sortMode == "important" && hasTS && ts.Before(cutoff) {
				continue
			}
			if len(searchTokens) > 0 || len(anyTerms) > 0 {
				haystack := foldSearchText(item.Headline + " " + item.Body + " " + strings.Join(item.Tags, " "))
				if len(searchTokens) > 0 {
					allMatch := true
					for _, tok := range searchTokens {
						if !strings.Contains(haystack, tok) {
							allMatch = false
							break
						}
					}
					if !allMatch {
						continue
					}
				}
				if len(anyTerms) > 0 {
					anyMatch := false
					for _, term := range anyTerms {
						if strings.Contains(haystack, term) {
							anyMatch = true
							break
						}
					}
					if !anyMatch {
						continue
					}
				}
			}
			idNum, _ := strconv.ParseInt(string(sig.ID), 10, 64)
			candidates = append(candidates, rankedItem{
				sig:  sig,
				item: item,
				rank: importanceRank(sig, item),
				ts:   ts,
				id:   idNum,
			})
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if sortMode == "important" && candidates[i].rank != candidates[j].rank {
			return candidates[i].rank > candidates[j].rank
		}
		if candidates[i].id != candidates[j].id {
			return candidates[i].id > candidates[j].id
		}
		return candidates[i].sig.CreatedAt > candidates[j].sig.CreatedAt
	})

	titleByID := make(map[string]string, len(candidates))
	for _, c := range candidates {
		titleByID[c.item.ID] = c.item.Headline
	}

	total := len(candidates)
	safeOffset := offset
	if safeOffset > total {
		safeOffset = total
	}
	end := safeOffset + limit
	if end > total {
		end = total
	}
	hasMore := end < total

	for _, c := range candidates[safeOffset:end] {
		it := c.item
		if it.ParentID != "" {
			if pt, ok := titleByID[it.ParentID]; ok {
				it.ParentTitle = pt
			} else if parentSig, pErr := srv.Client.GetSignal(store.ID(it.ParentID)); pErr == nil && parentSig != nil {
				it.ParentTitle, _ = extractSignalHeadlineAndBody(parentSig)
			}
		}
		items = append(items, it)
	}

	w.Header().Set("Cache-Control", cacheHeader)
	writeJSON(w, http.StatusOK, map[string]any{
		"items":   items,
		"count":   len(items),
		"total":   total,
		"offset":  safeOffset,
		"limit":   limit,
		"hasMore": hasMore,
		"sort":    sortMode,
		"type":    typeFilter,
	})
}

// GET /api/site/live-feed/{id} — lecture publique d'une dépêche unique
// (uniquement QUEUED ou PUBLISHED ; 404 pour tout autre statut ou ID invalide).
func (srv *Server) getLiveFeedItem(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" || len(id) > 12 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Dépêche introuvable"})
		return
	}
	if _, err := strconv.ParseInt(id, 10, 64); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Dépêche introuvable"})
		return
	}
	if srv.Client == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Dépêche introuvable"})
		return
	}

	sig, err := srv.Client.GetSignal(store.ID(id))
	if err != nil || sig == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Dépêche introuvable"})
		return
	}
	st := strings.ToUpper(strings.TrimSpace(sig.Status))
	if st != "QUEUED" && st != "PUBLISHED" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Dépêche introuvable"})
		return
	}

	item, ok := toLiveFeedItem(*sig)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "Dépêche introuvable"})
		return
	}
	if item.ParentID != "" {
		if parentSig, pErr := srv.Client.GetSignal(store.ID(item.ParentID)); pErr == nil && parentSig != nil {
			pst := strings.ToUpper(strings.TrimSpace(parentSig.Status))
			if pst == "QUEUED" || pst == "PUBLISHED" {
				item.ParentTitle, _ = extractSignalHeadlineAndBody(parentSig)
			}
		}
	}

	w.Header().Set("Cache-Control", "public, max-age=30")
	writeJSON(w, http.StatusOK, map[string]any{"item": item})
}
