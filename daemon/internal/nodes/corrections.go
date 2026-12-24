package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const (
	// 0.84 : les embeddings de ce modèle collent ~0.78-0.83 sur des sujets sans
	// rapport ; en dessous de 0.84, seules de vieilles corrections générales
	// remontaient (bruit). Les retours bien ciblés (sujet proche) sont >= 0.88.
	correctionDenseThreshold   = 0.84
	correctionLexicalThreshold = 0.22
)

// CorrectionEmbeddingText est le texte canonique vectorisé pour une correction
// (source unique pour le calcul initial côté Discord et le backfill).
func CorrectionEmbeddingText(ec store.EditorialCorrection) string {
	return strings.TrimSpace(ec.BeforeHeadline + "\n" + ec.AfterHeadline + "\n" + ec.Reason)
}

// RankTopCorrections sélectionne les corrections humaines (« Avant / Après »)
// les plus proches du sujet courant (cosinus >= correctionDenseThreshold, ou repli lexical >= 0.22).
func RankTopCorrections(queryVec []float32, queryText string, list []store.EditorialCorrection, topK int) []store.EditorialCorrection {
	if topK <= 0 || len(list) == 0 {
		return nil
	}
	type scored struct {
		ec  store.EditorialCorrection
		sim float64
	}
	var hits []scored
	for _, ec := range list {
		var sim float64
		if len(queryVec) > 0 && len(ec.Embedding) > 0 {
			vec := DecodeFloat32(ec.Embedding)
			if len(vec) == len(queryVec) {
				sim = CosineSimilarity(queryVec, vec)
				if sim < correctionDenseThreshold {
					continue
				}
			} else {
				continue
			}
		} else {
			doc := ec.BeforeHeadline + " " + ec.AfterHeadline + " " + ec.Reason
			sim = TokenSimilarity(queryText, doc)
			if sim < correctionLexicalThreshold {
				continue
			}
		}
		hits = append(hits, scored{ec: ec, sim: sim})
	}
	if len(hits) == 0 {
		return nil
	}
	sort.SliceStable(hits, func(i, j int) bool {
		return hits[i].sim > hits[j].sim
	})
	if len(hits) > topK {
		hits = hits[:topK]
	}
	out := make([]store.EditorialCorrection, len(hits))
	for i, h := range hits {
		out[i] = h.ec
	}
	return out
}

