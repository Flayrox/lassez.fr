package nodes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestIsCleanCandidateImageURL(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://upload.wikimedia.org/wikipedia/commons/thumb/a/a1/Macron.jpg/1200px-Macron.jpg", true},
		{"https://cdn.example.com/photos/manif-paris.webp", true},
		{"https://media.gettyimages.com/id/123/photo.jpg", false},
		{"https://www.shutterstock.com/image-photo/test.jpg", false},
		{"https://example.com/logo/brand.png", false},
		{"https://example.com/icon.svg", false},
		{"https://www.instagram.com/p/abc/media.jpg", false},
		{"https://www.valeursactuelles.com/assets/uploads/2026/01/photo.jpg", false},
		{"https://www.cnews.fr/sites/default/files/photo.jpg", false},
		{"https://as1.ftcdn.net/v2/jpg/03/63/12/96/1000_F_363129641_x.jpg", false},
		{"https://img-3.journaldesfemmes.fr/iB7FzzrK/1240x/photo.jpg", false},
		{"https://static.actu.fr/uploads/2017/04/Melenchon-Toulouse-8557-640x427.jpg", false},
		{"https://i.f1g.fr/media/cms/1200x630_crop/2023/01/22/photo.jpg", false},
		{"https://www.franceinfo.fr/pictures/x/0x0:1024x576/1500x843/2026/12/24/photo.jpg", true},
	}
	for _, tc := range cases {
		if got := isCleanCandidateImageURL(tc.url); got != tc.want {
			t.Fatalf("isCleanCandidateImageURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestExtractOGImageURL(t *testing.T) {
	html := `<html><head><meta property="og:image" content="https://img.lemonde.fr/photo.jpg?w=1200&amp;q=80" /></head></html>`
	got := extractOGImageURL(html)
	want := "https://img.lemonde.fr/photo.jpg?w=1200&q=80"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	alt := `<html><head><meta content="https://cdn.mediapart.fr/scene.jpg" name="twitter:image"></head></html>`
	if got := extractOGImageURL(alt); got != "https://cdn.mediapart.fr/scene.jpg" {
		t.Fatalf("unexpected alt og:image: %q", got)
	}
}

func TestParseWikimediaAndBingImageURLs(t *testing.T) {
	wikiJSON := `{
		"query": {"pages": {
			"1": {"title": "File:Small.jpg", "imageinfo": [{"url": "https://upload.wikimedia.org/small.jpg", "width": 300, "mime": "image/jpeg"}]},
			"2": {"title": "File:Big.jpg", "imageinfo": [{"url": "https://upload.wikimedia.org/big.jpg", "thumburl": "https://upload.wikimedia.org/1200px-big.jpg", "width": 1600, "mime": "image/jpeg"}]}
		}}
	}`
	urls := parseWikimediaImageURLs([]byte(wikiJSON), 4)
	if len(urls) != 1 || urls[0] != "https://upload.wikimedia.org/1200px-big.jpg" {
		t.Fatalf("unexpected wikimedia urls: %v", urls)
	}

	bingHTML := `<a m="{&quot;murl&quot;:&quot;https://photos.example.org/scene.jpg&quot;}"></a><a m="{&quot;murl&quot;:&quot;https://www.alamy.com/bad.jpg&quot;}"></a>`
	burls := parseBingImageURLs(bingHTML, 4)
	if len(burls) != 1 || burls[0] != "https://photos.example.org/scene.jpg" {
		t.Fatalf("unexpected bing urls: %v", burls)
	}
}

func TestParseMediaChoiceJSON(t *testing.T) {
	idx, reason, err := parseMediaChoiceJSON("```json\n{\"best_index\": 1, \"reason\": \"Portrait net\"}\n```", 3)
	if err != nil || idx != 1 || reason != "Portrait net" {
		t.Fatalf("unexpected parse: idx=%d reason=%q err=%v", idx, reason, err)
	}
	if _, _, err := parseMediaChoiceJSON(`{"best_index": 5}`, 3); err == nil {
		t.Fatalf("expected out-of-bounds error")
	}
	idx, _, err = parseMediaChoiceJSON(`{"best_index": -1, "reason": "Watermark"}`, 3)
	if err != nil || idx != -1 {
		t.Fatalf("expected -1 rejection, got idx=%d err=%v", idx, err)
	}
}

func TestFilterRecentlyUsedImages(t *testing.T) {
	recent := map[string]bool{
		"https://img.example/1.jpg": true,
		"https://img.example/2.jpg": true,
	}
	mixed := []string{"https://img.example/1.jpg", "https://img.example/3.jpg", "https://img.example/2.jpg"}
	got := filterRecentlyUsedImages(mixed, recent)
	if len(got) != 1 || got[0] != "https://img.example/3.jpg" {
		t.Fatalf("expected only fresh image, got %v", got)
	}
	allUsed := []string{"https://img.example/1.jpg", "https://img.example/2.jpg"}
	fallback := filterRecentlyUsedImages(allUsed, recent)
	if len(fallback) != 2 {
		t.Fatalf("expected fallback to keep original list when all used, got %v", fallback)
	}
	bank := []store.MediaBankItem{
		{PublicURL: "https://img.example/1.jpg"},
		{PublicURL: "https://img.example/4.jpg"},
	}
	sorted := sortBankItemsFreshFirst(bank, recent)
	if len(sorted) != 2 || sorted[0].PublicURL != "https://img.example/4.jpg" {
		t.Fatalf("expected fresh bank item first, got %+v", sorted)
	}
}

func setupMediaSelectTestEnv(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	oldBase := mediaSelectRESTBase
	oldDelay := mediaSelectRetryDelay

	globalQuota.mu.Lock()
	oldCounts := globalQuota.counts
	oldCooldowns := globalQuota.cooldowns
	oldHits := globalQuota.model503Hits
	oldModelCD := globalQuota.modelCooldowns
	oldLimiters := globalQuota.limiters
	oldStore := globalQuota.store
	globalQuota.counts = map[string]int{}
	globalQuota.cooldowns = map[string]time.Time{}
	globalQuota.model503Hits = map[string][]time.Time{}
	globalQuota.modelCooldowns = map[string]time.Time{}
	globalQuota.limiters = map[string]*geminiRateLimiter{}
	globalQuota.store = nil
	globalQuota.mu.Unlock()

	mediaSelectRESTBase = srv.URL
	mediaSelectRetryDelay = 0
	t.Cleanup(func() {
		srv.Close()
		mediaSelectRESTBase = oldBase
		mediaSelectRetryDelay = oldDelay
		globalQuota.mu.Lock()
		globalQuota.counts = oldCounts
		globalQuota.cooldowns = oldCooldowns
		globalQuota.model503Hits = oldHits
		globalQuota.modelCooldowns = oldModelCD
		globalQuota.limiters = oldLimiters
		globalQuota.store = oldStore
		globalQuota.mu.Unlock()
	})
}

func visionOKBody(jsonText string) string {
	b, _ := json.Marshal(map[string]any{
		"candidates": []any{
			map[string]any{
				"content": map[string]any{
					"parts": []any{map[string]any{"text": jsonText}},
				},
			},
		},
	})
	return string(b)
}

func TestSelectMediaWithFallback_RetrySameModelDifferentKey(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	setupMediaSelectTestEnv(t, func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		mu.Lock()
		calls = append(calls, r.URL.Path+"?key="+key)
		mu.Unlock()
		if key == "k1" {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"code":503,"message":"overloaded"}}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(visionOKBody(`{"best_index": 2, "reason": "ok"}`)))
	})
	keys := []NamedAPIKey{{Index: 1, Key: "k1"}, {Index: 2, Key: "k2"}}
	idx, reason, model, ok := selectMediaWithFallback(context.Background(), keys, []any{map[string]any{"text": "pick"}}, 3)
	if !ok || idx != 2 || reason != "ok" || model != "gemini-3.5-flash-lite" {
		t.Fatalf("unexpected result: ok=%v idx=%d reason=%q model=%q calls=%v", ok, idx, reason, model, calls)
	}
	if len(calls) != 2 || !strings.Contains(calls[0], "key=k1") || !strings.Contains(calls[1], "key=k2") {
		t.Fatalf("expected retry on k2 after k1 503, got calls=%v", calls)
	}
}

