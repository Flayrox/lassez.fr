package nodes

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/publish"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// ErrorEvent décrit n'importe quelle anomalie ou erreur du pipeline à tracer
// de manière unifiée (log structuré + SQLite dédupliqué + alerte Discord backoff).
type ErrorEvent struct {
	Severity   string         // "error" | "warn" (défaut "error")
	Component  string         // ex: "decision2", "editorialist", "rewrite", "triage"
	Operation  string         // ex: "call_failed", "fallback_used", "discarded", "exhausted"
	SignalID   int64          // optionnel
	Model      string         // optionnel
	KeyIndex   int            // optionnel
	HTTPStatus int            // auto-détecté depuis Err si 0
	Message    string         // message court lisible
	Err        error          // erreur Go brute (optionnelle)
	Detail     map[string]any // contexte structuré (agence, jargon, longueur, etc.)
	NoDiscord  bool           // true pour persister/loguer sans notifier Discord
}

var (
	errorReporterMu       sync.Mutex
	errorReporterStore    *store.Client
	errorLastDiscordSent  = map[string]time.Time{}
	errorBackoffHard      = 30 * time.Minute
	errorBackoffWarn      = 2 * time.Hour
	errorDiscordSendFn    = publish.SendDiscordOpsError
	httpStatusExtractRe   = regexp.MustCompile(`(?i)\b(?:http|gemini|decisions)\s+(\d{3})\b`)
	secretKeyRedactRe     = regexp.MustCompile(`(?:AIza[0-9A-Za-z_\-]{20,}|AQ\.[0-9A-Za-z_\-]{20,}|Bearer\s+[0-9A-Za-z_\-.]{16,})`)
	nonDigitSignalPrefixR = regexp.MustCompile(`[^0-9]`)
)

// AttachErrorStore branche SQLite pour la persistance dédupliquée des erreurs.
func AttachErrorStore(client *store.Client) {
	errorReporterMu.Lock()
	errorReporterStore = client
	errorReporterMu.Unlock()
}

