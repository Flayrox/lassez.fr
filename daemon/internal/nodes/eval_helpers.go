package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// TriageEvalResult contient le résultat strictement lecture seule d'un appel de triage.
type TriageEvalResult struct {
	SignalID      int64   `json:"signal_id"`
	Label         string  `json:"label"`
	Title         string  `json:"title"`
	Source        string  `json:"source"`
	OrigScore     float64 `json:"orig_score"`
	FitsEditorial bool    `json:"fits_editorial"`
	FitsProb      float64 `json:"fits_prob"`
	Score         float64 `json:"score"`
	Action        string  `json:"action"`
	Geo           string  `json:"geo"`
	Taxonomy      string  `json:"taxonomy"`
	ModelUsed     string  `json:"model_used"`
	Error         string  `json:"error,omitempty"`
}

// EditorialEvalResult contient la sortie complète + métriques automatiques d'un brouillon en mode sandbox.
type EditorialEvalResult struct {
	SignalID         int64  `json:"signal_id"`
	ArticleTitle     string `json:"article_title"`
	SourceURL        string `json:"source_url"`
	Taxonomy         string `json:"taxonomy"`
	Geo              string `json:"geo"`
	OrigHeadline     string `json:"orig_headline"`
	OrigBody         string `json:"orig_body"`
	OrigCharCount    int    `json:"orig_char_count"`
	AngleEditorial   string `json:"angle_editorial"`
	Headline         string `json:"headline"`
	Body             string `json:"body"`
	CharCount        int    `json:"char_count"`
	ModelUsed        string `json:"model_used"`
	Rewritten        bool   `json:"rewritten"`
	AgencyViolation  string `json:"agency_violation,omitempty"`
	JargonViolation  string `json:"jargon_violation,omitempty"`
	LengthViolation  string `json:"length_violation,omitempty"`
	ClicheViolation  string `json:"cliche_violation,omitempty"`
	HasEmDash        bool   `json:"has_em_dash"`
	NeedsHumanReview bool   `json:"needs_human_review"`
	ReviewReason     string `json:"review_reason,omitempty"`
	Error            string `json:"error,omitempty"`
}

var boomerClicheChecks = []struct {
	label string
	re    *regexp.Regexp
}{
	{"belle leçon de morale", regexp.MustCompile(`(?i)\bbelle\s+leçon\s+de\s+morale\b`)},
	{"poches vides", regexp.MustCompile(`(?i)\bpoches?\s+vides?\b`)},
	{"scotchés à leurs écrans", regexp.MustCompile(`(?i)\bscotchés?\s+à\s+(?:leurs?|vos|nos)\s+écrans?\b`)},
	{"les masques tombent", regexp.MustCompile(`(?i)\bles\s+masques\s+tombent\b`)},
	{"a de beaux jours devant", regexp.MustCompile(`(?i)\ba\s+de\s+beaux\s+jours\s+devant\b`)},
	{"cherchez l'erreur", regexp.MustCompile(`(?i)\bcherchez\s+l['’]erreur\b`)},
	{"tout est dit", regexp.MustCompile(`(?i)\btout\s+est\s+dit\b`)},
	{"un bel exemple de", regexp.MustCompile(`(?i)\bun\s+bel\s+exemple\s+de\b`)},
}

// violatesBoomerCliche détecte les clichés ringards / Facebook dans un brouillon (métrique d'évaluation).
func violatesBoomerCliche(body string) string {
	s := strings.TrimSpace(body)
	if s == "" {
		return ""
	}
	for _, chk := range boomerClicheChecks {
		if chk.re.MatchString(s) {
			return fmt.Sprintf("cliché ringard : %q", chk.label)
		}
	}
	return ""
}

