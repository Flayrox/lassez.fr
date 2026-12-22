package nodes

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const (
	defaultEmbeddingModel = "gemini-embedding-001"
	defaultEmbeddingDim   = 768
)

var embeddingHTTPClient = &http.Client{Timeout: 12 * time.Second}

// EmbeddingEndpointBase peut être surchargé en test (httptest).
var EmbeddingEndpointBase = geminiRESTBase

var (
	reHTMLTags      = regexp.MustCompile(`<[^>]+>`)
	reURLs          = regexp.MustCompile(`(?i)(https?://\S+|www\.\S+)`)
	reRSSPostFooter = regexp.MustCompile(`(?is)\bThe post\b.*?\bappeared first on\b.*$`)
	reSpaces        = regexp.MustCompile(`\s+`)
)

// cleanForEmbedding nettoie le texte brut (HTML, URLs, bruit de tracking, espaces)
// avant calcul d'embedding afin d'améliorer nettement la précision du clustering.
func cleanForEmbedding(text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	s := html.UnescapeString(text)
	s = reHTMLTags.ReplaceAllString(s, " ")
	s = reRSSPostFooter.ReplaceAllString(s, " ")
	s = reURLs.ReplaceAllString(s, " ")
	// Retire les caractères de contrôle invisibles (zero-width, BOM, soft hyphen).
	s = strings.Map(func(r rune) rune {
		switch r {
		case '\u200b', '\u200c', '\u200d', '\u2060', '\ufeff', '\u00ad':
			return -1
		}
		if r == '\u00a0' {
			return ' '
		}
		return r
	}, s)
	s = reSpaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// ComputeEmbedding appelle Google gemini-embedding-001 (taskType CLUSTERING) et
// retourne un vecteur float32 normalisé L2. Si apiKey est vide, retourne nil, nil.
func ComputeEmbedding(ctx context.Context, apiKey, text string) ([]float32, error) {
	cleaned := cleanForEmbedding(text)
	if strings.TrimSpace(apiKey) == "" || cleaned == "" {
		return nil, nil
	}
	payload := map[string]any{
		"model":    "models/" + defaultEmbeddingModel,
		"taskType": "CLUSTERING",
		"content": map[string]any{
			"parts": []map[string]string{{"text": truncateRunes(cleaned, 2000)}},
		},
		"outputDimensionality": defaultEmbeddingDim,
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(EmbeddingEndpointBase, "/") + "/models/" + defaultEmbeddingModel + ":embedContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	resp, err := embeddingHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("embedding HTTP %d: %s", resp.StatusCode, truncateRunes(string(body), 240))
	}

	var parsed struct {
		Embedding struct {
			Values []float32 `json:"values"`
		} `json:"embedding"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Embedding.Values) == 0 {
		return nil, fmt.Errorf("embedding vide")
	}
	return normalizeL2(parsed.Embedding.Values), nil
}

// ComputeEmbeddingPool calcule un embedding via le pool unifié de clés Gemini
// avec rotation automatique en cas de 429 / 503 / erreur réseau et suivi de quota.
func ComputeEmbeddingPool(ctx context.Context, keys []NamedAPIKey, text string) ([]float32, error) {
	cleaned := cleanForEmbedding(text)
	if len(keys) == 0 || cleaned == "" {
		return nil, nil
	}
	var lastErr error
	tried := map[int]bool{}
	for attempt := 0; attempt < len(keys); attempt++ {
		k, ok := globalQuota.reserveModelSlot(keys, defaultEmbeddingModel, tried)
		if !ok {
			break
		}
		tried[k.Index] = true
		vec, err := ComputeEmbedding(ctx, k.Key, cleaned)
		if err == nil {
			return vec, nil
		}
		lastErr = err
		globalQuota.recordSlotFailure(k.Index, defaultEmbeddingModel, err)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("toutes les clés embedding sont épuisées ou en cooldown")
	}
	return nil, lastErr
}

// UpdateCentroidL2 met à jour un centroïde normalisé L2 en moyenne glissante
// puis renormalise le vecteur résultant. count est le nombre d'éléments déjà
// représentés par centroid avant l'ajout de next.
func UpdateCentroidL2(centroid, next []float32, count int) []float32 {
	if len(next) == 0 {
		return centroid
	}
	if len(centroid) == 0 || len(centroid) != len(next) || count <= 0 {
		return normalizeL2(next)
	}
	n := float64(count)
	denom := n + 1.0
	avg := make([]float32, len(next))
	for i := range next {
		avg[i] = float32((float64(centroid[i])*n + float64(next[i])) / denom)
	}
	return normalizeL2(avg)
}

func normalizeL2(vec []float32) []float32 {
	var sum float64
	for _, v := range vec {
		sum += float64(v) * float64(v)
	}
	if sum == 0 {
		return vec
	}
	normVal := float32(math.Sqrt(sum))
	out := make([]float32, len(vec))
	for i, v := range vec {
		out[i] = v / normVal
	}
	return out
}

// EncodeFloat32 sérialise un vecteur float32 en BLOB little-endian compact.
func EncodeFloat32(vec []float32) []byte {
	if len(vec) == 0 {
		return nil
	}
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	return buf
}

// DecodeFloat32 désérialise un BLOB little-endian en vecteur float32.
func DecodeFloat32(blob []byte) []float32 {
	if len(blob) == 0 || len(blob)%4 != 0 {
		return nil
	}
	n := len(blob) / 4
	vec := make([]float32, n)
	for i := 0; i < n; i++ {
		vec[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4:]))
	}
	return vec
}

// CosineSimilarity calcule la similarité cosinus entre deux vecteurs [−1, 1].
func CosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		dot += fa * fb
		na += fa * fa
		nb += fb * fb
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

var frenchStopwords = map[string]struct{}{
	"le": {}, "la": {}, "les": {}, "un": {}, "une": {}, "des": {}, "du": {}, "de": {},
	"et": {}, "en": {}, "au": {}, "aux": {}, "ce": {}, "cet": {}, "cette": {}, "ces": {},
	"par": {}, "pour": {}, "sur": {}, "dans": {}, "avec": {}, "sans": {}, "sous": {},
	"plus": {}, "moins": {}, "est": {}, "sont": {}, "etre": {}, "avoir": {}, "qui": {},
	"que": {}, "quoi": {}, "dont": {}, "mais": {}, "ou": {}, "donc": {}, "car": {},
	"son": {}, "sa": {}, "ses": {}, "leur": {}, "leurs": {}, "elle": {}, "ils": {},
	"elles": {}, "nous": {}, "vous": {}, "tout": {}, "tous": {}, "toute": {}, "toutes": {},
	"pas": {}, "ne": {}, "se": {}, "si": {}, "apres": {}, "avant": {}, "entre": {},
	"contre": {}, "vers": {}, "chez": {}, "face": {}, "faire": {}, "fait": {},
}

func tokenizeNormalized(text string) map[string]struct{} {
	tr := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	clean, _, err := transform.String(tr, strings.ToLower(text))
	if err != nil {
		clean = strings.ToLower(text)
	}
	var b strings.Builder
	b.Grow(len(clean))
	for _, r := range clean {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else {
			b.WriteByte(' ')
		}
	}
	tokens := make(map[string]struct{})
	for _, tok := range strings.Fields(b.String()) {
		if len(tok) < 3 {
			continue
		}
		if _, isStop := frenchStopwords[tok]; isStop {
			continue
		}
		tokens[tok] = struct{}{}
	}
	return tokens
}

// TokenSimilarity calcule un score hybride Jaccard tokens + recouvrement
// (utilisé en fallback déterministe sans clé embedding).
func TokenSimilarity(a, b string) float64 {
	ta := tokenizeNormalized(a)
	tb := tokenizeNormalized(b)
	if len(ta) == 0 || len(tb) == 0 {
		return compareTwoStrings(strings.ToLower(a), strings.ToLower(b))
	}
	inter := 0
	for k := range ta {
		if _, ok := tb[k]; ok {
			inter++
		}
	}
	if inter == 0 {
		return 0
	}
	union := len(ta) + len(tb) - inter
	jaccard := float64(inter) / float64(union)
	minLen := len(ta)
	if len(tb) < minLen {
		minLen = len(tb)
	}
	overlap := float64(inter) / float64(minLen)
	return jaccard*0.65 + overlap*0.35
}

// ScoredMemory associe une entrée de mémoire éditoriale à sa similarité.
type ScoredMemory struct {
	Entry      store.MemoryVectorEntry
	Similarity float64
}

// RankTopMemory trie les souvenirs par similarité sémantique (vecteur si dispo,
// sinon tokens) et retourne les topK plus pertinents.
func RankTopMemory(queryVec []float32, queryText string, entries []store.MemoryVectorEntry, topK int) []ScoredMemory {
	if topK <= 0 || len(entries) == 0 {
		return nil
	}
	scored := make([]ScoredMemory, 0, len(entries))
	for _, e := range entries {
		var sim float64
		minSim := 0.28
		if len(queryVec) > 0 && len(e.Embedding) > 0 {
			sim = CosineSimilarity(queryVec, DecodeFloat32(e.Embedding))
			minSim = 0.72
		} else {
			sim = TokenSimilarity(queryText, e.Headline+" "+e.Body)
		}
		if sim >= minSim {
			scored = append(scored, ScoredMemory{Entry: e, Similarity: sim})
		}
	}
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Similarity > scored[j].Similarity
	})
	if len(scored) > topK {
		scored = scored[:topK]
	}
	return scored
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}
