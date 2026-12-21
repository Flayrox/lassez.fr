package publish

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNotifyIndexNowPayloadAndHeaders(t *testing.T) {
	var called int32
	var gotContentType string
	var gotPayload indexNowPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&called, 1)
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		gotContentType = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	const testKey = "testkey123456"
	t.Setenv("INDEXNOW_KEY", testKey)
	t.Setenv("INDEXNOW_ENDPOINT", srv.URL)
	t.Setenv("WEBSUB_ENABLED", "false")

	NotifySearchEcosystem(context.Background(), []string{
		"https://lassez.fr/articles/one",
		"https://lassez.fr/articles/one", // duplicate
		"ftp://lassez.fr/ignored",
	})

	if atomic.LoadInt32(&called) != 1 {
		t.Fatalf("expected 1 IndexNow request, got %d", called)
	}
	if !strings.HasPrefix(gotContentType, "application/json") {
		t.Errorf("Content-Type = %q, want application/json*", gotContentType)
	}
	if gotPayload.Host != "lassez.fr" {
		t.Errorf("host = %q, want lassez.fr", gotPayload.Host)
	}
	if gotPayload.Key != testKey {
		t.Errorf("key = %q, want %q", gotPayload.Key, testKey)
	}
	wantKeyLoc := "https://lassez.fr/" + testKey + ".txt"
	if gotPayload.KeyLocation != wantKeyLoc {
		t.Errorf("keyLocation = %q, want %q", gotPayload.KeyLocation, wantKeyLoc)
	}
	if len(gotPayload.URLList) != 1 || gotPayload.URLList[0] != "https://lassez.fr/articles/one" {
		t.Errorf("urlList = %#v, want single deduplicated https URL", gotPayload.URLList)
	}
}

func TestNotifyWebSubFormPayload(t *testing.T) {
	var called int32
	var gotContentType, gotMode, gotURL string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&called, 1)
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		gotContentType = r.Header.Get("Content-Type")
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse form: %v", err)
		}
		gotMode = r.FormValue("hub.mode")
		gotURL = r.FormValue("hub.url")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	t.Setenv("INDEXNOW_KEY", "")
	t.Setenv("WEBSUB_ENABLED", "true")
	t.Setenv("WEBSUB_HUB_URL", srv.URL)
	t.Setenv("WEBSUB_FEED_URL", "https://lassez.fr/rss.xml")

	NotifySearchEcosystem(context.Background(), nil)

	if atomic.LoadInt32(&called) != 1 {
		t.Fatalf("expected 1 WebSub request, got %d", called)
	}
	if !strings.HasPrefix(gotContentType, "application/x-www-form-urlencoded") {
		t.Errorf("Content-Type = %q, want application/x-www-form-urlencoded", gotContentType)
	}
	if gotMode != "publish" {
		t.Errorf("hub.mode = %q, want publish", gotMode)
	}
	if gotURL != "https://lassez.fr/rss.xml" {
		t.Errorf("hub.url = %q, want https://lassez.fr/rss.xml", gotURL)
	}
}

func TestNotifyNoOpWhenDisabled(t *testing.T) {
	var called int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&called, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	t.Setenv("INDEXNOW_KEY", "")
	t.Setenv("INDEXNOW_ENDPOINT", srv.URL)
	t.Setenv("WEBSUB_ENABLED", "false")
	t.Setenv("WEBSUB_HUB_URL", srv.URL)

	NotifySearchEcosystem(context.Background(), []string{"https://lassez.fr/articles/one"})

	if atomic.LoadInt32(&called) != 0 {
		t.Fatalf("expected 0 requests when disabled, got %d", called)
	}
}

func TestFilterHTTPURLs(t *testing.T) {
	in := []string{
		"  https://lassez.fr/a  ",
		"http://lassez.fr/b",
		"https://lassez.fr/a",
		"javascript:alert(1)",
		"ftp://lassez.fr/file",
		"/relative/path",
		"https://",
		"",
		"   ",
	}
	got := filterHTTPURLs(in)
	want := []string{"https://lassez.fr/a", "http://lassez.fr/b"}
	if len(got) != len(want) {
		t.Fatalf("filterHTTPURLs len = %d (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("filterHTTPURLs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
