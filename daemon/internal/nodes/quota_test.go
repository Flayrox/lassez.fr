package nodes

import "testing"

func TestQuotaTracker40DailyEditorialPool(t *testing.T) {
	qt := &quotaTracker{
		day:      utcDayNow(),
		counts:   map[string]int{},
		limiters: map[string]*geminiRateLimiter{},
	}

	// 20 premiers articles -> gemini-4-hydrogen (repli gemini-3.8-flash)
	for i := 0; i < 20; i++ {
		p, fb := qt.pickEditorialModel("gemini-4-hydrogen")
		if p != "gemini-4-hydrogen" || fb != "gemini-3.8-flash" {
			t.Fatalf("slot %d: attendu hydrogen/3.8-flash, obtenu %q/%q", i+1, p, fb)
		}
		qt.consume(p)
	}

	// 20 articles suivants -> bascule auto sur gemini-3.8-flash
	for i := 0; i < 20; i++ {
		p, fb := qt.pickEditorialModel("gemini-4-hydrogen")
		if p != "gemini-3.8-flash" || fb != "" {
			t.Fatalf("slot %d: attendu 3.8-flash/'', obtenu %q/%q", i+21, p, fb)
		}
		qt.consume(p)
	}

	// 41e article -> plafond atteint, pause propre
	if p, _ := qt.pickEditorialModel("gemini-4-hydrogen"); p != "" {
		t.Fatalf("41e article: attendu vide (plafond 40/j), obtenu %q", p)
	}

	// Bascule immédiate si markExhausted sur le modèle principal
	qt2 := &quotaTracker{
		day:      utcDayNow(),
		counts:   map[string]int{},
		limiters: map[string]*geminiRateLimiter{},
	}
	qt2.markExhausted("gemini-4-hydrogen")
	p, _ := qt2.pickEditorialModel("gemini-4-hydrogen")
	if p != "gemini-3.8-flash" {
		t.Fatalf("après markExhausted(hydrogen), attendu 3.8-flash, obtenu %q", p)
	}
}