// FormatCorrectionsBlock formate les corrections retenues en bloc sobre pour la rédaction.
func FormatCorrectionsBlock(list []store.EditorialCorrection) string {
	if len(list) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("\n\nCORRECTIONS PASSÉES DE LA RÉDACTION (ne refais pas ces erreurs) :\n")
	for _, ec := range list {
		before := truncateRunes(strings.TrimSpace(ec.BeforeHeadline), 180)
		after := truncateRunes(strings.TrimSpace(ec.AfterHeadline), 180)
		reason := strings.TrimSpace(ec.Reason)
		switch {
		case before != "" && after != "" && before != after:
			sb.WriteString(fmt.Sprintf("- Avant : « %s » -> Après : « %s »", before, after))
		case before != "" && reason != "":
			// Retour sans nouveau titre : la raison est la vraie règle, le
			// titre sert seulement de contexte (évite « Avant X -> Après X »).
			sb.WriteString(fmt.Sprintf("- Sur « %s » : %s\n", before, truncateRunes(reason, 240)))
			continue
		case after != "":
			sb.WriteString(fmt.Sprintf("- À privilégier : « %s »", after))
		default:
			continue
		}
		if reason != "" {
			sb.WriteString(fmt.Sprintf(" (Raison : %s)", truncateRunes(reason, 180)))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// isVisualFeedbackCorrection indique un retour qui ne porte que sur le visuel
// (titre et corps inchangés, raison qui parle d'image/photo) : il est déjà
// transmis au sélecteur d'images, inutile de le passer à la rédaction.
func isVisualFeedbackCorrection(ec store.EditorialCorrection) bool {
	if strings.TrimSpace(ec.BeforeHeadline) != strings.TrimSpace(ec.AfterHeadline) {
		return false
	}
	if strings.TrimSpace(ec.BeforeBody) != strings.TrimSpace(ec.AfterBody) {
		return false
	}
	low := strings.ToLower(ec.Reason)
	for _, kw := range []string{"image", "photo", "visuel", "illustration"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

// FormatHotContextBlock formate les notes d'actu chaude (7 jours) comme post-it de rédac
// toujours visibles par Hydrogen/Helium et DeskBrain.
func FormatHotContextBlock(notes []store.EditorialNote) string {
	if len(notes) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("\n\nNOTES D'ACTU CHAUDE DE LA RÉDACTION (post-it 7j, utilise-les uniquement quand le sujet est lié ; vérifie aussi les mensonges ou sous-estimations récurrents) :\n")
	for _, n := range notes {
		title := truncateRunes(strings.TrimSpace(n.Title), 100)
		content := truncateRunes(strings.TrimSpace(n.Content), 320)
		if title != "" {
			sb.WriteString(fmt.Sprintf("- %s : %s\n", title, content))
		} else if content != "" {
			sb.WriteString(fmt.Sprintf("- %s\n", content))
		}
	}
	return sb.String()
}

// BackfillMissingCorrectionEmbeddings calcule en arrière-plan les vecteurs 768-dim
// manquants dans daemon_editorial_corrections.
func BackfillMissingCorrectionEmbeddings(ctx context.Context, client *store.Client, resolver *config.Resolver) (int, error) {
	if client == nil || resolver == nil {
		return 0, nil
	}
	missing, err := client.ListCorrectionsMissingEmbeddings(50)
	if err != nil || len(missing) == 0 {
		return 0, err
	}
	keyPool := GeminiAPIKeyPool(resolver, "editor")
	if len(keyPool) == 0 {
		return 0, nil
	}
	updated := 0
	for _, ec := range missing {
		select {
		case <-ctx.Done():
			return updated, ctx.Err()
		default:
		}
		embedText := CorrectionEmbeddingText(ec)
		if embedText == "" {
			continue
		}
		eCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		vec, eErr := ComputeEmbeddingPool(eCtx, keyPool, embedText)
		cancel()
		if eErr == nil && len(vec) > 0 {
			if uErr := client.UpdateEditorialCorrectionEmbedding(ec.ID, EncodeFloat32(vec)); uErr == nil {
				updated++
			}
		}
	}
	return updated, nil
}

// DeskContextClassification indique comment ranger un message libre envoyé dans #desk-contexte.
type DeskContextClassification struct {
	Kind       string `json:"kind"` // "hot_context" | "permanent_rule" | "both"
	Title      string `json:"title"`
	Recurrence string `json:"recurrence"` // réflexe durable si pattern récurrent (ex: sous-estimation des manifs)
}

func heuristicClassifyDeskContext(text string) DeskContextClassification {
	low := strings.ToLower(strings.TrimSpace(text))
	hotHints := []string{"manif", "décembre", "decembre", "hier", "aujourd'hui", "ce matin", "semaine", "en cours", "ministre", "intérieur", "interieur", "préfecture", "prefecture", "gaza", "projet de loi", "73k", "73 000", "70k", "70 000"}
	ruleHints := []string{"toujours", "jamais", "évite", "evite", "arrête", "arrete", "style", "ton ", "angle", "cadrage", "ne mets pas", "ne cite", "point d'interrogation", "titre", "sous-estim", "mensonge", "récurrent", "recurrent", "systématique", "systematique"}
	isHot := false
	for _, h := range hotHints {
		if strings.Contains(low, h) {
			isHot = true
			break
		}
	}
	isRule := false
	for _, r := range ruleHints {
		if strings.Contains(low, r) {
			isRule = true
			break
		}
	}
	title := truncateRunes(strings.TrimSpace(text), 72)
	if isHot && isRule {
		return DeskContextClassification{Kind: "both", Title: title, Recurrence: strings.TrimSpace(text)}
	}
	if isHot {
		return DeskContextClassification{Kind: "hot_context", Title: title}
	}
	return DeskContextClassification{Kind: "permanent_rule", Title: title}
}

// ClassifyDeskContext classe un message libre de #desk-contexte en note chaude (7j),
// règle durable, ou les deux (si un mensonge/pattern récurrent est signalé).
func ClassifyDeskContext(ctx context.Context, keyPool []NamedAPIKey, text string, resolver *config.Resolver) DeskContextClassification {
	clean := strings.TrimSpace(text)
	if clean == "" {
		return DeskContextClassification{Kind: "permanent_rule"}
	}
	if len(keyPool) == 0 {
		return heuristicClassifyDeskContext(clean)
	}
	schema := map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"kind":       map[string]any{"type": "STRING", "enum": []string{"hot_context", "permanent_rule", "both"}},
			"title":      map[string]any{"type": "STRING"},
			"recurrence": map[string]any{"type": "STRING"},
		},
		"required": []string{"kind", "title"},
	}
	sys := "Tu classes une note envoyée par le rédacteur en chef de L'Assez.\n" +
		"- hot_context : info d'actualité chaude valable ~7 jours (un événement précis, un chiffre de manif récent, un contexte du moment).\n" +
		"- permanent_rule : règle de style, de ton, d'angle ou de ligne éditoriale durable.\n" +
		"- both : actu chaude qui illustre aussi un pattern/mensonge récurrent (ex : ministère de l'Intérieur qui sous-estime systématiquement les manifestants, mensonge ministériel répété). Dans ce cas, résume en 1 phrase le réflexe durable dans recurrence."
	k, m, ok := ReserveSlot(keyPool, "gemini-3.5-flash-lite")
	if !ok {
		return heuristicClassifyDeskContext(clean)
	}
	cCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	globalQuota.limiterForKey(k.Index, m).Wait()
	out, err := callGemini(cCtx, geminiParams{
		apiKey:            k.Key,
		model:             m,
		system:            sys,
		user:              clean,
		temperature:       0.1,
		maxTokens:         300,
		thinkingBudget:    0,
		search:            false,
		noInlineFallbacks: true,
		responseSchema:    schema,
		vertex:            VertexAIConfig(resolver),
	})
	if err != nil || strings.TrimSpace(out) == "" {
		if err != nil {
			globalQuota.releaseKey(k.Index, m)
		}
		return heuristicClassifyDeskContext(clean)
	}
	var parsed DeskContextClassification
	if err := json.Unmarshal([]byte(stripMarkdownFences(out)), &parsed); err != nil {
		return heuristicClassifyDeskContext(clean)
	}
	switch parsed.Kind {
	case "hot_context", "permanent_rule", "both":
	default:
		return heuristicClassifyDeskContext(clean)
	}
	if strings.TrimSpace(parsed.Title) == "" {
		parsed.Title = truncateRunes(clean, 72)
	}
	return parsed
}
