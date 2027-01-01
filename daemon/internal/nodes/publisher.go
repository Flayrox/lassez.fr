package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/publish"
	"github.com/Flayrox/lassez.fr/daemon/internal/qoe"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

type publisherPlatform struct {
	Name string
	Mode string
}

// RunPublisher — Node 6 : Tour de contrôle (explicite).
// Phase A (scheduling) : DRAFTED (si autoApprove) ou QUEUED → crée Publication par plateforme activée
// Phase B (dispatch) : missions arrivées à échéance → appel Channel.Publish (Discord/QOE/X/Bluesky) → PUBLISHED
// Le registry est modulaire : chaque plateforme = Channel, ajouté seulement si enableXXX=true.
func RunPublisher(client *store.Client, resolver *config.Resolver) error {
	log.Printf("\n[Node 6: Publisher] 🚀 Tour de contrôle — QOE (qoe.fi) + Discord/X/Bluesky")

	registry := buildRegistry(client, resolver)

	// ========================================================
	// PHASE A : CRÉATION DES MISSIONS DE PUBLICATION
	// ========================================================
	// Porte de modération : sans autoApprove, seuls les signaux QUEUED (approuvés
	// par un humain dans le studio) sont programmés. Avec enableAutoApprove, les
	// brouillons DRAFTED sont approuvés d'office.
	autoApprove := boolParam(resolver, "publisher", "enableAutoApprove", false)
	if autoApprove {
		log.Printf("[Node 6: Phase A] 👻 Auto-validation active : les signaux DRAFTED sont approuvés d'office.")
	} else {
		log.Printf("[Node 6: Phase A] ⏳ Modération active : seuls les signaux QUEUED (validation studio) sont programmés.")
	}

	pending, err := client.GetApprovableSignals(autoApprove)
	if err != nil {
		return fmt.Errorf("approvable signals: %w", err)
	}

	if len(pending) > 0 {
		log.Printf("[Node 6: Phase A] 📤 %d nouveaux articles à programmer.", len(pending))

		// Bascule atomique vers QUEUED (déjà QUEUED pour les approuvés manuels).
		ids := make([]store.ID, 0, len(pending))
		for _, t := range pending {
			ids = append(ids, t.ID)
		}
		if err := client.UpdateManySignals(ids, map[string]any{"status": "QUEUED"}); err != nil {
			log.Printf("[Node 6: Phase A] ⚠️ Bascule QUEUED partielle : %v", err)
		}

		minDelay := intParam(resolver, "publisher", "minPublishDelay", 60)
		maxDelay := intParam(resolver, "publisher", "maxPublishDelay", 120)
		if maxDelay < minDelay {
			maxDelay = minDelay
		}

		platforms := []publisherPlatform{}
		for _, name := range registry.Names() {
			mode := "DIRECT"
			switch name {
			case "DISCORD":
				mode = strParam(resolver, "publisher", "discordPublishMode", "DIRECT")
			case "X":
				mode = strParam(resolver, "publisher", "xPublishMode", "SCHEDULED")
			case "BLUESKY":
				mode = strParam(resolver, "publisher", "blueskyPublishMode", "SCHEDULED")
			case "MASTODON":
				mode = strParam(resolver, "publisher", "mastodonPublishMode", "SCHEDULED")
			}
			platforms = append(platforms, publisherPlatform{Name: name, Mode: mode})
		}

		// Matrice format → plateforme (targetsByType). La clé est l'id du format
		// (ex: "FLASH", "ALERTE") — le studio les écrit ainsi. Si la matrice est
		// absente, toutes les plateformes sont autorisées pour tous les formats.
		allowedByType := map[string]map[string]bool{}
		settings, _ := resolver.Settings()
		if raw, ok := settings["targetsByType"].(map[string]any); ok {
			for fmtID, v := range raw {
				if pm, ok := v.(map[string]any); ok {
					tgt := map[string]bool{}
					for k, val := range pm {
						b, _ := val.(bool)
						tgt[k] = b
					}
					allowedByType[fmtID] = tgt
				}
			}
		}
		// Fallback si la matrice est absente ou vide : tout est autorisé.
		resolveAllowed := func(fmtID string) map[string]bool {
			if m, ok := allowedByType[fmtID]; ok && len(m) > 0 {
				return m
			}
			// fallback : tout autorisé
			return map[string]bool{"qoe": true, "discord": true, "x": true, "bluesky": true, "mastodon": true}
		}

		// Espacement des missions par plateforme.
		lastScheduled := map[string]time.Time{}
		now := time.Now()
		for _, p := range platforms {
			if p.Mode == "SCHEDULED" {
				lastPub, err := client.GetLastScheduledPublication(p.Name)
				if err != nil {
					log.Printf("[Node 6: Phase A] ⚠️ dernière publication %s : %v", p.Name, err)
					lastScheduled[p.Name] = now
					continue
				}
				if lastPub != nil && lastPub.ScheduledAt.After(now) {
					lastScheduled[p.Name] = lastPub.ScheduledAt
				} else {
					lastScheduled[p.Name] = now
				}
			} else {
				lastScheduled[p.Name] = now
			}
		}

		var missions []store.PublicationInput
		nightOffsetByPlatform := map[string]int{}
		socialMinScore := toFloat64(resolver.GetEffectiveParam("publisher", "socialMinScore", 0.0), 0.0)
		for _, topic := range pending {
			scheduledForTopic := 0
			// La matrice filtre les plateformes autorisées pour ce signal.
			for _, platform := range platforms {
				// Matrice : si le format n'autorise pas cette plateforme, on saute.
				if allowed, ok := resolveAllowed(topic.Taxonomy)[strings.ToLower(platform.Name)]; ok && !allowed {
					continue
				}
				if !shouldPublishOnPlatform(platform.Name, topic, socialMinScore) {
					log.Printf("[Node 6: Phase A] ⏭️ [%s] Topic %s réservé au site/Discord (score %.1f < socialMinScore %.0f)", platform.Name, topic.ID, topic.TriageScore, socialMinScore)
					continue
				}
				finalScheduledAt := now
				// Si c'est une mise à jour d'un article ou breaking direct, on publie immédiatement
				isInstant := topic.IsUpdate || strings.ToUpper(topic.Taxonomy) == "FLASH" || strings.ToUpper(topic.Taxonomy) == "ALERTE"
				if platform.Mode == "SCHEDULED" && !isInstant {
					// Espacement léger quand une plateforme est explicitement en mode SCHEDULED.
					// Les créneaux hebdomadaires (weeklySlots) vivent désormais dans leur
					// propre pipeline annexe (internal/weeklyannex).
					delayMinutes := minDelay + rand.Intn(maxDelay-minDelay+1) // min <= max garanti plus haut
					base := lastScheduled[platform.Name]
					finalScheduledAt = base.Add(time.Duration(delayMinutes) * time.Minute)
					lastScheduled[platform.Name] = finalScheduledAt
				}
				shifted := applyQuietHours(finalScheduledAt, settings, nightOffsetByPlatform[platform.Name])
				if !shifted.Equal(finalScheduledAt) {
					nightOffsetByPlatform[platform.Name]++
					finalScheduledAt = shifted
				}
				missions = append(missions, store.PublicationInput{
					TopicID:     topic.ID,
					Platform:    platform.Name,
					Status:      "PENDING",
					ScheduledAt: finalScheduledAt,
				})
				scheduledForTopic++
			}
			if scheduledForTopic == 0 {
				if err := client.UpdateSignal(topic.ID, map[string]any{"status": "PUBLISHED", "publishedAt": now}); err != nil {
					log.Printf("[Node 6: Phase A] ⚠️ Publication directe site topic %s : %v", topic.ID, err)
				} else {
					log.Printf("[Node 6: Phase A] 📰 Topic %s publié directement sur le site (/en-continu uniquement, aucune mission sociale requise)", topic.ID)
				}
			}
		}

		if len(missions) > 0 {
			if err := client.CreatePublications(missions); err != nil {
				log.Printf("[Node 6: Phase A] ⚠️ Création des missions : %v", err)
			} else {
				log.Printf("[Node 6: Phase A] ✅ %d missions de publication créées.", len(missions))
			}
		}
	}

	// ========================================================
	// PHASE B : EXÉCUTION DES MISSIONS PRÊTES À PARTIR
	// ========================================================
	log.Printf("[Node 6: Phase B] ⏰ Vérification des publications programmées prêtes...")

	if !boolParam(resolver, "publisher", "enableAutoPublish", true) {
		log.Printf("[Node 6: Phase B] ⏸️ Pilote automatique désactivé (enableAutoPublish=false). Diffusion ignorée.")
		return nil
	}

	due, err := client.GetDuePublications(10)
	if err != nil {
		return fmt.Errorf("due publications: %w", err)
	}
	if len(due) == 0 {
		log.Printf("[Node 6: Phase B] 📭 Aucune publication en attente pour l'instant.")
		return nil
	}
	log.Printf("[Node 6: Phase B] ⚡ %d publications prêtes à être expédiées.", len(due))

	for _, pub := range due {
		if err := dispatchPublication(client, resolver, registry, pub); err != nil {
			log.Printf("[Node 6: Phase B] ❌ Erreur lors de la diffusion de la publication %s : %v", pub.ID, err)
		}
		// Pause anti-rate-limit entre les envois.
		time.Sleep(2 * time.Second)
	}
	return nil
}

