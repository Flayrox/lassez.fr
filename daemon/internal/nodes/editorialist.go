package nodes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/publish"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

type draftResult struct {
	AngleEditorial     string   `json:"angle_editorial"`
	Taxonomie          string   `json:"taxonomie"`
	Geo                string   `json:"geo"`
	Tags               []string `json:"tags"`
	Headline           string   `json:"headline"`
	Body               string   `json:"body"`
	ImageSearchQueries []string `json:"image_search_queries"`
	ImageKeyword       string   `json:"imageKeyword"`
	NeedsHumanReview   bool     `json:"needs_human_review"`
	ReviewReason       string   `json:"review_reason"`
	NeedsVideoFromDesk bool     `json:"needs_video_from_desk"`
	VideoRequest       string   `json:"video_request"`
	Metadata           struct {
		AccentColor string `json:"accent_color"`
	} `json:"metadata"`
}

// RunEditorialist is Node 4 of the pipeline: it writes the investigation
// draft (Hydrogen -> Helium -> 3.8 Flash) for RESEARCHED signals and moves them to DRAFTED.
func RunEditorialist(client *store.Client, resolver *config.Resolver) error {
	log.Printf("\n[Node 4: Editorialist] ✍️ Lancement de la rédaction IA (Modèle Pro)...")

	topics, err := client.GetSignalsByStatus("RESEARCHED")
	if err != nil {
		return err
	}
	if limit := maxItemsPerCycle(resolver, "editor", 10); len(topics) > limit {
		topics = topics[:limit]
	}
	if len(topics) == 0 {
		log.Printf("[Node 4] ℹ️ Aucun sujet (statut: RESEARCHED) à rédiger.")
		return nil
	}
	log.Printf("[Node 4] 📝 %d sujets à rédiger (limite de cycle).", len(topics))

	keyPool := GeminiAPIKeyPool(resolver, "editor")
	if len(keyPool) == 0 {
		log.Printf("[Node 4] ⚠️ Clé Gemini absente (GEMINI_API_KEY_1 / geminiApiKey). Étape ignorée.")
		return nil
	}

	sort.SliceStable(topics, func(i, j int) bool {
		return topics[i].TriageScore > topics[j].TriageScore
	})
	// Déduplique les signaux concurrents d'un même dossier : garde uniquement le meilleur score.
	seenThreads := map[int64]store.ID{}
	dedupedTopics := make([]store.Signal, 0, len(topics))
	for _, tp := range topics {
		if tp.ThreadID != nil && *tp.ThreadID > 0 {
			if keeper, exists := seenThreads[*tp.ThreadID]; exists {
				log.Printf("[Node 4] ⏭️ Doublon dossier #%d (%s) archivé au profit de %s.", *tp.ThreadID, tp.ID, keeper)
				_ = client.UpdateSignal(tp.ID, map[string]any{"status": "ARCHIVED"})
				continue
			}
			seenThreads[*tp.ThreadID] = tp.ID
		}
		dedupedTopics = append(dedupedTopics, tp)
	}
	topics = dedupedTopics
	log.Printf("[Node 4] 🔑 Pool actif : %d clé(s) · capacité rédaction %d articles/jour (Hydrogen → Helium → 3.8 Flash).", len(keyPool), dailyEditorialCapacity(keyPool))

	modelName := "gemini-4-hydrogen"
	if v := resolver.GetEffectiveParam("editor", "aiModelPro", modelName); v != nil {
		if s, ok := v.(string); ok && s != "" {
			modelName = s
		}
	}
	concurrency := 1
	if v := resolver.GetEffectiveParam("editor", "maxConcurrentTasks", float64(1)); v != nil {
		concurrency = int(toFloat64(v, 1))
	}
	if concurrency < 1 {
		concurrency = 1
	}

	searchWeb := boolParam(resolver, "editor", "webSearchEnabled", true)
	promptBase := loadEditorialPromptBase(resolver, searchWeb)
	if !searchWeb {
		log.Printf("[Node 4] 🔍 Recherche web désactivée : l'IA rédige sans vérification en ligne.")
	}

	templates, err := client.GetTaxonomyTemplates(true)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Templates taxonomie indisponibles: %v", err)
		templates = nil
	}

	thinkingBudget := editorThinking
	if v := resolver.GetEffectiveParam("editor", "thinkingBudget", float64(editorThinking)); v != nil {
		if n := int32(toFloat64(v, float64(editorThinking))); n > 0 {
			thinkingBudget = n
		}
	}
	thinkingLevel := ""
	if v, ok := resolver.GetEffectiveParam("editor", "thinkingLevel", "").(string); ok {
		thinkingLevel = strings.TrimSpace(v)
	}

	var memVectors []store.MemoryVectorEntry
	if memEnabled(resolver) {
		memVectors, err = client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
		if err != nil {
			log.Printf("[Node 4] ⚠️ Mémoire vectorielle illisible : %v", err)
		}
	}
	corrections, err := client.ListEditorialCorrections(100)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Cahier de corrections illisible : %v", err)
	}
	posExamples, err := client.ListPositiveExamples("", 100)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Posts modèles illisibles : %v", err)
	}
	hotNotes, err := client.ListActiveHotContext(6)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Notes d'actu chaude illisibles : %v", err)
	}
	recentImageURLs := map[string]bool{}
	if urls, rErr := client.GetRecentImageURLs(15); rErr == nil {
		for _, u := range urls {
			recentImageURLs[u] = true
		}
	}

	var (
		wg  sync.WaitGroup
		sem = make(chan struct{}, concurrency)
	)

	for _, topic := range topics {
		wg.Add(1)
		sem <- struct{}{}
		go func(topic store.Signal) {
			defer wg.Done()
			defer func() { <-sem }()

			raw := struct {
				ClusterTitle  string            `json:"clusterTitle"`
				Articles      []IngestedArticle `json:"articles"`
				RequireReview bool              `json:"require_review"`
			}{}
			_ = json.Unmarshal(topic.RawData, &raw)

			taxonomy := topic.Taxonomy
			if taxonomy == "" {
				taxonomy = "INFO"
			}
			template := findTaxonomyTemplate(templates, taxonomy)
			systemPrompt := buildEditorialSystemPrompt(promptBase, template)

			geo := topic.Geo
			if geo == "" {
				geo = "Global"
			}

			bundle := hydrateEditorialContext(context.Background(), client, resolver, keyPool, editorialContextInput{
				topic:       topic,
				cluster:     raw.ClusterTitle,
				articles:    raw.Articles,
				taxonomy:    taxonomy,
				memVectors:  memVectors,
				corrections: corrections,
				posExamples: posExamples,
				hotNotes:    hotNotes,
			})
			if len(bundle.appliedCorrections) > 0 {
				ids := make([]string, 0, len(bundle.appliedCorrections))
				for _, ec := range bundle.appliedCorrections {
					ids = append(ids, fmt.Sprintf("#%d", ec.ID))
				}
				log.Printf("[Node 4] 📝 Corrections passées appliquées à %s : %s", topic.ID, strings.Join(ids, ", "))
			}
			raw.Articles = bundle.articles
			if strings.TrimSpace(bundle.material+bundle.webBlock) == "" {
				log.Printf("[Node 4] ⏭️ Matière vide pour %s — rejet propre sans broder.", topic.ID)
				if err := client.UpdateSignal(topic.ID, map[string]any{"status": "REJECTED"}); err != nil {
					log.Printf("[Node 4] ❌ Rejet %s: %v", topic.ID, err)
				}
				return
			}

			parentContext := ""
			if topic.IsUpdate && topic.ParentSignalID != nil {
				if parent, pErr := client.GetSignal(store.ID(strconv.FormatInt(*topic.ParentSignalID, 10))); pErr == nil && parent != nil {
					var parentDraft struct {
						Headline string `json:"headline"`
						Body     string `json:"body"`
					}
					_ = json.Unmarshal(parent.FinalDraft, &parentDraft)
					parentContext = fmt.Sprintf("\n\n🚨 ATTENTION — C'EST UNE MISE À JOUR D'UNE DÉPÊCHE DÉJÀ PUBLIÉE :\nTitre original : %s\nTexte original : %s\nConsigne de mise à jour : Rédige une MISE À JOUR percutante sous la forme d'un flash/update. Mets en valeur ce qui a changé ou les nouveaux éléments révélés, en commençant impérativement le titre ou le texte par [MISE À JOUR].", parentDraft.Headline, parentDraft.Body)
				}
			}

			userPrompt := buildEditorialUserPrompt(orTitle(raw.ClusterTitle), taxonomy, geo, parentContext, bundle.factualContext, bundle.deskNotesBlock, template)
			prefModel := modelName
			if m := modelForFormat(resolver, taxonomy); m != "" {
				prefModel = m
			}

			draft, ok := generateAndGuardDraft(context.Background(), keyPool, resolver, string(topic.ID), topic.TriageScore, taxonomy, prefModel, systemPrompt, userPrompt, thinkingBudget, thinkingLevel, searchWeb)
			if !ok {
				return
			}

			draft.Headline = stripTrailingSelonOutlet(sanitizeAITics(draft.Headline))
			draft.Body = normalizeDraftLayout(taxonomy, ensureFormatPrefix(taxonomy, geo, sanitizeAITics(draft.Body)))
			if strings.TrimSpace(draft.Headline) == "" || strings.TrimSpace(draft.Body) == "" {
				log.Printf("[Node 4] ❌ Brouillon vide (headline ou body manquant) pour %s.", topic.ID)
				return
			}

			selectedImageURL, imageCandidates := selectEditorialVisual(client, resolver, keyPool, raw.ClusterTitle, raw.Articles, draft.Headline, draft.Body, draft.ImageSearchQueries, corrections, recentImageURLs)
			if selectedImageURL != "" {
				log.Printf("[Node 4] 🖼️ Visuel choisi pour %s (%d candidate(s)) : %s", topic.ID, len(imageCandidates), selectedImageURL)
			}

			persistEditorialDraft(client, topic, taxonomy, draft, selectedImageURL, imageCandidates, raw.RequireReview)
		}(topic)
	}
	wg.Wait()

	log.Printf("[Node 4: Editorialist] Rédaction terminée.")
	return nil
}

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	low := strings.ToLower(err.Error())
	return strings.Contains(low, "deadline exceeded") || strings.Contains(low, "timeout")
}

