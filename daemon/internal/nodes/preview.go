package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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
	Headline     string
	Body         string
	ModelUsed    string
	Error        string
}

// PreviewArticleDraft exécute la chaîne éditoriale simplifiée (plein texte +
// rédaction directe + hygiène déterministe) sur un article réel sans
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

	promptBase := loadEditorialPromptBase(resolver, true)
	sys := buildEditorialSystemPrompt(promptBase, nil)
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
	for _, pref := range editorialPoolOrder {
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
	template := findTaxonomyTemplate(templates, taxonomy)

	searchWeb := boolParam(resolver, "editor", "webSearchEnabled", true)
	promptBase := loadEditorialPromptBase(resolver, searchWeb)
	systemPrompt := buildEditorialSystemPrompt(promptBase, template)

	var memVectors []store.MemoryVectorEntry
	if memEnabled(resolver) {
		memVectors, _ = client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
	}
	corrections, _ := client.ListEditorialCorrections(100)
	posExamples, _ := client.ListPositiveExamples("", 100)
	hotNotes, _ := client.ListActiveHotContext(6)

	bundle := hydrateEditorialContext(ctx, client, resolver, keyPool, editorialContextInput{
		topic:       *topic,
		cluster:     raw.ClusterTitle,
		articles:    raw.Articles,
		taxonomy:    taxonomy,
		memVectors:  memVectors,
		corrections: corrections,
		posExamples: posExamples,
		hotNotes:    hotNotes,
	})

	geo := topic.Geo
	if geo == "" {
		geo = "Global"
	}
	userPrompt := buildEditorialUserPrompt(orTitle(raw.ClusterTitle), taxonomy, geo, "", bundle.factualContext, bundle.deskNotesBlock, template)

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
			system:            systemPrompt,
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
	draft = maybeRewriteDraft(ctx, "Preview", keyPool, resolver, fmt.Sprintf("#%d", signalID), taxonomy, prefModel, systemPrompt, userPrompt, thinkingBudget, thinkingLevel, draft)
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
