package nodes

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/publish"
)

// TokenStatus décrit l'état de santé d'un token technique (sans jamais exposer sa valeur).
type TokenStatus struct {
	Key           string `json:"key"`
	Label         string `json:"label"`
	Status        string `json:"status"` // "ok" | "warning" | "error"
	Message       string `json:"message"`
	LastCheckedAt string `json:"last_checked_at"`
	CanUpdateInUI bool   `json:"can_update_in_ui"`
}

var (
	allowedManagedTokens = map[string]string{
		"TWITTER_AUTH_TOKEN":  "Token X / RSSHub",
		"DISCORD_BOT_TOKEN":   "Token Bot Discord",
		"GEMINI_PAID_API_KEY": "Clé Gemini Payante (Google Search)",
		"GEMINI_API_KEY_1":    "Clé Gemini #1",
		"GEMINI_API_KEY_2":    "Clé Gemini #2",
		"GEMINI_API_KEY_3":    "Clé Gemini #3",
		"GEMINI_API_KEY_4":    "Clé Gemini #4",
	}

	discordBotStateMu sync.RWMutex
	discordBotOnline  bool

	tokenAlertMu      sync.Mutex
	tokenLastAlertAt  = map[string]time.Time{}
	tokenLastState    = map[string]string{}
	tokenAlertBackoff = 12 * time.Hour

	paidGeminiErrMu  sync.RWMutex
	paidGeminiErrMsg string
	paidGeminiErrSt  string // "warning" | "error"
	paidGeminiErrAt  time.Time

	rsshubTestURL = "http://127.0.0.1:1200/twitter/user/AlertesInfos"
	geminiTestURL = "https://generativelanguage.googleapis.com/v1beta/models"
)

// RecordPaidGeminiError mémorise une erreur runtime (401/403/429) sur la clé payante
// et déclenche immédiatement une alerte anti-spam dans #alertes-tech.
func RecordPaidGeminiError(err error) {
	if err == nil {
		return
	}
	msg := err.Error()
	low := strings.ToLower(msg)
	status := ""
	userMsg := ""
	switch {
	case strings.Contains(low, "401") || strings.Contains(low, "403") || strings.Contains(low, "permission_denied") || strings.Contains(low, "unauthenticated"):
		status = "error"
		userMsg = "Clé payante refusée ou révoquée lors d'un appel Google Search (" + truncateRunes(msg, 120) + ")."
	case strings.Contains(low, "429") || strings.Contains(low, "quota") || strings.Contains(low, "billing"):
		status = "warning"
		userMsg = "Plafond de budget / quota atteint sur la clé payante Google Search (HTTP 429). Repli auto sur RSS/Wikipédia."
	default:
		return
	}
	now := time.Now()
	paidGeminiErrMu.Lock()
	paidGeminiErrMsg = userMsg
	paidGeminiErrSt = status
	paidGeminiErrAt = now
	paidGeminiErrMu.Unlock()

	go notifyTechAlertIfNeeded(TokenStatus{
		Key:           "GEMINI_PAID_API_KEY",
		Label:         "Clé Gemini Payante (Google Search)",
		Status:        status,
		Message:       userMsg,
		LastCheckedAt: now.UTC().Format(time.RFC3339),
		CanUpdateInUI: true,
	})
}

// ClearPaidGeminiError efface l'erreur runtime dès qu'un appel Google Search réussit.
func ClearPaidGeminiError() {
	paidGeminiErrMu.Lock()
	paidGeminiErrMsg = ""
	paidGeminiErrSt = ""
	paidGeminiErrAt = time.Time{}
	paidGeminiErrMu.Unlock()
}

// SetDiscordBotConnected met à jour l'état Gateway du bot Discord pour le monitoring.
func SetDiscordBotConnected(online bool) {
	discordBotStateMu.Lock()
	discordBotOnline = online
	discordBotStateMu.Unlock()
}

// IsManagedTokenAllowed valide qu'une clé figure dans l'allowlist stricte.
func IsManagedTokenAllowed(key string) (label string, ok bool) {
	label, ok = allowedManagedTokens[strings.TrimSpace(key)]
	return label, ok
}

// CheckAllTokens vérifie la santé des tokens critiques sans jamais exposer leurs valeurs
// ni consommer de quota de génération Gemini.
func CheckAllTokens(ctx context.Context, resolver *config.Resolver) []TokenStatus {
	now := time.Now().UTC().Format(time.RFC3339)
	out := make([]TokenStatus, 0, 3)

	// 1. TWITTER_AUTH_TOKEN (via RSSHub loopback)
	out = append(out, checkRSSHubTwitterToken(ctx, now))

	// 2. GEMINI_API_KEY pool (check léger gratuit via GET /v1beta/models)
	out = append(out, checkGeminiKeys(ctx, resolver, now))

	// 2b. GEMINI_PAID_API_KEY dédiée Google Search (si renseignée)
	if paid := GeminiPaidAPIKey(); paid != "" {
		out = append(out, checkSingleGeminiKey(ctx, "GEMINI_PAID_API_KEY", "Clé Gemini Payante (Google Search)", paid, now))
	}

	// 3. DISCORD_BOT_TOKEN (présence + état Gateway)
	out = append(out, checkDiscordBotToken(now))

	return out
}

