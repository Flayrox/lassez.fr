package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

// QuoteDraft représente le brouillon généré en mode manuel « Citer & analyser ».
type QuoteDraft struct {
	Headline string   `json:"headline"`
	Body     string   `json:"body"`
	Tags     []string `json:"tags"`
}

func schemaQuoteAnalysis() map[string]any {
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"headline": map[string]any{
				"type":        "STRING",
				"description": "Titre court et percutant pour l'analyse (sans nom de média).",
			},
			"body": map[string]any{
				"type":        "STRING",
				"description": "Analyse politique ou économique en 3 à 5 lignes max, sans re-raconter la dépêche.",
			},
			"tags": map[string]any{
				"type":  "ARRAY",
				"items": map[string]any{"type": "STRING"},
			},
		},
		"required": []string{"headline", "body", "tags"},
	}
}

func buildQuoteAnalysisPrompt(parentHeadline, parentBody, angle, geo string) string {
	var sb strings.Builder
	sb.WriteString("DÉPÊCHE DE L'ASSEZ CITÉE :\n")
	sb.WriteString("Titre : " + strings.TrimSpace(parentHeadline) + "\n")
	if strings.TrimSpace(parentBody) != "" {
		sb.WriteString("Contenu : " + truncateRunes(strings.TrimSpace(parentBody), 1200) + "\n")
	}
	if strings.TrimSpace(geo) != "" {
		sb.WriteString("Zone : " + strings.TrimSpace(geo) + "\n")
	}
	if strings.TrimSpace(angle) != "" {
		sb.WriteString("\nANGLE DEMANDÉ PAR LA RÉDACTION :\n" + strings.TrimSpace(angle) + "\n")
	}
	sb.WriteString("\nÉcris un post « Quote-Analyse » de 3 à 5 lignes maximum qui répond à cette dépêche. ")
	sb.WriteString("Ne re-raconte pas la news : livre directement l'angle critique, économique ou politique (rapport de force, coût réel, précédent utile, contradiction). ")
	sb.WriteString("Voix directe, lucide et engagée de L'Assez. ")
	sb.WriteString("Aucun tiret long (— ou –), aucune ouverture « Selon X », aucun nom de média dans le titre, aucune morale cliché en « Quand X, Y ».")
	return sb.String()
}

func parseQuoteDraft(raw string) (*QuoteDraft, error) {
	var q QuoteDraft
	if err := json.Unmarshal([]byte(stripMarkdownFences(raw)), &q); err != nil {
		return nil, err
	}
	q.Headline = sanitizeAITics(stripTrailingSelonOutlet(strings.TrimSpace(q.Headline)))
	q.Body = sanitizeAITics(strings.TrimSpace(q.Body))
	if q.Headline == "" || q.Body == "" {
		return nil, fmt.Errorf("analyse générée vide")
	}
	cleanedTags := make([]string, 0, len(q.Tags))
	for _, t := range q.Tags {
		if c := strings.TrimSpace(t); c != "" {
			cleanedTags = append(cleanedTags, c)
		}
	}
	q.Tags = cleanedTags
	return &q, nil
}

// GenerateQuoteAnalysis génère une analyse courte citant une dépêche déjà publiée.
// Utilise le pool Hydrogen -> Helium -> 3.8 Flash avec thinkingLevel="low".
func GenerateQuoteAnalysis(ctx context.Context, keyPool []NamedAPIKey, parentHeadline, parentBody, angle, geo string, resolver *config.Resolver) (*QuoteDraft, error) {
	if len(keyPool) == 0 {
		return nil, fmt.Errorf("aucune clé Gemini disponible pour générer l'analyse")
	}
	if strings.TrimSpace(parentHeadline) == "" && strings.TrimSpace(parentBody) == "" {
		return nil, fmt.Errorf("dépêche parente vide")
	}

	sys := "Tu es l'éditorialiste économique et politique de L'Assez (gauche radicale, critique de la Macronie, du patronat et des aides publiques sans contrepartie). Tu réponds à un flash déjà publié avec une analyse courte, précise et tranchante. N'invente jamais de chiffres précis absents de la dépêche."
	user := buildQuoteAnalysisPrompt(parentHeadline, parentBody, angle, geo)

	var lastErr error
	for _, pref := range []string{"gemini-4-hydrogen", "gemini-helium", "gemini-3.8-flash"} {
		key, model, ok := ReserveSlot(keyPool, pref)
		if !ok {
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		globalQuota.limiterForKey(key.Index, model).Wait()
		raw, err := callGemini(callCtx, geminiParams{
			apiKey:            key.Key,
			model:             model,
			system:            sys,
			user:              user,
			temperature:       0.7,
			topP:              0.92,
			maxTokens:         4096,
			thinkingBudget:    2048,
			thinkingLevel:     "low",
			search:            false,
			noInlineFallbacks: true,
			responseSchema:    schemaQuoteAnalysis(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err != nil {
			lastErr = err
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(key.Index, model, err)
			} else {
				globalQuota.releaseKey(key.Index, model)
			}
			continue
		}
		draft, parseErr := parseQuoteDraft(raw)
		if parseErr != nil {
			globalQuota.releaseKey(key.Index, model)
			lastErr = parseErr
			continue
		}
		return draft, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("aucun slot Gemini disponible pour l'analyse")
	}
	return nil, lastErr
}
