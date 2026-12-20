package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/api"
	"github.com/Flayrox/lassez.fr/daemon/internal/assistant"
	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func setupTestServer(t *testing.T) (*api.Server, func()) {
	t.Helper()
	tmpDir, err := os.MkdirTemp("", "api_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	dbPath := filepath.Join(tmpDir, "test.db")
	cfgPath := filepath.Join(tmpDir, "config.yaml")

	// Init minimal config
	_ = os.WriteFile(cfgPath, []byte(`
scheduling:
  mode: weekly
  weeklySlots: []
publisher:
  enableDiscord: true
`), 0o644)

	provider := func() (map[string]any, error) {
		return config.LoadYAMLSettings(cfgPath)
	}
	resolver := config.NewResolverFromProvider(provider)
	client, err := store.NewLocal(dbPath, provider)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	pipelines := []config.PipelineMeta{
		{ID: "principal", Name: "Principal", Port: 4406, Enabled: true},
		{ID: "flash", Name: "Flash", Port: 4407, Enabled: true},
	}

	srv := api.New(client, cfgPath, resolver)
	srv.Pipelines = pipelines

	cleanup := func() {
		_ = client.Close()
		_ = os.RemoveAll(tmpDir)
	}

	return srv, cleanup
}

func TestHealthz(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/healthz", nil)
	rec := httptest.NewRecorder()

	srv.Mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	var res map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Errorf("invalid json response: %v", err)
	}
	if res["ok"] != true {
		t.Errorf("expected ok: true, got %v", res["ok"])
	}
}

func TestListPipelines(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/api/pipelines", nil)
	rec := httptest.NewRecorder()

	srv.Mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	var res struct {
		Data []config.PipelineMeta `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(res.Data) != 2 {
		t.Errorf("expected 2 pipelines, got %d", len(res.Data))
	}
}

func TestGetAndPatchConfig(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	// 1. GET config
	req := httptest.NewRequest(http.MethodGet, "/api/config", nil)
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /api/config: expected 200, got %d", rec.Code)
	}

	// 2. PATCH config
	patchBody := []byte(`{"scheduling": {"scrapingIntervalMinutes": 45}}`)
	reqPatch := httptest.NewRequest(http.MethodPatch, "/api/config", bytes.NewReader(patchBody))
	reqPatch.Header.Set("Content-Type", "application/json")
	recPatch := httptest.NewRecorder()
	srv.Mux.ServeHTTP(recPatch, reqPatch)
	if recPatch.Code != http.StatusOK {
		t.Errorf("PATCH /api/config: expected 200, got %d", recPatch.Code)
	}
}

func TestRouteSignal(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	// 1. Create a signal
	err := srv.Client.CreateSignals([]map[string]any{
		{
			"raw_data": `{"clusterTitle": "Test Signal"}`,
			"status":   "INGESTED",
			"tags":     `["test"]`,
		},
	})
	if err != nil {
		t.Fatalf("failed to create signal: %v", err)
	}

	sigs, err := srv.Client.GetSignalsByStatus("INGESTED")
	if err != nil || len(sigs) == 0 {
		t.Fatalf("signal not found")
	}
	sigID := sigs[0].ID.Number()

	// 2. Route signal to flash
	body := map[string]any{
		"signal_id":          sigID,
		"target_pipeline_id": "flash",
	}
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/signals/route", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("POST /api/signals/route: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestScheduleAndDeletePublication(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	if err := srv.Client.CreateSignals([]map[string]any{
		{
			"raw_data": `{"clusterTitle": "Signal à programmer"}`,
			"status":   "PENDING",
			"tags":     `["actu"]`,
		},
	}); err != nil {
		t.Fatalf("failed to create signal: %v", err)
	}
	sigs, err := srv.Client.GetSignalsByStatus("PENDING")
	if err != nil || len(sigs) == 0 {
		t.Fatalf("signal not found")
	}
	sigID := sigs[0].ID.Number()

	// Schedule signal
	when := time.Now().UTC().Add(2 * time.Hour).Truncate(time.Second).Format(time.RFC3339)
	raw, _ := json.Marshal(map[string]any{
		"signal_id":    sigID,
		"scheduled_at": when,
		"platforms":    []string{"QOE"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/signals/schedule", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/signals/schedule: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Verify publication listed
	getReq := httptest.NewRequest(http.MethodGet, "/api/publications?limit=10", nil)
	getRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /api/publications: expected 200, got %d", getRec.Code)
	}
	var pubResp struct {
		Data []struct {
			ID       string `json:"id"`
			Platform string `json:"platform"`
		} `json:"data"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &pubResp); err != nil {
		t.Fatalf("decode publications: %v", err)
	}
	if len(pubResp.Data) != 1 || pubResp.Data[0].Platform != "QOE" {
		t.Fatalf("expected 1 QOE publication, got %+v", pubResp.Data)
	}

	// Delete publication
	delRaw, _ := json.Marshal(map[string]any{
		"id":     pubResp.Data[0].ID,
		"delete": true,
	})
	delReq := httptest.NewRequest(http.MethodPatch, "/api/publications", bytes.NewReader(delRaw))
	delReq.Header.Set("Content-Type", "application/json")
	delRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("PATCH /api/publications delete: expected 200, got %d (%s)", delRec.Code, delRec.Body.String())
	}

	after, err := srv.Client.ListPublications(10)
	if err != nil {
		t.Fatalf("ListPublications after delete: %v", err)
	}
	if len(after) != 0 {
		t.Fatalf("expected 0 publications after delete, got %d", len(after))
	}
}

