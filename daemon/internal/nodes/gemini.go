package nodes

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"gopkg.in/yaml.v3"
)

var (
	secretsFileMu sync.RWMutex
	secretsFile   string
)

// SetSecretsFile indique à nodes le chemin exact de .secrets.yaml géré par l'API.
func SetSecretsFile(path string) {
	secretsFileMu.Lock()
	secretsFile = strings.TrimSpace(path)
	secretsFileMu.Unlock()
}

// MaskAPIKey masque une clé API pour l'affichage (jamais de clé brute exposée).
func MaskAPIKey(key string) string {
	k := strings.TrimSpace(key)
	if len(k) <= 10 {
		return "***"
	}
	return k[:6] + "..." + k[len(k)-4:]
}

// NamedAPIKey associe une clé Gemini à son numéro (1, 2, 3, 4...).
type NamedAPIKey struct {
	Index int
	Key   string
}

// GeminiPaidAPIKey retourne la clé Gemini payante dédiée (GEMINI_PAID_API_KEY)
// utilisée exclusivement pour les capacités payantes comme Google Search grounding natif.
// Elle est volontairement isolée du pool gratuit (GEMINI_API_KEY_1..N) pour limiter les coûts.
func GeminiPaidAPIKey() string {
	return strings.TrimSpace(os.Getenv("GEMINI_PAID_API_KEY"))
}

// envGeminiKeyPool lit les variables d'environnement GEMINI_API_KEY_1..20, dédupliquées.
func envGeminiKeyPool() []NamedAPIKey {
	seen := map[string]bool{}
	pool := make([]NamedAPIKey, 0, 4)
	for i := 1; i <= 20; i++ {
		k := strings.TrimSpace(os.Getenv(fmt.Sprintf("GEMINI_API_KEY_%d", i)))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		pool = append(pool, NamedAPIKey{Index: i, Key: k})
	}
	return pool
}

// secretsGeminiKeyPool lit la liste geminiApiKeys depuis resolver.Settings()
// (si présente) ou directement depuis .secrets.yaml (sans jamais logger les clés).
func secretsGeminiKeyPool(resolver *config.Resolver) []string {
	if resolver != nil {
		if settings, err := resolver.Settings(); err == nil && settings != nil {
			if raw, ok := settings["geminiApiKeys"]; ok && raw != nil {
				if keys := extractStringSlice(raw); len(keys) > 0 {
					return keys
				}
			}
		}
	}
	secretsFileMu.RLock()
	path := secretsFile
	secretsFileMu.RUnlock()
	candidates := make([]string, 0, 3)
	if path != "" {
		candidates = append(candidates, path)
	}
	candidates = append(candidates,
		filepath.Join("config", ".secrets.yaml"),
		filepath.Join("daemon", "config", ".secrets.yaml"),
	)
	for _, p := range candidates {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var doc struct {
			GeminiAPIKeys []string `yaml:"geminiApiKeys"`
		}
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			continue
		}
		if keys := extractStringSlice(doc.GeminiAPIKeys); len(keys) > 0 {
			return keys
		}
	}
	return nil
}

func extractStringSlice(v any) []string {
	out := make([]string, 0)
	seen := map[string]bool{}
	add := func(s string) {
		k := strings.TrimSpace(s)
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		out = append(out, k)
	}
	switch t := v.(type) {
	case []string:
		for _, s := range t {
			add(s)
		}
	case []any:
		for _, item := range t {
			if s, ok := item.(string); ok {
				add(s)
			}
		}
	}
	return out
}

// GeminiAPIKeyPool retourne toutes les clés Gemini disponibles en fusionnant
// GEMINI_API_KEY_1..20 et geminiApiKeys (.secrets.yaml / settings), dédupliquées
// et indexées séquentiellement 1..N. En l'absence de pool, retombe sur
// GeminiAPIKey comme clé #1.
func GeminiAPIKeyPool(resolver *config.Resolver, nodeType string) []NamedAPIKey {
	seen := map[string]bool{}
	pool := make([]NamedAPIKey, 0, 8)
	appendKey := func(k string) {
		k = strings.TrimSpace(k)
		if k == "" || seen[k] {
			return
		}
		seen[k] = true
		pool = append(pool, NamedAPIKey{Index: len(pool) + 1, Key: k})
	}
	for _, entry := range envGeminiKeyPool() {
		appendKey(entry.Key)
	}
	for _, k := range secretsGeminiKeyPool(resolver) {
		appendKey(k)
	}
	if len(pool) > 0 {
		return pool
	}
	if single := strings.TrimSpace(GeminiAPIKey(resolver, nodeType)); single != "" {
		return []NamedAPIKey{{Index: 1, Key: single}}
	}
	return nil
}

