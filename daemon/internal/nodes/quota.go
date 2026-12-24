package nodes

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

const transientSlotCooldown = 65 * time.Second

// QuotaStore persiste les compteurs quotidiens Gemini (ex: SQLite).
type QuotaStore interface {
	GetQuotaUsage(day string) (map[string]int, error)
	SetQuotaUsage(day string, keyIndex int, model string, count int) error
}

var pacificLoc = func() *time.Location {
	if loc, err := time.LoadLocation("America/Los_Angeles"); err == nil {
		return loc
	}
	return time.FixedZone("PST", -8*3600)
}()

// ModelSpec décrit un modèle Gemini de façon canonique (SSOT backend + /api/quotas).
type ModelSpec struct {
	ID             string `json:"id"`
	Label          string `json:"label"`
	Role           string `json:"role"`
	RPM            int    `json:"rpm"`
	RPD            int    `json:"rpd"`
	EditorialOrder int    `json:"editorial_order,omitempty"`
}

// ModelCatalog est la source unique de vérité des modèles, rôles et plafonds prudents AI Studio.
// Hiérarchie rédactionnelle validée sur 340 simulations : Hydrogen (low) -> Helium (low) -> 3.8 Flash.
var ModelCatalog = []ModelSpec{
	{ID: "gemini-4-hydrogen", Label: "Gemini 4 Hydrogen", Role: "Rédaction #1", RPM: 4, RPD: 20, EditorialOrder: 1},
	{ID: "gemini-helium", Label: "Gemini Helium", Role: "Rédaction #2", RPM: 4, RPD: 20, EditorialOrder: 2},
	{ID: "gemini-3.8-flash", Label: "Gemini 3.8 Flash", Role: "Rédaction #3", RPM: 4, RPD: 20, EditorialOrder: 3},
	{ID: "gemini-decision-2", Label: "Decision 2", Role: "Tri v2", RPM: 180, RPD: 9500},
	{ID: "gemini-embedding-001", Label: "Embedding 001", Role: "Clustering", RPM: 80, RPD: 950},
	{ID: "gemini-3.5-flash-lite", Label: "Flash Lite 3.5", Role: "Assistant & Vision", RPM: 12, RPD: 480},
}

var (
	modelSpecByID      = buildModelSpecIndex()
	defaultModelQuotas = buildDefaultModelQuotas()
	editorialPoolOrder = buildEditorialPoolOrder()
	snapshotModelOrder = buildSnapshotModelOrder()
)

func buildModelSpecIndex() map[string]ModelSpec {
	out := make(map[string]ModelSpec, len(ModelCatalog))
	for _, spec := range ModelCatalog {
		out[strings.ToLower(spec.ID)] = spec
	}
	return out
}

func buildDefaultModelQuotas() map[string]modelQuota {
	out := make(map[string]modelQuota, len(ModelCatalog))
	for _, spec := range ModelCatalog {
		out[strings.ToLower(spec.ID)] = modelQuota{RPM: spec.RPM, RPD: spec.RPD}
	}
	return out
}

func buildEditorialPoolOrder() []string {
	out := make([]string, 0, 3)
	for _, spec := range ModelCatalog {
		if spec.EditorialOrder > 0 {
			out = append(out, spec.ID)
		}
	}
	return out
}

func buildSnapshotModelOrder() []string {
	out := make([]string, 0, len(ModelCatalog))
	for _, spec := range ModelCatalog {
		out = append(out, spec.ID)
	}
	return out
}

func modelMeta(id string) (label, role string) {
	if spec, ok := modelSpecByID[strings.ToLower(strings.TrimSpace(id))]; ok {
		return spec.Label, spec.Role
	}
	return id, "IA"
}

// modelQuota définit les garde-fous prudents sous les plafonds réels AI Studio.
type modelQuota struct {
	RPM int
	RPD int
}

type quotaSlot struct {
	Key   NamedAPIKey
	Model string
}

const (
	model503Window   = 30 * time.Second
	model503Cooldown = 60 * time.Second
)