// applyQuietHours reporte toute publication prévue pendant la pause nocturne
// (défaut 00h00 → 08h00 heure de Paris) au matin à endHour:00, espacée de
// 5 minutes par mission reportée (nightOffsetIndex). En journée, t est inchangé.
func applyQuietHours(t time.Time, settings map[string]any, nightOffsetIndex int) time.Time {
	enabled := true
	startHour := 0
	endHour := 8
	tzName := "Europe/Paris"

	if settings != nil {
		if b, ok := settings["quietHoursEnabled"].(bool); ok {
			enabled = b
		}
		if v, ok := settings["quietHoursStart"]; ok {
			startHour = int(toFloat64(v, float64(startHour)))
		}
		if v, ok := settings["quietHoursEnd"]; ok {
			endHour = int(toFloat64(v, float64(endHour)))
		}
		if tz, ok := settings["schedulingTimezone"].(string); ok && strings.TrimSpace(tz) != "" {
			tzName = strings.TrimSpace(tz)
		}
	}
	if !enabled {
		return t
	}
	startHour = ((startHour % 24) + 24) % 24
	endHour = ((endHour % 24) + 24) % 24
	if startHour == endHour {
		return t
	}

	loc, err := time.LoadLocation(tzName)
	if err != nil {
		if fallback, err2 := time.LoadLocation("Europe/Paris"); err2 == nil {
			loc = fallback
		} else {
			loc = time.UTC
		}
	}

	local := t.In(loc)
	hour := local.Hour()
	var inQuiet bool
	var targetDay time.Time

	if startHour < endHour {
		// Plage classique dans la même journée (ex: 0h → 8h).
		if hour >= startHour && hour < endHour {
			inQuiet = true
			targetDay = local
		}
	} else {
		// Plage traversant minuit (ex: 23h → 7h).
		if hour >= startHour {
			inQuiet = true
			targetDay = local.AddDate(0, 0, 1)
		} else if hour < endHour {
			inQuiet = true
			targetDay = local
		}
	}
	if !inQuiet {
		return t
	}

	offsetMin := 0
	if nightOffsetIndex > 0 {
		offsetMin = nightOffsetIndex * 5
	}
	release := time.Date(targetDay.Year(), targetDay.Month(), targetDay.Day(), endHour, 0, 0, 0, loc)
	return release.Add(time.Duration(offsetMin) * time.Minute)
}