func TestPatchSignalTaxonomy(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	if err := srv.Client.CreateSignals([]map[string]any{
		{
			"raw_data": `{"clusterTitle": "Signal à reclasser"}`,
			"status":   "PENDING",
			"taxonomy": "FLASH",
			"tags":     `["politique"]`,
		},
	}); err != nil {
		t.Fatalf("failed to create signal: %v", err)
	}
	sigs, err := srv.Client.GetSignalsByStatus("PENDING")
	if err != nil || len(sigs) == 0 {
		t.Fatalf("signal not found")
	}
	sigID := sigs[0].ID.Number()

	raw, _ := json.Marshal(map[string]any{
		"ids":      []int64{sigID},
		"taxonomy": "alerte",
	})
	req := httptest.NewRequest(http.MethodPatch, "/api/signals", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH /api/signals taxonomy: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	updated, err := srv.Client.GetSignalsByStatus("PENDING")
	if err != nil || len(updated) == 0 {
		t.Fatalf("updated signal not found")
	}
	if updated[0].Taxonomy != "ALERTE" {
		t.Fatalf("expected taxonomy ALERTE, got %q", updated[0].Taxonomy)
	}
}

func TestAuthFailClosedAndMediaProxyProtected(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	t.Run("production without token fails closed", func(t *testing.T) {
		t.Setenv("DAEMON_API_TOKEN", "")
		t.Setenv("APP_ENV", "production")
		req := httptest.NewRequest(http.MethodGet, "/api/signals", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d (%s)", rec.Code, rec.Body.String())
		}

		// Public healthz still works
		hReq := httptest.NewRequest(http.MethodGet, "/api/healthz", nil)
		hRec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(hRec, hReq)
		if hRec.Code != http.StatusOK {
			t.Fatalf("expected healthz 200, got %d", hRec.Code)
		}
	})

	t.Run("RequireAuth true without token fails closed", func(t *testing.T) {
		t.Setenv("DAEMON_API_TOKEN", "")
		t.Setenv("APP_ENV", "development")
		srv.RequireAuth = true
		defer func() { srv.RequireAuth = false }()

		req := httptest.NewRequest(http.MethodGet, "/api/config", nil)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	})

	t.Run("media proxy requires auth and SSE accepts query token", func(t *testing.T) {
		t.Setenv("DAEMON_API_TOKEN", "secret-test-token")
		t.Setenv("APP_ENV", "production")

		mReq := httptest.NewRequest(http.MethodGet, "/api/media/proxy?url=https://example.com/a.png", nil)
		mRec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(mRec, mReq)
		if mRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected /api/media/proxy 401 without token, got %d", mRec.Code)
		}

		// Query token must NOT unlock non-SSE routes
		cReq := httptest.NewRequest(http.MethodGet, "/api/config?token=secret-test-token", nil)
		cRec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(cRec, cReq)
		if cRec.Code != http.StatusUnauthorized {
			t.Fatalf("expected /api/config 401 with query token, got %d", cRec.Code)
		}

		// Bearer token unlocks protected routes
		okReq := httptest.NewRequest(http.MethodGet, "/api/config", nil)
		okReq.Header.Set("Authorization", "Bearer secret-test-token")
		okRec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(okRec, okReq)
		if okRec.Code != http.StatusOK {
			t.Fatalf("expected /api/config 200 with bearer token, got %d", okRec.Code)
		}

		// SSE /api/events rejects invalid query token
		badSSE := httptest.NewRequest(http.MethodGet, "/api/events?token=wrong", nil)
		badSSERec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(badSSERec, badSSE)
		if badSSERec.Code != http.StatusUnauthorized {
			t.Fatalf("expected /api/events 401 with wrong query token, got %d", badSSERec.Code)
		}

		// SSE /api/events passes AuthMiddleware with valid query token
		passed := false
		authHandler := srv.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			passed = true
			w.WriteHeader(http.StatusOK)
		}))
		sseReq := httptest.NewRequest(http.MethodGet, "/api/events?token=secret-test-token", nil)
		sseRec := httptest.NewRecorder()
		authHandler.ServeHTTP(sseRec, sseReq)
		if !passed || sseRec.Code != http.StatusOK {
			t.Fatalf("expected /api/events to accept valid query token, got passed=%v code=%d", passed, sseRec.Code)
		}
	})
}

