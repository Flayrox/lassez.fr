package discordbot

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// Config regroupe les paramètres runtime du Bot Discord interactif.
type Config struct {
	Token              string
	FeedChannelID      string
	DeskChannelID      string
	TechChannelID      string
	MediaBankChannelID string
	Trigger            chan struct{}
	PublishTrigger     chan struct{}
}

// extractMediaAttachments extrait les URLs d'images ou vidéos jointes à un message Discord.
func extractMediaAttachments(attachments []*discordgo.MessageAttachment) []string {
	var out []string
	for _, a := range attachments {
		if a == nil || strings.TrimSpace(a.URL) == "" {
			continue
		}
		ct := strings.ToLower(strings.TrimSpace(a.ContentType))
		fn := strings.ToLower(strings.TrimSpace(a.Filename))
		isMedia := strings.HasPrefix(ct, "image/") || strings.HasPrefix(ct, "video/") ||
			strings.HasSuffix(fn, ".jpg") || strings.HasSuffix(fn, ".jpeg") ||
			strings.HasSuffix(fn, ".png") || strings.HasSuffix(fn, ".webp") ||
			strings.HasSuffix(fn, ".mp4") || strings.HasSuffix(fn, ".webm") ||
			strings.HasSuffix(fn, ".mov")
		if isMedia {
			out = append(out, strings.TrimSpace(a.URL))
		}
	}
	return out
}

func isNoVideoReply(text string) bool {
	low := strings.ToLower(strings.TrimSpace(text))
	if low == "" {
		return false
	}
	return strings.Contains(low, "pas de vid") || strings.Contains(low, "aucune vid") ||
		strings.Contains(low, "sans vid") || low == "photo" || strings.Contains(low, "photo générique") ||
		strings.Contains(low, "photo generique")
}

func attachPrimaryMediaToSignal(client *store.Client, signalID, mediaURL string) error {
	if client == nil || strings.TrimSpace(signalID) == "" || strings.TrimSpace(mediaURL) == "" {
		return nil
	}
	sig, err := client.GetSignal(store.ID(signalID))
	if err != nil || sig == nil {
		return err
	}
	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	cleanURL := strings.TrimSpace(mediaURL)
	draftMap["image_url"] = cleanURL
	draftMap["needs_video_from_desk"] = false
	updated := []string{cleanURL}
	if rawCands, ok := draftMap["image_candidates"].([]any); ok {
		for _, v := range rawCands {
			if s, ok := v.(string); ok {
				s = strings.TrimSpace(s)
				if s != "" && s != cleanURL {
					updated = append(updated, s)
				}
			}
		}
	}
	draftMap["image_candidates"] = updated
	b, _ := json.Marshal(draftMap)
	return client.UpdateSignal(store.ID(signalID), map[string]any{
		"image_url":   cleanURL,
		"final_draft": string(b),
	})
}

func findAndAttachFallbackPhoto(ctx context.Context, client *store.Client, resolver *config.Resolver, signalID string) (string, error) {
	sig, err := client.GetSignal(store.ID(signalID))
	if err != nil || sig == nil {
		return "", fmt.Errorf("signal %s introuvable", signalID)
	}
	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	headline, _ := draftMap["headline"].(string)
	body, _ := draftMap["body"].(string)
	var queries []string
	if rawQ, ok := draftMap["image_search_queries"].([]any); ok {
		for _, v := range rawQ {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				queries = append(queries, strings.TrimSpace(s))
			}
		}
	}
	if len(queries) == 0 && strings.TrimSpace(headline) != "" {
		queries = []string{headline}
	}
	var keyPool []nodes.NamedAPIKey
	if resolver != nil {
		keyPool = nodes.GeminiAPIKeyPool(resolver, "editor")
	}
	bankItems, _ := client.SearchMediaBank(headline, 3)
	recent := map[string]bool{}
	if urls, rErr := client.GetRecentImageURLs(15); rErr == nil {
		for _, u := range urls {
			recent[u] = true
		}
	}
	selCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	sel := nodes.SelectBestMedia(selCtx, keyPool, headline, body, queries, "", nil, bankItems, recent, "", resolver)
	if sel == nil || strings.TrimSpace(sel.URL) == "" {
		return "", fmt.Errorf("aucune photo propre trouvée")
	}
	if err := attachPrimaryMediaToSignal(client, signalID, sel.URL); err != nil {
		return "", err
	}
	return sel.URL, nil
}
func extractImageAttachments(attachments []*discordgo.MessageAttachment) []string {
	var out []string
	for _, a := range attachments {
		if a == nil || strings.TrimSpace(a.URL) == "" {
			continue
		}
		ct := strings.ToLower(strings.TrimSpace(a.ContentType))
		fn := strings.ToLower(strings.TrimSpace(a.Filename))
		isImg := strings.HasPrefix(ct, "image/") ||
			strings.HasSuffix(fn, ".jpg") || strings.HasSuffix(fn, ".jpeg") ||
			strings.HasSuffix(fn, ".png") || strings.HasSuffix(fn, ".webp")
		if isImg {
			out = append(out, strings.TrimSpace(a.URL))
		}
	}
	return out
}

func isDirectImageURL(raw string) bool {
	clean := strings.ToLower(strings.Split(strings.TrimSpace(raw), "?")[0])
	return strings.HasSuffix(clean, ".jpg") || strings.HasSuffix(clean, ".jpeg") ||
		strings.HasSuffix(clean, ".png") || strings.HasSuffix(clean, ".webp")
}

func resolveChannelMeta(s *discordgo.Session, channelID string) (isThread bool, parentID, name string) {
	ch, err := s.State.Channel(channelID)
	if err != nil || ch == nil {
		ch, err = s.Channel(channelID)
	}
	if err != nil || ch == nil {
		return false, "", ""
	}
	return ch.IsThread(), ch.ParentID, strings.TrimSpace(ch.Name)
}