// EvaluateArticleTriagePreview exécute la construction de contexte exacte de triage_v2.go
// et appelle le modèle de décision en mode strictement lecture seule (zéro écriture DB, zéro SSE).
func EvaluateArticleTriagePreview(
	ctx context.Context,
	client *store.Client,
	resolver *config.Resolver,
	article IngestedArticle,
	keyPool []NamedAPIKey,
	decisionModel string,
) TriageEvalResult {
	res := TriageEvalResult{
		Title:  article.Title,
		Source: article.SourceName,
	}
	if noisy, _ := isNoiseOrLiveblogArticle(article); noisy {
		res.FitsEditorial = false
		res.FitsProb = 0
		res.Score = 0
		res.Action = "DROP"
		res.Geo = "france"
		res.Taxonomy = "FLASH"
		res.ModelUsed = "prefilter-liveblog"
		return res
	}
	if len(keyPool) == 0 {
		res.Error = "aucune clé Gemini disponible pour le triage"
		return res
	}
	if strings.TrimSpace(decisionModel) == "" && resolver != nil {
		if v := resolver.GetEffectiveParam("research", "aiModelFlash", defaultDecisionModel); v != nil {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				decisionModel = strings.TrimSpace(s)
			}
		}
	}
	if strings.TrimSpace(decisionModel) == "" {
		decisionModel = defaultDecisionModel
	}

	var editorialFilter, rejectCriteria string
	if resolver != nil {
		if settings, err := resolver.Settings(); err == nil && settings != nil {
			if s, ok := settings["researcherSystemPrompt"].(string); ok {
				editorialFilter = strings.TrimSpace(s)
			}
			if s, ok := settings["researcherRejectCriteria"].(string); ok {
				rejectCriteria = strings.TrimSpace(s)
			}
		}
	}
	sourceDomain := store.NormalizeSourceDomain(article.URL, article.SourceName)
	cleanedContent := cleanForEmbedding(article.Content)

	var ctxBuf strings.Builder
	if editorialFilter != "" {
		fmt.Fprintf(&ctxBuf, "LIGNE ÉDITORIALE :\n%s\n\n", truncateRunes(editorialFilter, 1800))
	}
	if rejectCriteria != "" {
		fmt.Fprintf(&ctxBuf, "CRITÈRES DE REJET :\n%s\n\n", truncateRunes(rejectCriteria, 2500))
	}
	fmt.Fprintf(&ctxBuf, "DÉPÊCHE ENTRANTE\nTitre : %s\nSource : %s (domaine: %s, trust %d/10, biais: %s)\nContenu : %s\n",
		article.Title, article.SourceName, sourceDomain, article.TrustScore, article.SourceBias, truncateRunes(cleanedContent, 1600))

	taxMap := map[string]string{}
	if client != nil {
		if templates, err := client.GetTaxonomyTemplates(true); err == nil {
			for _, tpl := range templates {
				taxMap[tpl.Name] = tpl.Description
			}
		}
	}

	dec, err := EvaluateArticleWithPool(ctx, keyPool, decisionModel, ctxBuf.String(), taxMap, false, false)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.FitsEditorial = dec.FitsEditorial
	res.FitsProb = dec.FitsProb
	res.Score = dec.Score
	res.Action = dec.Action
	res.Geo = dec.Geo
	res.Taxonomy = dec.Taxonomy
	res.ModelUsed = dec.ModelUsed
	return res
}

