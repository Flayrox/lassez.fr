package discordbot

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// Config regroupe les paramètres runtime du Bot Discord interactif.
type Config struct {
	Token         string
	FeedChannelID string
	DeskChannelID string
	Trigger       chan struct{}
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
					if _, sid, ok := parseCustomID(btn.CustomID); ok {
						return sid
					}
				}
			}
		case discordgo.ActionsRow:
			for _, inner := range row.Components {
				if btn, ok := inner.(discordgo.Button); ok {
					if _, sid, ok := parseCustomID(btn.CustomID); ok {
						return sid
					}
				}
			}
		}
	}
	return ""
}

// parseCustomID décode les identifiants de boutons Discord ("img_ok:349", "note_open:349").
func parseCustomID(raw string) (action, signalID string, ok bool) {
	parts := strings.SplitN(strings.TrimSpace(raw), ":", 2)
	if len(parts) != 2 || parts[1] == "" {
		return "", "", false
	}
	switch parts[0] {
	case "img_ok", "img_next", "img_drop", "note_open":
		return parts[0], parts[1], true
	default:
		return "", "", false
	}
}

// parseModalID décode l'identifiant d'une modale Discord ("note_submit:349").
func parseModalID(raw string) (signalID string, ok bool) {
	parts := strings.SplitN(strings.TrimSpace(raw), ":", 2)
	if len(parts) != 2 || parts[0] != "note_submit" || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

type buttonResult struct {
	NewImageURL string
	RemoveImage bool
	FooterText  string
	KeepButtons bool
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
			FooterText:  "✅ Visuel validé",
			KeepButtons: true,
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

// saveFreeDeskContext enregistre un message libre de #desk-contexte dans le cahier
// vectoriel pour que le bot le réutilise sur tous les prochains sujets similaires.
func saveFreeDeskContext(ctx context.Context, client *store.Client, resolver *config.Resolver, text string) (int64, error) {
	clean := strings.TrimSpace(text)
	if clean == "" {
		return 0, fmt.Errorf("contexte vide")
	}
	id, err := client.InsertEditorialCorrection(store.EditorialCorrection{
		SignalID:       0,
		BeforeHeadline: "Contexte rédactionnel",
		AfterHeadline:  "Contexte rédactionnel",
		Reason:         clean,
	})
	if err != nil {
		return 0, err
	}
	saveAsyncEmbedding(ctx, client, resolver, id, "Contexte rédactionnel", "", clean)
	return id, nil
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

func registerHandlers(dg *discordgo.Session, ctx context.Context, cfg Config, client *store.Client, resolver *config.Resolver) {
	dg.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("[DiscordBot] 🤖 Connecté en tant que %s (%d serveur(s))", r.User.Username, len(r.Guilds))
	})

	dg.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.Type {
		case discordgo.InteractionMessageComponent:
			action, signalID, ok := parseCustomID(i.MessageComponentData().CustomID)
			if !ok {
				return
			}
			if action == "note_open" {
				if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseModal,
					Data: buildFeedbackModal(signalID),
				}); err != nil {
					log.Printf("[DiscordBot] ⚠️ Ouverture modale: %v", err)
				}
				return
			}

			res, err := handleButtonAction(client, action, signalID)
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

		case discordgo.InteractionModalSubmit:
			mData := i.ModalSubmitData()
			signalID, ok := parseModalID(mData.CustomID)
			if !ok {
				return
			}
			reason := extractModalField(mData, "reason")
			afterHeadline := extractModalField(mData, "after_headline")
			if _, err := handleFeedbackModalSubmit(ctx, client, resolver, signalID, reason, afterHeadline); err != nil {
				_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "Erreur : " + err.Error(),
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})
				return
			}
			_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "✅ Retour enregistré dans la mémoire du bot.",
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})
		}
	})

	dg.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil || m.Author.Bot {
			return
		}
		text := strings.TrimSpace(m.Content)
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

		// 2. Salon #desk-contexte -> ingestion de lien X/web OU contexte libre vectorisé
		if cfg.DeskChannelID != "" && m.ChannelID == cfg.DeskChannelID {
			if rawURL := extractFirstURL(text); rawURL != "" {
				_ = s.MessageReactionAdd(m.ChannelID, m.ID, "👀")
				go func() {
					keyPool := nodes.GeminiAPIKeyPool(resolver, "editor")
					fCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
					defer cancel()
					title, content, mediaURLs, err := nodes.FetchLinkContext(fCtx, keyPool, rawURL, resolver)
					if err != nil {
						_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Impossible de lire ce lien : "+err.Error(), m.Reference())
						return
					}
					note := strings.TrimSpace(strings.ReplaceAll(text, rawURL, ""))
					if note != "" {
						content = "CONSIGNE DE LA RÉDACTION : " + note + "\n\n" + content
					}
					rawJSON, _ := json.Marshal(map[string]any{
						"clusterTitle": title,
						"articles": []map[string]any{
							{
								"title":       title,
								"url":         rawURL,
								"content":     content,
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
						Taxonomy:  "ALERTE",
						Geo:       "france",
						CreatedAt: time.Now().UTC().Format(time.RFC3339),
					})
					if insErr != nil {
						_, _ = s.ChannelMessageSendReply(m.ChannelID, "⚠️ Erreur SQLite : "+insErr.Error(), m.Reference())
						return
					}
					if cfg.Trigger != nil {
						select {
						case cfg.Trigger <- struct{}{}:
						default:
						}
					}
					_, _ = s.ChannelMessageSendReply(m.ChannelID, fmt.Sprintf("✅ Lien analysé et envoyé en rédaction (signal #%d).", sigID), m.Reference())
				}()
				return
			}

			if _, err := saveFreeDeskContext(ctx, client, resolver, text); err == nil {
				_ = s.MessageReactionAdd(m.ChannelID, m.ID, "🧠")
				_, _ = s.ChannelMessageSendReply(m.ChannelID, "🧠 Contexte mémorisé pour les prochains articles.", m.Reference())
			}
		}
	})
}

// Start ouvre la connexion Gateway Discord et écoute les boutons, modales et messages
// (#fil-actu replies + #desk-contexte). Bascule automatiquement sans IntentMessageContent
// si cet intent privilégié n'est pas encore activé sur le portail Discord.
func Start(ctx context.Context, cfg Config, client *store.Client, resolver *config.Resolver) error {
	tok := strings.TrimSpace(cfg.Token)
	if tok == "" {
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
		log.Printf("[DiscordBot] ⚠️ IntentMessageContent non activé (%v) — repli sur les boutons/modales seuls. Active 'Message Content Intent' dans le Discord Developer Portal pour lire #desk-contexte.", err)
		dg, err = tryOpen(discordgo.IntentsGuilds | discordgo.IntentsGuildMessages)
		if err != nil {
			return err
		}
	}
	<-ctx.Done()
	return dg.Close()
}
