package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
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
			responseSchema:    schemaEditorialist(),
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
	res.Body = sanitizeAITics(draft.Body)
	if strings.TrimSpace(res.Headline) == "" || strings.TrimSpace(res.Body) == "" {
		res.Error = "brouillon vide (headline ou body manquant)"
		return res
	}
	return res
}

var trailingSelonRe = regexp.MustCompile(`(?i)\s*(?:,|\s-\s*|\|)\s*(?:selon|d['’]après)\s+[^.!?\n]{2,40}\s*$`)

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
