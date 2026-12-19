package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestSiteSettingsGetPatchAndValidation(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	srv := New(nil, cfgPath, nil)

	// GET par défaut
	req := httptest.NewRequest(http.MethodGet, "/api/site/settings", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET default expected 200, got %d", rec.Code)
	}
	var initial SiteSettings
	if err := json.NewDecoder(rec.Body).Decode(&initial); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if initial.Mode != "normal" {
		t.Fatalf("expected mode normal, got %q", initial.Mode)
	}
	if initial.Support == nil || initial.Support.Mode != "communaute" || !initial.Support.ShowHomeSupportCard {
		t.Fatalf("expected default support mode communaute with showHomeSupportCard=true, got %+v", initial.Support)
	}
	if len(initial.Socials) == 0 {
		t.Fatalf("expected default socials populated")
	}
	if initial.Elections == nil || !initial.Elections.Enabled || len(initial.Elections.FeaturedLinks) == 0 {
		t.Fatalf("expected default elections config populated, got %+v", initial.Elections)
	}

	// PATCH valide
	body := `{"mode":"degrade","message":"Pic de trafic","disabledServices":["Search","search"],"disabledCategories":["Politique"],"featuredCategorySlug":"Politique","headerNav":[{"id":"home","label":"À la une","href":"/","enabled":true,"highlighted":false},{"id":"elections","label":"Élections","href":"/elections","enabled":true,"highlighted":true,"badge":"2026"}],"elections":{"enabled":true,"title":"Élections","subtitle":"Suivi","keywords":["Municipales","élection"],"pinnedSlugs":["Mon-Article"],"featuredLinks":[{"label":"Municipales 2026","href":"/elections/municipales-2026","badge":"Spécial"}]},"banner":{"enabled":true,"text":"Opération prévue à 02h","level":"alerte"},"socials":[{"id":"qoefi","label":"qoe.fi","handle":"assez.qoe.fi","url":"https://assez.qoe.fi","enabled":true},{"id":"instagram","label":"Instagram","handle":"@lassez.fr","url":"https://instagram.com/lassez.fr","enabled":true}],"support":{"mode":"campagne","eyebrow":"Cagnotte","headline":"Aidez-nous","intro":"Texte","showHomeSupportCard":false,"showSocials":true,"showNewsletter":true,"showShareBlock":true,"showBudget":false,"showFaq":true,"campaignCtaLabel":"Participer","campaignUrl":"https://helloasso.com/lassez","campaignNote":"Sans frais"}}`
	req = httptest.NewRequest(http.MethodPatch, "/api/site/settings", strings.NewReader(body))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var updated SiteSettings
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated failed: %v", err)
	}
	if updated.Mode != "degrade" || len(updated.DisabledServices) != 1 || updated.DisabledServices[0] != "search" {
		t.Fatalf("unexpected updated settings: %+v", updated)
	}
	if updated.FeaturedCategorySlug != "politique" {
		t.Fatalf("expected featuredCategorySlug politique, got %q", updated.FeaturedCategorySlug)
	}
	if len(updated.HeaderNav) != 2 || !updated.HeaderNav[1].Highlighted || updated.HeaderNav[1].Badge != "2026" {
		t.Fatalf("unexpected headerNav: %+v", updated.HeaderNav)
	}
	if updated.Elections == nil || len(updated.Elections.Keywords) != 2 || updated.Elections.PinnedSlugs[0] != "mon-article" {
		t.Fatalf("unexpected elections: %+v", updated.Elections)
	}
	if updated.Banner == nil || updated.Banner.Level != "alerte" || !updated.Banner.Enabled {
		t.Fatalf("unexpected banner: %+v", updated.Banner)
	}
	if len(updated.Socials) != 2 || updated.Socials[1].URL != "https://instagram.com/lassez.fr" {
		t.Fatalf("unexpected socials: %+v", updated.Socials)
	}
	if updated.Support == nil || updated.Support.Mode != "campagne" || updated.Support.CampaignUrl != "https://helloasso.com/lassez" || updated.Support.ShowHomeSupportCard {
		t.Fatalf("unexpected support: %+v", updated.Support)
	}

	// PATCH invalide : mode global
	bad := httptest.NewRequest(http.MethodPatch, "/api/site/settings", bytes.NewBufferString(`{"mode":"boom"}`))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, bad)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid mode expected 400, got %d", rec.Code)
	}

	// PATCH invalide : URL javascript dans socials
	badJS := httptest.NewRequest(http.MethodPatch, "/api/site/settings", bytes.NewBufferString(`{"socials":[{"id":"x","label":"X","url":"javascript:alert(1)","enabled":true}]}`))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, badJS)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("javascript URL expected 400, got %d", rec.Code)
	}

	// PATCH invalide : href dangereux dans headerNav
	badNav := httptest.NewRequest(http.MethodPatch, "/api/site/settings", bytes.NewBufferString(`{"headerNav":[{"id":"bad","label":"Bad","href":"javascript:alert(1)","enabled":true}]}`))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, badNav)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("javascript headerNav href expected 400, got %d", rec.Code)
	}

	// PATCH invalide : href dangereux dans elections.featuredLinks
	badEl := httptest.NewRequest(http.MethodPatch, "/api/site/settings", bytes.NewBufferString(`{"elections":{"enabled":true,"featuredLinks":[{"label":"Bad","href":"//evil.example"}]}}`))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, badEl)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("protocol-relative elections href expected 400, got %d", rec.Code)
	}

	// PATCH invalide : support.mode
	badSupport := httptest.NewRequest(http.MethodPatch, "/api/site/settings", bytes.NewBufferString(`{"support":{"mode":"invalide"}}`))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, badSupport)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid support mode expected 400, got %d", rec.Code)
	}
}

