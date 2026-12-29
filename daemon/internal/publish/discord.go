package publish

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var discordAPIBase = "https://discord.com/api/v10"

// DiscordConfig configures the Discord channel (Bot API interactive mode when
// BotToken + ChannelID are set, otherwise legacy WebhookURL fallback).
type DiscordConfig struct {
	BotToken   string // bot token; may also come from DISCORD_BOT_TOKEN
	ChannelID  string // target channel ID; may also come from DISCORD_CHANNEL_ID
	WebhookURL string // webhook URL; may also come from DISCORD_WEBHOOK_URL
	ColorHex   string // embed color as #RRGGBB (default #DC2626)
	Footer     string // embed footer text
	HTTP       *http.Client
}

type discordChannel struct {
	cfg DiscordConfig
}

// NewDiscord creates the Discord channel. BotToken/ChannelID fall back to
// DISCORD_BOT_TOKEN/DISCORD_CHANNEL_ID; WebhookURL falls back to DISCORD_WEBHOOK_URL.
func NewDiscord(cfg DiscordConfig) Channel {
	if cfg.ColorHex == "" {
		cfg.ColorHex = "#DC2626"
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{Timeout: 20 * time.Second}
	}
	return &discordChannel{cfg: cfg}
}

func (c *discordChannel) Name() string { return "DISCORD" }

func isHTTPMediaURL(raw string) bool {
	low := strings.ToLower(strings.TrimSpace(raw))
	return strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://")
}

func isVideoURL(raw string) bool {
	low := strings.ToLower(strings.Split(strings.TrimSpace(raw), "?")[0])
	return strings.HasSuffix(low, ".mp4") || strings.HasSuffix(low, ".webm")
}

func buildImageFeedbackComponents(signalID string) []map[string]any {
	sid := strings.TrimSpace(signalID)
	if sid == "" {
		return nil
	}
	return []map[string]any{
		{
			"type": 1, // ActionRow
			"components": []map[string]any{
				{"type": 2, "style": 3, "label": "Image top", "emoji": map[string]any{"name": "🖼️"}, "custom_id": "img_ok:" + sid},
				{"type": 2, "style": 3, "label": "Post modèle", "emoji": map[string]any{"name": "⭐"}, "custom_id": "post_ok:" + sid},
				{"type": 2, "style": 2, "label": "Autre image", "emoji": map[string]any{"name": "🔄"}, "custom_id": "img_next:" + sid},
				{"type": 2, "style": 4, "label": "Retirer l'image", "emoji": map[string]any{"name": "❌"}, "custom_id": "img_drop:" + sid},
				{"type": 2, "style": 1, "label": "Retour / Corriger", "emoji": map[string]any{"name": "📝"}, "custom_id": "note_open:" + sid},
			},
		},
	}
}