func isManagedBankChannel(cfg Config, channelID string, isThread bool, parentID string) bool {
	if cfg.MediaBankChannelID != "" && channelID == cfg.MediaBankChannelID {
		return true
	}
	if !isThread || parentID == "" {
		return false
	}
	return (cfg.MediaBankChannelID != "" && parentID == cfg.MediaBankChannelID) ||
		(cfg.FeedChannelID != "" && parentID == cfg.FeedChannelID) ||
		(cfg.DeskChannelID != "" && parentID == cfg.DeskChannelID)
}

// inferSubjectFromContext choisit le meilleur sujet pour ranger une image :
// message explicite > personnalité connue dans le thread > personnalité connue dans le titre parent.
func inferSubjectFromContext(threadName, messageText, parentHeadline string) string {
	msgClean := strings.TrimSpace(firstURLRe.ReplaceAllString(messageText, ""))
	if fig := nodes.ExtractKnownFigure(msgClean); fig != "" {
		return fig
	}
	if msgClean != "" && len([]rune(msgClean)) <= 64 {
		return msgClean
	}
	if fig := nodes.ExtractKnownFigure(threadName); fig != "" {
		return fig
	}
	if fig := nodes.ExtractKnownFigure(parentHeadline); fig != "" {
		return fig
	}
	if strings.TrimSpace(threadName) != "" {
		return strings.TrimSpace(threadName)
	}
	return strings.TrimSpace(parentHeadline)
}

// appendImageCandidateToSignal ajoute la nouvelle image locale en tête de image_candidates
// du signal parent afin qu'elle soit aussitôt utilisable via le bouton 🔄 Autre image.
func appendImageCandidateToSignal(client *store.Client, signalID, newURL string) error {
	if client == nil || strings.TrimSpace(signalID) == "" || strings.TrimSpace(newURL) == "" {
		return nil
	}
	sig, err := client.GetSignal(store.ID(signalID))
	if err != nil || sig == nil {
		return err
	}
	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	updated := []string{strings.TrimSpace(newURL)}
	if rawCands, ok := draftMap["image_candidates"].([]any); ok {
		for _, v := range rawCands {
			if s, ok := v.(string); ok {
				s = strings.TrimSpace(s)
				if s != "" && s != updated[0] {
					updated = append(updated, s)
				}
			}
		}
	}
	draftMap["image_candidates"] = updated
	b, _ := json.Marshal(draftMap)
	return client.UpdateSignal(store.ID(signalID), map[string]any{
		"final_draft": string(b),
	})
}

var firstURLRe = regexp.MustCompile(`https?://[^\s<>]+`)

// extractFirstURL extrait la première URL http(s) d'un message Discord.
func extractFirstURL(text string) string {
	m := firstURLRe.FindString(text)
	return strings.TrimRight(strings.TrimSpace(m), ".,;:!?)")
}

// extractSignalIDFromComponents retrouve le signalID dans les boutons d'un message du bot.
func extractSignalIDFromComponents(comps []discordgo.MessageComponent) string {
	for _, c := range comps {
		switch row := c.(type) {
		case *discordgo.ActionsRow:
			for _, inner := range row.Components {
				if btn, ok := inner.(*discordgo.Button); ok {
					if act, sid, ok := parseCustomID(btn.CustomID); ok && act != "token_update_open" {
						return sid
					}
				}
			}
		case discordgo.ActionsRow:
			for _, inner := range row.Components {
				if btn, ok := inner.(discordgo.Button); ok {
					if act, sid, ok := parseCustomID(btn.CustomID); ok && act != "token_update_open" {
						return sid
					}
				}
			}
		}
	}
	return ""
}

// parseCustomID décode les identifiants de boutons Discord.
func parseCustomID(raw string) (action, targetID string, ok bool) {
	parts := strings.SplitN(strings.TrimSpace(raw), ":", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", "", false
	}
	switch parts[0] {
	case "img_ok", "post_ok", "img_next", "img_drop", "note_open",
		"desk_pub", "desk_edit", "desk_drop", "desk_photo",
		"token_update_open":
		return parts[0], parts[1], true
	default:
		return "", "", false
	}
}

// parseModalID décode l'identifiant d'une modale Discord ("note_submit:349", "desk_edit_submit:349", "token_update_submit:TWITTER_AUTH_TOKEN").
func parseModalID(raw string) (kind, targetID string, ok bool) {
	parts := strings.SplitN(strings.TrimSpace(raw), ":", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", "", false
	}
	switch parts[0] {
	case "note_submit", "desk_edit_submit", "token_update_submit":
		return parts[0], parts[1], true
	default:
		return "", "", false
	}
}

type buttonResult struct {
	NewImageURL         string
	RemoveImage         bool
	FooterText          string
	KeepButtons         bool
	PositiveExampleID   int64
	PositiveExampleText string
}