func generateAndGuardDraft(ctx context.Context, keyPool []NamedAPIKey, resolver *config.Resolver, logID string, score float64, taxonomy, prefModel, systemPrompt, userPrompt string, thinkingBudget int32, thinkingLevel string, searchWeb bool) (draftResult, bool) {
	var text string
	var err error
	maxAttempts := len(keyPool)*len(editorialPoolOrder) + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	for attempt := 0; attempt < maxAttempts; attempt++ {
		slot, ok := globalQuota.reserveEditorialSlot(keyPool, prefModel)
		if !ok {
			log.Printf("[Node 4] ⏸️ Quotas épuisés ou en cooldown sur les %d clé(s) (%d articles/jour). « %s » reporté.", len(keyPool), dailyEditorialCapacity(keyPool), logID)
			return draftResult{}, false
		}

		callCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
		globalQuota.limiterForKey(slot.Key.Index, slot.Model).Wait()
		log.Printf("[Node 4] 🎯 « %s » (score %.0f) → clé #%d · %s", logID, score, slot.Key.Index, slot.Model)
		text, err = callGemini(callCtx, geminiParams{
			apiKey:            slot.Key.Key,
			model:             slot.Model,
			system:            systemPrompt,
			user:              userPrompt,
			temperature:       editorTemp,
			topP:              editorTopP,
			maxTokens:         editorTokens,
			thinkingBudget:    thinkingBudget,
			thinkingLevel:     thinkingLevel,
			search:            searchWeb,
			noInlineFallbacks: true,
			responseSchemaRaw: orderedSchemaEditorialistJSON(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err != nil && searchWeb && (isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) || isTimeoutError(err)) {
			log.Printf("[Node 4] ⚠️ Clé #%d · %s grounding 429/timeout — repli immédiat sans Google Search.", slot.Key.Index, slot.Model)
			globalQuota.limiterForKey(slot.Key.Index, slot.Model).Wait()
			retryCtx, retryCancel := context.WithTimeout(ctx, 90*time.Second)
			text, err = callGemini(retryCtx, geminiParams{
				apiKey:            slot.Key.Key,
				model:             slot.Model,
				system:            stripGoogleSearch(systemPrompt),
				user:              userPrompt,
				temperature:       editorTemp,
				topP:              editorTopP,
				maxTokens:         editorTokens,
				thinkingBudget:    thinkingBudget,
				thinkingLevel:     thinkingLevel,
				search:            false,
				noInlineFallbacks: true,
				responseSchemaRaw: orderedSchemaEditorialistJSON(),
				vertex:            VertexAIConfig(resolver),
			})
			retryCancel()
		}
		if err == nil && strings.TrimSpace(text) != "" {
			break
		}
		if err == nil {
			err = fmt.Errorf("réponse vide du modèle %s", slot.Model)
		}
		if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
			globalQuota.recordSlotFailure(slot.Key.Index, slot.Model, err)
			if isDailyQuotaError(err) {
				log.Printf("[Node 4] ↪️ Clé #%d · %s quota RPD épuisé (%v) — bascule sur le slot suivant.", slot.Key.Index, slot.Model, err)
			} else {
				log.Printf("[Node 4] ↪️ Clé #%d · %s erreur transitoire RPM/503 (%v) — cooldown 65s (RPD préservé), bascule sur le slot suivant.", slot.Key.Index, slot.Model, err)
			}
			continue
		}
		globalQuota.releaseKey(slot.Key.Index, slot.Model)
		lowErr := strings.ToLower(err.Error())
		if strings.Contains(lowErr, "deadline exceeded") || strings.Contains(lowErr, "timeout") {
			globalQuota.markCooldownKey(slot.Key.Index, slot.Model, transientSlotCooldown)
		}
		log.Printf("[Node 4] ↪️ Erreur rédaction %s (clé #%d · %s): %v — rotation slot suivant (RPD libéré).", logID, slot.Key.Index, slot.Model, err)
		ReportError(ErrorEvent{
			Severity:  "warn",
			Component: "editorialist",
			Operation: "slot_error",
			SignalID:  parseSignalID(logID),
			Model:     slot.Model,
			KeyIndex:  slot.Key.Index,
			Err:       err,
		})
	}
	if err != nil {
		log.Printf("[Node 4] ❌ Tous les slots ont échoué pour %s: %v", logID, err)
		ReportError(ErrorEvent{
			Severity:  "error",
			Component: "editorialist",
			Operation: "all_slots_failed",
			SignalID:  parseSignalID(logID),
			Model:     prefModel,
			Err:       err,
		})
		return draftResult{}, false
	}

	var draft draftResult
	if err := json.Unmarshal([]byte(stripMarkdownFences(text)), &draft); err != nil {
		log.Printf("[Node 4] ❌ JSON invalide pour %s: %v", logID, err)
		ReportError(ErrorEvent{
			Severity:  "error",
			Component: "editorialist",
			Operation: "invalid_json",
			SignalID:  parseSignalID(logID),
			Model:     prefModel,
			Err:       err,
			Detail:    map[string]any{"preview": truncateRunes(text, 300)},
		})
		return draftResult{}, false
	}
	draft = maybeRewriteDraft(ctx, "Node 4", keyPool, resolver, logID, taxonomy, prefModel, systemPrompt, userPrompt, thinkingBudget, thinkingLevel, draft)
	if strings.TrimSpace(draft.AngleEditorial) != "" {
		log.Printf("[Node 4] 💡 Angle %s (%d car.) : %s", logID, len([]rune(strings.TrimSpace(draft.Body))), truncateRunes(strings.TrimSpace(draft.AngleEditorial), 200))
	}
	return draft, true
}

func maybeRewriteDraft(ctx context.Context, tag string, keyPool []NamedAPIKey, resolver *config.Resolver, logID, taxonomy, prefModel, systemPrompt, userPrompt string, thinkingBudget int32, thinkingLevel string, draft draftResult) draftResult {
	agencyReason := violatesAgencyVoice(draft.Body)
	lenReason := violatesLengthBudget(taxonomy, draft.Body)
	jargonReason := violatesJournalese(draft.Body)
	if agencyReason == "" && lenReason == "" && jargonReason == "" {
		return draft
	}
	reasons := make([]string, 0, 3)
	if agencyReason != "" {
		reasons = append(reasons, agencyReason)
	}
	if lenReason != "" {
		reasons = append(reasons, lenReason)
	}
	if jargonReason != "" {
		reasons = append(reasons, jargonReason)
	}
	const maxRewriteTries = 3
	log.Printf("[%s] ⚠️ Garde-fou déclenché sur %s (%s) — réécriture multi-clés (max %d essais).", tag, logID, strings.Join(reasons, " ; "), maxRewriteTries)
	retryPrompt := buildRewritePrompt(userPrompt, agencyReason, lenReason, jargonReason)
	sigID := parseSignalID(logID)
	rewritten := false
	for rTry := 0; rTry < maxRewriteTries; rTry++ {
		fixSlot, ok := globalQuota.reserveEditorialSlot(keyPool, prefModel)
		if !ok {
			log.Printf("[%s] ⚠️ Aucun slot libre pour réécrire %s (essai %d/%d).", tag, logID, rTry+1, maxRewriteTries)
			ReportError(ErrorEvent{
				Severity:  "warn",
				Component: "rewrite",
				Operation: "no_slot",
				SignalID:  sigID,
				Model:     prefModel,
				Message:   fmt.Sprintf("Aucun slot libre à l'essai %d/%d", rTry+1, maxRewriteTries),
			})
			break
		}
		globalQuota.limiterForKey(fixSlot.Key.Index, fixSlot.Model).Wait()
		fixCtx, fixCancel := context.WithTimeout(ctx, 90*time.Second)
		fixText, fixErr := callGemini(fixCtx, geminiParams{
			apiKey:            fixSlot.Key.Key,
			model:             fixSlot.Model,
			system:            stripGoogleSearch(systemPrompt),
			user:              retryPrompt,
			temperature:       editorTemp,
			topP:              editorTopP,
			maxTokens:         editorTokens,
			thinkingBudget:    thinkingBudget,
			thinkingLevel:     thinkingLevel,
			search:            false,
			noInlineFallbacks: true,
			responseSchemaRaw: orderedSchemaEditorialistJSON(),
			vertex:            VertexAIConfig(resolver),
		})
		fixCancel()
		if fixErr != nil || strings.TrimSpace(fixText) == "" {
			if fixErr == nil {
				fixErr = fmt.Errorf("réponse vide de %s", fixSlot.Model)
			}
			lowErr := strings.ToLower(fixErr.Error())
			isTimeout := strings.Contains(lowErr, "deadline exceeded") || strings.Contains(lowErr, "timeout")
			if isDailyQuotaError(fixErr) || isTransientQuotaOrUnavailableError(fixErr) {
				globalQuota.recordSlotFailure(fixSlot.Key.Index, fixSlot.Model, fixErr)
			} else if isTimeout {
				globalQuota.releaseKey(fixSlot.Key.Index, fixSlot.Model)
				globalQuota.markCooldownKey(fixSlot.Key.Index, fixSlot.Model, transientSlotCooldown)
			} else {
				globalQuota.releaseKey(fixSlot.Key.Index, fixSlot.Model)
			}
			log.Printf("[%s] ⚠️ Réécriture %s essai %d/%d échouée (%s · clé #%d) : %v — rotation slot.", tag, logID, rTry+1, maxRewriteTries, fixSlot.Model, fixSlot.Key.Index, fixErr)
			ReportError(ErrorEvent{
				Severity:  "warn",
				Component: "rewrite",
				Operation: "call_failed",
				SignalID:  sigID,
				Model:     fixSlot.Model,
				KeyIndex:  fixSlot.Key.Index,
				Message:   fmt.Sprintf("Essai %d/%d échoué", rTry+1, maxRewriteTries),
				Err:       fixErr,
				Detail:    map[string]any{"try": rTry + 1, "timeout": isTimeout},
			})
			continue
		}
		var fixed draftResult
		if uErr := json.Unmarshal([]byte(stripMarkdownFences(fixText)), &fixed); uErr != nil {
			log.Printf("[%s] ⚠️ Réécriture %s essai %d/%d JSON invalide : %v", tag, logID, rTry+1, maxRewriteTries, uErr)
			ReportError(ErrorEvent{
				Severity:  "warn",
				Component: "rewrite",
				Operation: "invalid_json",
				SignalID:  sigID,
				Model:     fixSlot.Model,
				KeyIndex:  fixSlot.Key.Index,
				Err:       uErr,
				Detail:    map[string]any{"try": rTry + 1, "preview": truncateRunes(fixText, 240)},
			})
			continue
		}
		if shouldAcceptRewrite(draft, fixed, agencyReason, lenReason, jargonReason) {
			draft = fixed
			rewritten = true
			log.Printf("[%s] ✅ Réécriture %s retenue via %s (clé #%d · %d car., agence=%q, jargon=%q).", tag, logID, fixSlot.Model, fixSlot.Key.Index, len([]rune(strings.TrimSpace(draft.Body))), violatesAgencyVoice(draft.Body), violatesJournalese(draft.Body))
			break
		}
		origLen := len([]rune(strings.TrimSpace(draft.Body)))
		fixedLen := len([]rune(strings.TrimSpace(fixed.Body)))
		fixedAgency := violatesAgencyVoice(fixed.Body)
		fixedJargon := violatesJournalese(fixed.Body)
		log.Printf("[%s] ⚠️ Réécriture %s essai %d/%d écartée (%d car. -> %d car., agence=%q, jargon=%q).", tag, logID, rTry+1, maxRewriteTries, origLen, fixedLen, fixedAgency, fixedJargon)
		ReportError(ErrorEvent{
			Severity:  "warn",
			Component: "rewrite",
			Operation: "discarded",
			SignalID:  sigID,
			Model:     fixSlot.Model,
			KeyIndex:  fixSlot.Key.Index,
			Message:   fmt.Sprintf("Réécriture %d/%d écartée", rTry+1, maxRewriteTries),
			Detail: map[string]any{
				"orig_len":      origLen,
				"fixed_len":     fixedLen,
				"orig_agency":   agencyReason,
				"orig_jargon":   jargonReason,
				"fixed_agency":  fixedAgency,
				"fixed_jargon":  fixedJargon,
			},
		})
	}
	if !rewritten {
		log.Printf("[%s] ⚠️ Réécriture %s non retenue après rotation.", tag, logID)
		ReportError(ErrorEvent{
			Severity:  "error",
			Component: "rewrite",
			Operation: "exhausted",
			SignalID:  sigID,
			Model:     prefModel,
			Message:   "Réécriture non retenue après rotation — envoi REVIEW probable",
			Detail:    map[string]any{"reasons": reasons},
		})
	}
	return draft
}

func selectEditorialVisual(client *store.Client, resolver *config.Resolver, keyPool []NamedAPIKey, clusterTitle string, articles []IngestedArticle, headline, body string, queries []string, corrections []store.EditorialCorrection, recentImageURLs map[string]bool) (string, []string) {
	articleURL := ""
	if len(articles) > 0 {
		articleURL = strings.TrimSpace(articles[0].URL)
	}
	var radarMediaURLs []string
	var visualPositives []string
	if mediaItems, mErr := client.ListPersonaMemory(30); mErr == nil {
		sigText := strings.ToLower(headline + " " + clusterTitle)
		for _, pm := range mediaItems {
			if pm.Source == "discord_bot" && pm.Kind == "positive" && len(visualPositives) < 3 {
				visualPositives = append(visualPositives, truncateRunes(pm.Content, 160))
				continue
			}
			auth := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(pm.Author), "@"))
			if auth != "alertesinfos" && auth != "impactmediafr" && auth != "impact" {
				continue
			}
			if strings.TrimSpace(pm.MediaURLs) == "" || pm.MediaURLs == "[]" {
				continue
			}
			if TokenSimilarity(sigText, strings.ToLower(pm.Content)) < 0.35 {
				continue
			}
			var urls []string
			if json.Unmarshal([]byte(pm.MediaURLs), &urls) == nil {
				radarMediaURLs = append(radarMediaURLs, urls...)
			}
		}
	}
	var visualNegatives []string
	for _, ec := range corrections {
		if strings.Contains(strings.ToLower(ec.Reason), "image") && len(visualNegatives) < 3 {
			visualNegatives = append(visualNegatives, truncateRunes(ec.BeforeHeadline+" : "+ec.Reason, 160))
		}
	}
	visualMemoryBlock := ""
	if len(visualPositives) > 0 || len(visualNegatives) > 0 {
		var vb strings.Builder
		vb.WriteString("Retours récents de la rédaction sur les visuels :")
		for _, p := range visualPositives {
			vb.WriteString("\n- Validé : " + p)
		}
		for _, n := range visualNegatives {
			vb.WriteString("\n- Rejeté : " + n)
		}
		visualMemoryBlock = vb.String()
	}
	bankItems, _ := client.SearchMediaBank(headline+" "+clusterTitle, 3)
	selCtx, selCancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer selCancel()
	if sel := SelectBestMedia(selCtx, keyPool, headline, body, queries, articleURL, radarMediaURLs, bankItems, recentImageURLs, visualMemoryBlock, resolver); sel != nil {
		return sel.URL, sel.Candidates
	}
	return "", nil
}

