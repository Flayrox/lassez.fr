package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// PreviewResult contient la sortie complète en lecture seule (aucune écriture DB ni Discord).
type PreviewResult struct {
	ArticleTitle string
	SourceURL    string
	Taxonomy     string
	Brief        *FactualBrief
	Headline     string
	Body         string
	ModelUsed    string
	Error        string
}

// PreviewArticleDraft exécute la chaîne éditoriale simplifiée (plein texte Bing News +
// rédaction directe gemini-helium + hygiène déterministe) sur un article réel sans
// jamais modifier SQLite ni publier sur Discord.
func PreviewArticleDraft(ctx context.Context, resolver *config.Resolver, article IngestedArticle, taxonomy string) PreviewResult {
	res := PreviewResult{
		ArticleTitle: article.Title,
		SourceURL:    article.URL,
		Taxonomy:     taxonomy,
	}
	keyPool := GeminiAPIKeyPool(resolver, "editor")
	if len(keyPool) == 0 {
		res.Error = "aucune clé Gemini chargée"
		return res
	}
	if taxonomy == "" {
		taxonomy = "ALERTE"
		res.Taxonomy = taxonomy
	}

	material := buildSourceMaterial([]IngestedArticle{article})

	rCtx, rCancel := context.WithTimeout(ctx, 25*time.Second)
	webBlock := EnrichWithWebResearch(rCtx, keyPool, article.Title, material, resolver)
	rCancel()

	factualContext := material + webBlock
	if strings.TrimSpace(factualContext) == "" {
		res.Error = "REJETÉ (matière vide)"
		return res
	}

	baseIdentity := strParamFallback(resolver, "baseIdentityPrompt", fallbackBaseIdentity)
	researchMission := strParamFallback(resolver, "researchMissionPrompt", fallbackResearchMission)
	vocabularyRules := strParamFallback(resolver, "vocabularyRulesPrompt", fallbackVocabularyRules)
	sys := baseIdentity + "\n" + researchMission + "\n" + vocabularyRules
	user := buildEditorialUserPrompt(article.Title, taxonomy, "", "", factualContext, "", nil)

	thinkingBudget := int32(2048)
	if resolver != nil {
		if v := resolver.GetEffectiveParam("editor", "thinkingBudget", float64(2048)); v != nil {
			if n := int32(toFloat64(v, 2048)); n > 0 {
				thinkingBudget = n
			}
		}
	}
	thinkingLevel := "low"
	if resolver != nil {
		if v, ok := resolver.GetEffectiveParam("editor", "thinkingLevel", "low").(string); ok && strings.TrimSpace(v) != "" {
			thinkingLevel = strings.TrimSpace(v)
		}
	}

	var text string
	var err error
	for _, pref := range []string{"gemini-4-hydrogen", "gemini-helium", "gemini-3.8-flash"} {
		k, m, ok := ReserveSlot(keyPool, pref)
		if !ok {
			continue
		}
		cCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
		globalQuota.limiterForKey(k.Index, m).Wait()
		text, err = callGemini(cCtx, geminiParams{
			apiKey:            k.Key,
			model:             m,
			system:            sys,
			user:              user,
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
		cancel()
		if err == nil && strings.TrimSpace(text) != "" {
			res.ModelUsed = m
			break
		}
		if err != nil {
			globalQuota.recordSlotFailure(k.Index, m, err)
		}
	}
	if err != nil || strings.TrimSpace(text) == "" {
		res.Error = fmt.Sprintf("échec rédaction : %v", err)
		return res
	}
	var draft draftResult
	if uErr := json.Unmarshal([]byte(stripMarkdownFences(text)), &draft); uErr != nil {
		res.Error = fmt.Sprintf("JSON invalide : %v", uErr)
		return res
	}
	res.Headline = stripTrailingSelonOutlet(sanitizeAITics(draft.Headline))
	res.Body = normalizeDraftLayout(taxonomy, sanitizeAITics(draft.Body))
	if strings.TrimSpace(res.Headline) == "" || strings.TrimSpace(res.Body) == "" {
		res.Error = "brouillon vide (headline ou body manquant)"
		return res
	}
	return res
}

// PreviewSignalDraft relance la chaîne éditoriale complète de production
// (prompt YAML + format actif + recherche web + mémoire vectorielle + corrections + hygiène)
// sur un signal existant en SQLite, en mode STRICTEMENT LECTURE SEULE (aucune écriture DB ni Discord).
func PreviewSignalDraft(ctx context.Context, client *store.Client, resolver *config.Resolver, signalID int64) PreviewResult {
	res := PreviewResult{}
	if client == nil || resolver == nil {
		res.Error = "client ou resolver manquant"
		return res
	}
	topic, err := client.GetSignal(store.ID(strconv.FormatInt(signalID, 10)))
	if err != nil || topic == nil {
		res.Error = fmt.Sprintf("signal #%d introuvable : %v", signalID, err)
		return res
	}
	keyPool := GeminiAPIKeyPool(resolver, "editor")
	if len(keyPool) == 0 {
		res.Error = "aucune clé Gemini chargée"
		return res
	}

	raw := struct {
		ClusterTitle string            `json:"clusterTitle"`
		Articles     []IngestedArticle `json:"articles"`
	}{}
	_ = json.Unmarshal(topic.RawData, &raw)
	res.ArticleTitle = orTitle(raw.ClusterTitle)
	if len(raw.Articles) > 0 {
		res.SourceURL = raw.Articles[0].URL
	}

	taxonomy := topic.Taxonomy
	if taxonomy == "" {
		taxonomy = "INFO"
	}
	res.Taxonomy = taxonomy

	templates, _ := client.GetTaxonomyTemplates(true)
	var template *store.TaxonomyTemplate
	for i := range templates {
		if strings.EqualFold(templates[i].Name, taxonomy) || strings.EqualFold(templates[i].DisplayName, taxonomy) {
			template = &templates[i]
			break
		}
	}

	baseIdentity := strParamFallback(resolver, "baseIdentityPrompt", fallbackBaseIdentity)
	researchMission := strParamFallback(resolver, "researchMissionPrompt", fallbackResearchMission)
	vocabularyRules := strParamFallback(resolver, "vocabularyRulesPrompt", fallbackVocabularyRules)
	imageRules := strParamFallback(resolver, "imageRulesPrompt", fallbackImageRules)
	personaName := strParamFallback(resolver, "personaName", "Le Mécanicien")
	renamePersona := func(s string) string { return strings.ReplaceAll(s, "Le Mécanicien", personaName) }
	baseIdentity = renamePersona(baseIdentity)
	researchMission = renamePersona(researchMission)
	vocabularyRules = renamePersona(vocabularyRules)
	imageRules = renamePersona(imageRules)

	if !boolParam(resolver, "editor", "webSearchEnabled", true) {
		researchMission = stripGoogleSearch(researchMission)
	}

	var sb strings.Builder
	sb.WriteString(baseIdentity)
	sb.WriteString("\n")
	sb.WriteString(researchMission)
	sb.WriteString("\n")
	sb.WriteString(vocabularyRules)
	sb.WriteString("\n")
	sb.WriteString(imageRules)
	if template != nil {
		if template.PromptText != "" {
			sb.WriteString(fmt.Sprintf("\n\nCONSIGNES CATÉGORIE [%s] :\n%s\n", template.DisplayName, template.PromptText))
		}
		if len(template.Examples) > 0 {
			sb.WriteString(fmt.Sprintf("\nEXEMPLES DE POSTS [%s] (imite le style, jamais le contenu) :\n", template.DisplayName))
			for i, ex := range template.Examples {
				sb.WriteString(fmt.Sprintf("--- EXEMPLE %d ---\n%s\n", i+1, ex))
			}
		}
	} else {
		sb.WriteString("\n\n" + fallbackFormatPrompt + "\n")
	}

	if topic.ThreadID != nil && *topic.ThreadID > 0 {
		if threadArts, tErr := client.GetThreadArticles(*topic.ThreadID); tErr == nil && len(threadArts) > 0 {
			seenURLs := map[string]bool{}
			for _, a := range raw.Articles {
				if u := strings.TrimSpace(a.URL); u != "" {
					seenURLs[u] = true
				}
			}
			for _, ta := range threadArts {
				u := strings.TrimSpace(ta.URL)
				if u == "" || seenURLs[u] {
					continue
				}
				if TokenSimilarity(raw.ClusterTitle, ta.Title) < 0.12 {
					continue
				}
				seenURLs[u] = true
				raw.Articles = append(raw.Articles, IngestedArticle{
					URL:        u,
					Title:      ta.Title,
					SourceName: ta.SourceDomain,
					Content:    ta.Summary,
					TrustScore: 4,
				})
			}
		}
	}
	material := buildSourceMaterial(raw.Articles)

	rCtx, rCancel := context.WithTimeout(ctx, 25*time.Second)
	webBlock := EnrichWithWebResearch(rCtx, keyPool, orTitle(raw.ClusterTitle), material, resolver)
	rCancel()

	var memVectors []store.MemoryVectorEntry
	if memEnabled(resolver) {
		memVectors, _ = client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
	}
	corrections, _ := client.ListEditorialCorrections(100)
	posExamples, _ := client.ListPositiveExamples("", 100)
	hotNotes, _ := client.ListActiveHotContext(6)

	var queryVec []float32
	queryText := ""
	if len(memVectors) > 0 || len(corrections) > 0 || len(posExamples) > 0 {
		queryText = cleanForEmbedding(orTitle(raw.ClusterTitle) + "\n" + truncateRunes(material, 1200))
		if queryText != "" {
			embCtx, embCancel := context.WithTimeout(ctx, 12*time.Second)
			if v, embErr := ComputeEmbeddingPool(embCtx, keyPool, queryText); embErr == nil && len(v) > 0 {
				queryVec = v
			}
			embCancel()
		}
	}
	memoryBlock := ""
	if len(memVectors) > 0 {
		var filteredMem []store.MemoryVectorEntry
		for _, mv := range memVectors {
			if mv.SignalID == signalID {
				continue
			}
			if topic.ThreadID != nil && *topic.ThreadID > 0 && mv.ThreadID != nil && *mv.ThreadID == *topic.ThreadID {
				continue
			}
			filteredMem = append(filteredMem, mv)
		}
		topMem := RankTopMemory(queryVec, queryText, filteredMem, 3)
		if len(topMem) > 0 {
			var sbMem strings.Builder
			sbMem.WriteString("\n\nMÉMOIRE ÉDITORIALE (utilise un élément ci-dessous UNIQUEMENT s'il concerne directement la même affaire/dossier ou un précédent strictement analogue ; sinon ignore-le pour rester concentré sur le sujet) :\n")
			for _, m := range topMem {
				sbMem.WriteString(fmt.Sprintf("- [sim=%.2f | %s] %s [%s] : %s\n",
					m.Similarity, dateOnly(m.Entry.PublishedAt), orTitle(m.Entry.Headline), orTitle(m.Entry.Taxonomy), truncateRunes(m.Entry.Body, 240)))
			}
			memoryBlock = sbMem.String()
		}
	}
	factualContext := material + webBlock + memoryBlock

	var deskNotesBlock string
	if activeNotes, _ := client.ListActiveEditorialNotes(2); len(activeNotes) > 0 {
		var matchedNotes []store.EditorialNote
		for _, n := range activeNotes {
			if TokenSimilarity(raw.ClusterTitle, n.Title+" "+n.Content) >= 0.12 {
				matchedNotes = append(matchedNotes, n)
			}
		}
		if len(matchedNotes) > 0 {
			deskNotesBlock += "\n\nREPÈRES DU DESK (à utiliser uniquement s'ils éclairent directement ce sujet) :\n"
			for _, n := range matchedNotes {
				deskNotesBlock += fmt.Sprintf("- %s : %s\n", n.Title, truncateRunes(n.Content, 180))
			}
		}
	}
	if len(hotNotes) > 0 {
		deskNotesBlock += FormatHotContextBlock(hotNotes)
	}
	if len(corrections) > 0 {
		deskNotesBlock += FormatCorrectionsBlock(RankTopCorrections(queryVec, queryText, corrections, 2))
	}
	if len(posExamples) > 0 {
		var sameTax []store.PositiveExample
		for _, ex := range posExamples {
			if strings.EqualFold(ex.Taxonomy, taxonomy) && ex.SignalID != signalID {
				sameTax = append(sameTax, ex)
			}
		}
		if topPos := RankTopPositiveExamples(queryVec, queryText, sameTax, 2); len(topPos) > 0 {
			deskNotesBlock += FormatPositiveExamplesBlock(topPos)
		}
	}

	geo := topic.Geo
	if geo == "" {
		geo = "Global"
	}
	userPrompt := buildEditorialUserPrompt(orTitle(raw.ClusterTitle), taxonomy, geo, "", factualContext, deskNotesBlock, template)

	thinkingBudget := int32(2048)
	if v := resolver.GetEffectiveParam("editor", "thinkingBudget", float64(2048)); v != nil {
		if n := int32(toFloat64(v, 2048)); n > 0 {
			thinkingBudget = n
		}
	}
	thinkingLevel := "low"
	if v, ok := resolver.GetEffectiveParam("editor", "thinkingLevel", "low").(string); ok && strings.TrimSpace(v) != "" {
		thinkingLevel = strings.TrimSpace(v)
	}

	prefModel := "gemini-4-hydrogen"
	if m := modelForFormat(resolver, taxonomy); m != "" {
		prefModel = m
	}

	var text string
	var callErr error
	maxAttempts := len(keyPool)*len(editorialPoolOrder) + 1
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	for attempt := 0; attempt < maxAttempts; attempt++ {
		slot, ok := globalQuota.reserveEditorialSlot(keyPool, prefModel)
		if !ok {
			callErr = fmt.Errorf("quotas éditoriaux épuisés")
			break
		}
		cCtx, cancel := context.WithTimeout(ctx, 180*time.Second)
		globalQuota.limiterForKey(slot.Key.Index, slot.Model).Wait()
		text, callErr = callGemini(cCtx, geminiParams{
			apiKey:            slot.Key.Key,
			model:             slot.Model,
			system:            sb.String(),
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
		cancel()
		if callErr == nil && strings.TrimSpace(text) != "" {
			res.ModelUsed = slot.Model
			break
		}
		if callErr == nil {
			callErr = fmt.Errorf("réponse vide de %s", slot.Model)
		}
		if isDailyQuotaError(callErr) || isTransientQuotaOrUnavailableError(callErr) {
			globalQuota.recordSlotFailure(slot.Key.Index, slot.Model, callErr)
		} else {
			globalQuota.releaseKey(slot.Key.Index, slot.Model)
		}
	}
	if callErr != nil || strings.TrimSpace(text) == "" {
		res.Error = fmt.Sprintf("échec rédaction : %v", callErr)
		return res
	}
	var draft draftResult
	if uErr := json.Unmarshal([]byte(stripMarkdownFences(text)), &draft); uErr != nil {
		res.Error = fmt.Sprintf("JSON invalide : %v", uErr)
		return res
	}
	agencyReason := violatesAgencyVoice(draft.Body)
	lenReason := violatesLengthBudget(taxonomy, draft.Body)
	jargonReason := violatesJournalese(draft.Body)
	if agencyReason != "" || lenReason != "" || jargonReason != "" {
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
		log.Printf("[Preview] ⚠️ Garde-fou déclenché sur #%d (%s) — réécriture multi-clés (max 2 essais).", signalID, strings.Join(reasons, " ; "))
		retryPrompt := buildRewritePrompt(userPrompt, agencyReason, lenReason, jargonReason)
		rewritten := false
		for rTry := 0; rTry < 2; rTry++ {
			fixSlot, ok := globalQuota.reserveEditorialSlot(keyPool, prefModel)
			if !ok {
				log.Printf("[Preview] ⚠️ Aucun slot libre pour réécrire #%d (essai %d/2).", signalID, rTry+1)
				break
			}
			globalQuota.limiterForKey(fixSlot.Key.Index, fixSlot.Model).Wait()
			fixCtx, fixCancel := context.WithTimeout(ctx, 180*time.Second)
			fixText, fixErr := callGemini(fixCtx, geminiParams{
				apiKey:            fixSlot.Key.Key,
				model:             fixSlot.Model,
				system:            stripGoogleSearch(sb.String()),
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
				if isDailyQuotaError(fixErr) || isTransientQuotaOrUnavailableError(fixErr) {
					globalQuota.recordSlotFailure(fixSlot.Key.Index, fixSlot.Model, fixErr)
				} else {
					globalQuota.releaseKey(fixSlot.Key.Index, fixSlot.Model)
				}
				log.Printf("[Preview] ⚠️ Réécriture #%d essai %d/2 échouée (%s · clé #%d) : %v — rotation slot.", signalID, rTry+1, fixSlot.Model, fixSlot.Key.Index, fixErr)
				continue
			}
			var fixed draftResult
			if uErr := json.Unmarshal([]byte(stripMarkdownFences(fixText)), &fixed); uErr != nil {
				log.Printf("[Preview] ⚠️ Réécriture #%d essai %d/2 JSON invalide : %v", signalID, rTry+1, uErr)
				continue
			}
			if shouldAcceptRewrite(draft, fixed, agencyReason, lenReason, jargonReason) {
				draft = fixed
				rewritten = true
				log.Printf("[Preview] ✅ Réécriture #%d retenue via %s (clé #%d · %d car., agence=%q, jargon=%q).", signalID, fixSlot.Model, fixSlot.Key.Index, len([]rune(strings.TrimSpace(draft.Body))), violatesAgencyVoice(draft.Body), violatesJournalese(draft.Body))
				break
			}
			log.Printf("[Preview] ⚠️ Réécriture #%d essai %d/2 écartée (%d car. -> %d car.).", signalID, rTry+1, len([]rune(strings.TrimSpace(draft.Body))), len([]rune(strings.TrimSpace(fixed.Body))))
		}
		if !rewritten {
			log.Printf("[Preview] ⚠️ Réécriture #%d non retenue après rotation.", signalID)
		}
	}
	if strings.TrimSpace(draft.AngleEditorial) != "" {
		log.Printf("[Preview] 💡 Angle #%d (%d car.) : %s", signalID, len([]rune(strings.TrimSpace(draft.Body))), truncateRunes(strings.TrimSpace(draft.AngleEditorial), 200))
	}
	res.Headline = stripTrailingSelonOutlet(sanitizeAITics(draft.Headline))
	res.Body = normalizeDraftLayout(taxonomy, ensureFormatPrefix(taxonomy, geo, sanitizeAITics(draft.Body)))
	if strings.TrimSpace(res.Headline) == "" || strings.TrimSpace(res.Body) == "" {
		res.Error = "brouillon vide (headline ou body manquant)"
		return res
	}
	return res
}

var trailingSelonRe = regexp.MustCompile(`(?i)\s*(?:,|\s-\s*|\|)\s*(?:selon|d['’]après|révèle(?:nt)?|rapporte(?:nt)?)\s+[^.!?\n]{2,40}\s*$`)

// stripTrailingSelonOutlet retire de façon déterministe un suffixe d'agence type
// « , SELON RTL » en fin de titre, sans jamais relancer un modèle plus faible.
func stripTrailingSelonOutlet(headline string) string {
	return strings.TrimSpace(trailingSelonRe.ReplaceAllString(strings.TrimSpace(headline), ""))
}

func strParamFallback(resolver *config.Resolver, key, fb string) string {
	if resolver == nil {
		return fb
	}
	if v, ok := resolver.GetEffectiveParam("editor", key, fb).(string); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fb
}
