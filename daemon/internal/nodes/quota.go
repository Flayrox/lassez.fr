package nodes

import (
	"strings"
	"sync"
	"time"
)

// modelQuota définit les garde-fous prudents sous les plafonds réels AI Studio.
type modelQuota struct {
	RPM int
	RPD int
}

// Plafonds prudents basés sur le palier gratuit AI Studio de L'Assez :
//   - gemini-4-hydrogen     : 5 RPM / 250K TPM / 20 RPD
//   - gemini-3.8-flash      : 5 RPM / 250K TPM / 20 RPD
//   - gemini-helium         : 5 RPM / 250K TPM / 20 RPD
//   - gemini-3.5-flash-lite : 15 RPM / 250K TPM / 500 RPD
//   - gemini-decision-2     : 200 RPM / 50K TPM / 10K RPD
//   - gemini-embedding-001  : 100 RPM / 30K TPM / 1K RPD
var defaultModelQuotas = map[string]modelQuota{
	"gemini-4-hydrogen":     {RPM: 4, RPD: 20},
	"gemini-3.8-flash":      {RPM: 4, RPD: 20},
	"gemini-helium":         {RPM: 4, RPD: 20},
	"gemini-3.5-flash-lite": {RPM: 12, RPD: 480},
	"gemini-decision-2":     {RPM: 180, RPD: 9500},
	"gemini-embedding-001":  {RPM: 80, RPD: 950},
}

// editorialPoolOrder : 20 Hydrogen + 20 Flash = 40 articles / jour.
// Gemini Helium (20 RPD) reste réservé aux urgences/tests manuels.
var editorialPoolOrder = []string{
	"gemini-4-hydrogen",
	"gemini-3.8-flash",
}

const maxDailyEditorialDrafts = 40

type quotaTracker struct {
	mu       sync.Mutex
	day      string
	counts   map[string]int
	limiters map[string]*geminiRateLimiter
}

var globalQuota = &quotaTracker{
	counts:   map[string]int{},
	limiters: map[string]*geminiRateLimiter{},
}

func utcDayNow() string {
	return time.Now().UTC().Format("2006-01-02")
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

func (q *quotaTracker) limiterFor(model string) *geminiRateLimiter {
	key := strings.ToLower(strings.TrimSpace(model))
	q.mu.Lock()
	defer q.mu.Unlock()
	if rl, ok := q.limiters[key]; ok {
		return rl
	}
	rl := newGeminiRateLimiter(q.quotaFor(key).RPM)
	q.limiters[key] = rl
	return rl
}

func (q *quotaTracker) remainingLocked(model string) int {
	q.resetIfNewDayLocked()
	key := strings.ToLower(strings.TrimSpace(model))
	return q.quotaFor(key).RPD - q.counts[key]
}

func (q *quotaTracker) consume(model string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	key := strings.ToLower(strings.TrimSpace(model))
	q.counts[key]++
}

func (q *quotaTracker) markExhausted(model string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.resetIfNewDayLocked()
	key := strings.ToLower(strings.TrimSpace(model))
	q.counts[key] = q.quotaFor(key).RPD
}

func (q *quotaTracker) editorialTotalTodayLocked() int {
	q.resetIfNewDayLocked()
	total := 0
	for _, m := range editorialPoolOrder {
		total += q.counts[m]
	}
	return total
}

// pickEditorialModel choisit le modèle de rédaction disponible en respectant
// le plafond de 40 news/jour (20 gemini-4-hydrogen + 20 gemini-3.8-flash).
// Retourne ("", "") quand le quota quotidien est atteint.
func (q *quotaTracker) pickEditorialModel(preferred string) (primary string, fallback string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.editorialTotalTodayLocked() >= maxDailyEditorialDrafts {
		return "", ""
	}
	candidates := make([]string, 0, len(editorialPoolOrder)+1)
	pref := strings.ToLower(strings.TrimSpace(preferred))
	if pref != "" {
		candidates = append(candidates, pref)
	}
	for _, m := range editorialPoolOrder {
		if m != pref {
			candidates = append(candidates, m)
		}
	}
	for _, m := range candidates {
		if q.remainingLocked(m) > 0 {
			if primary == "" {
				primary = m
			} else if fallback == "" {
				fallback = m
			}
		}
	}
	return primary, fallback
}
