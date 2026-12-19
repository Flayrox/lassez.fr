package nodes

import (
	"fmt"
	"testing"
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

	// 80 premiers slots -> gemini-helium (clés 1..4 × 20)
	for i := 0; i < 80; i++ {
		slot, ok := qt.pickEditorialSlot(keys, "gemini-helium")
		if !ok || slot.Model != "gemini-helium" {
			t.Fatalf("slot %d: attendu gemini-helium, obtenu %+v (ok=%v)", i+1, slot, ok)
		}
		wantKey := (i / 20) + 1
		if slot.Key.Index != wantKey {
			t.Fatalf("slot %d: attendu clé #%d, obtenu clé #%d", i+1, wantKey, slot.Key.Index)
		}
		qt.consumeKey(slot.Key.Index, slot.Model)
	}

	// 80 slots suivants -> gemini-4-hydrogen
	for i := 0; i < 80; i++ {
		slot, ok := qt.pickEditorialSlot(keys, "gemini-helium")
		if !ok || slot.Model != "gemini-4-hydrogen" {
			t.Fatalf("slot %d: attendu gemini-4-hydrogen, obtenu %+v (ok=%v)", i+81, slot, ok)
		}
		qt.consumeKey(slot.Key.Index, slot.Model)
	}

	// 80 derniers slots -> gemini-3.8-flash
	for i := 0; i < 80; i++ {
		slot, ok := qt.pickEditorialSlot(keys, "gemini-helium")
		if !ok || slot.Model != "gemini-3.8-flash" {
			t.Fatalf("slot %d: attendu gemini-3.8-flash, obtenu %+v (ok=%v)", i+161, slot, ok)
		}
		qt.consumeKey(slot.Key.Index, slot.Model)
	}

	// 241e slot -> épuisé proprement
	if _, ok := qt.pickEditorialSlot(keys, "gemini-helium"); ok {
		t.Fatalf("241e slot devrait être refusé (pool épuisé)")
	}

	// Bascule clé #1 -> clé #2 sur Helium si 429
	qt2 := &quotaTracker{
		day:      ptDayNow(),
		counts:   map[string]int{},
		limiters: map[string]*geminiRateLimiter{},
	}
	qt2.markExhaustedKey(1, "gemini-helium")
	slot, ok := qt2.pickEditorialSlot(keys, "gemini-helium")
	if !ok || slot.Model != "gemini-helium" || slot.Key.Index != 2 {
		t.Fatalf("après markExhaustedKey(1, helium), attendu clé #2 · helium, obtenu %+v", slot)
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