// buildRegistry instantiates the enabled channels from the config (section
// publisher, gérée par le Studio). This
// is the modular seam: every enabled platform becomes a Channel, and Phase A
// only schedules missions for registered platforms.
func buildRegistry(client *store.Client, resolver *config.Resolver) *publish.Registry {
	registry := publish.NewRegistry()

	httpClient := &http.Client{Timeout: 30 * time.Second}

	if boolParam(resolver, "publisher", "enableDiscord", true) {
		registry.Add(publish.NewDiscord(publish.DiscordConfig{
			WebhookURL: strParam(resolver, "publisher", "discordWebhookUrl", ""),
			ColorHex:   strParam(resolver, "publisher", "discordEmbedColor", "#DC2626"),
			Footer:     strParam(resolver, "publisher", "discordFooterText", "L'Assez • Investigation"),
			HTTP:       httpClient,
		}))
	}
	if boolParam(resolver, "publisher", "enableX", false) {
		registry.Add(publish.NewX(publish.XConfig{
			APIKey:           strParam(resolver, "publisher", "xApiKey", ""),
			APISecret:        strParam(resolver, "publisher", "xApiSecret", ""),
			AccessToken:      strParam(resolver, "publisher", "xAccessToken", ""),
			AccessSecret:     strParam(resolver, "publisher", "xAccessSecret", ""),
			MaxLength:        intParam(resolver, "publisher", "xMaxLength", 280),
			IncludeSourceURL: boolParam(resolver, "publisher", "includeSourceUrl", false),
			HTTP:             httpClient,
		}))
	}
	if boolParam(resolver, "publisher", "enableBluesky", false) {
		registry.Add(publish.NewBluesky(publish.BlueskyConfig{
			Identifier:       strParam(resolver, "publisher", "blueskyIdentifier", ""),
			AppPassword:      strParam(resolver, "publisher", "blueskyAppPassword", ""),
			MaxLength:        intParam(resolver, "publisher", "blueskyMaxLength", 300),
			IncludeSourceURL: boolParam(resolver, "publisher", "includeSourceUrl", false),
			HTTP:             httpClient,
		}))
	}
	if boolParam(resolver, "publisher", "enableMastodon", false) {
		registry.Add(publish.NewMastodon(publish.MastodonConfig{
			InstanceURL:      strParam(resolver, "publisher", "mastodonInstanceUrl", ""),
			AccessToken:      strParam(resolver, "publisher", "mastodonAccessToken", ""),
			MaxLength:        intParam(resolver, "publisher", "mastodonMaxLength", 500),
			IncludeSourceURL: boolParam(resolver, "publisher", "includeSourceUrl", false),
			HTTP:             httpClient,
		}))
	}
	// QOE — qoe.fi : canal de publication principal. La clé vient de
	// .secrets.yaml (qoeApiKey/qoePublicationId) via le resolver — le studio la
	// colle dans Système. Tant qu'aucune clé n'est présente : mode test (mock).
	if boolParam(resolver, "publisher", "enableQoe", true) {
		registry.Add(publish.NewQoe(publish.QoeConfig{Client: qoe.New(qoe.Config{
			BaseURL:       strParam(resolver, "publisher", "qoeBaseUrl", "https://api.qoe.fi/v1"),
			APIKey:        strParam(resolver, "publisher", "qoeApiKey", ""),
			PublicationID: strParam(resolver, "publisher", "qoePublicationId", ""),
		})}))
	}

	return registry
}

