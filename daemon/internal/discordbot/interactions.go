package discordbot

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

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
		embedText := nodes.CorrectionEmbeddingText(store.EditorialCorrection{BeforeHeadline: bh, AfterHeadline: fh, Reason: rsn})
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
