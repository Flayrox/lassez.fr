package api

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxOAuthRespBytes int64 = 1 << 20 // 1 MiB
	oauthRateWindow         = 5 * time.Minute
	oauthRateMax            = 30
	oauthRateMaxKeys        = 5000
)

type oauthRateBucket struct {
	count   int
	resetAt time.Time
}

var (
	oauthRateMu      sync.Mutex
	oauthRateBuckets = map[string]oauthRateBucket{}
	oauthHTTPClient  = &http.Client{Timeout: 15 * time.Second}
)

func oauthClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			if ip := strings.TrimSpace(parts[i]); ip != "" {
				return ip
			}
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func allowOAuthRequest(r *http.Request) (bool, int) {
	ip := oauthClientIP(r)
	now := time.Now()
	oauthRateMu.Lock()
	defer oauthRateMu.Unlock()

	b, ok := oauthRateBuckets[ip]
	if !ok || !now.Before(b.resetAt) {
		if len(oauthRateBuckets) >= oauthRateMaxKeys {
			for k, v := range oauthRateBuckets {
				if !now.Before(v.resetAt) {
					delete(oauthRateBuckets, k)
				}
			}
			if len(oauthRateBuckets) >= oauthRateMaxKeys {
				for k := range oauthRateBuckets {
					delete(oauthRateBuckets, k)
					break
				}
			}
		}
		oauthRateBuckets[ip] = oauthRateBucket{count: 1, resetAt: now.Add(oauthRateWindow)}
		return true, 0
	}
	if b.count >= oauthRateMax {
		retryAfter := int(time.Until(b.resetAt).Seconds())
		if retryAfter < 1 {
			retryAfter = 1
		}
		return false, retryAfter
	}
	b.count++
	oauthRateBuckets[ip] = b
	return true, 0
}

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
	if ok, retryAfter := allowOAuthRequest(r); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "rate_limit_exceeded", "error_description": "Trop de requêtes, réessayez plus tard."})
		return
	}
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
	if ok, retryAfter := allowOAuthRequest(r); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": "rate_limit_exceeded", "error_description": "Trop de requêtes, réessayez plus tard."})
		return
	}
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
