package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type QoeCatalogCategory struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type QoeCatalogArticle struct {
	Slug         string `json:"slug"`
	Title        string `json:"title"`
	CategorySlug string `json:"categorySlug"`
	CreatedAt    string `json:"createdAt"`
}

type qoeCatalogResponse struct {
	Categories []QoeCatalogCategory `json:"categories"`
	Articles   []QoeCatalogArticle  `json:"articles"`
	Offline    bool                 `json:"offline,omitempty"`
}

var (
	qoeCatalogHTTPClient = &http.Client{Timeout: 10 * time.Second}
	qoeCatalogMu         sync.RWMutex
	qoeCatalogCache      qoeCatalogResponse
	qoeCatalogExpiresAt  time.Time
)

func (srv *Server) getQoeCatalog(w http.ResponseWriter, r *http.Request) {
	qoeCatalogMu.RLock()
	if time.Now().Before(qoeCatalogExpiresAt) && (len(qoeCatalogCache.Categories) > 0 || len(qoeCatalogCache.Articles) > 0) {
		cached := qoeCatalogCache
		qoeCatalogMu.RUnlock()
		writeJSON(w, http.StatusOK, cached)
		return
	}
	qoeCatalogMu.RUnlock()

	apiKey := strings.TrimSpace(os.Getenv("QOE_API_KEY"))
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("QOE_API_URL")), "/")
	if baseURL == "" {
		baseURL = "https://api.qoe.fi"
	}
	if apiKey == "" {
		writeJSON(w, http.StatusOK, qoeCatalogResponse{
			Categories: []QoeCatalogCategory{},
			Articles:   []QoeCatalogArticle{},
			Offline:    true,
		})
		return
	}

	fetchJSON := func(path string) ([]byte, error) {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, baseURL+path, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		resp, err := qoeCatalogHTTPClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 {
			return nil, http.ErrNotSupported
		}
		var raw json.RawMessage
		if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&raw); err != nil {
			return nil, err
		}
		return raw, nil
	}

	type catRaw struct {
		Slug string `json:"slug"`
		Name string `json:"name"`
	}
	type artRaw struct {
		Slug      string  `json:"slug"`
		Title     string  `json:"title"`
		CreatedAt string  `json:"createdAt"`
		Category  *catRaw `json:"category"`
	}

	var wg sync.WaitGroup
	var cats []QoeCatalogCategory
	var arts []QoeCatalogArticle
	var catErr, artErr error

	wg.Add(2)
	go func() {
		defer wg.Done()
		raw, err := fetchJSON("/v1/categories")
		if err != nil {
			catErr = err
			return
		}
		var wrapped struct {
			Data []catRaw `json:"data"`
		}
		var list []catRaw
		if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Data != nil {
			list = wrapped.Data
		} else {
			_ = json.Unmarshal(raw, &list)
		}
		cats = make([]QoeCatalogCategory, 0, len(list))
		for _, c := range list {
			slug := strings.TrimSpace(c.Slug)
			if slug == "" || slug == "uncategorized" || slug == "non-classe" {
				continue
			}
			cats = append(cats, QoeCatalogCategory{Slug: slug, Name: strings.TrimSpace(c.Name)})
		}
	}()

	go func() {
		defer wg.Done()
		raw, err := fetchJSON("/v1/articles?page=1&limit=40&published=true")
		if err != nil {
			artErr = err
			return
		}
		var wrapped struct {
			Data []artRaw `json:"data"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil {
			artErr = err
			return
		}
		arts = make([]QoeCatalogArticle, 0, len(wrapped.Data))
		for _, a := range wrapped.Data {
			slug := strings.TrimSpace(a.Slug)
			if slug == "" {
				continue
			}
			catSlug := ""
			if a.Category != nil {
				catSlug = strings.TrimSpace(a.Category.Slug)
			}
			arts = append(arts, QoeCatalogArticle{
				Slug:         slug,
				Title:        strings.TrimSpace(a.Title),
				CategorySlug: catSlug,
				CreatedAt:    strings.TrimSpace(a.CreatedAt),
			})
		}
	}()
	wg.Wait()

	if catErr != nil && artErr != nil {
		writeJSON(w, http.StatusOK, qoeCatalogResponse{
			Categories: []QoeCatalogCategory{},
			Articles:   []QoeCatalogArticle{},
			Offline:    true,
		})
		return
	}

	if cats == nil {
		cats = []QoeCatalogCategory{}
	}
	if arts == nil {
		arts = []QoeCatalogArticle{}
	}

	out := qoeCatalogResponse{Categories: cats, Articles: arts}
	qoeCatalogMu.Lock()
	qoeCatalogCache = out
	qoeCatalogExpiresAt = time.Now().Add(60 * time.Second)
	qoeCatalogMu.Unlock()

	writeJSON(w, http.StatusOK, out)
}