func (c *discordChannel) Publish(msg Message) error {
	taxonomy := msg.Taxonomy
	if taxonomy == "" {
		taxonomy = "INFO"
	}
	geo := msg.Geo
	if geo == "" {
		geo = "Global"
	}
	headline := msg.Headline
	if headline == "" {
		headline = taxonomy
	}
	body := Truncate(msg.Body, 4000)

	imgURL := strings.TrimSpace(msg.ImageURL)
	contentText := ""
	embed := map[string]any{
		"title":       headline,
		"description": body,
		"color":       hexToDecimal(c.cfg.ColorHex),
		"fields": []map[string]any{
			{"name": "Niveau d'Alerte", "value": taxonomy, "inline": true},
			{"name": "Silo Éditorial", "value": geo, "inline": true},
		},
		"footer":    map[string]any{"text": c.cfg.Footer},
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}
	if isHTTPMediaURL(imgURL) {
		if isVideoURL(imgURL) {
			contentText = imgURL
		} else {
			embed["image"] = map[string]any{"url": imgURL}
		}
	}

	botToken := credential(c.cfg.BotToken, "DISCORD_BOT_TOKEN")
	channelID := credential(c.cfg.ChannelID, "DISCORD_CHANNEL_ID")
	if botToken != "" && channelID != "" {
		payload := map[string]any{
			"embeds": []map[string]any{embed},
		}
		if contentText != "" {
			payload["content"] = contentText
		}
		if comps := buildImageFeedbackComponents(msg.SignalID); len(comps) > 0 {
			payload["components"] = comps
		}
		reqBody, _ := json.Marshal(payload)
		endpoint := fmt.Sprintf("%s/channels/%s/messages", strings.TrimRight(discordAPIBase, "/"), channelID)
		req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(reqBody))
		if err != nil {
			return fmt.Errorf("[DISCORD] %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bot "+botToken)

		resp, err := c.cfg.HTTP.Do(req)
		if err != nil {
			return fmt.Errorf("[DISCORD] %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("[DISCORD] bot erreur HTTP %d", resp.StatusCode)
		}
		return nil
	}

	webhookURL := credential(c.cfg.WebhookURL, "DISCORD_WEBHOOK_URL")
	if webhookURL == "" {
		return fmt.Errorf("[DISCORD] DISCORD_WEBHOOK_URL absente du fichier .env")
	}

	whPayload := map[string]any{"embeds": []map[string]any{embed}}
	if contentText != "" {
		whPayload["content"] = contentText
	}
	reqBody, _ := json.Marshal(whPayload)
	req, err := http.NewRequest(http.MethodPost, webhookURL, bytes.NewReader(reqBody))
	if err != nil {
		return fmt.Errorf("[DISCORD] %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.cfg.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("[DISCORD] %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("[DISCORD] erreur HTTP %d", resp.StatusCode)
	}
	return nil
}

// hexToDecimal converts a #RRGGBB color to the decimal Discord expects.
func hexToDecimal(hex string) int {
	clean := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if clean == "" {
		return 0
	}
	v, err := strconv.ParseUint(clean, 16, 32)
	if err != nil {
		return 0
	}
	return int(v)
}

// SendDiscordDeskQuestion poste une question proactive courte du DeskBrain
// dans le salon #desk-contexte pour que la rédaction réponde par simple message.
func SendDiscordDeskQuestion(botToken, deskChannelID, question string) error {
	tok := strings.TrimSpace(botToken)
	chID := strings.TrimSpace(deskChannelID)
	q := strings.TrimSpace(question)
	if tok == "" || chID == "" || q == "" {
		return nil
	}
	payload := map[string]any{
		"content": "🤔 **Question du desk :** " + Truncate(q, 1800) + "\n*(Réponds directement ici, je mémorise ta réponse.)*",
	}
	return postDiscordBotJSON(tok, chID, payload, "desk question")
}

// SendDiscordDeskReview poste un brouillon à valider dans #desk-contexte avec
// les boutons interactifs : Publier / Ajuster / Ignorer (+ Pas de vidéo si demandé).
func SendDiscordDeskReview(botToken, deskChannelID, signalID, headline, body, imageURL, reviewReason string, needsVideo bool) error {
	tok := strings.TrimSpace(botToken)
	chID := strings.TrimSpace(deskChannelID)
	sid := strings.TrimSpace(signalID)
	if tok == "" || chID == "" || sid == "" {
		return nil
	}
	embed := map[string]any{
		"title":       Truncate(strings.TrimSpace(headline), 250),
		"description": Truncate(strings.TrimSpace(body), 3800),
		"color":       0xF59E0B,
		"footer":      map[string]any{"text": fmt.Sprintf("Validation requise • Signal #%s", sid)},
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	}
	if reason := strings.TrimSpace(reviewReason); reason != "" {
		embed["fields"] = []map[string]any{
			{"name": "Pourquoi je te demande", "value": Truncate(reason, 900), "inline": false},
		}
	}
	img := strings.TrimSpace(imageURL)
	content := fmt.Sprintf("🧐 **Proposition à valider (signal #%s)**", sid)
	if isHTTPMediaURL(img) {
		if isVideoURL(img) {
			content += "\n" + img
		} else {
			embed["image"] = map[string]any{"url": img}
		}
	}
	buttons := []map[string]any{
		{"type": 2, "style": 3, "label": "Publier", "emoji": map[string]any{"name": "✅"}, "custom_id": "desk_pub:" + sid},
		{"type": 2, "style": 1, "label": "Ajuster", "emoji": map[string]any{"name": "✏️"}, "custom_id": "desk_edit:" + sid},
		{"type": 2, "style": 4, "label": "Ignorer", "emoji": map[string]any{"name": "🗑️"}, "custom_id": "desk_drop:" + sid},
	}
	if needsVideo {
		buttons = append(buttons, map[string]any{
			"type": 2, "style": 2, "label": "Pas de vidéo (photo)", "emoji": map[string]any{"name": "🖼️"}, "custom_id": "desk_photo:" + sid,
		})
	}
	payload := map[string]any{
		"content": content,
		"embeds":  []map[string]any{embed},
		"components": []map[string]any{
			{
				"type":       1,
				"components": buttons,
			},
		},
	}
	return postDiscordBotJSON(tok, chID, payload, "desk review")
}

// SendDiscordTechAlert poste une alerte de santé d'un token dans #alertes-tech
// avec un bouton ouvrant une modale privée de mise à jour.
func SendDiscordTechAlert(botToken, techChannelID, key, label, status, message string) error {
	tok := strings.TrimSpace(botToken)
	chID := strings.TrimSpace(techChannelID)
	k := strings.TrimSpace(key)
	if tok == "" || chID == "" || k == "" {
		return nil
	}
	color := 0xDC2626
	prefix := "🚨"
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "ok":
		color = 0x10B981
		prefix = "✅"
	case "warning":
		color = 0xF59E0B
		prefix = "⚠️"
	}
	embed := map[string]any{
		"title":       fmt.Sprintf("%s %s (%s)", prefix, Truncate(strings.TrimSpace(label), 120), strings.ToUpper(strings.TrimSpace(status))),
		"description": Truncate(strings.TrimSpace(message), 2000),
		"color":       color,
		"footer":      map[string]any{"text": "L'Assez • Alertes techniques (mise à jour privée via modale)"},
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	}
	payload := map[string]any{
		"embeds": []map[string]any{embed},
	}
	if !strings.EqualFold(strings.TrimSpace(status), "ok") {
		payload["components"] = []map[string]any{
			{
				"type": 1,
				"components": []map[string]any{
					{"type": 2, "style": 1, "label": "Mettre à jour le token", "emoji": map[string]any{"name": "🔑"}, "custom_id": "token_update_open:" + k},
				},
			},
		}
	}
	return postDiscordBotJSON(tok, chID, payload, "tech alert")
}

// SendDiscordOpsError poste une alerte d'erreur pipeline structurée dans #alertes-tech
// (sans bouton de mise à jour de token).
func SendDiscordOpsError(botToken, techChannelID, title, severity string, fields [][2]string, detail string) error {
	tok := strings.TrimSpace(botToken)
	chID := strings.TrimSpace(techChannelID)
	if tok == "" || chID == "" {
		return nil
	}
	color := 0xDC2626
	prefix := "🚨"
	if strings.EqualFold(strings.TrimSpace(severity), "warn") {
		color = 0xF59E0B
		prefix = "⚠️"
	}
	embedFields := make([]map[string]any, 0, len(fields))
	for _, f := range fields {
		k := strings.TrimSpace(f[0])
		v := strings.TrimSpace(f[1])
		if k == "" || v == "" {
			continue
		}
		embedFields = append(embedFields, map[string]any{
			"name":   Truncate(k, 80),
			"value":  Truncate(v, 300),
			"inline": true,
		})
	}
	desc := ""
	if strings.TrimSpace(detail) != "" {
		desc = "```\n" + Truncate(strings.TrimSpace(detail), 1200) + "\n```"
	}
	embed := map[string]any{
		"title":       fmt.Sprintf("%s %s", prefix, Truncate(strings.TrimSpace(title), 220)),
		"description": desc,
		"color":       color,
		"fields":      embedFields,
		"footer":      map[string]any{"text": "L'Assez • Observabilité unifiée"},
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	}
	payload := map[string]any{
		"embeds": []map[string]any{embed},
	}
	return postDiscordBotJSON(tok, chID, payload, "ops error alert")
}

func postDiscordBotJSON(botToken, channelID string, payload map[string]any, label string) error {
	reqBody, _ := json.Marshal(payload)
	endpoint := fmt.Sprintf("%s/channels/%s/messages", strings.TrimRight(discordAPIBase, "/"), channelID)
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bot "+botToken)
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("[DISCORD] %s HTTP %d", label, resp.StatusCode)
	}
	return nil
}
