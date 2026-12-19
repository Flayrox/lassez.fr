package watcher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestFetchFeedConditional304(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.Header.Get("If-None-Match") == `"etag-v1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"etag-v1"`)
		w.Header().Set("Last-Modified", "Sat, 19 Dec 2026 00:00:00 GMT")
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0"><channel><title>Test</title>
<item><title>Nouvelle dépêche</title><link>https://example.org/a1</link><description>Contenu court</description></item>
</channel></rss>`))
	}))
	defer srv.Close()

	client, err := store.NewLocal(filepath.Join(t.TempDir(), "watch.db"), func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	defer client.Close()

	src := store.Source{URL: srv.URL, SourceName: "Test", TrustScore: 9}

	res1, err := FetchFeedConditional(context.Background(), client, src, srv.Client())
	if err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	if res1.NotModified || len(res1.Articles) != 1 || res1.ETag != `"etag-v1"` {
		t.Fatalf("unexpected first result: %+v", res1)
	}

	res2, err := FetchFeedConditional(context.Background(), client, src, srv.Client())
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if !res2.NotModified || len(res2.Articles) != 0 {
		t.Fatalf("expected 304 NotModified, got %+v", res2)
	}
	if hits != 2 {
		t.Fatalf("expected 2 server hits, got %d", hits)
	}
}