// handleButtonAction applique l'action métier en base SQLite (testable sans Gateway).
func handleButtonAction(client *store.Client, action, signalID string) (buttonResult, error) {
	sig, err := client.GetSignal(store.ID(signalID))
	if err != nil || sig == nil {
		return buttonResult{FooterText: "Signal introuvable", KeepButtons: false}, err
	}

	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	headline, _ := draftMap["headline"].(string)
	currentImg, _ := draftMap["image_url"].(string)
	if currentImg == "" && strings.HasPrefix(strings.ToLower(strings.TrimSpace(sig.ImageURL)), "http") {
		currentImg = strings.TrimSpace(sig.ImageURL)
	}
	var cands []string
	if rawCands, ok := draftMap["image_candidates"].([]any); ok {
		for _, v := range rawCands {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				cands = append(cands, strings.TrimSpace(s))
			}
		}
	}

	switch action {
	case "img_ok":
		content := strings.TrimSpace(headline)
		if currentImg != "" {
			content += " [VISUEL VALIDÉ : " + currentImg + "]"
		}
		_, _ = client.InsertPersonaMemory(store.PersonaMemoryEntry{
			Source:     "discord_bot",
			Kind:       "positive",
			Author:     "redaction",
			ExternalID: "discord_img_ok:" + signalID,
			Content:    content,
			MediaURLs:  mustJSONString([]string{currentImg}),
		})
		return buttonResult{
			NewImageURL: currentImg,
			FooterText:  "🖼️ Image validée",
			KeepButtons: true,
		}, nil

	case "post_ok":
		body, _ := draftMap["body"].(string)
		tax, _ := draftMap["taxonomie"].(string)
		if strings.TrimSpace(tax) == "" {
			tax = sig.Taxonomy
		}
		if strings.TrimSpace(tax) == "" {
			tax = "FLASH"
		}
		if strings.TrimSpace(headline) == "" || strings.TrimSpace(body) == "" {
			return buttonResult{
				NewImageURL: currentImg,
				FooterText:  "Texte vide — impossible d'enregistrer",
				KeepButtons: true,
			}, nil
		}
		sigIDInt, _ := strconv.ParseInt(strings.TrimSpace(signalID), 10, 64)
		exID, uErr := client.UpsertPositiveExample(store.PositiveExample{
			SignalID: sigIDInt,
			Taxonomy: tax,
			Headline: headline,
			Body:     body,
		})
		if uErr != nil {
			return buttonResult{FooterText: "Erreur sauvegarde modèle", KeepButtons: true}, uErr
		}
		return buttonResult{
			NewImageURL:         currentImg,
			FooterText:          "⭐ Post enregistré comme modèle pour le rédacteur",
			KeepButtons:         true,
			PositiveExampleID:   exID,
			PositiveExampleText: strings.TrimSpace(headline) + "\n" + strings.TrimSpace(body),
		}, nil

	case "img_next":
		if len(cands) <= 1 {
			return buttonResult{
				NewImageURL: currentImg,
				FooterText:  "Aucune autre image candidate",
				KeepButtons: true,
			}, nil
		}
		nextIdx := 0
		for i, c := range cands {
			if c == currentImg {
				nextIdx = (i + 1) % len(cands)
				break
			}
		}
		nextURL := cands[nextIdx]
		draftMap["image_url"] = nextURL
		draftBytes, _ := json.Marshal(draftMap)
		if err := client.UpdateSignal(store.ID(signalID), map[string]any{
			"final_draft": string(draftBytes),
			"image_url":   nextURL,
		}); err != nil {
			return buttonResult{}, err
		}
		return buttonResult{
			NewImageURL: nextURL,
			FooterText:  fmt.Sprintf("🔄 Candidate %d/%d", nextIdx+1, len(cands)),
			KeepButtons: true,
		}, nil

	case "img_drop":
		draftMap["image_url"] = ""
		draftBytes, _ := json.Marshal(draftMap)
		if err := client.UpdateSignal(store.ID(signalID), map[string]any{
			"final_draft": string(draftBytes),
			"image_url":   "",
		}); err != nil {
			return buttonResult{}, err
		}
		_, _ = client.InsertEditorialCorrection(store.EditorialCorrection{
			SignalID:       sig.ID.Number(),
			BeforeHeadline: headline,
			AfterHeadline:  headline,
			Reason:         "Image retirée depuis Discord (mauvaise illustration : " + currentImg + ")",
		})
		return buttonResult{
			RemoveImage: true,
			FooterText:  "❌ Image retirée",
			KeepButtons: true,
		}, nil
	}
	return buttonResult{}, fmt.Errorf("action inconnue: %s", action)
}

// handleDeskReviewAction gère les boutons ✅ Publier et 🗑️ Ignorer dans #desk-contexte.
func handleDeskReviewAction(ctx context.Context, client *store.Client, resolver *config.Resolver, action, signalID string) (buttonResult, error) {
	sig, err := client.GetSignal(store.ID(signalID))
	if err != nil || sig == nil {
		return buttonResult{FooterText: "Signal introuvable", KeepButtons: false}, err
	}
	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	headline, _ := draftMap["headline"].(string)
	body, _ := draftMap["body"].(string)

	switch action {
	case "desk_pub":
		if err := client.UpdateSignal(store.ID(signalID), map[string]any{"status": "QUEUED"}); err != nil {
			return buttonResult{}, err
		}
		return buttonResult{
			FooterText:  "✅ Validé et envoyé en publication",
			KeepButtons: false,
		}, nil

	case "desk_drop":
		if err := client.UpdateSignal(store.ID(signalID), map[string]any{"status": "REJECTED"}); err != nil {
			return buttonResult{}, err
		}
		reason := "Angle rejeté par la rédaction dans #desk-contexte : pas assez pertinent ou mauvais cadrage"
		corrID, cErr := client.InsertEditorialCorrection(store.EditorialCorrection{
			SignalID:       sig.ID.Number(),
			BeforeHeadline: headline,
			AfterHeadline:  "NE PAS PUBLIER",
			BeforeBody:     body,
			Reason:         reason,
		})
		if cErr == nil && corrID > 0 {
			saveAsyncEmbedding(ctx, client, resolver, corrID, headline, "", reason)
		}
		return buttonResult{
			FooterText:  "🗑️ Ignoré et mémorisé",
			KeepButtons: false,
		}, nil
	}
	return buttonResult{}, fmt.Errorf("action review inconnue: %s", action)
}

func buildFeedbackModal(signalID string) *discordgo.InteractionResponseData {
	return &discordgo.InteractionResponseData{
		CustomID: "note_submit:" + signalID,
		Title:    "Retour #" + signalID,
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.TextInput{
						CustomID:    "reason",
						Label:       "Ton retour (ton, angle, image)",
						Style:       discordgo.TextInputParagraph,
						Placeholder: "Ex : cadrage trop neutre / image hors-sujet / titre hostile",
						Required:    true,
						MaxLength:   600,
					},
				},
			},
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.TextInput{
						CustomID:    "after_headline",
						Label:       "Nouveau titre (optionnel)",
						Style:       discordgo.TextInputShort,
						Placeholder: "Laisse vide si tu ne changes pas le titre",
						Required:    false,
						MaxLength:   220,
					},
				},
			},
		},
	}
}

