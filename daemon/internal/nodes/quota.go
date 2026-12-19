package nodes

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// modelQuota définit les garde-fous prudents sous les plafonds réels AI Studio.
type modelQuota struct {
	RPM int
	RPD int
}

// Plafonds prudents par clé API sur le palier gratuit AI Studio :
//   - gemini-helium         : 5 RPM / 250K TPM / 20 RPD  (meilleur modèle, priorité #1)
//   - gemini-4-hydrogen     : 5 RPM / 250K TPM / 20 RPD  (priorité #2)
//   - gemini-3.8-flash      : 5 RPM / 250K TPM / 20 RPD  (priorité #3)
//   - gemini-3.5-flash-lite : 15 RPM / 250K TPM / 500 RPD (assistant / tâches annexes)
//   - gemini-decision-2     : 200 RPM / 50K TPM / 10K RPD (triage Étage 1)
//   - gemini-embedding-001  : 100 RPM / 30K TPM / 1K RPD  (dédup vectoriel)
var defaultModelQuotas = map[string]modelQuota{
	"gemini-helium":         {RPM: 4, RPD: 20},
	"gemini-4-hydrogen":     {RPM: 4, RPD: 20},
	"gemini-3.8-flash":      {RPM: 4, RPD: 20},
	"gemini-3.5-flash-lite": {RPM: 12, RPD: 480},
	"gemini-decision-2":     {RPM: 180, RPD: 9500},
	"gemini-embedding-001":  {RPM: 80, RPD: 950},
}

// editorialPoolOrder fixe la hiérarchie stricte de qualité :
// les news les plus importantes passent d'abord sur Helium, puis Hydrogen, puis 3.8 Flash.
var editorialPoolOrder = []string{
	"gemini-helium",
	"gemini-4-hydrogen",
	"gemini-3.8-flash",
}

type quotaSlot struct {
	Key   NamedAPIKey
	Model string
}

type quotaTracker struct {
	mu       sync.Mutex
	day      string
	counts   map[string]int // "keyIdx:model" -> nb d'appels du jour (UTC)
	limiters map[string]*geminiRateLimiter
}

var globalQuota = &quotaTracker{
	counts:   map[string]int{},
	limiters: map[string]*geminiRateLimiter{},
}

func utcDayNow() string {
	return time.Now().UTC().Format("2006-01-02")
}

func slotKey(keyIndex int, model string) string {
	return fmt.Sprintf("%d:%s", keyIndex, strings.ToLower(strings.TrimSpace(model)))
}

func (q *quotaTracker) resetIfNewDayLocked() {
	today := utcDayNow()
	if q.day != today {
		q.day = today
		q.counts = map[string]int{}
	}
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
	return q.quotaFor(model).RPD - q.counts[sk]
}

func (q *quotaTracker) consumeKey(keyIndex int, model string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	sk := slotKey(keyIndex, model)
	q.counts[sk]++
}

func (q *quotaTracker) markExhaustedKey(keyIndex int, model string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	sk := slotKey(keyIndex, model)
	q.counts[sk] = q.quotaFor(model).RPD
}

// pickEditorialSlot choisit le meilleur couple (clé #i, modèle) disponible :
//   - Modèles dans l'ordre strict : gemini-helium → gemini-4-hydrogen → gemini-3.8-flash
//   - Clés numérotées dans l'ordre : #1, #2, #3, #4...
// Retourne (zero, false) quand toutes les clés et tous les modèles sont épuisés.
func (q *quotaTracker) pickEditorialSlot(keys []NamedAPIKey, preferred string) (quotaSlot, bool) {
	if len(keys) == 0 {
		return quotaSlot{}, false
	}
	q.mu.Lock()
	defer q.mu.Unlock()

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

	for _, m := range models {
		for _, k := range keys {
			if q.remainingLocked(k.Index, m) > 0 {
				return quotaSlot{Key: k, Model: m}, true
			}
		}
	}
	return quotaSlot{}, false
}

// dailyCapacity retourne la capacité totale rédaction (nb clés × 3 modèles × 20 RPD).
func dailyEditorialCapacity(keys []NamedAPIKey) int {
	return len(keys) * len(editorialPoolOrder) * 20
}
