package nodes

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type memQuotaStore struct {
	data map[string]map[string]int
}

func (m *memQuotaStore) GetQuotaUsage(day string) (map[string]int, error) {
	out := map[string]int{}
	for k, v := range m.data[day] {
		out[k] = v
	}
	return out, nil
}

func (m *memQuotaStore) SetQuotaUsage(day string, keyIndex int, model string, count int) error {
	if m.data[day] == nil {
		m.data[day] = map[string]int{}
	}
	m.data[day][fmt.Sprintf("%d:%s", keyIndex, model)] = count
	return nil
}

func TestQuotaPool4KeysHeliumHydrogenFlashOrder(t *testing.T) {
	keys := []NamedAPIKey{
		{Index: 1, Key: "k1"},
		{Index: 2, Key: "k2"},
		{Index: 3, Key: "k3"},
		{Index: 4, Key: "k4"},
	}
	if got := dailyEditorialCapacity(keys); got != 240 {
		t.Fatalf("capacité attendue 240, obtenu %d", got)
	}

	qt := &quotaTracker{
		day:      ptDayNow(),
		counts:   map[string]int{},
		limiters: map[string]*geminiRateLimiter{},
	}

	// 80 premiers slots -> gemini-4-hydrogen (clés 1..4 × 20)
	for i := 0; i < 80; i++ {
		slot, ok := qt.pickEditorialSlot(keys, "gemini-4-hydrogen")
		if !ok || slot.Model != "gemini-4-hydrogen" {
			t.Fatalf("slot %d: attendu gemini-4-hydrogen, obtenu %+v (ok=%v)", i+1, slot, ok)
		}
		wantKey := (i / 20) + 1
		if slot.Key.Index != wantKey {
			t.Fatalf("slot %d: attendu clé #%d, obtenu clé #%d", i+1, wantKey, slot.Key.Index)
		}
		qt.consumeKey(slot.Key.Index, slot.Model)
	}

	// 80 slots suivants -> gemini-helium
	for i := 0; i < 80; i++ {
		slot, ok := qt.pickEditorialSlot(keys, "gemini-4-hydrogen")
		if !ok || slot.Model != "gemini-helium" {
			t.Fatalf("slot %d: attendu gemini-helium, obtenu %+v (ok=%v)", i+81, slot, ok)
		}
		qt.consumeKey(slot.Key.Index, slot.Model)
	}

	// 80 derniers slots -> gemini-3.8-flash
	for i := 0; i < 80; i++ {
		slot, ok := qt.pickEditorialSlot(keys, "gemini-4-hydrogen")
		if !ok || slot.Model != "gemini-3.8-flash" {
			t.Fatalf("slot %d: attendu gemini-3.8-flash, obtenu %+v (ok=%v)", i+161, slot, ok)
		}
		qt.consumeKey(slot.Key.Index, slot.Model)
	}

	// 241e slot -> épuisé proprement
	if _, ok := qt.pickEditorialSlot(keys, "gemini-4-hydrogen"); ok {
		t.Fatalf("241e slot devrait être refusé (pool épuisé)")
	}

	// Bascule clé #1 -> clé #2 sur Hydrogen si 429
	qt2 := &quotaTracker{
		day:      ptDayNow(),
		counts:   map[string]int{},
		limiters: map[string]*geminiRateLimiter{},
	}
	qt2.markExhaustedKey(1, "gemini-4-hydrogen")
	slot, ok := qt2.pickEditorialSlot(keys, "gemini-4-hydrogen")
	if !ok || slot.Model != "gemini-4-hydrogen" || slot.Key.Index != 2 {
		t.Fatalf("après markExhaustedKey(1, hydrogen), attendu clé #2 · hydrogen, obtenu %+v", slot)
	}
}

func TestQuotaPersistenceReload(t *testing.T) {
	ms := &memQuotaStore{data: map[string]map[string]int{}}
	keys := []NamedAPIKey{{Index: 1, Key: "k1"}, {Index: 2, Key: "k2"}}

	qt1 := &quotaTracker{counts: map[string]int{}, limiters: map[string]*geminiRateLimiter{}}
	qt1.attachStore(ms)
	for i := 0; i < 20; i++ {
		qt1.consumeKey(1, "gemini-helium")
	}

	// Simule un redémarrage du daemon : nouveau tracker rechargé depuis le store.
	qt2 := &quotaTracker{counts: map[string]int{}, limiters: map[string]*geminiRateLimiter{}}
	qt2.attachStore(ms)
	slot, ok := qt2.pickEditorialSlot(keys, "gemini-helium")
	if !ok || slot.Key.Index != 2 || slot.Model != "gemini-helium" {
		t.Fatalf("après reload, attendu clé #2 · helium (clé #1 épuisée), obtenu %+v (ok=%v)", slot, ok)
	}
}