func buildDeskEditModal(signalID string) *discordgo.InteractionResponseData {
	return &discordgo.InteractionResponseData{
		CustomID: "desk_edit_submit:" + signalID,
		Title:    "Ajuster #" + signalID,
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.TextInput{
						CustomID:    "instruction",
						Label:       "Ta consigne d'ajustement",
						Style:       discordgo.TextInputParagraph,
						Placeholder: "Ex : titre trop mou, insiste sur la contradiction, angle plus incisif",
						Required:    true,
						MaxLength:   600,
					},
				},
			},
		},
	}
}

func buildTokenUpdateModal(tokenKey string) *discordgo.InteractionResponseData {
	title := "Maj " + tokenKey
	if len(title) > 45 {
		title = title[:45]
	}
	return &discordgo.InteractionResponseData{
		CustomID: "token_update_submit:" + tokenKey,
		Title:    title,
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.TextInput{
						CustomID:    "token_value",
						Label:       "Nouveau token (privé)",
						Style:       discordgo.TextInputShort,
						Placeholder: "Colle ici le nouveau token (non affiché dans le salon)",
						Required:    true,
						MaxLength:   400,
					},
				},
			},
		},
	}
}

func saveAsyncEmbedding(ctx context.Context, client *store.Client, resolver *config.Resolver, corrID int64, bh, fh, rsn string) {
	if resolver == nil {
		return
	}
	go func() {
		keyPool := nodes.GeminiAPIKeyPool(resolver, "editor")
		if len(keyPool) == 0 {
			return
		}
		embedText := strings.TrimSpace(bh + "\n" + fh + "\n" + rsn)
		if embedText == "" {
			return
		}
		embCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if vec, embErr := nodes.ComputeEmbeddingPool(embCtx, keyPool, embedText); embErr == nil && len(vec) > 0 {
			_ = client.UpdateEditorialCorrectionEmbedding(corrID, nodes.EncodeFloat32(vec))
		}
	}()
}

// handleFeedbackModalSubmit enregistre immédiatement un retour rédactionnel libre
// (et un nouveau titre optionnel) en SQLite sans bloquer le timeout de 3s de Discord.
func handleFeedbackModalSubmit(ctx context.Context, client *store.Client, resolver *config.Resolver, signalID, reason, afterHeadline string) (int64, error) {
	reason = strings.TrimSpace(reason)
	afterHeadline = strings.TrimSpace(afterHeadline)
	if reason == "" && afterHeadline == "" {
		return 0, fmt.Errorf("retour vide")
	}
	sig, err := client.GetSignal(store.ID(signalID))
	if err != nil || sig == nil {
		return 0, fmt.Errorf("signal %s introuvable", signalID)
	}
	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	beforeHeadline, beforeBody := "", ""
	if h, ok := draftMap["headline"].(string); ok {
		beforeHeadline = strings.TrimSpace(h)
	}
	if b, ok := draftMap["body"].(string); ok {
		beforeBody = strings.TrimSpace(b)
	}
	finalHeadline := beforeHeadline
	if afterHeadline != "" {
		finalHeadline = afterHeadline
		draftMap["headline"] = afterHeadline
		draftBytes, _ := json.Marshal(draftMap)
		if err := client.UpdateSignal(store.ID(signalID), map[string]any{
			"final_draft": string(draftBytes),
		}); err != nil {
			return 0, err
		}
	}

	id, err := client.InsertEditorialCorrection(store.EditorialCorrection{
		SignalID:       sig.ID.Number(),
		BeforeHeadline: beforeHeadline,
		AfterHeadline:  finalHeadline,
		BeforeBody:     beforeBody,
		AfterBody:      beforeBody,
		Reason:         reason,
	})
	if err != nil {
		return 0, err
	}
	saveAsyncEmbedding(ctx, client, resolver, id, beforeHeadline, finalHeadline, reason)
	return id, nil
}

// handleDeskEditModalSubmit mémorise la recommandation, injecte la consigne dans raw_data,
// garde require_review=true et repasse le signal en RESEARCHED pour re-rédaction.
func handleDeskEditModalSubmit(ctx context.Context, client *store.Client, resolver *config.Resolver, signalID, instruction string) (int64, error) {
	instruction = strings.TrimSpace(instruction)
	if instruction == "" {
		return 0, fmt.Errorf("consigne vide")
	}
	sig, err := client.GetSignal(store.ID(signalID))
	if err != nil || sig == nil {
		return 0, fmt.Errorf("signal %s introuvable", signalID)
	}
	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	beforeHeadline, _ := draftMap["headline"].(string)
	beforeBody, _ := draftMap["body"].(string)

	rawMap := map[string]any{}
	if len(sig.RawData) > 0 {
		_ = json.Unmarshal(sig.RawData, &rawMap)
	}
	rawMap["require_review"] = true
	if arts, ok := rawMap["articles"].([]any); ok && len(arts) > 0 {
		if a0, ok := arts[0].(map[string]any); ok {
			prev, _ := a0["content"].(string)
			a0["content"] = "AJUSTEMENT DE LA RÉDACTION : " + instruction + "\n\n" + prev
		}
	} else {
		rawMap["articles"] = []map[string]any{
			{"title": beforeHeadline, "content": "AJUSTEMENT DE LA RÉDACTION : " + instruction + "\n\n" + beforeBody},
		}
	}
	rawBytes, _ := json.Marshal(rawMap)
	if err := client.UpdateSignal(store.ID(signalID), map[string]any{
		"raw_data": string(rawBytes),
		"status":   "RESEARCHED",
	}); err != nil {
		return 0, err
	}

	corrID, err := client.InsertEditorialCorrection(store.EditorialCorrection{
		SignalID:       sig.ID.Number(),
		BeforeHeadline: beforeHeadline,
		AfterHeadline:  beforeHeadline,
		BeforeBody:     beforeBody,
		Reason:         instruction,
	})
	if err != nil {
		return 0, err
	}
	saveAsyncEmbedding(ctx, client, resolver, corrID, beforeHeadline, beforeHeadline, instruction)
	return corrID, nil
}

