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
	Token              string
	FeedChannelID      string
	DeskChannelID      string
	TechChannelID      string
	MediaBankChannelID string
	Trigger            chan struct{}
	PublishTrigger     chan struct{}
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