// dispatchPublication sends one due publication to its platform through the
// registry and updates the mission + signal statuses.
func dispatchPublication(client *store.Client, resolver *config.Resolver, registry *publish.Registry, pub store.Publication) error {
	markFailed := func() {
		_ = client.UpdatePublication(pub.ID, map[string]any{"status": "FAILED"})
	}

	topic := (*store.Signal)(nil)
	if t, ok := pub.Topic(); ok {
		topic = t
	} else if topicID, ok := pub.TopicID(); ok {
		t, err := client.GetSignal(topicID)
		if err != nil {
			markFailed()
			return fmt.Errorf("récupération du signal %s : %w", topicID, err)
		}
		topic = t
	}
	if topic == nil {
		log.Printf("[Node 6: Phase B] ❌ Topic introuvable pour la publication %s", pub.ID)
		markFailed()
		return nil
	}

	var draft struct {
		Headline  string `json:"headline"`
		Body      string `json:"body"`
		URL       string `json:"url"`
		PublicURL string `json:"publicUrl"`
		ImageURL  string `json:"image_url"`
	}
	if len(topic.FinalDraft) > 0 {
		if err := json.Unmarshal(topic.FinalDraft, &draft); err != nil {
			log.Printf("[Node 6: Phase B] ❌ Erreur parsing final_draft pour topic %s", topic.ID)
			markFailed()
			return nil
		}
	}

	channel, ok := registry.Get(pub.Platform)
	if !ok {
		log.Printf("[Node 6: Phase B] ⚠️ Plateforme %q non activée (ou inconnue).", pub.Platform)
		markFailed()
		return nil
	}

	imgURL := strings.TrimSpace(draft.ImageURL)
	if imgURL == "" {
		imgURL = strings.TrimSpace(topic.ImageURL)
	}
	msg := publish.Message{
		Headline: draft.Headline,
		Body:     draft.Body,
		Tags:     []string{},
		Geo:      topic.Geo,
		Taxonomy: topic.Taxonomy,
		ImageURL: imgURL,
		SignalID: string(topic.ID),
	}
	if len(topic.Tags) > 0 {
		_ = json.Unmarshal(topic.Tags, &msg.Tags)
	}
	var raw struct {
		Articles []struct {
			URL string `json:"url"`
		} `json:"articles"`
	}
	if len(topic.RawData) > 0 {
		_ = json.Unmarshal(topic.RawData, &raw)
	}
	if len(raw.Articles) > 0 {
		msg.URL = raw.Articles[0].URL
	}

	if err := channel.Publish(msg); err != nil {
		log.Printf("[Node 6: Phase B] ❌ %v", err)
		ReportError(ErrorEvent{
			Severity:  "error",
			Component: "publisher",
			Operation: strings.ToLower(pub.Platform) + "_failed",
			SignalID:  parseSignalID(string(topic.ID)),
			Message:   fmt.Sprintf("Échec publication %s", pub.Platform),
			Err:       err,
		})
		markFailed()
		return nil
	}

	now := time.Now()
	if err := client.UpdatePublication(pub.ID, map[string]any{"status": "PUBLISHED", "publishedAt": now}); err != nil {
		return err
	}
	log.Printf("[Node 6: Phase B] ✅ [%s] Message expédié pour le topic %s.", pub.Platform, topic.ID)

	if strings.EqualFold(pub.Platform, "QOE") {
		publicURL := strings.TrimSpace(draft.PublicURL)
		if publicURL == "" {
			publicURL = strings.TrimSpace(draft.URL)
		}
		if publicURL != "" {
			go func(u string) {
				defer func() { _ = recover() }()
				notifyCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer cancel()
				publish.NotifySearchEcosystem(notifyCtx, []string{u})
			}(publicURL)
		}
	}

	if topicID, ok := pub.TopicID(); ok {
		remaining, err := client.CountPendingPublications(topicID)
		if err != nil {
			log.Printf("[Node 6: Phase B] ⚠️ CountPending %s : %v", topicID, err)
			return nil
		}
		if remaining == 0 {
			if err := client.UpdateSignal(topicID, map[string]any{"status": "PUBLISHED", "publishedAt": now}); err != nil {
				log.Printf("[Node 6: Phase B] ⚠️ Update signal %s : %v", topicID, err)
			}
			// Prolonge le cooldown à 4h lors de la publication finale (post_count exact).
			if topic.ThreadID != nil && *topic.ThreadID > 0 {
				if err := client.MarkThreadPublished(*topic.ThreadID, now.Add(defaultCooldownDuration)); err != nil {
					log.Printf("[Node 6: Phase B] ⚠️ Cooldown dossier #%d : %v", *topic.ThreadID, err)
				}
			}
			// Mémoire éditoriale vectorisée : archive la publication (sans doublon)
			// avec son embedding pour le RAG et la détection de contradictions.
			if memEnabled(resolver) {
				memID, hasEmb, hErr := client.HasMemoryForSignal(topicID.Number())
				if hErr != nil {
					log.Printf("[Node 6: Phase B] ⚠️ Vérif mémoire éditoriale : %v", hErr)
				} else if memID == 0 || !hasEmb {
					var embBlob []byte
					embText := cleanForEmbedding(draft.Headline + "\n" + draft.Body)
					if keyPool := GeminiAPIKeyPool(resolver, "research"); len(keyPool) > 0 && embText != "" {
						embCtx, embCancel := context.WithTimeout(context.Background(), 12*time.Second)
						if vec, embErr := ComputeEmbeddingPool(embCtx, keyPool, embText); embErr == nil && len(vec) > 0 {
							embBlob = EncodeFloat32(vec)
						} else if embErr != nil {
							log.Printf("[Node 6: Phase B] ⚠️ Embedding mémoire : %v", embErr)
						}
						embCancel()
					}
					if memID == 0 {
						if err := client.AddMemoryWithEmbedding(store.MemoryEntry{
							SignalID:    topicID.Number(),
							Headline:    draft.Headline,
							Body:        draft.Body,
							Tags:        string(topic.Tags),
							Geo:         topic.Geo,
							Taxonomy:    topic.Taxonomy,
							PublishedAt: now.UTC().Format(time.RFC3339),
						}, embBlob, topic.ThreadID); err != nil {
							log.Printf("[Node 6: Phase B] ⚠️ Mémoire éditoriale : %v", err)
						}
					} else if len(embBlob) > 0 {
						if err := client.UpdateMemoryEmbedding(memID, embBlob); err != nil {
							log.Printf("[Node 6: Phase B] ⚠️ Mise à jour embedding mémoire : %v", err)
						}
					}
				}
			}
		}
	}
	return nil
}