// saveFreeDeskContext classe un message libre de #desk-contexte en :
//   - note d'actu chaude 7 jours (daemon_editorial_notes kind='hot_context')
//   - règle durable vectorisée (daemon_editorial_corrections)
//   - ou les deux si un mensonge/pattern récurrent est détecté.
func saveFreeDeskContext(ctx context.Context, client *store.Client, resolver *config.Resolver, text string) (kind string, reply string, err error) {
	clean := strings.TrimSpace(text)
	if clean == "" {
		return "", "", fmt.Errorf("contexte vide")
	}
	var keyPool []nodes.NamedAPIKey
	if resolver != nil {
		keyPool = nodes.GeminiAPIKeyPool(resolver, "editor")
	}
	cls := nodes.ClassifyDeskContext(ctx, keyPool, clean, resolver)
	title := strings.TrimSpace(cls.Title)
	if title == "" {
		title = clean
		if len([]rune(title)) > 72 {
			title = string([]rune(title)[:72]) + "..."
		}
	}

	expiresAt := time.Now().UTC().Add(7 * 24 * time.Hour).Format(time.RFC3339)
	switch cls.Kind {
	case "hot_context":
		if _, err := client.InsertEditorialNote(store.EditorialNote{
			Kind:       "hot_context",
			Title:      title,
			Content:    clean,
			Confidence: 1.0,
			ExpiresAt:  expiresAt,
		}); err != nil {
			return "", "", err
		}
		return "hot_context", "🔥 Note d'actu chaude mémorisée (7 jours) et visible par la rédaction.", nil

	case "both":
		if _, err := client.InsertEditorialNote(store.EditorialNote{
			Kind:       "hot_context",
			Title:      title,
			Content:    clean,
			Confidence: 1.0,
			ExpiresAt:  expiresAt,
		}); err != nil {
			return "", "", err
		}
		ruleText := strings.TrimSpace(cls.Recurrence)
		if ruleText == "" {
			ruleText = clean
		}
		corrID, err := client.InsertEditorialCorrection(store.EditorialCorrection{
			SignalID:       0,
			BeforeHeadline: "Réflexe récurrence",
			AfterHeadline:  "Réflexe récurrence",
			Reason:         ruleText,
		})
		if err != nil {
			return "", "", err
		}
		saveAsyncEmbedding(ctx, client, resolver, corrID, "Réflexe récurrence", "", ruleText)
		return "both", "🔥+📘 Note chaude (7j) **et** réflexe durable (récurrence) mémorisés.", nil

	default:
		corrID, err := client.InsertEditorialCorrection(store.EditorialCorrection{
			SignalID:       0,
			BeforeHeadline: "Contexte rédactionnel",
			AfterHeadline:  "Contexte rédactionnel",
			Reason:         clean,
		})
		if err != nil {
			return "", "", err
		}
		saveAsyncEmbedding(ctx, client, resolver, corrID, "Contexte rédactionnel", "", clean)
		return "permanent_rule", "📘 Règle durable mémorisée pour les prochains articles.", nil
	}
}

func extractModalField(data discordgo.ModalSubmitInteractionData, customID string) string {
	for _, comp := range data.Components {
		row, ok := comp.(*discordgo.ActionsRow)
		if !ok {
			continue
		}
		for _, inner := range row.Components {
			if ti, ok := inner.(*discordgo.TextInput); ok && ti.CustomID == customID {
				return strings.TrimSpace(ti.Value)
			}
		}
	}
	return ""
}

func mustJSONString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func signalTrigger(ch chan struct{}) {
	if ch == nil {
		return
	}
	select {
	case ch <- struct{}{}:
	default:
	}
}

