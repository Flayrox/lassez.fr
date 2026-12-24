package discordbot

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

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