func checkRSSHubTwitterToken(ctx context.Context, now string) TokenStatus {
	st := TokenStatus{
		Key:           "TWITTER_AUTH_TOKEN",
		Label:         "Token X / RSSHub",
		Status:        "ok",
		Message:       "Flux X accessible via RSSHub local.",
		LastCheckedAt: now,
		CanUpdateInUI: true,
	}
	rCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(rCtx, http.MethodGet, rsshubTestURL, nil)
	if err != nil {
		st.Status = "warning"
		st.Message = "Impossible de préparer le test RSSHub : " + err.Error()
		return st
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		st.Status = "error"
		st.Message = "RSSHub injoignable en local (127.0.0.1:1200) ou délai dépassé."
		return st
	}
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	bodyLow := strings.ToLower(string(bodyBytes))
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		st.Status = "error"
		st.Message = fmt.Sprintf("Token X expiré ou refusé (HTTP %d). Régénère auth_token sur X.", resp.StatusCode)
		return st
	}
	if resp.StatusCode >= 500 || strings.Contains(bodyLow, "auth_token") || strings.Contains(bodyLow, "twitter authentication") || strings.Contains(bodyLow, "invalid or expired") || strings.Contains(bodyLow, "could not authenticate") {
		st.Status = "error"
		st.Message = fmt.Sprintf("RSSHub renvoie une erreur d'auth X (HTTP %d). Pense à renouveler auth_token.", resp.StatusCode)
		return st
	}
	if resp.StatusCode >= 400 {
		st.Status = "warning"
		st.Message = fmt.Sprintf("Réponse RSSHub inhabituelle (HTTP %d).", resp.StatusCode)
		return st
	}
	return st
}

func checkSingleGeminiKey(ctx context.Context, envKey, label, apiKey, now string) TokenStatus {
	st := TokenStatus{
		Key:           envKey,
		Label:         label,
		Status:        "ok",
		Message:       "Clé payante active (Google Search natif prêt).",
		LastCheckedAt: now,
		CanUpdateInUI: true,
	}
	client := &http.Client{Timeout: 6 * time.Second}
	cCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cCtx, http.MethodGet, geminiTestURL+"?pageSize=1", nil)
	if err != nil {
		st.Status = "warning"
		st.Message = "Vérification impossible : " + err.Error()
		return st
	}
	req.Header.Set("x-goog-api-key", apiKey)
	resp, dErr := client.Do(req)
	if dErr != nil {
		st.Status = "warning"
		st.Message = "Réseau transitoire lors de la vérification."
		return st
	}
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		st.Status = "error"
		st.Message = fmt.Sprintf("Clé payante refusée ou révoquée (HTTP %d).", resp.StatusCode)
		return st
	}
	paidGeminiErrMu.RLock()
	rtSt, rtMsg, rtAt := paidGeminiErrSt, paidGeminiErrMsg, paidGeminiErrAt
	paidGeminiErrMu.RUnlock()
	if rtSt != "" && time.Since(rtAt) < 6*time.Hour {
		st.Status = rtSt
		st.Message = rtMsg
	}
	return st
}

func checkGeminiKeys(ctx context.Context, resolver *config.Resolver, now string) TokenStatus {
	pool := GeminiAPIKeyPool(resolver, "editor")
	st := TokenStatus{
		Key:           "GEMINI_API_KEY_1",
		Label:         "Clés Gemini (Pool)",
		Status:        "ok",
		LastCheckedAt: now,
		CanUpdateInUI: true,
	}
	if len(pool) == 0 {
		st.Status = "error"
		st.Message = "Aucune clé Gemini configurée dans le pool."
		return st
	}
	valid := 0
	var badIdx []string
	firstBadIndex := 0
	client := &http.Client{Timeout: 6 * time.Second}
	for _, entry := range pool {
		cCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
		req, err := http.NewRequestWithContext(cCtx, http.MethodGet, geminiTestURL+"?pageSize=1", nil)
		if err == nil {
			req.Header.Set("x-goog-api-key", entry.Key)
			resp, dErr := client.Do(req)
			cancel()
			if dErr != nil {
				valid++ // réseau transitoire : ne pas alerter faussement sur une clé révoquée
				continue
			}
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
				if firstBadIndex == 0 {
					firstBadIndex = entry.Index
				}
				badIdx = append(badIdx, fmt.Sprintf("#%d (HTTP %d)", entry.Index, resp.StatusCode))
				continue
			}
			valid++
		} else {
			cancel()
		}
	}
	if firstBadIndex > 0 {
		st.Key = fmt.Sprintf("GEMINI_API_KEY_%d", firstBadIndex)
		st.Label = fmt.Sprintf("Clé Gemini #%d (Pool)", firstBadIndex)
	}
	if len(badIdx) > 0 && valid == 0 {
		st.Status = "error"
		st.Message = "Toutes les clés Gemini semblent refusées : " + strings.Join(badIdx, ", ")
		return st
	}
	if len(badIdx) > 0 {
		st.Status = "warning"
		st.Message = fmt.Sprintf("%d/%d clé(s) active(s) ; refus sur %s", valid, len(pool), strings.Join(badIdx, ", "))
		return st
	}
	st.Message = fmt.Sprintf("%d clé(s) Gemini active(s) dans le pool.", len(pool))
	return st
}