func registerHandlers(dg *discordgo.Session, ctx context.Context, cfg Config, client *store.Client, resolver *config.Resolver) {
	dg.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		nodes.SetDiscordBotConnected(true)
		log.Printf("[DiscordBot] 🤖 Connecté en tant que %s (%d serveur(s))", r.User.Username, len(r.Guilds))
	})

	dg.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.Type {
		case discordgo.InteractionMessageComponent:
			action, targetID, ok := parseCustomID(i.MessageComponentData().CustomID)
			if !ok {
				return
			}
			switch action {
			case "note_open":
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseModal,
					Data: buildFeedbackModal(targetID),
				}); err != nil {
					log.Printf("[DiscordBot] ⚠️ Ouverture modale note: %v", err)
				}
				return

			case "desk_edit":
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseModal,
					Data: buildDeskEditModal(targetID),
				}); err != nil {
					log.Printf("[DiscordBot] ⚠️ Ouverture modale ajustement: %v", err)
				}
				return

			case "token_update_open":
				if _, allowed := nodes.IsManagedTokenAllowed(targetID); !allowed {
					_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "⚠️ Clé de token non autorisée.",
							Flags:   discordgo.MessageFlagsEphemeral,
						},
					})
					return
				}
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseModal,
					Data: buildTokenUpdateModal(targetID),
				}); err != nil {
					log.Printf("[DiscordBot] ⚠️ Ouverture modale token: %v", err)
				}
				return

			case "desk_photo":
				// ACK immédiat (defer update) car la recherche Bing/Flash Lite peut prendre > 3s.
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseDeferredMessageUpdate,
				}); err != nil {
					log.Printf("[DiscordBot] ⚠️ Defer desk_photo: %v", err)
					return
				}
				go func() {
					photoURL, pErr := findAndAttachFallbackPhoto(ctx, client, resolver, targetID)
					embeds := i.Message.Embeds
					if len(embeds) > 0 {
						em := *embeds[0]
						if pErr == nil && photoURL != "" && !strings.HasSuffix(strings.ToLower(strings.Split(photoURL, "?")[0]), ".mp4") {
							em.Image = &discordgo.MessageEmbedImage{URL: photoURL}
							em.Footer = &discordgo.MessageEmbedFooter{Text: "🖼️ Photo générique trouvée et attachée • Prêt à publier"}
						} else if pErr != nil {
							em.Footer = &discordgo.MessageEmbedFooter{Text: "⚠️ Aucune photo trouvée : " + pErr.Error()}
						}
						embeds = []*discordgo.MessageEmbed{&em}
					}
					keepComps := []discordgo.MessageComponent{
						discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								discordgo.Button{Style: discordgo.SuccessButton, Label: "Publier", Emoji: &discordgo.ComponentEmoji{Name: "✅"}, CustomID: "desk_pub:" + targetID},
								discordgo.Button{Style: discordgo.PrimaryButton, Label: "Ajuster", Emoji: &discordgo.ComponentEmoji{Name: "✏️"}, CustomID: "desk_edit:" + targetID},
								discordgo.Button{Style: discordgo.DangerButton, Label: "Ignorer", Emoji: &discordgo.ComponentEmoji{Name: "🗑️"}, CustomID: "desk_drop:" + targetID},
							},
						},
					}
					_, _ = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
						Embeds:     &embeds,
						Components: &keepComps,
					})
				}()
				return

			case "desk_pub", "desk_drop":
				res, err := handleDeskReviewAction(ctx, client, resolver, action, targetID)
				if err != nil {
					_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
						Type: discordgo.InteractionResponseChannelMessageWithSource,
						Data: &discordgo.InteractionResponseData{
							Content: "Erreur : " + err.Error(),
							Flags:   discordgo.MessageFlagsEphemeral,
						},
					})
					return
				}
				if action == "desk_pub" {
					signalTrigger(cfg.PublishTrigger)
				}
				embeds := i.Message.Embeds
				if len(embeds) > 0 {
					em := *embeds[0]
					if action == "desk_pub" {
						em.Color = 0x10B981
					} else {
						em.Color = 0x6B7280
					}
					em.Footer = &discordgo.MessageEmbedFooter{Text: res.FooterText}
					embeds = []*discordgo.MessageEmbed{&em}
				}
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseUpdateMessage,
					Data: &discordgo.InteractionResponseData{Embeds: embeds, Components: []discordgo.MessageComponent{}},
				}); err != nil {
					log.Printf("[DiscordBot] ⚠️ InteractionRespond desk review: %v", err)
				}
				return
			}

			res, err := handleButtonAction(client, action, targetID)
			if err != nil {
				_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Erreur : " + err.Error(),
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				return
			}

			embeds := i.Message.Embeds
			if len(embeds) > 0 {
				em := *embeds[0]
				if res.RemoveImage {
					em.Image = nil
				} else if res.NewImageURL != "" && !strings.HasSuffix(strings.ToLower(strings.Split(res.NewImageURL, "?")[0]), ".mp4") {
					em.Image = &discordgo.MessageEmbedImage{URL: res.NewImageURL}
				}
				em.Footer = &discordgo.MessageEmbedFooter{Text: res.FooterText}
				embeds = []*discordgo.MessageEmbed{&em}
			}

			data := &discordgo.InteractionResponseData{Embeds: embeds}
			if res.KeepButtons {
				data.Components = i.Message.Components
			}
			if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseUpdateMessage,
				Data: data,
			}); err != nil {
				log.Printf("[DiscordBot] ⚠️ InteractionRespond: %v", err)
			}
			if res.PositiveExampleID > 0 && strings.TrimSpace(res.PositiveExampleText) != "" {
				exID, exTxt := res.PositiveExampleID, res.PositiveExampleText
				go func() {
					keyPool := nodes.GeminiAPIKeyPool(resolver, "editor")
					if len(keyPool) == 0 {
						return
					}
					embCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
					defer cancel()
					if vec, embErr := nodes.ComputeEmbeddingPool(embCtx, keyPool, exTxt); embErr == nil && len(vec) > 0 {
						_ = client.UpdatePositiveExampleEmbedding(exID, nodes.EncodeFloat32(vec))
					}
				}()
			}

		case discordgo.InteractionModalSubmit:
			mData := i.ModalSubmitData()
			kind, targetID, ok := parseModalID(mData.CustomID)
			if !ok {
				return
			}
			switch kind {
			case "note_submit":
				reason := extractModalField(mData, "reason")
				afterHeadline := extractModalField(mData, "after_headline")
				if _, err := handleFeedbackModalSubmit(ctx, client, resolver, targetID, reason, afterHeadline); err != nil {
					respondEphemeral(s, i.Interaction, "Erreur : "+err.Error())
					return
				}
				respondEphemeral(s, i.Interaction, "✅ Retour enregistré dans la mémoire du bot.")

			case "desk_edit_submit":
				instruction := extractModalField(mData, "instruction")
				if _, err := handleDeskEditModalSubmit(ctx, client, resolver, targetID, instruction); err != nil {
					respondEphemeral(s, i.Interaction, "Erreur : "+err.Error())
					return
				}
				signalTrigger(cfg.Trigger)
				respondEphemeral(s, i.Interaction, "✏️ Ajustement enregistré et renvoyé en rédaction (signal #"+targetID+").")

			case "token_update_submit":
				newVal := extractModalField(mData, "token_value")
				// ACK immédiat (defer éphémère) car le reload Docker RSSHub peut prendre > 3s.
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{Flags: discordgo.MessageFlagsEphemeral},
				}); err != nil {
					log.Printf("[DiscordBot] ⚠️ Defer modal token: %v", err)
					return
				}
				go func() {
					uCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
					defer cancel()
					st, err := nodes.UpdateManagedToken(uCtx, resolver, targetID, newVal)
					msg := ""
					if err != nil {
						msg = "⚠️ Échec mise à jour : " + err.Error()
					} else {
						msg = fmt.Sprintf("✅ **%s** mis à jour : %s", st.Label, st.Message)
					}
					_, _ = s.FollowupMessageCreate(i.Interaction, false, &discordgo.WebhookParams{
						Content: msg,
						Flags:   discordgo.MessageFlagsEphemeral,
					})
				}()
			}
		}
	})

	dg.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil || m.Author.Bot {
			return
		}
		text := strings.TrimSpace(m.Content)
		imgURLs := extractImageAttachments(m.Attachments)
		if len(imgURLs) == 0 && text != "" {
			if rawURL := extractFirstURL(text); rawURL != "" && isDirectImageURL(rawURL) {
				imgURLs = append(imgURLs, rawURL)
			}
		}

		// 0. Banque d'images locale via #banque-images ou tout Thread ouvert sous #banque-images / #fil-actu / #desk-contexte
		isThread, parentID, chName := resolveChannelMeta(s, m.ChannelID)
		if len(imgURLs) > 0 && isManagedBankChannel(cfg, m.ChannelID, isThread, parentID) {
			go func() {
				parentSignalID := ""
				parentHeadline := ""
				if isThread && cfg.FeedChannelID != "" && parentID == cfg.FeedChannelID {
					if starterMsg, sErr := s.ChannelMessage(parentID, m.ChannelID); sErr == nil && starterMsg != nil {
						parentSignalID = extractSignalIDFromComponents(starterMsg.Components)
						if len(starterMsg.Embeds) > 0 {
							parentHeadline = strings.TrimSpace(starterMsg.Embeds[0].Title)
						}
					}
				}
				subject := inferSubjectFromContext(chName, text, parentHeadline)
				note := strings.TrimSpace(firstURLRe.ReplaceAllString(text, ""))

				saved := 0
				camp := ""
				var savedURLs []string
				for _, u := range imgURLs {
					sCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
					item, err := nodes.SaveMediaBankImage(sCtx, client, subject, note, m.ChannelID, u)
					cancel()
					if err == nil && item != nil {
						saved++
						camp = item.Camp
						subject = item.Subject
						savedURLs = append(savedURLs, item.PublicURL)
					} else {
						log.Printf("[DiscordBot] ⚠️ Banque image : %v", err)
					}
				}
				if saved > 0 {
					attached := false
					if parentSignalID != "" {
						for i := len(savedURLs) - 1; i >= 0; i-- {
							if err := appendImageCandidateToSignal(client, parentSignalID, savedURLs[i]); err == nil {
								attached = true
							}
						}
					}
					_ = s.MessageReactionAdd(m.ChannelID, m.ID, "🖼️")
					reply := fmt.Sprintf("🖼️ %d image(s) ajoutée(s) à la banque locale pour « %s » (camp : %s)", saved, subject, camp)
					if attached {
						reply += fmt.Sprintf(" et rattachée(s) aux candidates du signal #%s (dispo via 🔄 Autre image).", parentSignalID)
					} else {
						reply += "."
					}
					_, _ = s.ChannelMessageSendReply(m.ChannelID, reply, m.Reference())
				} else {
					_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Impossible d'enregistrer ces images (formats acceptés : JPG, PNG, WebP).", m.Reference())
				}
			}()
			return
		}

		if text == "" {
			return
		}

		// 1. Reply à un post du bot dans #fil-actu -> retour direct enregistré !
		if cfg.FeedChannelID != "" && m.ChannelID == cfg.FeedChannelID && m.MessageReference != nil && m.MessageReference.MessageID != "" {
			ref := m.ReferencedMessage
			if ref == nil {
				ref, _ = s.ChannelMessage(m.ChannelID, m.MessageReference.MessageID)
			}
			if ref != nil {
				if sid := extractSignalIDFromComponents(ref.Components); sid != "" {
					if _, err := handleFeedbackModalSubmit(ctx, client, resolver, sid, text, ""); err == nil {
						_ = s.MessageReactionAdd(m.ChannelID, m.ID, "📝")
					}
					return
				}
			}
		}

		// 2. Salon #desk-contexte -> Reply à une carte REVIEW (vidéo/média/pas de vidéo) OU lien X/web OU contexte 2 couches
		if cfg.DeskChannelID != "" && m.ChannelID == cfg.DeskChannelID {
			if m.MessageReference != nil && m.MessageReference.MessageID != "" {
				ref := m.ReferencedMessage
				if ref == nil {
					ref, _ = s.ChannelMessage(m.ChannelID, m.MessageReference.MessageID)
				}
				if ref != nil {
					if sid := extractSignalIDFromComponents(ref.Components); sid != "" {
						mediaAtts := extractMediaAttachments(m.Attachments)
						rawURL := extractFirstURL(text)
						if len(mediaAtts) > 0 || (rawURL != "" && (strings.Contains(strings.ToLower(rawURL), "x.com/") || strings.Contains(strings.ToLower(rawURL), "twitter.com/") || isDirectImageURL(rawURL) || strings.HasSuffix(strings.ToLower(strings.Split(rawURL, "?")[0]), ".mp4"))) {
							_ = s.MessageReactionAdd(m.ChannelID, m.ID, "🎬")
							go func() {
								targetURL := ""
								if len(mediaAtts) > 0 {
									if item, err := nodes.SaveMediaBankMedia(ctx, client, "signal-"+sid, text, m.ChannelID, mediaAtts[0]); err == nil && item != nil {
										targetURL = item.PublicURL
									}
								} else if strings.Contains(strings.ToLower(rawURL), "x.com/") || strings.Contains(strings.ToLower(rawURL), "twitter.com/") {
									keyPool := nodes.GeminiAPIKeyPool(resolver, "editor")
									fCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
									_, _, mURLs, fErr := nodes.FetchLinkContext(fCtx, keyPool, rawURL, resolver)
									cancel()
									if fErr == nil && len(mURLs) > 0 {
										targetURL = mURLs[0]
									}
								} else {
									targetURL = rawURL
								}
								if targetURL == "" {
									_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Impossible d'extraire la vidéo ou l'image de cette réponse.", m.Reference())
									return
								}
								if err := attachPrimaryMediaToSignal(client, sid, targetURL); err != nil {
									_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Erreur SQLite : "+err.Error(), m.Reference())
									return
								}
								_, _ = s.ChannelMessageSendReply(m.ChannelID, fmt.Sprintf("🎬 Média attaché au signal #%s. Clique sur **✅ Publier** sur la carte au-dessus quand c'est bon !", sid), m.Reference())
							}()
							return
						}
						if isNoVideoReply(text) {
							_ = s.MessageReactionAdd(m.ChannelID, m.ID, "🖼️")
							go func() {
								photoURL, pErr := findAndAttachFallbackPhoto(ctx, client, resolver, sid)
								if pErr != nil {
									_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Aucune photo propre trouvée automatiquement : "+pErr.Error(), m.Reference())
									return
								}
								_, _ = s.ChannelMessageSendReply(m.ChannelID, fmt.Sprintf("🖼️ Photo trouvée et attachée au signal #%s (%s). Clique sur **✅ Publier** quand c'est bon !", sid, photoURL), m.Reference())
							}()
							return
						}
					}
				}
			}

			if rawURL := extractFirstURL(text); rawURL != "" {
				_ = s.MessageReactionAdd(m.ChannelID, m.ID, "👀")
				go func() {
					keyPool := nodes.GeminiAPIKeyPool(resolver, "editor")
					fCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
					defer cancel()
					title, content, mediaURLs, err := nodes.FetchLinkContext(fCtx, keyPool, rawURL, resolver)
					if err != nil {
						_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Impossible de lire ce lien : "+err.Error(), m.Reference())
						return
					}
					note := strings.TrimSpace(strings.ReplaceAll(text, rawURL, ""))
					anglesRes, aErr := nodes.ExtractLinkAngles(fCtx, keyPool, title, content, note, resolver)
					if aErr != nil {
						// Repli prudent : on crée 1 signal soumis à validation humaine plutôt que tout perdre.
						anglesRes = &nodes.LinkAnglesResult{
							WorthPosting: true,
							Angles: []nodes.LinkAngle{
								{Title: title, Angle: note, Taxonomy: "ALERTE", Geo: "france", Summary: content},
							},
						}
					}
					if !anglesRes.WorthPosting || len(anglesRes.Angles) == 0 {
						reason := strings.TrimSpace(anglesRes.SkipReason)
						if reason == "" {
							reason = "rien d'assez fort ni de nouveau à sortir selon la ligne L'Assez."
						}
						_, _ = s.ChannelMessageSendReply(m.ChannelID, "🤫 Rien à publier sur ce lien : "+reason, m.Reference())
						return
					}

					var ids []string
					for _, ang := range anglesRes.Angles {
						bodyContent := content
						if ang.Angle != "" {
							bodyContent = "ANGLE RETENU : " + ang.Angle + "\nRÉSUMÉ : " + ang.Summary + "\n\n" + content
						}
						if note != "" {
							bodyContent = "CONSIGNE DE LA RÉDACTION : " + note + "\n\n" + bodyContent
						}
						rawJSON, _ := json.Marshal(map[string]any{
							"clusterTitle":   ang.Title,
							"require_review": true,
							"articles": []map[string]any{
								{
									"title":       ang.Title,
									"url":         rawURL,
									"content":     bodyContent,
									"source_name": "",
									"source_bias": "",
									"trust_score": 7,
								},
							},
							"media_urls": mediaURLs,
						})
						sigID, insErr := client.InsertChildSignal(&store.Signal{
							RawData:   rawJSON,
							Tags:      []byte(`[]`),
							Status:    "RESEARCHED",
							Taxonomy:  ang.Taxonomy,
							Geo:       ang.Geo,
							CreatedAt: time.Now().UTC().Format(time.RFC3339),
						})
						if insErr == nil {
							ids = append(ids, fmt.Sprintf("#%d", sigID))
						}
					}
					if len(ids) == 0 {
						_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Erreur SQLite lors de la création des signaux.", m.Reference())
						return
					}
					signalTrigger(cfg.Trigger)
					_, _ = s.ChannelMessageSendReply(m.ChannelID, fmt.Sprintf("👀 %d angle(s) détecté(s) (%s), rédaction en cours pour validation ici.", len(ids), strings.Join(ids, ", ")), m.Reference())
				}()
				return
			}

			if _, reply, err := saveFreeDeskContext(ctx, client, resolver, text); err == nil {
				_ = s.MessageReactionAdd(m.ChannelID, m.ID, "🧠")
				_, _ = s.ChannelMessageSendReply(m.ChannelID, reply, m.Reference())
			}
		}
	})
}

