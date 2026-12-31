package nodes

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultDecisionModel = "gemini-decision-2"

// DecisionsEndpointBase peut être surchargé dans les tests (httptest.Server).
var DecisionsEndpointBase = geminiRESTBase

var decisionsHTTPClient = &http.Client{Timeout: 25 * time.Second}

// DecisionRequest suit le contrat officiel Gemini Decisions API (v1beta/decisions).
type DecisionRequest struct {
	Model     string                      `json:"model"`
	Input     string                      `json:"input"`
	Questions map[string]DecisionQuestion `json:"questions"`
}

type DecisionQuestion struct {
	Type         string `json:"type"` // "noul" | "choice" | "score"
	Instructions string `json:"instructions"`
	Criteria     any    `json:"criteria,omitempty"`
}

type DecisionAnswer struct {
	Type          string             `json:"type"`
	Noul          float64            `json:"noul,omitempty"`
	Probability   float64            `json:"probability,omitempty"`
	Choice        string             `json:"choice,omitempty"`
	Score         float64            `json:"score,omitempty"`
	Confidence    float64            `json:"confidence,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
}

// noulProb lit le champ officiel "noul" retourné par /v1beta/decisions,
// avec repli sur "probability" pour compatibilité.
func (a DecisionAnswer) noulProb() float64 {
	if a.Noul > 0 {
		return a.Noul
	}
	return a.Probability
}

type DecisionResponse struct {
	Answers map[string]DecisionAnswer `json:"answers"`
}

// TriageDecision représente le verdict calibré de l'Étage 1 (Gemini Decision 2).
type TriageDecision struct {
	FitsEditorial    bool    `json:"fits_editorial"`
	FitsProb         float64 `json:"fits_prob"`
	IsDuplicate      bool    `json:"is_duplicate"`
	DuplicateProb    float64 `json:"duplicate_prob"`
	BreaksCooldown   bool    `json:"breaks_cooldown"`
	HasContradiction bool    `json:"has_contradiction"`
	Score            float64 `json:"score"` // 0..100 calibré depuis la rubrique 0..4
	Confidence       float64 `json:"confidence"`
	Action           string  `json:"action"` // DROP | MERGE_SILENT | UPDATE_NOW | PUBLISH_NOW | QUEUE_SCHEDULE
	Geo              string  `json:"geo"`    // france | international
	Taxonomy         string  `json:"taxonomy"`
	ModelUsed        string  `json:"model_used"`
}

// CallGeminiDecision2 exécute une évaluation multi-questions en une seule passe
// (0 output tokens) sur https://generativelanguage.googleapis.com/v1beta/decisions.
func CallGeminiDecision2(ctx context.Context, apiKey, model string, input string, questions map[string]DecisionQuestion) (*DecisionResponse, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("clé API Gemini manquante")
	}
	if strings.TrimSpace(model) == "" {
		model = defaultDecisionModel
	}
	payload := DecisionRequest{
		Model:     model,
		Input:     truncateRunes(input, 12000),
		Questions: questions,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(DecisionsEndpointBase, "/") + "/decisions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	resp, err := decisionsHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("decisions HTTP %d: %s", resp.StatusCode, truncateRunes(string(body), 260))
	}

	var parsed DecisionResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("décodage réponse decisions: %w", err)
	}
	if len(parsed.Answers) == 0 {
		return nil, fmt.Errorf("réponse decisions sans answers")
	}
	return &parsed, nil
}

// BuildTriageQuestions construit les questions structurées pour l'Étage 1 de L'Assez.
func BuildTriageQuestions(taxonomies map[string]string, hasThread bool, inCooldown bool) map[string]DecisionQuestion {
	if len(taxonomies) == 0 {
		taxonomies = map[string]string{
			"FLASH":   "Actualité chaude courte et factuelle.",
			"ENQUETE": "Dossier de fond documenté ou révélation.",
			"DECRYPT": "Analyse ou décryptage politique/économique.",
		}
	}

	q := map[string]DecisionQuestion{
		"fits_editorial": {
			Type:         "noul",
			Instructions: "Ce sujet correspond-il à la ligne éditoriale de L'Assez (lutte des classes, pouvoir d'achat, attaques/dérives/condamnations de la droite et de l'extrême droite, deux poids deux mesures, répression, médias/milliardaires type Bolloré, racisme/homophobie politique, services publics, scandales sanitaires ou écologiques, anti-impérialisme/Palestine/Afrique/USA) ? OUI si c'est un vrai fait politique, social, médiatique, sanitaire ou idéologique servant cette ligne, même s'il est court. NON si micro-candidature anecdotique (< 3 % sans acte politique majeur), querelle privée ou médiation entre milliardaires sans impact social ou fiscal direct (ex : conflit privé d'actionnaires), actu étrangère périphérique sans lien direct avec la France, la Palestine/Liban, Cuba/Amérique latine, l'Iran/impérialisme US ou le panafricanisme/Françafrique, livre/recueil/exposition rétrospective sans acte politique actuel, teaser ou « ce qu'il faut retenir » d'une rencontre diplomatique sans décision ni annonce concrète, reportage consommation/produits de saison, sport, people, tech gadget, micro-sujet technique de niche ou fait divers isolé sans enjeu systémique.",
		},
		"is_duplicate": {
			Type:         "noul",
			Instructions: "Par rapport aux mémoires éditoriales et au dossier existant fournis, cette dépêche répète-t-elle une information ou un même angle thématique déjà couvert dans les dernières 24 h (ex : deuxième dépêche sur les jets privés de milliardaires ou même mesure déjà couverte) sans événement, vote, sanction ni chiffre inédit significatif ?",
		},
		"has_contradiction": {
			Type:         "noul",
			Instructions: "Ce sujet contredit-il une promesse, déclaration ou chiffre passé présent dans la mémoire éditoriale ?",
		},
		"impact_score": {
			Type:         "score",
			Instructions: "Évalue la force politique, sociale et éditoriale de ce sujet pour L'Assez (un fait chaud et percutant sur nos axes prioritaires mérite 3 même en FLASH ; une dépêche froide, académique, secondaire ou militaire hors zone prioritaire vaut 0 ou 1).",
			Criteria: []string{
				"0 — Hors-ligne, bruit, liveblog d'introduction (« Bienvenue sur ce direct »), homélie ou vœu diplomatique sans décision, catastrophe météo brute sans responsable politique nommé, sport/lifestyle/people, fait divers isolé, sondage sans fait nouveau, source hostile attaquant sans recoupement.",
				"1 — Faible intérêt ou trop loin de nos axes : micro-candidature anecdotique (< 3 % d'intentions de vote), querelle privée entre milliardaires sans impact social ou fiscal direct, actu étrangère périphérique sans lien fort avec nos axes, reprise d'un angle déjà couvert dans les 24 h sans fait nouveau, micro-vie d'appareil locale, tribune froide ou recension académique sans événement chaud, dépêche militaire/guerre régionale sans lien direct avec la France, la Palestine/Liban, Cuba/Amérique latine, l'Iran/impérialisme US ou le panafricanisme, reportage humanitaire/ONG sans cible politique.",
				"2 — Sujet politique ou social secondaire, anecdotique, incomplet ou à faible enjeu immédiat (souvent à écarter).",
				"3 — Bon à très bon sujet chaud, concret et fort sur les axes prioritaires de L'Assez : social/salaires/logement/santé/éducation, 49.3/coupes budgétaires, Macronie/LR/RN/extrême droite (condamnations, dérives, mesures), Bolloré/médias, répression/police, scandale écologique/industriel d'État, Palestine/Gaza/Cisjordanie, Cuba/impérialisme US, Iran/anti-guerre, panafricanisme/Françafrique, même court (FLASH).",
				"4 — Actualité brûlante majeure : crise sociale ou sanitaire grave, passage en force budgétaire, scandale d'État, mort/répression majeure, offensive impérialiste US ou israélienne brûlante (ALERTE).",
			},
		},
		"action": {
			Type:         "choice",
			Instructions: "Quelle décision de routage prendre pour cette dépêche ? Choisis DROP si fits_editorial est NON, si impact_score <= 1, si c'est une micro-candidature anecdotique, une querelle privée de milliardaires, un sujet secondaire hors axes, une intro de liveblog, une homélie, une catastrophe naturelle brute sans cible politique, une tribune froide ou une guerre régionale hors Palestine/Liban/Cuba/Amérique latine/Iran/Afrique. Choisis MERGE_SILENT si le même angle thématique a déjà été couvert dans les dernières 24 h sans fait nouveau concret.",
			Criteria: map[string]string{
				"DROP":           "Rejeter définitivement (fits_editorial=NON, impact_score <= 1, micro-candidature anecdotique, querelle privée de milliardaires, sujet secondaire hors axes, intro de liveblog, tribune froide, catastrophe météo brute, homélie, guerre régionale hors axes).",
				"MERGE_SILENT":   "Fusionner silencieusement dans le dossier existant comme source complémentaire sans publier de nouveau post (même angle thématique déjà couvert dans les dernières 24 h sans fait nouveau concret).",
				"UPDATE_NOW":     "Publier une mise à jour immédiate (vrai rebondissement, chiffre inédit ou contradiction majeure sur un dossier existant).",
				"PUBLISH_NOW":    "Traiter et publier immédiatement (actualité brûlante de niveau 4 à fort impact).",
				"QUEUE_SCHEDULE": "Garder pour rédaction et publication programmée (bon sujet concret de niveau 3, ou niveau 2 vraiment utile).",
			},
		},
		"geo": {
			Type:         "choice",
			Instructions: "Quelle est la zone géographique principale de ce sujet ?",
			Criteria: map[string]string{
				"france":        "France ou impact direct principal en France.",
				"international": "Événement international majeur.",
			},
		},
		"taxonomy": {
			Type:         "choice",
			Instructions: "Quel format éditorial convient le mieux ? Choisis FLASH pour un fait court, incisif ou ponctuel (score < 78). Réserve ALERTE aux crises graves, systémiques, nationales ou bilans multi-sources majeurs (score >= 78 ou scandale d'État).",
			Criteria:     taxonomies,
		},
	}

	if hasThread && inCooldown {
		q["breaks_cooldown"] = DecisionQuestion{
			Type:         "noul",
			Instructions: "Le dossier est actuellement en période de cooldown anti-spam. Ce nouveau développement est-il suffisamment majeur (nouveau chiffre clé, décision officielle, revirement ou démenti) pour casser le cooldown ?",
		}
	}

	return q
}

// EvaluateArticleWithDecision2 transforme une réponse Decision 2 en TriageDecision.
// Si un modèle génératif est explicitement sélectionné (ex: gemini-3.5-flash-lite
// ou gemini-3.8-flash), on appelle directement generateContent en JSON strict.
// Sinon (gemini-decision-2), on appelle d'abord /v1beta/decisions, puis repli
// automatique sur gemini-3.5-flash-lite en cas d'indisponibilité.
func EvaluateArticleWithDecision2(ctx context.Context, apiKey, model, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
	trimmed := strings.TrimSpace(model)
	if trimmed != "" && !strings.HasPrefix(strings.ToLower(trimmed), "gemini-decision") {
		return callTriageJSONWithModel(ctx, apiKey, trimmed, input, taxonomies, hasThread, inCooldown, false)
	}
	questions := BuildTriageQuestions(taxonomies, hasThread, inCooldown)
	resp, err := CallGeminiDecision2(ctx, apiKey, trimmed, input, questions)
	if err == nil {
		return parseDecisionResponse(resp, trimmed), nil
	}
	fallback, fbErr := callTriageJSONWithModel(ctx, apiKey, "gemini-3.5-flash-lite", input, taxonomies, hasThread, inCooldown, true)
	if fbErr == nil {
		return fallback, nil
	}
	return nil, err
}

// EvaluateArticleWithPool évalue une dépêche en tournant sur le pool unifié de
// clés Gemini (avec respect strict du schéma /v1beta/decisions : lecture "noul",
// jamais de "criteria" sur les questions noul), puis repli sur gemini-3.5-flash-lite.
func EvaluateArticleWithPool(ctx context.Context, keys []NamedAPIKey, model, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
	if len(keys) == 0 {
		return nil, fmt.Errorf("aucune clé API Gemini disponible dans le pool")
	}
	trimmed := strings.TrimSpace(model)
	if trimmed == "" {
		trimmed = defaultDecisionModel
	}
	isDecisionModel := strings.HasPrefix(strings.ToLower(trimmed), "gemini-decision")

	var lastErr error
	if isDecisionModel {
		questions := BuildTriageQuestions(taxonomies, hasThread, inCooldown)
		tryDecisionPass := func(pass int, bypassCooldown bool) (*TriageDecision, bool, error) {
			tried := map[int]bool{}
			sawTransient := false
			var passErr error
			for attempt := 0; attempt < len(keys); attempt++ {
				var k NamedAPIKey
				var ok bool
				if bypassCooldown {
					for _, cand := range keys {
						if !tried[cand.Index] && strings.TrimSpace(cand.Key) != "" {
							k, ok = cand, true
							break
						}
					}
				} else {
					k, ok = globalQuota.reserveModelSlot(keys, trimmed, tried)
				}
				if !ok {
					break
				}
				tried[k.Index] = true
				globalQuota.limiterForKey(k.Index, trimmed).Wait()
				resp, err := CallGeminiDecision2(ctx, k.Key, trimmed, input, questions)
				if err == nil {
					return parseDecisionResponse(resp, trimmed), false, nil
				}
				passErr = err
				low := strings.ToLower(err.Error())
				transient := isTransientQuotaOrUnavailableError(err) || strings.Contains(low, "timeout") || strings.Contains(low, "deadline exceeded") || strings.Contains(low, "eof")
				if transient {
					sawTransient = true
				}
				ReportError(ErrorEvent{
					Severity:  "warn",
					Component: "decision2",
					Operation: "call_failed",
					Model:     trimmed,
					KeyIndex:  k.Index,
					Message:   fmt.Sprintf("Passe %d échouée", pass),
					Err:       err,
					Detail:    map[string]any{"pass": pass, "transient": transient},
					NoDiscord: true, // évite le spam tant que le fallback/retry réussit
				})
				if !bypassCooldown {
					if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
						globalQuota.recordSlotFailure(k.Index, trimmed, err)
					} else {
						globalQuota.releaseKey(k.Index, trimmed)
					}
				}
			}
			return nil, sawTransient, passErr
		}

		dec, sawTransient, err := tryDecisionPass(1, false)
		if err == nil {
			return dec, nil
		}
		lastErr = err
		// Seconde tentative sur Decision 2 après courte pause (uniquement sur erreur transitoire).
		if sawTransient && ctx.Err() == nil {
			select {
			case <-time.After(1500 * time.Millisecond):
			case <-ctx.Done():
			}
			if ctx.Err() == nil {
				if dec2, _, err2 := tryDecisionPass(2, true); err2 == nil {
					return dec2, nil
				} else if err2 != nil {
					lastErr = err2
				}
			}
		}
		// Repli ultime sur gemini-3.5-flash-lite uniquement après double passe Decision 2.
		ReportError(ErrorEvent{
			Severity:  "warn",
			Component: "decision2",
			Operation: "fallback_used",
			Model:     "gemini-3.5-flash-lite",
			Message:   "Fallback ultime vers gemini-3.5-flash-lite après 2 passes Decision 2",
			Err:       lastErr,
		})
		fbModel := "gemini-3.5-flash-lite"
		triedFB := map[int]bool{}
		for attempt := 0; attempt < len(keys); attempt++ {
			k, ok := globalQuota.reserveModelSlot(keys, fbModel, triedFB)
			if !ok {
				break
			}
			triedFB[k.Index] = true
			globalQuota.limiterForKey(k.Index, fbModel).Wait()
			dec, err := callTriageJSONWithModel(ctx, k.Key, fbModel, input, taxonomies, hasThread, inCooldown, true)
			if err == nil {
				return dec, nil
			}
			lastErr = err
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(k.Index, fbModel, err)
			} else {
				globalQuota.releaseKey(k.Index, fbModel)
			}
		}
		if lastErr == nil {
			lastErr = fmt.Errorf("toutes les clés du pool sont épuisées ou en cooldown pour %s", trimmed)
		}
		return nil, lastErr
	}

	tried := map[int]bool{}
	for attempt := 0; attempt < len(keys); attempt++ {
		k, ok := globalQuota.reserveModelSlot(keys, trimmed, tried)
		if !ok {
			break
		}
		tried[k.Index] = true
		globalQuota.limiterForKey(k.Index, trimmed).Wait()
		dec, err := callTriageJSONWithModel(ctx, k.Key, trimmed, input, taxonomies, hasThread, inCooldown, false)
		if err == nil {
			return dec, nil
		}
		lastErr = err
		if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
			globalQuota.recordSlotFailure(k.Index, trimmed, err)
		} else {
			globalQuota.releaseKey(k.Index, trimmed)
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("toutes les clés du pool sont épuisées ou en cooldown pour %s", trimmed)
	}
	return nil, lastErr
}

func callFlashLiteTriageFallback(ctx context.Context, apiKey, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
	return callTriageJSONWithModel(ctx, apiKey, "gemini-3.5-flash-lite", input, taxonomies, hasThread, inCooldown, true)
}

func callTriageJSONWithModel(ctx context.Context, apiKey, modelName, input string, taxonomies map[string]string, hasThread, inCooldown, isFallback bool) (*TriageDecision, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("clé API Gemini manquante")
	}
	if strings.TrimSpace(modelName) == "" {
		modelName = "gemini-3.5-flash-lite"
	}
	taxKeys := make([]string, 0, len(taxonomies))
	for k := range taxonomies {
		taxKeys = append(taxKeys, k)
	}
	if len(taxKeys) == 0 {
		taxKeys = []string{"FLASH", "ALERTE", "INFO", "DECRYPTAGE"}
	}

	prompt := fmt.Sprintf(`Tu es le trieur éditorial STRICT de L'Assez (média populaire, gauche sociale, anti-impérialiste, panafricaniste).
Barème obligatoire pour "score" (0 à 100) :
- 0-24 : hors-ligne, intro/stub de liveblog (« Bienvenue sur ce direct »), homélie/vœu diplomatique sans décision, catastrophe météo brute sans responsable politique nommé, sport/lifestyle/people, fait divers isolé, sondage sans fait nouveau, source d'extrême droite attaquant sans recoupement.
- 25-44 : faible intérêt ou trop loin de nos axes : micro-candidature anecdotique (< 3 %% d'intentions de vote), querelle privée entre milliardaires sans impact social ou fiscal direct, actu étrangère périphérique sans lien fort avec nos axes, reprise d'un même angle déjà couvert dans les dernières 24 h sans fait nouveau, tribune froide / recension académique sans événement chaud, dépêche militaire/guerre régionale sans lien direct avec la France, la Palestine/Liban, Cuba/Amérique latine, l'Iran/impérialisme US ou le panafricanisme, reportage humanitaire/ONG sans cible politique, vie d'appareil locale.
- 45-64 : sujet politique ou social secondaire, anecdotique, incomplet ou à faible enjeu immédiat (souvent DROP si hors cœur de ligne).
- 65-82 : bon à très bon sujet CHAUD, concret et fort sur nos axes prioritaires (social/salaires/logement/santé/éducation, 49.3/coupes budgétaires, Macronie/LR/RN/extrême droite, Bolloré/médias, répression/police, scandale écologique/industriel d'État, Palestine/Gaza/Cisjordanie, Cuba/impérialisme US, Iran/anti-guerre, panafricanisme/Françafrique), même court (FLASH).
- 83-100 : actualité brûlante majeure (ALERTE : crise sociale/sanitaire grave, passage en force, mort/répression majeure, agression US ou israélienne brûlante).

Choisis "action": "DROP" si fits_editorial=false, score < 45, micro-candidature anecdotique, querelle privée de milliardaires ou sujet secondaire hors axes. Choisis "MERGE_SILENT" (avec is_duplicate=true) si le même angle thématique a déjà été couvert dans les dernières 24 h sans fait nouveau concret.
Analyse la dépêche ci-dessous et réponds UNIQUEMENT par un objet JSON valide avec ces champs exacts :
{
  "fits_editorial": boolean,
  "is_duplicate": boolean,
  "has_contradiction": boolean,
  "breaks_cooldown": boolean,
  "score": number (0 à 100),
  "action": "DROP" | "MERGE_SILENT" | "UPDATE_NOW" | "PUBLISH_NOW" | "QUEUE_SCHEDULE",
  "geo": "france" | "international",
  "taxonomy": "%s"
}
Contexte dossier existant: %v | Cooldown actif: %v

%s`, strings.Join(taxKeys, `" | "`), hasThread, inCooldown, truncateRunes(input, 9000))

	genCfg := map[string]any{
		"temperature":      0.1,
		"responseMimeType": "application/json",
	}
	if isGemini4Model(modelName) {
		genCfg["thinkingConfig"] = map[string]any{"thinkingLevel": "low"}
		genCfg["maxOutputTokens"] = int32(4096)
	}
	reqBody := map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]any{{"text": prompt}}},
		},
		"generationConfig": genCfg,
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(geminiRESTBase, "/") + "/models/" + modelName + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	resp, err := decisionsHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("flash-lite fallback HTTP %d: %s", resp.StatusCode, truncateRunes(string(body), 200))
	}

	var envelope struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil || len(envelope.Candidates) == 0 || len(envelope.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("réponse flash-lite illisible")
	}
	text := strings.TrimSpace(envelope.Candidates[0].Content.Parts[0].Text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	var out struct {
		FitsEditorial    bool    `json:"fits_editorial"`
		IsDuplicate      bool    `json:"is_duplicate"`
		HasContradiction bool    `json:"has_contradiction"`
		BreaksCooldown   bool    `json:"breaks_cooldown"`
		Score            float64 `json:"score"`
		Action           string  `json:"action"`
		Geo              string  `json:"geo"`
		Taxonomy         string  `json:"taxonomy"`
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		return nil, fmt.Errorf("JSON flash-lite invalide: %w", err)
	}
	score := out.Score
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	action := strings.ToUpper(strings.TrimSpace(out.Action))
	switch action {
	case "DROP", "MERGE_SILENT", "UPDATE_NOW", "PUBLISH_NOW", "QUEUE_SCHEDULE":
	default:
		if !out.FitsEditorial {
			action = "DROP"
		} else if out.IsDuplicate {
			action = "MERGE_SILENT"
		} else if score >= 85 {
			action = "PUBLISH_NOW"
		} else {
			action = "QUEUE_SCHEDULE"
		}
	}
	geo := strings.ToLower(strings.TrimSpace(out.Geo))
	if geo != "international" {
		geo = "france"
	}
	tax := strings.ToUpper(strings.TrimSpace(out.Taxonomy))
	if tax == "" {
		tax = taxKeys[0]
	}
	modelLabel := modelName
	if isFallback {
		modelLabel = modelName + " (fallback)"
	}
	return &TriageDecision{
		FitsEditorial:    out.FitsEditorial,
		FitsProb:         map[bool]float64{true: 0.85, false: 0.15}[out.FitsEditorial],
		IsDuplicate:      out.IsDuplicate,
		DuplicateProb:    map[bool]float64{true: 0.85, false: 0.15}[out.IsDuplicate],
		BreaksCooldown:   out.BreaksCooldown,
		HasContradiction: out.HasContradiction,
		Score:            score,
		Confidence:       0.75,
		Action:           action,
		Geo:              geo,
		Taxonomy:         tax,
		ModelUsed:        modelLabel,
	}, nil
}

func parseDecisionResponse(resp *DecisionResponse, model string) *TriageDecision {
	fits := resp.Answers["fits_editorial"]
	dup := resp.Answers["is_duplicate"]
	brk := resp.Answers["breaks_cooldown"]
	contra := resp.Answers["has_contradiction"]
	impact := resp.Answers["impact_score"]
	action := resp.Answers["action"]
	geo := resp.Answers["geo"]
	tax := resp.Answers["taxonomy"]

	// Convertit la rubrique 0..4 en échelle 0..100.
	score100 := impact.Score * 25.0
	if score100 < 0 {
		score100 = 0
	}
	if score100 > 100 {
		score100 = 100
	}

	fitsProb := fits.noulProb()
	dupProb := dup.noulProb()
	brkProb := brk.noulProb()
	contraProb := contra.noulProb()

	chosenAction := strings.ToUpper(strings.TrimSpace(action.Choice))
	switch chosenAction {
	case "DROP", "MERGE_SILENT", "UPDATE_NOW", "PUBLISH_NOW", "QUEUE_SCHEDULE":
	default:
		if fitsProb < 0.5 {
			chosenAction = "DROP"
		} else if dupProb >= 0.7 {
			chosenAction = "MERGE_SILENT"
		} else if score100 >= 85 {
			chosenAction = "PUBLISH_NOW"
		} else {
			chosenAction = "QUEUE_SCHEDULE"
		}
	}

	chosenGeo := strings.ToLower(strings.TrimSpace(geo.Choice))
	if chosenGeo != "international" {
		chosenGeo = "france"
	}

	if strings.TrimSpace(model) == "" {
		model = defaultDecisionModel
	}

	return &TriageDecision{
		FitsEditorial:    fitsProb >= 0.5,
		FitsProb:         fitsProb,
		IsDuplicate:      dupProb >= 0.65,
		DuplicateProb:    dupProb,
		BreaksCooldown:   brkProb >= 0.70,
		HasContradiction: contraProb >= 0.65,
		Score:            score100,
		Confidence:       impact.Confidence,
		Action:           chosenAction,
		Geo:              chosenGeo,
		Taxonomy:         strings.TrimSpace(tax.Choice),
		ModelUsed:        model,
	}
}