type quotaTracker struct {
	mu             sync.Mutex
	day            string
	counts         map[string]int         // "keyIdx:model" -> nb d'appels du jour (Pacific Time)
	cooldowns      map[string]time.Time   // "keyIdx:model" -> fin du cooldown transitoire (RPM 429 / 503)
	model503Hits   map[string][]time.Time // model -> horodatages récents de 503
	modelCooldowns map[string]time.Time   // model -> backoff global temporaire si >=2 clés en 503
	limiters       map[string]*geminiRateLimiter
	store          QuotaStore
}

var globalQuota = &quotaTracker{
	counts:         map[string]int{},
	cooldowns:      map[string]time.Time{},
	model503Hits:   map[string][]time.Time{},
	modelCooldowns: map[string]time.Time{},
	limiters:       map[string]*geminiRateLimiter{},
}

// QuotaSlotStatus décrit l'état instantané d'un couple (clé #i, modèle).
type QuotaSlotStatus struct {
	KeyIndex      int    `json:"key_index"`
	Model         string `json:"model"`
	Label         string `json:"label"`
	Role          string `json:"role"`
	Used          int    `json:"used"`
	Limit         int    `json:"limit"`
	Remaining     int    `json:"remaining"`
	Exhausted     bool   `json:"exhausted"`
	InCooldown    bool   `json:"in_cooldown"`
	CooldownUntil string `json:"cooldown_until,omitempty"`
}

// QuotaModelTotal agrège l'usage quotidien sur toutes les clés pour un modèle.
type QuotaModelTotal struct {
	Model     string `json:"model"`
	Label     string `json:"label"`
	Role      string `json:"role"`
	Used      int    `json:"used"`
	Limit     int    `json:"limit"`
	Remaining int    `json:"remaining"`
}

// QuotaEditorialSummary résume la capacité de rédaction (Hydrogen → Helium → 3.8 Flash).
type QuotaEditorialSummary struct {
	Used      int `json:"used"`
	Limit     int `json:"limit"`
	Remaining int `json:"remaining"`
}

// QuotaSnapshotData représente l'instantané complet du pool de quotas pour GET /api/quotas.
type QuotaSnapshotData struct {
	Day       string                `json:"day"`
	ResetAt   string                `json:"reset_at"`
	KeyCount  int                   `json:"key_count"`
	Models    []ModelSpec           `json:"models"`
	Slots     []QuotaSlotStatus     `json:"slots"`
	Totals    []QuotaModelTotal     `json:"totals"`
	Editorial QuotaEditorialSummary `json:"editorial"`
}

// AttachQuotaStore branche la persistance SQLite et recharge les compteurs du jour.
func AttachQuotaStore(st QuotaStore) {
	globalQuota.attachStore(st)
}