func respondEphemeral(s *discordgo.Session, i *discordgo.Interaction, msg string) {
	_ = s.InteractionRespond(i, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

// Start ouvre la connexion Gateway Discord et écoute les boutons, modales et messages
// (#fil-actu replies, #desk-contexte, #alertes-tech).
func Start(ctx context.Context, cfg Config, client *store.Client, resolver *config.Resolver) error {
	tok := strings.TrimSpace(cfg.Token)
	if tok == "" {
		nodes.SetDiscordBotConnected(false)
		return nil
	}
	tryOpen := func(intents discordgo.Intent) (*discordgo.Session, error) {
		dg, err := discordgo.New("Bot " + tok)
		if err != nil {
			return nil, err
		}
		dg.Identify.Intents = intents
		registerHandlers(dg, ctx, cfg, client, resolver)
		if err := dg.Open(); err != nil {
			_ = dg.Close()
			return nil, err
		}
		return dg, nil
	}

	fullIntents := discordgo.IntentsGuilds | discordgo.IntentsGuildMessages | discordgo.IntentMessageContent
	dg, err := tryOpen(fullIntents)
	if err != nil {
		log.Printf("[DiscordBot] ⚠️ IntentMessageContent non activé (%v) — repli sur les boutons/modales seuls.", err)
		dg, err = tryOpen(discordgo.IntentsGuilds | discordgo.IntentsGuildMessages)
		if err != nil {
			nodes.SetDiscordBotConnected(false)
			return err
		}
	}
	nodes.SetDiscordBotConnected(true)
	<-ctx.Done()
	nodes.SetDiscordBotConnected(false)
	return dg.Close()
}