func checkDiscordBotToken(now string) TokenStatus {
	tok := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN"))
	discordBotStateMu.RLock()
	online := discordBotOnline
	discordBotStateMu.RUnlock()

	st := TokenStatus{
		Key:           "DISCORD_BOT_TOKEN",
		Label:         "Token Bot Discord",
		Status:        "ok",
		Message:       "Bot Discord connecté (Gateway actif).",
		LastCheckedAt: now,
		CanUpdateInUI: true,
	}
	if tok == "" {
		st.Status = "warning"
		st.Message = "DISCORD_BOT_TOKEN absent : boutons et #desk-contexte désactivés."
		return st
	}
	if !online {
		st.Status = "error"
		st.Message = "Bot Discord déconnecté (token invalide/révoqué ou Gateway indisponible)."
		return st
	}
	return st
}

// resolveRepoEnvPath retrouve le fichier .env racine du repo.
func resolveRepoEnvPath() string {
	if p := strings.TrimSpace(os.Getenv("LASSEZ_ENV_PATH")); p != "" {
		return p
	}
	candidates := []string{
		"/var/www/lassez-v2/.env",
		".env",
		"../.env",
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ".env"
}

func resolveRSSHubEnvPath() (envPath, composePath string) {
	if p := strings.TrimSpace(os.Getenv("RSSHUB_ENV_PATH")); p != "" {
		return p, strings.TrimSpace(os.Getenv("RSSHUB_COMPOSE_PATH"))
	}
	candidates := []struct {
		env     string
		compose string
	}{
		{"/var/www/lassez-v2/deploy/rsshub/.env", "/var/www/lassez-v2/deploy/rsshub/docker-compose.yml"},
		{"deploy/rsshub/.env", "deploy/rsshub/docker-compose.yml"},
		{"../deploy/rsshub/.env", "../deploy/rsshub/docker-compose.yml"},
	}
	for _, c := range candidates {
		if _, err := os.Stat(c.compose); err == nil {
			return c.env, c.compose
		}
	}
	return "", ""
}

// upsertEnvFile met à jour atomiquement une clé dans un fichier .env (mode 0600) sans jamais la logger.
func upsertEnvFile(path, key, value string) error {
	cleanVal := strings.TrimSpace(value)
	cleanVal = strings.ReplaceAll(cleanVal, "\n", "")
	cleanVal = strings.ReplaceAll(cleanVal, "\r", "")
	if cleanVal == "" {
		return fmt.Errorf("valeur vide")
	}
	var lines []string
	found := false
	if f, err := os.Open(path); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, key+"=") {
				lines = append(lines, fmt.Sprintf(`%s="%s"`, key, strings.ReplaceAll(cleanVal, `"`, `\"`)))
				found = true
			} else {
				lines = append(lines, line)
			}
		}
		_ = f.Close()
	}
	if !found {
		lines = append(lines, fmt.Sprintf(`%s="%s"`, key, strings.ReplaceAll(cleanVal, `"`, `\"`)))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	content := strings.Join(lines, "\n") + "\n"
	if err := os.WriteFile(tmp, []byte(content), 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// UpdateManagedToken met à jour un token autorisé de manière atomique et sans jamais logger sa valeur.
func UpdateManagedToken(ctx context.Context, resolver *config.Resolver, key, newValue string) (TokenStatus, error) {
	k := strings.TrimSpace(key)
	label, ok := IsManagedTokenAllowed(k)
	if !ok {
		return TokenStatus{}, fmt.Errorf("clé non autorisée : %s", k)
	}
	val := strings.TrimSpace(newValue)
	if len(val) < 12 {
		return TokenStatus{}, fmt.Errorf("token trop court ou invalide")
	}

	envPath := resolveRepoEnvPath()
	if err := upsertEnvFile(envPath, k, val); err != nil {
		return TokenStatus{}, fmt.Errorf("écriture .env impossible : %w", err)
	}
	_ = os.Setenv(k, val)
	if resolver != nil {
		resolver.Invalidate()
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if k == "TWITTER_AUTH_TOKEN" {
		if rEnv, rCompose := resolveRSSHubEnvPath(); rEnv != "" {
			if err := upsertEnvFile(rEnv, "TWITTER_AUTH_TOKEN", val); err != nil {
				return TokenStatus{}, fmt.Errorf("écriture .env RSSHub impossible : %w", err)
			}
			if rCompose != "" {
				cCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
				defer cancel()
				cmd := exec.CommandContext(cCtx, "docker", "compose", "-f", rCompose, "up", "-d", "--force-recreate", "rsshub")
				if out, err := cmd.CombinedOutput(); err != nil {
					return TokenStatus{}, fmt.Errorf("redémarrage RSSHub échoué : %v (%s)", err, truncateRunes(string(out), 180))
				}
			}
		}
		log.Printf("[Tokens] 🔑 TWITTER_AUTH_TOKEN mis à jour (valeur masquée) et RSSHub rechargé.")
		return TokenStatus{
			Key:           k,
			Label:         label,
			Status:        "ok",
			Message:       "Token X mis à jour et conteneur RSSHub relancé.",
			LastCheckedAt: now,
			CanUpdateInUI: true,
		}, nil
	}

	if k == "DISCORD_BOT_TOKEN" {
		log.Printf("[Tokens] 🔑 DISCORD_BOT_TOKEN mis à jour dans .env (valeur masquée). Redémarrage daemon requis.")
		return TokenStatus{
			Key:           k,
			Label:         label,
			Status:        "warning",
			Message:       "Token Bot Discord enregistré dans .env. Redémarre lassez-daemon pour reconnecter le Gateway.",
			LastCheckedAt: now,
			CanUpdateInUI: true,
		}, nil
	}

	if k == "GEMINI_PAID_API_KEY" {
		ClearPaidGeminiError()
		log.Printf("[Tokens] 🔑 GEMINI_PAID_API_KEY mise à jour dans .env (valeur masquée).")
		return checkSingleGeminiKey(ctx, k, label, val, now), nil
	}

	log.Printf("[Tokens] 🔑 %s mis à jour dans .env (valeur masquée).", k)
	return checkGeminiKeys(ctx, resolver, now), nil
}

func notifyTechAlertIfNeeded(st TokenStatus) {
	botTok := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN"))
	techID := strings.TrimSpace(os.Getenv("DISCORD_TECH_CHANNEL_ID"))
	if techID == "" {
		techID = strings.TrimSpace(os.Getenv("DISCORD_DESK_CHANNEL_ID"))
	}
	if botTok == "" || techID == "" {
		return
	}
	tokenAlertMu.Lock()
	prev := tokenLastState[st.Key]
	lastSent := tokenLastAlertAt[st.Key]
	tokenLastState[st.Key] = st.Status
	shouldSend := false
	if st.Status == "error" || st.Status == "warning" {
		if prev != st.Status || time.Since(lastSent) >= tokenAlertBackoff {
			shouldSend = true
			tokenLastAlertAt[st.Key] = time.Now()
		}
	} else if st.Status == "ok" && (prev == "error" || prev == "warning") {
		shouldSend = true
		delete(tokenLastAlertAt, st.Key)
	}
	tokenAlertMu.Unlock()

	if shouldSend {
		if err := publish.SendDiscordTechAlert(botTok, techID, st.Key, st.Label, st.Status, st.Message); err != nil {
			log.Printf("[Tokens] ⚠️ Envoi alerte Discord %s : %v", st.Key, err)
		}
	}
}

// RunTokenHealthMonitor vérifie la santé des tokens toutes les 30 minutes avec anti-spam (12h).
func RunTokenHealthMonitor(ctx context.Context, resolver *config.Resolver) {
	// Première vérif après 45s pour laisser le bot Discord et RSSHub finir leur boot.
	initTimer := time.NewTimer(45 * time.Second)
	select {
	case <-ctx.Done():
		initTimer.Stop()
		return
	case <-initTimer.C:
	}

	runOnce := func() {
		for _, st := range CheckAllTokens(ctx, resolver) {
			notifyTechAlertIfNeeded(st)
		}
	}

	runOnce()
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runOnce()
		}
	}
}

// MarshalTokenStatusesJSON helper pour éviter toute fuite accidentelle dans les handlers API.
func MarshalTokenStatusesJSON(statuses []TokenStatus) []byte {
	b, _ := json.Marshal(statuses)
	return b
}