func TestCORSAndAuthMiddleware(t *testing.T) {
	t.Setenv("DAEMON_API_TOKEN", "secret-token-test")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://regie.lassez.fr")

	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	srv := New(nil, cfgPath, nil)

	// Origin autorisée + méthode DELETE
	opt := httptest.NewRequest(http.MethodOptions, "/api/site/settings", nil)
	opt.Header.Set("Origin", "https://regie.lassez.fr")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, opt)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS expected 204, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://regie.lassez.fr" {
		t.Fatalf("expected allowed origin echoed, got %q", got)
	}
	if !strings.Contains(rec.Header().Get("Access-Control-Allow-Methods"), "DELETE") {
		t.Fatalf("expected DELETE in Allow-Methods, got %q", rec.Header().Get("Access-Control-Allow-Methods"))
	}

	// Origin refusée
	badOpt := httptest.NewRequest(http.MethodOptions, "/api/site/settings", nil)
	badOpt.Header.Set("Origin", "https://evil.example")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, badOpt)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("evil origin should not be allowed, got %q", got)
	}

	// Route publique GET /api/site/settings sans jeton -> 200
	pub := httptest.NewRequest(http.MethodGet, "/api/site/settings", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, pub)
	if rec.Code != http.StatusOK {
		t.Fatalf("public GET expected 200, got %d", rec.Code)
	}

	// Route admin PATCH sans jeton -> 401
	unauth := httptest.NewRequest(http.MethodPatch, "/api/site/settings", strings.NewReader(`{"mode":"maintenance"}`))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, unauth)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth PATCH expected 401, got %d", rec.Code)
	}

	// Route admin PATCH avec bon jeton -> 200
	authReq := httptest.NewRequest(http.MethodPatch, "/api/site/settings", strings.NewReader(`{"mode":"maintenance"}`))
	authReq.Header.Set("Authorization", "Bearer secret-token-test")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, authReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("auth PATCH expected 200, got %d", rec.Code)
	}
}
