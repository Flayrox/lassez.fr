package nodes

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// RankTopPositiveExamples sélectionne les topK posts modèles du même format les plus
// pertinents (0.70 dense + 0.30 lexical si vecteurs présents, sinon lexical pur),
// sans jamais tout jeter car il s'agit de modèles de STYLE du même format.
func RankTopPositiveExamples(queryVec []float32, queryText string, list []store.PositiveExample, topK int) []store.PositiveExample {
	if topK <= 0 || len(list) == 0 {
		return nil
	}
	type scored struct {
		ex    store.PositiveExample
		score float64
	}
	items := make([]scored, 0, len(list))
	for _, ex := range list {
		lex := TokenSimilarity(queryText, ex.Headline+" "+ex.Body)
		sc := lex
		if len(queryVec) > 0 && len(ex.Embedding) > 0 {
			vec := DecodeFloat32(ex.Embedding)
			if len(vec) == len(queryVec) {
				dense := CosineSimilarity(queryVec, vec)
				sc = 0.70*dense + 0.30*lex
			}
		}
		items = append(items, scored{ex: ex, score: sc})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].score != items[j].score {
			return items[i].score > items[j].score
		}
		return items[i].ex.ID > items[j].ex.ID
	})
	if len(items) > topK {
		items = items[:topK]
	}
	out := make([]store.PositiveExample, len(items))
	for i, it := range items {
		out[i] = it.ex
	}
	return out
}

// FormatPositiveExamplesBlock formate les posts modèles validés « ⭐ Post modèle »
// pour injection Dynamic Few-Shot juste avant la rédaction.
func FormatPositiveExamplesBlock(list []store.PositiveExample) string {
	if len(list) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("\n\nPOSTS VALIDÉS « ⭐ MODÈLE » PAR LA RÉDACTION (imite ce niveau de clarté, ce rythme et ce ton, JAMAIS le contenu) :\n")
	for i, ex := range list {
		sb.WriteString(fmt.Sprintf("--- MODÈLE %d ---\nTitre : %s\n%s\n", i+1, strings.TrimSpace(ex.Headline), strings.TrimSpace(ex.Body)))
	}
	return sb.String()
}

// BackfillMissingPositiveExampleEmbeddings calcule en arrière-plan les vecteurs 768-dim
// manquants des posts modèles validés (ex: seed initial).
func BackfillMissingPositiveExampleEmbeddings(ctx context.Context, client *store.Client, resolver *config.Resolver) (int, error) {
	if client == nil || resolver == nil {
		return 0, nil
	}
	missing, err := client.ListPositiveExamplesWithoutEmbedding(50)
	if err != nil || len(missing) == 0 {
		return 0, err
	}
	keyPool := GeminiAPIKeyPool(resolver, "editor")
	if len(keyPool) == 0 {
		return 0, nil
	}
	updated := 0
	for _, ex := range missing {
		if ctx.Err() != nil {
			break
		}
		txt := cleanForEmbedding(strings.TrimSpace(ex.Headline) + "\n" + strings.TrimSpace(ex.Body))
		if txt == "" {
			continue
		}
		cCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
		vec, embErr := ComputeEmbeddingPool(cCtx, keyPool, txt)
		cancel()
		if embErr != nil || len(vec) == 0 {
			continue
		}
		if uErr := client.UpdatePositiveExampleEmbedding(ex.ID, EncodeFloat32(vec)); uErr == nil {
			updated++
		}
	}
	return updated, nil
}