func persistEditorialDraft(client *store.Client, topic store.Signal, taxonomy string, draft draftResult, selectedImageURL string, imageCandidates []string, requireReview bool) {
	reviewReason := strings.TrimSpace(draft.ReviewReason)
	stillAgency := violatesAgencyVoice(draft.Body)
	bodyRunes := len([]rune(strings.TrimSpace(draft.Body)))
	hardTooLong := (strings.EqualFold(taxonomy, "FLASH") && bodyRunes > 820) || (strings.EqualFold(taxonomy, "ALERTE") && bodyRunes > 1050)
	if stillAgency != "" || hardTooLong {
		draft.NeedsHumanReview = true
		guardMsg := "Garde-fou auto : tournure d'agence ou longueur excessive persistante après réécriture — validation humaine requise."
		if stillAgency != "" && hardTooLong {
			guardMsg = fmt.Sprintf("Garde-fou auto : %s + trop long (%d car.) après réécriture.", stillAgency, bodyRunes)
		} else if stillAgency != "" {
			guardMsg = fmt.Sprintf("Garde-fou auto : %s après réécriture.", stillAgency)
		} else {
			guardMsg = fmt.Sprintf("Garde-fou auto : %s trop long (%d car.) après réécriture.", taxonomy, bodyRunes)
		}
		if reviewReason != "" {
			reviewReason += "\n" + guardMsg
		} else {
			reviewReason = guardMsg
		}
		log.Printf("[Node 4] 🛡️ %s dirigé vers REVIEW (#desk-contexte) : %s", topic.ID, guardMsg)
	}
	needsVideo := draft.NeedsVideoFromDesk && !isVideoMediaURL(selectedImageURL)
	needsReview := requireReview || draft.NeedsHumanReview || needsVideo
	if needsVideo {
		vr := strings.TrimSpace(draft.VideoRequest)
		if vr == "" {
			vr = "Tu as une vidéo de terrain pour illustrer ce post ?"
		}
		videoNote := "🎬 " + vr + " (Réponds ici avec la vidéo ou un lien X, ou clique sur « Pas de vidéo (photo) ».)"
		if reviewReason != "" {
			reviewReason += "\n" + videoNote
		} else {
			reviewReason = videoNote
		}
	}
	if needsReview && reviewReason == "" && requireReview {
		reviewReason = "Lien transmis via #desk-contexte : validation humaine avant publication."
	}
	finalDraft, _ := json.Marshal(map[string]any{
		"taxonomie": draft.Taxonomie, "geo": draft.Geo,
		"headline": draft.Headline, "body": draft.Body,
		"tags":                  draft.Tags,
		"image_search_queries":  draft.ImageSearchQueries,
		"image_url":             selectedImageURL,
		"image_candidates":      imageCandidates,
		"needs_human_review":    needsReview,
		"review_reason":         reviewReason,
		"needs_video_from_desk": needsVideo,
		"metadata":              draft.Metadata,
	})
	tagsJSON, _ := json.Marshal(draft.Tags)
	if len(tagsJSON) == 0 {
		tagsJSON = []byte("[]")
	}
	imageKeyword := selectedImageURL
	if imageKeyword == "" {
		imageKeyword = draft.ImageKeyword
	}
	if imageKeyword == "" && len(draft.ImageSearchQueries) > 0 {
		imageKeyword = draft.ImageSearchQueries[0]
	}
	if imageKeyword == "" {
		imageKeyword = topic.ImageURL
	}
	if imageKeyword == "" {
		imageKeyword = "investigation"
	}

	targetStatus := "DRAFTED"
	if needsReview {
		targetStatus = "REVIEW"
	}
	if err := client.UpdateSignal(topic.ID, map[string]any{
		"status":      targetStatus,
		"final_draft": string(finalDraft),
		"tags":        string(tagsJSON),
		"image_url":   imageKeyword,
	}); err != nil {
		log.Printf("[Node 4] ❌ Update %s: %v", topic.ID, err)
		return
	}
	if needsReview {
		if botTok, deskID := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN")), strings.TrimSpace(os.Getenv("DISCORD_DESK_CHANNEL_ID")); botTok != "" && deskID != "" {
			if rErr := publish.SendDiscordDeskReview(botTok, deskID, string(topic.ID), draft.Headline, draft.Body, selectedImageURL, reviewReason, needsVideo); rErr != nil {
				log.Printf("[Node 4] ⚠️ Envoi review #desk-contexte %s : %v", topic.ID, rErr)
			}
		}
		log.Printf("[Node 4] 🧐 Article #%s envoyé en REVIEW dans #desk-contexte : %s", topic.ID, draft.Headline)
		return
	}
	if topic.ThreadID != nil && *topic.ThreadID > 0 {
		if err := client.MarkThreadPublished(*topic.ThreadID, time.Now().Add(draftCooldownDuration)); err != nil {
			log.Printf("[Node 4] ⚠️ Cooldown dossier #%d : %v", *topic.ThreadID, err)
		}
		if th, tErr := client.GetStoryThread(*topic.ThreadID); tErr == nil && th != nil && th.EventClusterID != nil && *th.EventClusterID > 0 {
			_ = client.MarkEventClusterDrafted(*th.EventClusterID)
		}
	}
	log.Printf("[Node 4] ✅ Article rédigé : %s", draft.Headline)
}