func TestSelectMediaWithFallback_EscalateToNextModel(t *testing.T) {
	var mu sync.Mutex
	var models []string
	setupMediaSelectTestEnv(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		models = append(models, r.URL.Path)
		mu.Unlock()
		if strings.Contains(r.URL.Path, "gemini-3.5-flash-lite") {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"code":503}}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(visionOKBody(`{"best_index": 1, "reason": "flash 3.8"}`)))
	})
	keys := []NamedAPIKey{{Index: 1, Key: "k1"}, {Index: 2, Key: "k2"}}
	idx, reason, model, ok := selectMediaWithFallback(context.Background(), keys, []any{map[string]any{"text": "pick"}}, 3)
	if !ok || idx != 1 || reason != "flash 3.8" || model != "gemini-3.8-flash" {
		t.Fatalf("unexpected escalation: ok=%v idx=%d reason=%q model=%q models=%v", ok, idx, reason, model, models)
	}
}

func TestSelectMediaWithFallback_EscalateToGemini4WithThinkingConfig(t *testing.T) {
	var capturedCfg map[string]any
	setupMediaSelectTestEnv(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "gemini-3.5-flash-lite") || strings.Contains(r.URL.Path, "gemini-3.8-flash") {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":{"code":503}}`))
			return
		}
		bodyBytes, _ := io.ReadAll(r.Body)
		var reqMap map[string]any
		_ = json.Unmarshal(bodyBytes, &reqMap)
		capturedCfg, _ = reqMap["generationConfig"].(map[string]any)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(visionOKBody(`{"best_index": 0, "reason": "helium"}`)))
	})
	keys := []NamedAPIKey{{Index: 1, Key: "k1"}, {Index: 2, Key: "k2"}}
	idx, reason, model, ok := selectMediaWithFallback(context.Background(), keys, []any{map[string]any{"text": "pick"}}, 3)
	if !ok || idx != 0 || reason != "helium" || model != "gemini-helium" {
		t.Fatalf("unexpected gemini4 escalation: ok=%v idx=%d reason=%q model=%q", ok, idx, reason, model)
	}
	th, _ := capturedCfg["thinkingConfig"].(map[string]any)
	if th["thinkingLevel"] != "low" {
		t.Fatalf("expected thinkingLevel=low for gemini-helium, got %#v", capturedCfg)
	}
	if maxTok, _ := capturedCfg["maxOutputTokens"].(float64); maxTok < 2048 {
		t.Fatalf("expected maxOutputTokens >= 2048 for gemini-helium, got %v", maxTok)
	}
}

func TestSelectMediaWithFallback_InvalidJSONRetriesNextModel(t *testing.T) {
	attempt := 0
	setupMediaSelectTestEnv(t, func(w http.ResponseWriter, r *http.Request) {
		attempt++
		w.WriteHeader(http.StatusOK)
		if attempt == 1 {
			_, _ = w.Write([]byte(visionOKBody(`not json at all`)))
			return
		}
		_, _ = w.Write([]byte(visionOKBody(`{"best_index": 2, "reason": "recovered"}`)))
	})
	keys := []NamedAPIKey{{Index: 1, Key: "k1"}}
	idx, reason, model, ok := selectMediaWithFallback(context.Background(), keys, []any{map[string]any{"text": "pick"}}, 3)
	if !ok || idx != 2 || reason != "recovered" || model != "gemini-3.8-flash" {
		t.Fatalf("unexpected recovery: ok=%v idx=%d reason=%q model=%q attempts=%d", ok, idx, reason, model, attempt)
	}
}