func TestRecoverAndMaxBodyMiddlewares(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	t.Setenv("DAEMON_API_TOKEN", "")
	t.Setenv("APP_ENV", "development")

	t.Run("panic recovery returns 500 JSON", func(t *testing.T) {
		h := api.RecoverMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic("boom test")
		}))
		req := httptest.NewRequest(http.MethodGet, "/panic", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "erreur interne") {
			t.Fatalf("unexpected body: %s", rec.Body.String())
		}
	})

	t.Run("oversized body rejected with 413", func(t *testing.T) {
		big := `{"message":"` + strings.Repeat("a", (2<<20)+100) + `"}`
		req := httptest.NewRequest(http.MethodPatch, "/api/site/settings", strings.NewReader(big))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("expected 413, got %d (%s)", rec.Code, rec.Body.String())
		}
	})
}

func TestSecretsFilePermissions(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	body := []byte(`{"publisher":{"qoeApiKey":"dummy-test-placeholder"}}`)
	req := httptest.NewRequest(http.MethodPatch, "/api/secrets", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH /api/secrets: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	secPath := filepath.Join(filepath.Dir(srv.ConfigPath), ".secrets.yaml")
	info, err := os.Stat(secPath)
	if err != nil {
		t.Fatalf("stat .secrets.yaml: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected .secrets.yaml mode 0600, got %04o", perm)
	}
}

func TestAssistantPipelineIDValidation(t *testing.T) {
	valid := []string{"principal", "flash_v2", "palestine-2026", "A1_b2-c3"}
	for _, id := range valid {
		if !assistant.IsValidPipelineID(id) {
			t.Errorf("expected valid pipeline ID %q", id)
		}
	}
	invalid := []string{"", "../evil", "a/b", "a\\b", "has space", strings.Repeat("x", 65), "foo.bar", "pipe;rm"}
	for _, id := range invalid {
		if assistant.IsValidPipelineID(id) {
			t.Errorf("expected invalid pipeline ID %q to be rejected", id)
		}
	}
}

func TestEventHubUnsubscribeOnce(t *testing.T) {
	hub := api.NewEventHub()
	_, unsub := hub.Subscribe()
	// Calling unsub twice must not panic.
	unsub()
	unsub()
}

func TestMediaProxySSRFCGNATAndNoWildcardCORS(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	blocked := []string{
		"http://100.64.0.1/a.png",
		"http://100.127.255.254/a.png",
		"http://[fd00::1]/a.png",
		"http://[fe80::1]/a.png",
		"http://224.0.0.1/a.png",
		"http://0.0.0.0/a.png",
		"http://[::ffff:127.0.0.1]/a.png",
		"http://[::ffff:100.64.0.1]/a.png",
	}
	for _, target := range blocked {
		req := httptest.NewRequest(http.MethodGet, "/api/media/proxy?url="+target, nil)
		rec := httptest.NewRecorder()
		srv.Mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("expected 403 for %s, got %d (%s)", target, rec.Code, rec.Body.String())
		}
		if acao := rec.Header().Get("Access-Control-Allow-Origin"); acao == "*" {
			t.Errorf("unexpected wildcard CORS header for %s", target)
		}
	}
}
