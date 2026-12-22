package nodes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsManagedTokenAllowed(t *testing.T) {
	if _, ok := IsManagedTokenAllowed("TWITTER_AUTH_TOKEN"); !ok {
		t.Fatalf("TWITTER_AUTH_TOKEN must be allowed")
	}
	if _, ok := IsManagedTokenAllowed("GEMINI_API_KEY_1"); !ok {
		t.Fatalf("GEMINI_API_KEY_1 must be allowed")
	}
	if _, ok := IsManagedTokenAllowed("DAEMON_API_TOKEN"); ok {
		t.Fatalf("DAEMON_API_TOKEN must NOT be exposed in token updater allowlist")
	}
}

func TestUpsertEnvFileAtomic(t *testing.T) {
	dir := t.TempDir()
	envFile := filepath.Join(dir, ".env")
	if err := os.WriteFile(envFile, []byte("FOO=bar\nTWITTER_AUTH_TOKEN=\"oldtoken\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := upsertEnvFile(envFile, "TWITTER_AUTH_TOKEN", "new_secret_token_value"); err != nil {
		t.Fatalf("upsertEnvFile error: %v", err)
	}
	raw, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	txt := string(raw)
	if !strings.Contains(txt, "FOO=bar") || !strings.Contains(txt, `TWITTER_AUTH_TOKEN="new_secret_token_value"`) || strings.Contains(txt, "oldtoken") {
		t.Fatalf("unexpected .env content: %s", txt)
	}
	st, err := os.Stat(envFile)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("expected 0600 mode, got %o", st.Mode().Perm())
	}
}

func TestCheckRSSHubTwitterToken(t *testing.T) {
	orig := rsshubTestURL
	defer func() { rsshubTestURL = orig }()

	srv401 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid auth_token"))
	}))
	defer srv401.Close()

	rsshubTestURL = srv401.URL
	st := checkRSSHubTwitterToken(context.Background(), "2026-12-22T18:00:00Z")
	if st.Status != "error" || !strings.Contains(st.Message, "401") {
		t.Fatalf("expected error on 401, got %+v", st)
	}

	srv200 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<rss></rss>"))
	}))
	defer srv200.Close()

	rsshubTestURL = srv200.URL
	st2 := checkRSSHubTwitterToken(context.Background(), "2026-12-22T18:00:00Z")
	if st2.Status != "ok" {
		t.Fatalf("expected ok on 200, got %+v", st2)
	}
}

func TestRecordAndClearPaidGeminiError(t *testing.T) {
	ClearPaidGeminiError()
	RecordPaidGeminiError(os.ErrNotExist) // non-auth/quota error ignored
	paidGeminiErrMu.RLock()
	if paidGeminiErrSt != "" {
		paidGeminiErrMu.RUnlock()
		t.Fatalf("unrelated error must be ignored")
	}
	paidGeminiErrMu.RUnlock()

	RecordPaidGeminiError(httpErrStub("HTTP 429 quota exceeded"))
	paidGeminiErrMu.RLock()
	if paidGeminiErrSt != "warning" {
		paidGeminiErrMu.RUnlock()
		t.Fatalf("expected warning on 429, got %q", paidGeminiErrSt)
	}
	paidGeminiErrMu.RUnlock()

	ClearPaidGeminiError()
	paidGeminiErrMu.RLock()
	if paidGeminiErrSt != "" {
		paidGeminiErrMu.RUnlock()
		t.Fatalf("expected cleared error state")
	}
	paidGeminiErrMu.RUnlock()
}

type httpErrStub string

func (e httpErrStub) Error() string { return string(e) }