// GeminiAPIKey résout la clé API Gemini pour un nœud du pipeline, dans cet
// ordre :
//  1. Override par nœud dans le graphe du pipeline (pipelineGraphJson) ;
//  2. Variable d'environnement dédiée GEMINI_DAEMON_API_KEY ;
//  3. Secrets studio (daemon/config/.secrets.yaml → champ geminiApiKey, écrit
//     par le studio via Système → Clé API Gemini) ;
//  4. Ancienne variable GEMINI_API_KEY (repli de compatibilité) ;
//  5. Première clé du pool GEMINI_API_KEY_1..20 (repli unifié).
//
// La clé du daemon est volontairement séparée de celle utilisée par les
// autres consommateurs (SEO, studio-ai, GEMINI_API_KEY) : la variable dédiée
// prime sur le champ studio pour garantir que le daemon ne consomme jamais la
// clé des autres usages, même si quelqu'un remplit le champ dans l'interface.
func GeminiAPIKey(resolver *config.Resolver, nodeType string) string {
	// 1. Override par nœud dans le graphe (priorité absolue).
	if resolver != nil {
		if v, ok := resolver.GraphOverride(nodeType, "geminiApiKey"); ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	// 2. Clé dédiée du daemon (environnement).
	if k := strings.TrimSpace(os.Getenv("GEMINI_DAEMON_API_KEY")); k != "" {
		return k
	}
	// 3. Clé dans la config (geminiApiKey, gérée par le Studio).
	if resolver != nil {
		if settings, err := resolver.Settings(); err == nil && settings != nil {
			if s, ok := settings["geminiApiKey"].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	// 4. Repli de compatibilité.
	if k := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); k != "" {
		return k
	}
	// 5. Repli unifié sur le pool GEMINI_API_KEY_1..20.
	if pool := envGeminiKeyPool(); len(pool) > 0 {
		return pool[0].Key
	}
	return ""
}

// VertexAIConfig résout le secours Vertex AI pour un nœud du pipeline : le
// compte de service Google Cloud vient des secrets studio (daemon/config/
// .secrets.yaml → champs vertexServiceAccount + vertexRegion, écrits par le
// studio via Système → Vertex AI (secours)). Le project_id est extrait du JSON
// du compte de service ; la région par défaut est « global » (endpoint global).
// Retourne nil si aucun compte de service n'est configuré (pas de secours).
func VertexAIConfig(resolver *config.Resolver) *vertexConfig {
	if resolver == nil {
		return nil
	}
	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return nil
	}
	sa, _ := settings["vertexServiceAccount"].(string)
	if strings.TrimSpace(sa) == "" {
		return nil
	}
	region, _ := settings["vertexRegion"].(string)
	if region == "" {
		region = "global"
	}
	var parsed struct {
		ProjectID string `json:"project_id"`
	}
	project := ""
	if err := json.Unmarshal([]byte(sa), &parsed); err == nil {
		project = parsed.ProjectID
	}
	return &vertexConfig{ProjectID: project, Region: region, ServiceAccountJSON: sa}
}

// pipelineGraphNodeEnabled indique si un nœud du graphe (config.yaml, section
// pipeline → graphJson, éditée via l'Atelier) est actif. Un nœud absent du
// graphe ou sans champ "enabled" est considéré actif (défaut graph). Sert à
// savoir si un nœud aval prendra le relais (ex: le Média sort les brouillons
// de DRAFTED → PENDING) et à router les statuts en conséquence.
func pipelineGraphNodeEnabled(resolver *config.Resolver, nodeType string) bool {
	if resolver == nil {
		return true
	}
	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return true
	}
	graphStr, _ := settings["pipelineGraphJson"].(string)
	if strings.TrimSpace(graphStr) == "" || graphStr == "{}" || graphStr == "[]" {
		return true
	}
	var graph struct {
		Nodes []struct {
			Type    string `json:"type"`
			Enabled *bool  `json:"enabled"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(graphStr), &graph); err != nil || len(graph.Nodes) == 0 {
		return true
	}
	for _, n := range graph.Nodes {
		if n.Type == nodeType {
			return n.Enabled == nil || *n.Enabled
		}
	}
	return true
}

// GoogleCSEConfig résout les identifiants de la recherche d'images officielle
// Google (Custom Search JSON API) depuis les secrets studio (daemon/config/
// .secrets.yaml → champs googleCseApiKey + googleCseId, écrits par le studio via
// Système → Recherche d'images). Gratuit : 100 requêtes/jour. Retourne deux
// chaînes vides si rien n'est configuré (le nœud média retombe alors sur
// Wikimedia Commons).
func GoogleCSEConfig(resolver *config.Resolver) (apiKey, cseID string) {
	if resolver == nil {
		return "", ""
	}
	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return "", ""
	}
	apiKey, _ = settings["googleCseApiKey"].(string)
	cseID, _ = settings["googleCseId"].(string)
	return strings.TrimSpace(apiKey), strings.TrimSpace(cseID)
}

// geminiRateLimiter limite le nombre d'appels Gemini par minute, pour rester
// sous le quota (free tier : ~15 requêtes/min/modèle). C'est un verrou global
// partagé par tous les nœuds IA : le quota est par compte, pas par nœud.
type geminiRateLimiter struct {
	mu         sync.Mutex
	interval   time.Duration // espace minimum entre deux appels
	lastCall   time.Time
}

func newGeminiRateLimiter(maxPerMinute int) *geminiRateLimiter {
	if maxPerMinute < 1 {
		maxPerMinute = 12 // défaut prudent : 12 req/min, sous le free tier (15)
	}
	return &geminiRateLimiter{
		interval: time.Duration(float64(time.Minute) / float64(maxPerMinute)),
	}
}

// Wait bloque jusqu'à ce que l'appel suivant soit autorisé.
func (r *geminiRateLimiter) Wait() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.lastCall.IsZero() {
		r.lastCall = time.Now()
		return
	}
	elapsed := time.Since(r.lastCall)
	if elapsed < r.interval {
		time.Sleep(r.interval - elapsed)
	}
	r.lastCall = time.Now()
}

// isQuotaError détecte les erreurs 429 (quota dépassé) pour ne pas marquer
// les sujets comme REJECTED_ERROR : ils doivent simplement attendre le
// prochain cycle.
func isQuotaError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "quota") ||
		strings.Contains(msg, "rate limit") ||
		strings.Contains(msg, "resource has been exhausted") ||
		strings.Contains(msg, "resource_exhausted")
}

// isDailyQuotaError distingue un épuisement réel du quota journalier (RPD)
// d'un simple rate-limit par minute (RPM 429) ou d'une surcharge temporaire (503).
func isDailyQuotaError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	// Un 503 / UNAVAILABLE n'est jamais un épuisement journalier.
	if strings.Contains(msg, "503") || strings.Contains(msg, "unavailable") || strings.Contains(msg, "overloaded") {
		return false
	}
	// Signaux explicites d'un quota RPM transitoire (à ne pas confondre avec RPD).
	isRPMOnly := (strings.Contains(msg, "perminute") || strings.Contains(msg, "per minute") || strings.Contains(msg, "rpm")) &&
		!(strings.Contains(msg, "perday") || strings.Contains(msg, "per day") || strings.Contains(msg, "per_day") || strings.Contains(msg, "daily"))
	if isRPMOnly {
		return false
	}
	return strings.Contains(msg, "perday") ||
		strings.Contains(msg, "per day") ||
		strings.Contains(msg, "per_day") ||
		strings.Contains(msg, "requestsperday") ||
		strings.Contains(msg, "daily quota") ||
		strings.Contains(msg, "daily limit") ||
		strings.Contains(msg, "quota exceeded for metric: generativelanguage.googleapis.com/generate_requests_per_model_per_day")
}

// isTransientQuotaOrUnavailableError détecte les erreurs transitoires (RPM 429, 503,
// UNAVAILABLE, surcharge) qui méritent un cooldown court (~65s) sans empoisonner le RPD.
func isTransientQuotaOrUnavailableError(err error) bool {
	if err == nil || isDailyQuotaError(err) {
		return false
	}
	msg := strings.ToLower(err.Error())
	return isQuotaError(err) ||
		strings.Contains(msg, "503") ||
		strings.Contains(msg, "unavailable") ||
		strings.Contains(msg, "overloaded") ||
		strings.Contains(msg, "high demand")
}

// maxItemsPerCycle lit la limite de sujets traités par cycle (maxItemsPerCycle),
// pour ne pas vider tout le backlog en un seul passage (quota + temps réel).
// Défaut : 10.
func maxItemsPerCycle(resolver *config.Resolver, nodeType string, def int) int {
	if def <= 0 {
		def = 10
	}
	if resolver == nil {
		return def
	}
	// 1. Réglage de nœud (maxItemsPerCycle) ou clé globale du même nom.
	if v := resolver.GetEffectiveParam(nodeType, "maxItemsPerCycle", nil); v != nil {
		if n := int(toFloat64(v, float64(def))); n > 0 {
			return n
		}
	}
	// 2. Clé globale aplatie maxArticles (= ingestion.maxArticlesPerScan, le
	//    "Maximum d'articles par passage" du studio — Sources/Atelier).
	if settings, err := resolver.Settings(); err == nil && settings != nil {
		if n := int(toFloat64(settings["maxArticles"], 0)); n > 0 {
			return n
		}
	}
	return def
}
