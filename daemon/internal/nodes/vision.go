package nodes

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

const (
	visionModel         = "gemini-3.5-flash-lite"
	visionMaxImageBytes = 4 << 20  // 4 Mo pour images
	visionMaxVideoBytes = 12 << 20 // 12 Mo pour clips vidéo MP4
	visionDLTimeout     = 15 * time.Second
	visionCallTimeout   = 30 * time.Second
)

// AnalyzeMediaURL télécharge une image (<= 4 Mo) ou un clip vidéo MP4 (<= 12 Mo)
// en mode SSRF-safe et retourne une description factuelle de 2 phrases via
// gemini-3.5-flash-lite (2 000 RPD gratuits sur 4 clés, sans toucher au quota rédaction).
func AnalyzeMediaURL(ctx context.Context, keyPool []NamedAPIKey, mediaURL, contextText string, resolver *config.Resolver) (string, error) {
	if len(keyPool) == 0 {
		return "", fmt.Errorf("aucune clé Gemini disponible pour l'analyse visuelle")
	}
	rawURL := strings.TrimSpace(mediaURL)
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return "", fmt.Errorf("URL média invalide")
	}

	dlClient := &http.Client{
		Timeout:       visionDLTimeout,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	reqCtx, cancel := context.WithTimeout(ctx, visionDLTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/2.0; +https://lassez.fr)")
	resp, err := dlClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("média HTTP %d", resp.StatusCode)
	}
	mimeType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	isVideo := false
	maxBytes := int64(visionMaxImageBytes)
	switch mimeType {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	case "video/mp4":
		isVideo = true
		maxBytes = visionMaxVideoBytes
	default:
		if strings.HasSuffix(strings.ToLower(strings.Split(rawURL, "?")[0]), ".mp4") {
			mimeType = "video/mp4"
			isVideo = true
			maxBytes = visionMaxVideoBytes
		} else {
			return "", fmt.Errorf("type média non supporté (%s)", mimeType)
		}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) == 0 || int64(len(data)) > maxBytes {
		return "", fmt.Errorf("taille média hors bornes (%d octets)", len(data))
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	mediaLabel := "cette image/miniature vidéo"
	if isVideo {
		mediaLabel = "ce clip vidéo (décris les mouvements et actions visibles : charges policières ou CRS, gaz lacrymogène, interpellations, taille de foule, citations ou chiffres affichés à l'écran)"
	}
	prompt := fmt.Sprintf(
		"Décris en 2 à 3 phrases courtes, froides et strictement factuelles ce qui est visible sur %s. "+
			"N'invente rien qui ne soit pas directement visible. Zéro tiret long (— ou –).\nContexte du post : %s",
		mediaLabel, truncateRunes(contextText, 240),
	)
	body := map[string]any{
		"contents": []any{
			map[string]any{
				"parts": []any{
					map[string]any{"text": prompt},
					map[string]any{"inlineData": map[string]any{"mimeType": mimeType, "data": b64}},
				},
			},
		},
		"generationConfig": map[string]any{
			"temperature":     0.1,
			"maxOutputTokens": 280,
		},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	var lastErr error
	maxTries := len(keyPool)
	if maxTries > 2 {
		maxTries = 2
	}
	for i := 0; i < maxTries; i++ {
		key, ok := ReserveModelSlot(keyPool, visionModel)
		if !ok {
			return "", fmt.Errorf("aucun slot flash-lite disponible pour la vision")
		}
		endpoint := fmt.Sprintf("%s/models/%s:generateContent?key=%s", geminiRESTBase, url.PathEscape(visionModel), url.QueryEscape(key.Key))
		cCtx, cCancel := context.WithTimeout(ctx, visionCallTimeout)
		globalQuota.limiterForKey(key.Index, visionModel).Wait()
		hReq, rErr := http.NewRequestWithContext(cCtx, http.MethodPost, endpoint, bytes.NewReader(payload))
		if rErr != nil {
			cCancel()
			globalQuota.releaseKey(key.Index, visionModel)
			lastErr = rErr
			continue
		}
		hReq.Header.Set("Content-Type", "application/json")
		hResp, doErr := geminiHTTPClient.Do(hReq)
		cCancel()
		if doErr != nil {
			globalQuota.releaseKey(key.Index, visionModel)
			lastErr = doErr
			continue
		}
		respBytes, _ := io.ReadAll(io.LimitReader(hResp.Body, 256<<10))
		_ = hResp.Body.Close()
		if hResp.StatusCode != http.StatusOK {
			errMsg := fmt.Errorf("vision HTTP %d: %s", hResp.StatusCode, truncateRunes(string(respBytes), 180))
			if isDailyQuotaError(errMsg) || isTransientQuotaOrUnavailableError(errMsg) {
				globalQuota.recordSlotFailure(key.Index, visionModel, errMsg)
			} else {
				globalQuota.releaseKey(key.Index, visionModel)
			}
			lastErr = errMsg
			continue
		}
		caption := extractVisionText(respBytes)
		if caption != "" {
			return sanitizeAITics(caption), nil
		}
		globalQuota.releaseKey(key.Index, visionModel)
		lastErr = fmt.Errorf("réponse vision vide")
	}
	return "", lastErr
}

func extractVisionText(raw []byte) string {
	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ""
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return ""
	}
	return strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text)
}
