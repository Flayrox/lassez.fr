// Endpoint de test Gemini — le studio (Système → Clé API Gemini) vérifie que la
// clé/pool configuré est valide avec gemini-3.5-flash-lite (500 RPD gratuits)
// pour ne jamais gaspiller le quota précieux des modèles lourds. Aucune clé
// brute n'est jamais journalisée ni retournée.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
)

const geminiTestModel = "gemini-3.5-flash-lite"

var geminiTestHTTPClient = &http.Client{Timeout: 15 * time.Second}

func pingGeminiLite(ctx context.Context, apiKey string) (int64, string, error) {
	payload := map[string]any{
		"contents": []map[string]any{
			{
				"role": "user",
				"parts": []map[string]any{
					{"text": "Réponds uniquement par le mot : OK"},
				},
			},
		},
		"generationConfig": map[string]any{
			"temperature":     0,
			"maxOutputTokens": 16,
		},
	}
	rawBody, err := json.Marshal(payload)
	if err != nil {
		return 0, "", err
	}
	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", geminiTestModel)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	start := time.Now()
	resp, err := geminiTestHTTPClient.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("erreur réseau Gemini : %s", scrubKey(err.Error(), apiKey))
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, "", fmt.Errorf("réponse Gemini illisible")
	}
	if resp.StatusCode != http.StatusOK {
		return 0, "", fmt.Errorf("Gemini HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return 0, "", fmt.Errorf("JSON Gemini invalide")
	}
	reply := ""
	if len(parsed.Candidates) > 0 && len(parsed.Candidates[0].Content.Parts) > 0 {
		reply = strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text)
	}
	return time.Since(start).Milliseconds(), reply, nil
}

func scrubKey(msg, key string) string {
	if key == "" {
		return msg
	}
	return strings.ReplaceAll(msg, key, "[REDACTED]")
}

// testGemini — POST /api/gemini/test → {ok:true, model, latencyMs, reply, keyIndex, poolSize}
// ou {ok:false, error}. Toujours 200 : l'échec est une donnée métier que l'UI
// affiche, pas une panne HTTP.
func (srv *Server) testGemini(w http.ResponseWriter, r *http.Request) {
	pool := nodes.GeminiAPIKeyPool(srv.Resolver, "research")
	if len(pool) == 0 {
		writeJSON(w, 200, map[string]any{
			"ok":    false,
			"error": "Aucune clé Gemini configurée (GEMINI_API_KEY_1..4 ou Système → Clé API Gemini).",
		})
		return
	}

	var lastErr error
	for _, entry := range pool {
		latency, reply, err := pingGeminiLite(r.Context(), entry.Key)
		if err == nil {
			writeJSON(w, 200, map[string]any{
				"ok":        true,
				"model":     geminiTestModel,
				"latencyMs": latency,
				"reply":     reply,
				"keyIndex":  entry.Index,
				"poolSize":  len(pool),
			})
			return
		}
		lastErr = fmt.Errorf("clé #%d : %w", entry.Index, err)
	}

	errMsg := "échec du test Gemini"
	if lastErr != nil {
		errMsg = lastErr.Error()
	}
	writeJSON(w, 200, map[string]any{"ok": false, "model": geminiTestModel, "poolSize": len(pool), "error": errMsg})
}

// testVertex — POST /api/vertex/test → {ok:true, latencyMs, reply, project,
// region, model} ou {ok:false, error}. Teste le secours Vertex AI (compte de
// service Google Cloud) sur le MÊME chemin que le pipeline, recherche web
// comprise.
func (srv *Server) testVertex(w http.ResponseWriter, r *http.Request) {
	vc := nodes.VertexAIConfig(srv.Resolver)
	if vc == nil {
		writeJSON(w, 200, map[string]any{
			"ok":    false,
			"error": "Aucun compte de service Vertex AI configuré. Colle le JSON dans Système → Vertex AI (secours), puis enregistre.",
		})
		return
	}

	latency, reply, err := nodes.PingVertex(r.Context(), vc)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{
		"ok":        true,
		"model":     "gemini-3.8-flash",
		"latencyMs": latency,
		"reply":     reply,
		"project":   vc.ProjectID,
		"region":    vc.Region,
	})
}