// parseSignalID convertit proprement un identifiant string ("505", "#505") en int64.
func parseSignalID(s string) int64 {
	cleaned := nonDigitSignalPrefixR.ReplaceAllString(strings.TrimSpace(s), "")
	if cleaned == "" {
		return 0
	}
	v, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func redactSecrets(s string) string {
	return secretKeyRedactRe.ReplaceAllString(s, "[REDACTED]")
}

func extractHTTPStatus(msg string) int {
	if m := httpStatusExtractRe.FindStringSubmatch(msg); len(m) == 2 {
		if code, err := strconv.Atoi(m[1]); err == nil && code >= 400 && code <= 599 {
			return code
		}
	}
	return 0
}

func buildErrorFingerprint(ev ErrorEvent, msg string) string {
	// Normalise les nombres volatils/longueurs pour regrouper les pannes identiques.
	base := fmt.Sprintf("%s|%s|%d|%s|%d|%d", ev.Component, ev.Operation, ev.SignalID, ev.Model, ev.KeyIndex, ev.HTTPStatus)
	sum := sha1.Sum([]byte(strings.ToLower(strings.TrimSpace(truncateRunes(msg, 120)))))
	return base + "|" + hex.EncodeToString(sum[:4])
}

// ReportError enregistre, logue et alerte (avec anti-spam) toute erreur pipeline.
// Sûr en concurrence, ne panique jamais et masque automatiquement tout secret.
func ReportError(ev ErrorEvent) {
	sev := strings.ToLower(strings.TrimSpace(ev.Severity))
	if sev != "warn" && sev != "error" {
		sev = "error"
	}
	comp := strings.TrimSpace(ev.Component)
	if comp == "" {
		comp = "pipeline"
	}
	op := strings.TrimSpace(ev.Operation)
	if op == "" {
		op = "failure"
	}
	msg := strings.TrimSpace(ev.Message)
	if ev.Err != nil {
		errStr := redactSecrets(strings.TrimSpace(ev.Err.Error()))
		if msg == "" {
			msg = errStr
		} else if !strings.Contains(msg, errStr) {
			msg = msg + " : " + errStr
		}
	}
	msg = redactSecrets(truncateRunes(msg, 600))
	if msg == "" {
		msg = comp + "/" + op
	}
	httpStatus := ev.HTTPStatus
	if httpStatus == 0 {
		httpStatus = extractHTTPStatus(msg)
	}
	ev.Severity = sev
	ev.Component = comp
	ev.Operation = op
	ev.HTTPStatus = httpStatus

	detailStr := ""
	if len(ev.Detail) > 0 {
		if b, err := json.Marshal(ev.Detail); err == nil {
			detailStr = redactSecrets(truncateRunes(string(b), 1200))
		}
	}
	fp := buildErrorFingerprint(ev, msg)

	// 1. Log structuré immédiat (toujours visible dans daemon-principal.log / pm2).
	icon := "❌"
	if sev == "warn" {
		icon = "⚠️"
	}
	var meta []string
	if ev.SignalID > 0 {
		meta = append(meta, fmt.Sprintf("sig=#%d", ev.SignalID))
	}
	if ev.Model != "" {
		meta = append(meta, "model="+ev.Model)
	}
	if ev.KeyIndex > 0 {
		meta = append(meta, fmt.Sprintf("key=#%d", ev.KeyIndex))
	}
	if httpStatus > 0 {
		meta = append(meta, fmt.Sprintf("http=%d", httpStatus))
	}
	metaStr := ""
	if len(meta) > 0 {
		metaStr = " (" + strings.Join(meta, " · ") + ")"
	}
	if detailStr != "" {
		log.Printf("[Obs] %s [%s/%s]%s %s | %s", icon, comp, op, metaStr, msg, detailStr)
	} else {
		log.Printf("[Obs] %s [%s/%s]%s %s", icon, comp, op, metaStr, msg)
	}

	// 2. Persistance SQLite dédupliquée.
	errorReporterMu.Lock()
	st := errorReporterStore
	errorReporterMu.Unlock()

	count := 1
	isNew := true
	if st != nil {
		if _, n, c, err := st.RecordDaemonError(store.DaemonError{
			Fingerprint: fp,
			Severity:    sev,
			Component:   comp,
			Operation:   op,
			SignalID:    ev.SignalID,
			Model:       ev.Model,
			KeyIndex:    ev.KeyIndex,
			HTTPStatus:  httpStatus,
			Message:     msg,
			Detail:      detailStr,
		}); err == nil {
			isNew = n
			count = c
		}
	}

	// 3. Alerte Discord #alertes-tech avec anti-spam par fingerprint.
	if ev.NoDiscord {
		return
	}
	botTok := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN"))
	techID := strings.TrimSpace(os.Getenv("DISCORD_TECH_CHANNEL_ID"))
	if techID == "" {
		techID = strings.TrimSpace(os.Getenv("DISCORD_DESK_CHANNEL_ID"))
	}
	if botTok == "" || techID == "" {
		return
	}
	backoff := errorBackoffHard
	if sev == "warn" {
		backoff = errorBackoffWarn
	}
	errorReporterMu.Lock()
	lastSent := errorLastDiscordSent[fp]
	shouldNotify := isNew || lastSent.IsZero() || time.Since(lastSent) >= backoff
	if shouldNotify {
		errorLastDiscordSent[fp] = time.Now()
	}
	errorReporterMu.Unlock()

	if !shouldNotify {
		return
	}
	title := fmt.Sprintf("[%s/%s] %s", comp, op, truncateRunes(msg, 120))
	fields := [][2]string{
		{"Composant", comp + " / " + op},
	}
	if ev.SignalID > 0 {
		fields = append(fields, [2]string{"Signal", fmt.Sprintf("#%d", ev.SignalID)})
	}
	if ev.Model != "" {
		keyLabel := ev.Model
		if ev.KeyIndex > 0 {
			keyLabel += fmt.Sprintf(" (clé #%d)", ev.KeyIndex)
		}
		fields = append(fields, [2]string{"Modèle", keyLabel})
	}
	if httpStatus > 0 {
		fields = append(fields, [2]string{"HTTP", strconv.Itoa(httpStatus)})
	}
	fields = append(fields, [2]string{"Occurrences", strconv.Itoa(count)})

	detailBody := msg
	if detailStr != "" {
		detailBody = msg + "\n" + detailStr
	}
	go func() {
		if err := errorDiscordSendFn(botTok, techID, title, sev, fields, detailBody); err != nil {
			log.Printf("[Obs] ⚠️ Échec envoi alerte Discord : %v", err)
		}
	}()
}