func isSocialPlatform(platformName string) bool {
	switch strings.ToUpper(strings.TrimSpace(platformName)) {
	case "BLUESKY", "MASTODON", "X":
		return true
	default:
		return false
	}
}

// shouldPublishOnPlatform applique le filtre deux vitesses (Option A) :
// Discord / QOE reçoivent tout ce qui passe le tri global, tandis que
// Bluesky / Mastodon / X exigent topic.TriageScore >= socialMinScore
// (sauf ALERTE, mise à jour enfant explicite liée à un signal parent,
// ou signal manuel à score 0).
func shouldPublishOnPlatform(platformName string, topic store.Signal, socialMinScore float64) bool {
	if !isSocialPlatform(platformName) || socialMinScore <= 0 {
		return true
	}
	if strings.EqualFold(strings.TrimSpace(topic.Taxonomy), "ALERTE") || (topic.IsUpdate && topic.ParentSignalID != nil && *topic.ParentSignalID > 0) {
		return true
	}
	if topic.TriageScore <= 0 {
		return true
	}
	return topic.TriageScore >= socialMinScore
}

func boolParam(resolver *config.Resolver, nodeType, key string, def bool) bool {
	v := resolver.GetEffectiveParam(nodeType, key, def)
	if b, ok := v.(bool); ok {
		return b
	}
	if s, ok := v.(string); ok {
		if parsed, err := strconv.ParseBool(s); err == nil {
			return parsed
		}
	}
	return def
}

func intParam(resolver *config.Resolver, nodeType, key string, def int) int {
	v := resolver.GetEffectiveParam(nodeType, key, float64(def))
	if f, ok := v.(float64); ok {
		return int(f)
	}
	if s, ok := v.(string); ok {
		if parsed, err := strconv.Atoi(s); err == nil {
			return parsed
		}
	}
	return def
}

func strParam(resolver *config.Resolver, nodeType, key, def string) string {
	v := resolver.GetEffectiveParam(nodeType, key, def)
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return def
}
