package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestElectionsPublicAllowlist(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "pipeline.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) { return map[string]any{}, nil })
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	defer client.Close()

	srv := New(client, filepath.Join(tmp, "config.yaml"), nil)
	t.Setenv("DAEMON_API_TOKEN", "admin-secret-token")

	electionsDir := srv.electionsDir()
	if err := os.MkdirAll(electionsDir, 0o755); err != nil {
		t.Fatalf("mkdir elections: %v", err)
	}
	reg := electionsRegistry{
		DisplaySlugs: []string{"municipales-2026"},
		SitemapSlugs: []string{"municipales-2026"},
		TargetSlug:   "municipales-2026",
	}
	if err := srv.writeRegistry(reg); err != nil {
		t.Fatalf("writeRegistry: %v", err)
	}

	regDB := filepath.Join(electionsDir, "municipales-2026.db")
	strayDB := filepath.Join(electionsDir, "stray-junk.db")
	if err := createElectionDb(regDB); err != nil {
		t.Fatalf("createElectionDb registered: %v", err)
	}
	if err := createElectionDb(strayDB); err != nil {
		t.Fatalf("createElectionDb stray: %v", err)
	}
	defer CloseCachedDBs()

	handler := srv.Handler()

	// 1. Unauthenticated GET /api/elections returns ONLY registered slugs.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/elections", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/elections expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Elections []electionInfo `json:"elections"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listResp.Elections) != 1 || listResp.Elections[0].Slug != "municipales-2026" {
		t.Fatalf("expected only municipales-2026, got %+v", listResp.Elections)
	}

	// 2. Unregistered stray DB summary/results return 404.
	for _, p := range []string{"/api/elections/stray-junk/summary", "/api/elections/stray-junk/results"} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, p, nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s expected 404, got %d (%s)", p, rec.Code, rec.Body.String())
		}
	}

	// 3. Unknown slug returns 404 and does NOT create unknown-slug.db.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/elections/unknown-slug/summary", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET unknown-slug summary expected 404, got %d (%s)", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(electionsDir, "unknown-slug.db")); !os.IsNotExist(err) {
		t.Fatalf("unknown-slug.db must NOT be created on disk")
	}

	// 4. Registered slug returns 200.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/summary", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET municipales-2026 summary expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
}
