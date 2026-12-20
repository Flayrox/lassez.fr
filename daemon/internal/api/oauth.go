package api

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxOAuthRespBytes int64 = 1 << 20 // 1 MiB

var oauthHTTPClient = &http.Client{Timeout: 15 * time.Second}

func (srv *Server) qoeOAuthBaseURL() string {
	if u := os.Getenv("QOE_API_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	if srv.Resolver != nil {
		if s, err := srv.Resolver.Settings(); err == nil {
			if b, ok := s["qoeBaseUrl"].(string); ok && strings.TrimSpace(b) != "" {
				b = strings.TrimRight(b, "/")
				b = strings.TrimSuffix(b, "/v1")
				return b
			}
		}
	}
	return "https://api.qoe.fi"
}

// POST /api/oauth/token — relaye l'échange de token OAuth PKCE vers qoe.fi
// sans bloquage CORS côté navigateur.
func (srv *Server) oauthToken(w http.ResponseWriter, r *http.Request) {
	baseURL := srv.qoeOAuthBaseURL()
	body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid_request", "error_description": "Corps de requête invalide"})
		return
	}

	targetURL := baseURL + "/v1/oauth/token"
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "server_error", "error_description": err.Error()})
		return
	}

	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/x-www-form-urlencoded"
	}
	req.Header.Set("Content-Type", contentType)
	if auth := r.Header.Get("Authorization"); auth != "" {
		req.Header.Set("Authorization", auth)
	}

	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "bad_gateway", "error_description": "Impossible de joindre qoe.fi : " + err.Error()})
		return
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxOAuthRespBytes))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "bad_gateway", "error_description": "Réponse amont illisible"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(respBody)
}

// GET /api/oauth/userinfo — relaye la requête userinfo (OIDC) avec le Bearer token.
func (srv *Server) oauthUserInfo(w http.ResponseWriter, r *http.Request) {
	baseURL := srv.qoeOAuthBaseURL()
	targetURL := baseURL + "/v1/oauth/userinfo"
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, targetURL, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "server_error", "error_description": err.Error()})
		return
	}

	if auth := r.Header.Get("Authorization"); auth != "" {
		req.Header.Set("Authorization", auth)
	}

	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "bad_gateway", "error_description": "Impossible de joindre qoe.fi : " + err.Error()})
		return
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxOAuthRespBytes))
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": "bad_gateway", "error_description": "Réponse amont illisible"})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(respBody)
}
