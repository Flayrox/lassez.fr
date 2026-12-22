package nodes

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const (
	correctionDenseThreshold   = 0.72
	correctionLexicalThreshold = 0.22
)

// RankTopCorrections sélectionne les corrections humaines (« Avant / Après »)
// les plus proches du sujet courant (cosinus >= 0.72, ou repli lexical >= 0.22).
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
		if before != "" && after != "" {
			sb.WriteString(fmt.Sprintf("- Avant : « %s » -> Après : « %s »", before, after))
		} else if after != "" {
			sb.WriteString(fmt.Sprintf("- À privilégier : « %s »", after))
		} else {
			continue
		}
		if r := strings.TrimSpace(ec.Reason); r != "" {
			sb.WriteString(fmt.Sprintf(" (Raison : %s)", truncateRunes(r, 180)))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}