func TestQuotaAtomicReserveAndTransientCooldownVsDailyExhaustion(t *testing.T) {
	keys := []NamedAPIKey{
		{Index: 1, Key: "k1"},
		{Index: 2, Key: "k2"},
	}
	qt := &quotaTracker{
		day:       ptDayNow(),
		counts:    map[string]int{},
		cooldowns: map[string]time.Time{},
		limiters:  map[string]*geminiRateLimiter{},
	}

	// 1. Concurrency : 40 goroutines réservent simultanément -> exactement 40 slots helium (2*20), zéro dépassement.
	var wg sync.WaitGroup
	var mu sync.Mutex
	heliumCount := 0
	hydrogenCount := 0
	for i := 0; i < 45; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slot, ok := qt.reserveEditorialSlot(keys, "gemini-helium")
			if !ok {
				return
			}
			mu.Lock()
			if slot.Model == "gemini-helium" {
				heliumCount++
			} else if slot.Model == "gemini-4-hydrogen" {
				hydrogenCount++
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	if heliumCount != 40 || hydrogenCount != 5 {
		t.Fatalf("attendu 40 helium + 5 hydrogen, obtenu helium=%d hydrogen=%d", heliumCount, hydrogenCount)
	}

	// 2. RPM 429 / 503 : cooldown 65s + refund du slot, ne doit PAS empoisonner le RPD journalier !
	qt2 := &quotaTracker{
		day:       ptDayNow(),
		counts:    map[string]int{},
		cooldowns: map[string]time.Time{},
		limiters:  map[string]*geminiRateLimiter{},
	}
	s1, ok := qt2.reserveEditorialSlot(keys, "gemini-helium")
	if !ok || s1.Key.Index != 1 {
		t.Fatalf("attendu clé #1, obtenu %+v", s1)
	}
	qt2.recordSlotFailure(s1.Key.Index, s1.Model, errors.New("gemini 429: quota exceeded per minute (RPM)"))

	snap := qt2.snapshot(keys)
	var k1Helium *QuotaSlotStatus
	for i := range snap.Slots {
		if snap.Slots[i].KeyIndex == 1 && snap.Slots[i].Model == "gemini-helium" {
			k1Helium = &snap.Slots[i]
			break
		}
	}
	if k1Helium == nil {
		t.Fatalf("slot clé #1 helium absent du snapshot")
	}
	if k1Helium.Used != 0 || k1Helium.Exhausted || !k1Helium.InCooldown {
		t.Fatalf("RPM 429 ne doit pas consommer RPD et doit activer cooldown, obtenu %+v", *k1Helium)
	}

	// La réservation suivante doit contourner clé #1 en cooldown et prendre clé #2.
	s2, ok := qt2.reserveEditorialSlot(keys, "gemini-helium")
	if !ok || s2.Key.Index != 2 || s2.Model != "gemini-helium" {
		t.Fatalf("attendu clé #2 pendant cooldown clé #1, obtenu %+v", s2)
	}

	// 3. 503 UNAVAILABLE : cooldown sans empoisonner RPD.
	qt2.recordSlotFailure(s2.Key.Index, s2.Model, errors.New("gemini 503: UNAVAILABLE high demand"))
	if rem := qt2.remainingLocked(2, "gemini-helium"); rem != 20 {
		t.Fatalf("503 ne doit pas empoisonner RPD, remaining attendu 20, obtenu %d", rem)
	}

	// 4. Daily quota 429 : doit marquer la clé épuisée pour la journée PT.
	qt2.recordSlotFailure(2, "gemini-4-hydrogen", errors.New("gemini 429: GenerateRequestsPerDayPerProjectPerModel exceeded per day"))
	if rem := qt2.remainingLocked(2, "gemini-4-hydrogen"); rem != 0 {
		t.Fatalf("RPD 429 doit épuiser la journée, remaining attendu 0, obtenu %d", rem)
	}
	if snap.ResetAt == "" || snap.Editorial.Limit != 120 {
		t.Fatalf("snapshot invalide: reset=%q editorial=%+v", snap.ResetAt, snap.Editorial)
	}
}

func TestGeminiAPIKeyFallsBackToPool(t *testing.T) {
	t.Setenv("GEMINI_DAEMON_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GEMINI_API_KEY_1", "pool-key-alpha")
	t.Setenv("GEMINI_API_KEY_2", "pool-key-beta")

	if got := GeminiAPIKey(nil, "research"); got != "pool-key-alpha" {
		t.Fatalf("attendu fallback pool-key-alpha, obtenu %q", got)
	}
}

func TestModelWide503BackoffSkipsToNextModel(t *testing.T) {
	q := &quotaTracker{
		counts:         map[string]int{},
		cooldowns:      map[string]time.Time{},
		model503Hits:   map[string][]time.Time{},
		modelCooldowns: map[string]time.Time{},
		limiters:       map[string]*geminiRateLimiter{},
	}
	keys := []NamedAPIKey{
		{Index: 1, Key: "k1"},
		{Index: 2, Key: "k2"},
		{Index: 3, Key: "k3"},
		{Index: 4, Key: "k4"},
	}
	err503 := errors.New("gemini 503: This model is currently experiencing high demand")

	// Simule 2 échecs 503 sur clés #1 et #2 de gemini-helium -> backoff global.
	q.consumeLocked(1, "gemini-helium")
	q.recordSlotFailure(1, "gemini-helium", err503)
	q.consumeLocked(2, "gemini-helium")
	q.recordSlotFailure(2, "gemini-helium", err503)

	slot, ok := q.reserveEditorialSlot(keys, "gemini-helium")
	if !ok {
		t.Fatalf("expected fallback slot on gemini-4-hydrogen")
	}
	if slot.Model != "gemini-4-hydrogen" {
		t.Fatalf("expected model-wide backoff to skip gemini-helium -> gemini-4-hydrogen, got %s (key #%d)", slot.Model, slot.Key.Index)
	}
}