func (q *quotaTracker) attachStore(st QuotaStore) {
	if st == nil {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.store = st
	q.day = ptDayNow()
	if q.cooldowns == nil {
		q.cooldowns = map[string]time.Time{}
	}
	if loaded, err := st.GetQuotaUsage(q.day); err == nil {
		q.counts = loaded
		log.Printf("[Quota] 💾 Compteurs du jour %s (Pacific Time) rechargés depuis SQLite (%d entrée(s)).", q.day, len(loaded))
	} else {
		log.Printf("[Quota] ⚠️ Lecture compteurs SQLite impossible : %v", err)
	}
}

// ptDayNow retourne la date courante en heure du Pacifique (reset officiel Google RPD).
func ptDayNow() string {
	return time.Now().In(pacificLoc).Format("2006-01-02")
}

// nextPTResetAt retourne le prochain minuit en heure du Pacifique (RFC3339 UTC).
func nextPTResetAt(now time.Time) time.Time {
	ptNow := now.In(pacificLoc)
	nextMidnight := time.Date(ptNow.Year(), ptNow.Month(), ptNow.Day()+1, 0, 0, 0, 0, pacificLoc)
	return nextMidnight.UTC()
}

func slotKey(keyIndex int, model string) string {
	return fmt.Sprintf("%d:%s", keyIndex, strings.ToLower(strings.TrimSpace(model)))
}

func (q *quotaTracker) resetIfNewDayLocked() {
	today := ptDayNow()
	if q.day != today {
		q.day = today
		q.counts = map[string]int{}
		q.cooldowns = map[string]time.Time{}
		if q.store != nil {
			if loaded, err := q.store.GetQuotaUsage(today); err == nil {
				q.counts = loaded
			}
		}
	}
	if q.cooldowns == nil {
		q.cooldowns = map[string]time.Time{}
	}
	if q.model503Hits == nil {
		q.model503Hits = map[string][]time.Time{}
	}
	if q.modelCooldowns == nil {
		q.modelCooldowns = map[string]time.Time{}
	}
}

func (q *quotaTracker) isModelInCooldownLocked(model string, now time.Time) bool {
	m := strings.ToLower(strings.TrimSpace(model))
	until, ok := q.modelCooldowns[m]
	if !ok {
		return false
	}
	if !until.After(now) {
		delete(q.modelCooldowns, m)
		return false
	}
	return true
}

func (q *quotaTracker) recordModel503(model string, now time.Time) {
	m := strings.ToLower(strings.TrimSpace(model))
	if m == "" {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.model503Hits == nil {
		q.model503Hits = map[string][]time.Time{}
	}
	if q.modelCooldowns == nil {
		q.modelCooldowns = map[string]time.Time{}
	}
	cutoff := now.Add(-model503Window)
	kept := make([]time.Time, 0, len(q.model503Hits[m])+1)
	for _, ts := range q.model503Hits[m] {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	kept = append(kept, now)
	q.model503Hits[m] = kept
	if len(kept) >= 2 {
		q.modelCooldowns[m] = now.Add(model503Cooldown)
	}
}

func (q *quotaTracker) isInCooldownLocked(keyIndex int, model string, now time.Time) (bool, time.Time) {
	sk := slotKey(keyIndex, model)
	until, ok := q.cooldowns[sk]
	if !ok {
		return false, time.Time{}
	}
	if !until.After(now) {
		delete(q.cooldowns, sk)
		return false, time.Time{}
	}
	return true, until
}

func (q *quotaTracker) quotaFor(model string) modelQuota {
	if mq, ok := defaultModelQuotas[strings.ToLower(strings.TrimSpace(model))]; ok {
		return mq
	}
	return modelQuota{RPM: 4, RPD: 20}
}

func (q *quotaTracker) limiterForKey(keyIndex int, model string) *geminiRateLimiter {
	sk := slotKey(keyIndex, model)
	q.mu.Lock()
	defer q.mu.Unlock()
	if rl, ok := q.limiters[sk]; ok {
		return rl
	}
	rl := newGeminiRateLimiter(q.quotaFor(model).RPM)
	q.limiters[sk] = rl
	return rl
}

func (q *quotaTracker) remainingLocked(keyIndex int, model string) int {
	q.resetIfNewDayLocked()
	sk := slotKey(keyIndex, model)
	rem := q.quotaFor(model).RPD - q.counts[sk]
	if rem < 0 {
		return 0
	}
	return rem
}

func (q *quotaTracker) consumeLocked(keyIndex int, model string) {
	q.resetIfNewDayLocked()
	normModel := strings.ToLower(strings.TrimSpace(model))
	sk := slotKey(keyIndex, normModel)
	q.counts[sk]++
	if q.store != nil {
		_ = q.store.SetQuotaUsage(q.day, keyIndex, normModel, q.counts[sk])
	}
}

func (q *quotaTracker) consumeKey(keyIndex int, model string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.consumeLocked(keyIndex, model)
}

func (q *quotaTracker) releaseKey(keyIndex int, model string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	normModel := strings.ToLower(strings.TrimSpace(model))
	sk := slotKey(keyIndex, normModel)
	if q.counts[sk] > 0 {
		q.counts[sk]--
		if q.store != nil {
			_ = q.store.SetQuotaUsage(q.day, keyIndex, normModel, q.counts[sk])
		}
	}
}

// ReleaseSlot rend un slot RPD réservé lorsque l'appel a échoué pour une erreur
// transitoire (RPM 429 / 503) afin de ne jamais empoisonner le quota journalier.
func ReleaseSlot(keyIndex int, model string) {
	globalQuota.releaseKey(keyIndex, model)
}

func (q *quotaTracker) markCooldownKey(keyIndex int, model string, d time.Duration) {
	if d <= 0 {
		d = transientSlotCooldown
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	sk := slotKey(keyIndex, model)
	q.cooldowns[sk] = time.Now().Add(d)
}

// MarkCooldown place un couple (clé #i, modèle) en pause temporaire (défaut 65s)
// sans toucher au compteur RPD journalier.
func MarkCooldown(keyIndex int, model string, d time.Duration) {
	globalQuota.markCooldownKey(keyIndex, model, d)
}

func (q *quotaTracker) markExhaustedKey(keyIndex int, model string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	normModel := strings.ToLower(strings.TrimSpace(model))
	sk := slotKey(keyIndex, normModel)
	q.counts[sk] = q.quotaFor(normModel).RPD
	if q.store != nil {
		_ = q.store.SetQuotaUsage(q.day, keyIndex, normModel, q.counts[sk])
	}
}

// MarkExhausted marque un couple (clé #i, modèle) comme épuisé pour le jour PT courant.
func MarkExhausted(keyIndex int, model string) {
	globalQuota.markExhaustedKey(keyIndex, model)
}

// recordSlotFailure applique la bonne sanction après un échec :
//   - Epuisement RPD journalier avéré → MarkExhausted (jusqu'à minuit PT).
//   - RPM 429 / 503 / UNAVAILABLE → refund du slot RPD + cooldown transitoire 65s.
func (q *quotaTracker) recordSlotFailure(keyIndex int, model string, err error) {
	if err == nil {
		return
	}
	if isDailyQuotaError(err) {
		q.markExhaustedKey(keyIndex, model)
		return
	}
	if isTransientQuotaOrUnavailableError(err) {
		q.releaseKey(keyIndex, model)
		q.markCooldownKey(keyIndex, model, transientSlotCooldown)
		if strings.Contains(strings.ToLower(err.Error()), "503") || strings.Contains(strings.ToLower(err.Error()), "unavailable") {
			q.recordModel503(model, time.Now())
		}
	}
}

// editorialModelsFor construit l'ordre strict : modèle préféré (s'il est précisé),
// puis gemini-4-hydrogen → gemini-helium → gemini-3.8-flash.
func editorialModelsFor(preferred string) []string {
	models := make([]string, 0, len(editorialPoolOrder)+1)
	pref := strings.ToLower(strings.TrimSpace(preferred))
	if pref != "" {
		models = append(models, pref)
	}
	for _, m := range editorialPoolOrder {
		if m != pref {
			models = append(models, m)
		}
	}
	return models
}

// pickEditorialSlot choisit le meilleur couple (clé #i, modèle) disponible :
//   - Modèles dans l'ordre strict : gemini-4-hydrogen → gemini-helium → gemini-3.8-flash
//   - Clés numérotées dans l'ordre : #1, #2, #3, #4...
//
// Retourne (zero, false) quand toutes les clés et tous les modèles sont épuisés ou en cooldown.
func (q *quotaTracker) pickEditorialSlot(keys []NamedAPIKey, preferred string) (quotaSlot, bool) {
	if len(keys) == 0 {
		return quotaSlot{}, false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	for _, m := range editorialModelsFor(preferred) {
		if q.isModelInCooldownLocked(m, now) {
			continue
		}
		for _, k := range keys {
			if q.remainingLocked(k.Index, m) > 0 {
				if inCD, _ := q.isInCooldownLocked(k.Index, m, now); !inCD {
					return quotaSlot{Key: k, Model: m}, true
				}
			}
		}
	}
	return quotaSlot{}, false
}

// ReserveSlot vérifie et réserve atomiquement (sous mutex) un slot éditorial disponible
// avant de retourner la clé et le modèle. Évite toute course entre goroutines concurrentes.
func (q *quotaTracker) reserveEditorialSlot(keys []NamedAPIKey, preferred string) (quotaSlot, bool) {
	if len(keys) == 0 {
		return quotaSlot{}, false
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	for _, m := range editorialModelsFor(preferred) {
		if q.isModelInCooldownLocked(m, now) {
			continue
		}
		for _, k := range keys {
			if q.remainingLocked(k.Index, m) > 0 {
				if inCD, _ := q.isInCooldownLocked(k.Index, m, now); !inCD {
					q.consumeLocked(k.Index, m)
					return quotaSlot{Key: k, Model: m}, true
				}
			}
		}
	}
	return quotaSlot{}, false
}

// ReserveSlot réserve atomiquement un slot rédactionnel dans le pool global.
func ReserveSlot(keys []NamedAPIKey, preferred string) (NamedAPIKey, string, bool) {
	slot, ok := globalQuota.reserveEditorialSlot(keys, preferred)
	if !ok {
		return NamedAPIKey{}, "", false
	}
	return slot.Key, slot.Model, true
}

// reserveModelSlot vérifie et réserve atomiquement un slot pour un modèle donné
// (embeddings, decision-2, flash-lite, assistant), en évitant les clés épuisées ou en cooldown.
func (q *quotaTracker) reserveModelSlot(keys []NamedAPIKey, model string, skip map[int]bool) (NamedAPIKey, bool) {
	if len(keys) == 0 {
		return NamedAPIKey{}, false
	}
	normModel := strings.ToLower(strings.TrimSpace(model))
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	for _, k := range keys {
		if skip != nil && skip[k.Index] {
			continue
		}
		if q.remainingLocked(k.Index, normModel) > 0 {
			if inCD, _ := q.isInCooldownLocked(k.Index, normModel, now); !inCD {
				q.consumeLocked(k.Index, normModel)
				return k, true
			}
		}
	}
	return NamedAPIKey{}, false
}

// ReserveModelSlot réserve atomiquement un slot pour un modèle donné dans le pool global.
func ReserveModelSlot(keys []NamedAPIKey, model string) (NamedAPIKey, bool) {
	return globalQuota.reserveModelSlot(keys, model, nil)
}

// snapshot retourne l'état complet (clé × modèle) + totaux + heure de reset Pacific Time.
func (q *quotaTracker) snapshot(keys []NamedAPIKey) QuotaSnapshotData {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	now := time.Now()

	modelsCopy := make([]ModelSpec, len(ModelCatalog))
	copy(modelsCopy, ModelCatalog)

	data := QuotaSnapshotData{
		Day:      q.day,
		ResetAt:  nextPTResetAt(now).Format(time.RFC3339),
		KeyCount: len(keys),
		Models:   modelsCopy,
		Slots:    make([]QuotaSlotStatus, 0, len(keys)*len(snapshotModelOrder)),
		Totals:   make([]QuotaModelTotal, 0, len(snapshotModelOrder)),
	}

	isEditorial := make(map[string]bool, len(editorialPoolOrder))
	for _, m := range editorialPoolOrder {
		isEditorial[m] = true
	}

	for _, model := range snapshotModelOrder {
		mq := q.quotaFor(model)
		label, role := modelMeta(model)
		total := QuotaModelTotal{
			Model: model,
			Label: label,
			Role:  role,
			Limit: mq.RPD * len(keys),
		}
		for _, k := range keys {
			sk := slotKey(k.Index, model)
			used := q.counts[sk]
			if used > mq.RPD {
				used = mq.RPD
			}
			rem := mq.RPD - used
			inCD, until := q.isInCooldownLocked(k.Index, model, now)
			st := QuotaSlotStatus{
				KeyIndex:   k.Index,
				Model:      model,
				Label:      label,
				Role:       role,
				Used:       used,
				Limit:      mq.RPD,
				Remaining:  rem,
				Exhausted:  rem == 0,
				InCooldown: inCD,
			}
			if inCD {
				st.CooldownUntil = until.UTC().Format(time.RFC3339)
			}
			data.Slots = append(data.Slots, st)
			total.Used += used
			total.Remaining += rem
		}
		data.Totals = append(data.Totals, total)
		if isEditorial[model] {
			data.Editorial.Used += total.Used
			data.Editorial.Limit += total.Limit
			data.Editorial.Remaining += total.Remaining
		}
	}
	return data
}

// QuotaSnapshot retourne l'instantané des quotas pour les clés fournies.
func QuotaSnapshot(keys []NamedAPIKey) QuotaSnapshotData {
	return globalQuota.snapshot(keys)
}

// GlobalQuotaSnapshot retourne l'instantané des quotas pour le pool actif résolu.
func GlobalQuotaSnapshot(resolver *config.Resolver) QuotaSnapshotData {
	return globalQuota.snapshot(GeminiAPIKeyPool(resolver, "editor"))
}

// dailyCapacity retourne la capacité totale rédaction (nb clés × 3 modèles × 20 RPD).
func dailyEditorialCapacity(keys []NamedAPIKey) int {
	return len(keys) * len(editorialPoolOrder) * 20
}
