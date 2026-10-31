package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOAuthTokenAndUserInfoProxy(t *testing.T) {
	// Mock qoe.fi server
	mockQoe := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/oauth/token":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			_ = r.ParseForm()
			if r.FormValue("grant_type") != "authorization_code" {
				w.WriteHeader(http.StatusBadRequest)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": "unsupported_grant_type"})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "mock_access_token_123",
				"token_type":   "Bearer",
				"expires_in":   3600,
				"id_token":     "mock_id_token",
			})
		case "/v1/oauth/userinfo":
			if r.Header.Get("Authorization") != "Bearer mock_access_token_123" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub":   "user_123",
				"email": "test@lassez.fr",
				"name":  "Testeur L'Assez",
				"media": map[string]any{
					"isMember": true,
					"role":     "OWNER",
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockQoe.Close()

	t.Setenv("QOE_API_URL", mockQoe.URL)

	srv := &Server{Mux: http.NewServeMux()}
	srv.Mux.HandleFunc("POST /api/oauth/token", srv.oauthToken)
	srv.Mux.HandleFunc("GET /api/oauth/userinfo", srv.oauthUserInfo)

	// 1. Test POST /api/oauth/token
	formBody := strings.NewReader("grant_type=authorization_code&code=test_code&client_id=cid&redirect_uri=https://studio.lassez.fr/auth/callback&code_verifier=cv")
	req := httptest.NewRequest(http.MethodPost, "/api/oauth/token", formBody)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body: %s)", rec.Code, rec.Body.String())
	}
	var tokenRes map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &tokenRes); err != nil {
		t.Fatalf("failed to decode token response: %v", err)
	}
	if tokenRes["access_token"] != "mock_access_token_123" {
		t.Errorf("unexpected access_token: %v", tokenRes["access_token"])
	}

	// 2. Test GET /api/oauth/userinfo
	reqUser := httptest.NewRequest(http.MethodGet, "/api/oauth/userinfo", nil)
	reqUser.Header.Set("Authorization", "Bearer mock_access_token_123")
	recUser := httptest.NewRecorder()
	srv.Mux.ServeHTTP(recUser, reqUser)

	if recUser.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body: %s)", recUser.Code, recUser.Body.String())
	}
	var userRes map[string]any
	if err := json.Unmarshal(recUser.Body.Bytes(), &userRes); err != nil {
		t.Fatalf("failed to decode userinfo response: %v", err)
	}
	if userRes["email"] != "test@lassez.fr" {
		t.Errorf("unexpected email: %v", userRes["email"])
	}
}
