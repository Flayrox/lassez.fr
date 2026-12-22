package nodes

import (
	"context"
	"encoding/json"
	"fmt"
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

// PreviewArticleDraft exécute la vraie chaîne éditoriale (plein texte Bing News +
// Étage 1 Dossier factuel flash-lite + Étage 2 Rédaction gemini-helium + sanitizeAITics)
// sur un article réel sans jamais modifier SQLite ni publier sur Discord.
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

	bCtx, bCancel := context.WithTimeout(ctx, 25*time.Second)
	brief, bErr := ExtractFactualBrief(bCtx, keyPool, article.Title, material, webBlock, "", resolver)
	bCancel()
	if bErr == nil && brief != nil {
		res.Brief = brief
		if !brief.MatiereSuffisante {
			res.Error = "REJETÉ (matiere_suffisante=false)"
			return res
		}
	}

	factualContext := material + webBlock
	if res.Brief != nil {
		if formatted := FormatFactualBrief(res.Brief); formatted != "" {
			factualContext = formatted
		}
	}

	baseIdentity := strParamFallback(resolver, "baseIdentityPrompt", fallbackBaseIdentity)
	researchMission := strParamFallback(resolver, "researchMissionPrompt", fallbackResearchMission)
	vocabularyRules := strParamFallback(resolver, "vocabularyRulesPrompt", fallbackVocabularyRules)
	sys := baseIdentity + "\n" + researchMission + "\n" + vocabularyRules
	hint := buildFormatEnforcementHint(taxonomy, nil)
	user := fmt.Sprintf(
		"REDACTION DU DOSSIER :\nTitre source : %s\nCatégorie : %s%s\n\n%s\n\nCONSIGNE FINALE (IMPÉRATIVE) : Appuie-toi STRICTEMENT sur le dossier factuel vérifié ci-dessus, sans JAMAIS inventer un fait, un chiffre, une citation ou un précédent absent. Relève explicitement la réaction officielle (ou son silence/minimisation) lorsqu'elle y figure. DISCIPLINE DE SUJET : reste strictement concentré sur le sujet principal. RÈGLE DES SOURCES : cite 1 SEULE source maximum dans tout le post (soit dans la phrase comme « sur France Inter », soit une seule mention finale « (RFI) »), JAMAIS de liste de médias entre parenthèses. ANTI-TICS IA : ZÉRO tiret long (« — » ou « – ») ; termine par une chute affirmative et sèche (évite les questions rhétoriques clichés). Un FLASH fait 1 à 3 phrases courtes max. Applique immédiatement le format éditorial L'Assez demandé.",
		article.Title, taxonomy, factualContext, hint,
	)

	var text string
	var err error
	for _, pref := range []string{"gemini-helium", "gemini-4-hydrogen", "gemini-3.8-flash"} {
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
			thinkingBudget:    8192,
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
	if needsFormatRewrite(taxonomy, draft.Body) {
		if rw, rwErr := rewriteDraftToFormat(keyPool, sys, taxonomy, nil, draft, truncateRunes(factualContext, 2800), resolver); rwErr == nil && !needsFormatRewrite(taxonomy, rw.Body) {
			draft = rw
		}
	}
	res.Headline = sanitizeAITics(draft.Headline)
	res.Body = sanitizeAITics(draft.Body)
	return res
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