// callEditorialDirect appelle Gemini directement avec une clé dédiée (ex: GEMINI_PAID_API_KEY
// en mode banc d'essai -paid) sans toucher aux compteurs RPD du pool gratuit.
func callEditorialDirect(ctx context.Context, apiKey string, resolver *config.Resolver, sys, user string, thinkingBudget int32, thinkingLevel string, prefModel string) (string, string, error) {
	order := append([]string{}, editorialPoolOrder...)
	if strings.TrimSpace(prefModel) != "" {
		next := []string{strings.TrimSpace(prefModel)}
		for _, m := range order {
			if m != strings.TrimSpace(prefModel) {
				next = append(next, m)
			}
		}
		order = next
	}
	var lastErr error
	for _, m := range order {
		cCtx, cancel := context.WithTimeout(ctx, 180*time.Second)
		text, err := callGemini(cCtx, geminiParams{
			apiKey:            apiKey,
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
			responseSchema:    schemaEditorialist(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err == nil && strings.TrimSpace(text) != "" {
			return text, m, nil
		}
		if err == nil {
			err = fmt.Errorf("réponse vide de %s", m)
		}
		lastErr = err
	}
	return "", "", lastErr
}

// PreviewSignalDraftEval exécute le pipeline éditorial complet sur un signal existant
// en mode strictement lecture seule et retourne toutes les métriques Avant/Après.
func PreviewSignalDraftEval(
	ctx context.Context,
	client *store.Client,
	resolver *config.Resolver,
	signalID int64,
	keyPool []NamedAPIKey,
	bypassQuotaCap bool,
	skipWebResearch bool,
	embedKeyPool []NamedAPIKey,
	modelOverride string,
	thinkingOverride string,
) EditorialEvalResult {
	res := EditorialEvalResult{SignalID: signalID}
	if client == nil || resolver == nil {
		res.Error = "client ou resolver manquant"
		return res
	}
	topic, err := client.GetSignal(store.ID(strconv.FormatInt(signalID, 10)))
	if err != nil || topic == nil {
		res.Error = fmt.Sprintf("signal #%d introuvable : %v", signalID, err)
		return res
	}
	if len(keyPool) == 0 {
		res.Error = "aucune clé Gemini fournie"
		return res
	}

	var origDraft struct {
		Headline string `json:"headline"`
		Body     string `json:"body"`
	}
	_ = json.Unmarshal(topic.FinalDraft, &origDraft)
	res.OrigHeadline = strings.TrimSpace(origDraft.Headline)
	res.OrigBody = strings.TrimSpace(origDraft.Body)
	res.OrigCharCount = len([]rune(res.OrigBody))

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
	geo := topic.Geo
	if geo == "" {
		geo = "Global"
	}
	res.Taxonomy = taxonomy
	res.Geo = geo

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
		if template.OutputSchema != "" {
			sb.WriteString(fmt.Sprintf("\nSCHÉMA DE SORTIE JSON ATTENDU :\n%s\n", template.OutputSchema))
		}
	} else {
		sb.WriteString("\n\n" + fallbackFormatPrompt + "\n")
	}

	if topic.ThreadID != nil && *topic.ThreadID > 0 {
		if threadArts, tErr := client.GetThreadArticles(*topic.ThreadID); tErr == nil && len(threadArts) > 0 {
			threadTitle := ""
			if th, thErr := client.GetStoryThread(*topic.ThreadID); thErr == nil && th != nil {
				threadTitle = th.CanonicalTitle
			}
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
				if TokenSimilarity(raw.ClusterTitle, ta.Title) < 0.12 && TokenSimilarity(threadTitle, ta.Title) < 0.12 {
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

	webBlock := ""
	if !skipWebResearch {
		rCtx, rCancel := context.WithTimeout(ctx, 25*time.Second)
		webBlock = EnrichWithWebResearch(rCtx, keyPool, orTitle(raw.ClusterTitle), material, resolver)
		rCancel()
	}

	var memVectors []store.MemoryVectorEntry
	if memEnabled(resolver) {
		memVectors, _ = client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
	}
	corrections, _ := client.ListEditorialCorrections(100)
	posExamples, _ := client.ListPositiveExamples("", 100)
	hotNotes, _ := client.ListActiveHotContext(6)

	var queryVec []float32
	queryText := ""
	embPool := embedKeyPool
	if len(embPool) == 0 {
		embPool = keyPool
	}
	if len(memVectors) > 0 || len(corrections) > 0 || len(posExamples) > 0 {
		queryText = cleanForEmbedding(orTitle(raw.ClusterTitle) + "\n" + truncateRunes(material, 1200))
		if queryText != "" {
			embCtx, embCancel := context.WithTimeout(ctx, 12*time.Second)
			if v, embErr := ComputeEmbeddingPool(embCtx, embPool, queryText); embErr == nil && len(v) > 0 {
				queryVec = v
			}
			embCancel()
		}
	}
	memoryBlock := ""
	if len(memVectors) > 0 {
		topMem := RankTopMemory(queryVec, queryText, memVectors, 3)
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
	if strings.TrimSpace(thinkingOverride) != "" {
		thinkingLevel = strings.TrimSpace(thinkingOverride)
	}
	prefModel := "gemini-helium"
	if m := modelForFormat(resolver, taxonomy); m != "" {
		prefModel = m
	}
	if strings.TrimSpace(modelOverride) != "" {
		prefModel = strings.TrimSpace(modelOverride)
	}

	var text, usedModel string
	var callErr error
	if bypassQuotaCap {
		text, usedModel, callErr = callEditorialDirect(ctx, keyPool[0].Key, resolver, sb.String(), userPrompt, thinkingBudget, thinkingLevel, prefModel)
	} else {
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
				responseSchema:    schemaEditorialist(),
				vertex:            VertexAIConfig(resolver),
			})
			cancel()
			if callErr == nil && strings.TrimSpace(text) != "" {
				usedModel = slot.Model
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
	}
	res.ModelUsed = usedModel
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
		retryPrompt := buildRewritePrompt(userPrompt, agencyReason, lenReason, jargonReason)
		for rTry := 0; rTry < 2; rTry++ {
			var fixText, fixModel string
			var fixErr error
			if bypassQuotaCap {
				fixText, fixModel, fixErr = callEditorialDirect(ctx, keyPool[0].Key, resolver, stripGoogleSearch(sb.String()), retryPrompt, thinkingBudget, thinkingLevel, prefModel)
			} else {
				fixSlot, ok := globalQuota.reserveEditorialSlot(keyPool, prefModel)
				if !ok {
					break
				}
				globalQuota.limiterForKey(fixSlot.Key.Index, fixSlot.Model).Wait()
				fixCtx, fixCancel := context.WithTimeout(ctx, 180*time.Second)
				fixText, fixErr = callGemini(fixCtx, geminiParams{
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
					responseSchema:    schemaEditorialist(),
					vertex:            VertexAIConfig(resolver),
				})
				fixCancel()
				fixModel = fixSlot.Model
				if fixErr != nil {
					if isDailyQuotaError(fixErr) || isTransientQuotaOrUnavailableError(fixErr) {
						globalQuota.recordSlotFailure(fixSlot.Key.Index, fixSlot.Model, fixErr)
					} else {
						globalQuota.releaseKey(fixSlot.Key.Index, fixSlot.Model)
					}
				}
			}
			if fixErr != nil || strings.TrimSpace(fixText) == "" {
				continue
			}
			var fixed draftResult
			if uErr := json.Unmarshal([]byte(stripMarkdownFences(fixText)), &fixed); uErr != nil {
				continue
			}
			if shouldAcceptRewrite(draft, fixed, agencyReason, lenReason, jargonReason) {
				draft = fixed
				res.Rewritten = true
				res.ModelUsed = fixModel
				break
			}
		}
	}

	res.AngleEditorial = strings.TrimSpace(draft.AngleEditorial)
	res.Headline = stripTrailingSelonOutlet(sanitizeAITics(draft.Headline))
	res.Body = normalizeDraftLayout(taxonomy, ensureFormatPrefix(taxonomy, geo, sanitizeAITics(draft.Body)))
	res.CharCount = len([]rune(strings.TrimSpace(res.Body)))
	res.AgencyViolation = violatesAgencyVoice(res.Body)
	res.JargonViolation = violatesJournalese(res.Body)
	res.LengthViolation = violatesLengthBudget(taxonomy, res.Body)
	res.ClicheViolation = violatesBoomerCliche(res.Body)
	res.HasEmDash = strings.ContainsRune(res.Body, '—') || strings.ContainsRune(res.Body, '–') ||
		strings.ContainsRune(res.Headline, '—') || strings.ContainsRune(res.Headline, '–')
	res.NeedsHumanReview = draft.NeedsHumanReview
	res.ReviewReason = strings.TrimSpace(draft.ReviewReason)
	if strings.TrimSpace(res.Headline) == "" || strings.TrimSpace(res.Body) == "" {
		res.Error = "brouillon vide (headline ou body manquant)"
	}
	return res
}
