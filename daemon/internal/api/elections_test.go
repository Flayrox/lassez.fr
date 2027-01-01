package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestElectionsPublicAllowlist(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "pipeline.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) { return map[string]any{}, nil })
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	defer client.Close()

	srv := New(client, filepath.Join(tmp, "config.yaml"), nil)
	t.Setenv("DAEMON_API_TOKEN", "admin-secret-token")

	electionsDir := srv.electionsDir()
	if err := os.MkdirAll(electionsDir, 0o755); err != nil {
		t.Fatalf("mkdir elections: %v", err)
	}
	reg := electionsRegistry{
		DisplaySlugs: []string{"municipales-2026"},
		SitemapSlugs: []string{"municipales-2026"},
		TargetSlug:   "municipales-2026",
	}
	if err := srv.writeRegistry(reg); err != nil {
		t.Fatalf("writeRegistry: %v", err)
	}

	regDB := filepath.Join(electionsDir, "municipales-2026.db")
	strayDB := filepath.Join(electionsDir, "stray-junk.db")
	if err := createElectionDb(regDB); err != nil {
		t.Fatalf("createElectionDb registered: %v", err)
	}
	if err := createElectionDb(strayDB); err != nil {
		t.Fatalf("createElectionDb stray: %v", err)
	}
	defer CloseCachedDBs()

	handler := srv.Handler()

	// 1. Unauthenticated GET /api/elections returns ONLY registered slugs.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/elections", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/elections expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Elections []electionInfo `json:"elections"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(listResp.Elections) != 1 || listResp.Elections[0].Slug != "municipales-2026" {
		t.Fatalf("expected only municipales-2026, got %+v", listResp.Elections)
	}

	// 2. Unregistered stray DB summary/results return 404.
	for _, p := range []string{"/api/elections/stray-junk/summary", "/api/elections/stray-junk/results"} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, p, nil)
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s expected 404, got %d (%s)", p, rec.Code, rec.Body.String())
		}
	}

	// 3. Unknown slug returns 404 and does NOT create unknown-slug.db.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/elections/unknown-slug/summary", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET unknown-slug summary expected 404, got %d (%s)", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(electionsDir, "unknown-slug.db")); !os.IsNotExist(err) {
		t.Fatalf("unknown-slug.db must NOT be created on disk")
	}

	// 4. Registered slug returns 200.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/summary", nil)
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET municipales-2026 summary expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestElectionsOverviewDepartmentCommuneSuggest(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "pipeline.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) { return map[string]any{}, nil })
	if err != nil {
		t.Fatalf("NewLocal: %v", err)
	}
	defer client.Close()

	srv := New(client, filepath.Join(tmp, "config.yaml"), nil)
	t.Setenv("DAEMON_API_TOKEN", "admin-secret-token")

	electionsDir := srv.electionsDir()
	if err := os.MkdirAll(electionsDir, 0o755); err != nil {
		t.Fatalf("mkdir elections: %v", err)
	}
	reg := electionsRegistry{
		DisplaySlugs: []string{"municipales-2026"},
		SitemapSlugs: []string{"municipales-2026"},
		TargetSlug:   "municipales-2026",
	}
	if err := srv.writeRegistry(reg); err != nil {
		t.Fatalf("writeRegistry: %v", err)
	}

	regDB := filepath.Join(electionsDir, "municipales-2026.db")
	if err := createElectionDb(regDB); err != nil {
		t.Fatalf("createElectionDb: %v", err)
	}
	defer CloseCachedDBs()

	db, err := openElectionDBHandle(regDB)
	if err != nil {
		t.Fatalf("openElectionDBHandle: %v", err)
	}
	rows := []struct {
		dept, insee, ville, vnorm, cand, nuance, statut string
		tour, voix                                      int
		pct                                             float64
	}{
		{"75", "7575056", "Paris", "paris", "Emmanuel GRÉGOIRE (Paris est à vous)", "LUG", "qualifie", 2, 428143, 50.52},
		{"75", "7575056", "Paris", "paris", "Rachida DATI (Changer Paris)", "LUD", "qualifie", 2, 351825, 41.52},
		{"75", "7575056", "Paris", "paris", "Emmanuel GRÉGOIRE (Paris est à vous)", "LUG", "qualifie", 1, 309693, 37.98},
		{"69", "6969123", "Lyon", "lyon", "Grégory DOUCET (Vivre Lyon)", "LDVG", "qualifie", 2, 104702, 50.67},
		{"13", "1313055", "Marseille", "marseille", "Benoît PAYAN (Pour Marseille)", "LUG", "qualifie", 2, 163586, 54.34},
		{"13", "1313001", "Aix-en-Provence", "aixenprovence", "Sophie JOISSAINS (Aix au coeur)", "LDVD", "qualifie", 1, 30100, 52.10},
	}
	for _, rw := range rows {
		if _, err := db.Exec(
			`INSERT INTO elections_officiel_cache(election_slug, code_departement, code_insee, ville, ville_norm, tour, candidat, nuance, pct, voix, statut) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			"municipales-2026", rw.dept, rw.insee, rw.ville, rw.vnorm, rw.tour, rw.cand, rw.nuance, rw.pct, rw.voix, rw.statut,
		); err != nil {
			t.Fatalf("insert row: %v", err)
		}
	}

	handler := srv.Handler()

	// Unregistered slug must return 404 on every new route
	for _, p := range []string{
		"/api/elections/fake-slug/overview",
		"/api/elections/fake-slug/departments/13",
		"/api/elections/fake-slug/departments/13/slugs",
		"/api/elections/fake-slug/communes/75056",
		"/api/elections/fake-slug/suggest?q=par",
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s expected 404, got %d", p, rec.Code)
		}
	}

	// Overview
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/overview", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("overview expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var ov electionOverviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ov); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}
	if !ov.Available || ov.Communes != 4 || ov.Departments != 3 || ov.Tour2Communes != 3 {
		t.Fatalf("unexpected overview counters: %+v", ov)
	}
	if len(ov.TopCities) == 0 || ov.TopCities[0].Insee5 != "75056" || ov.TopCities[0].Ville != "Paris" {
		t.Fatalf("expected Paris first in topCities, got %+v", ov.TopCities)
	}
	if ov.BlockSummary.NuancedCommunes != 4 || ov.BlockSummary.NuancedVotesT1 <= 0 {
		t.Fatalf("unexpected blockSummary: %+v", ov.BlockSummary)
	}
	foundParisDept := false
	for _, ds := range ov.DepartmentStats {
		if ds.Code == "75" {
			foundParisDept = true
			if ds.DominantBlock != "left" || ds.LeftPct < 99 {
				t.Fatalf("expected Paris dept dominant=left (>99%%), got %+v", ds)
			}
		}
	}
	if !foundParisDept {
		t.Fatalf("dept 75 missing from departmentStats: %+v", ov.DepartmentStats)
	}

	// Department 13
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/departments/13", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("dept 13 expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var deptResp struct {
		CommunesCount int                         `json:"communesCount"`
		Tour2Count    int                         `json:"tour2Count"`
		Communes      []electionCommuneSummaryRow `json:"communes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &deptResp); err != nil {
		t.Fatalf("unmarshal dept: %v", err)
	}
	if deptResp.CommunesCount != 2 || deptResp.Tour2Count != 1 || len(deptResp.Communes) != 2 {
		t.Fatalf("unexpected dept 13 resp: %+v", deptResp)
	}

	// Department slugs
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/departments/13/slugs", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("dept slugs expected 200, got %d", rec.Code)
	}

	// Commune Paris via 5-char INSEE
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/communes/75056", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("commune 75056 expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var commResp struct {
		Ville  string                `json:"ville"`
		Insee5 string                `json:"insee5"`
		Rounds []electionRoundDetail `json:"rounds"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &commResp); err != nil {
		t.Fatalf("unmarshal commune: %v", err)
	}
	if commResp.Ville != "Paris" || commResp.Insee5 != "75056" || len(commResp.Rounds) != 2 {
		t.Fatalf("unexpected commune resp: %+v", commResp)
	}
	if !commResp.Rounds[0].Candidates[0].IsWinner || commResp.Rounds[0].Candidates[1].IsWinner {
		t.Fatalf("expected rank 1 winner and rank 2 non-winner in tour 2: %+v", commResp.Rounds[0].Candidates)
	}

	// Suggest
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/suggest?q=par", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("suggest expected 200, got %d", rec.Code)
	}
	var sugResp struct {
		Items []electionSuggestItem `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &sugResp); err != nil {
		t.Fatalf("unmarshal suggest: %v", err)
	}
	if len(sugResp.Items) != 1 || sugResp.Items[0].Insee5 != "75056" {
		t.Fatalf("expected Paris in suggest, got %+v", sugResp.Items)
	}
	if len(sugResp.Items[0].CodesPostaux) == 0 {
		t.Fatalf("expected Paris codesPostaux to be populated, got %+v", sugResp.Items[0])
	}

	// Suggest by Paris postcode 75011 must find Paris (75056).
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/elections/municipales-2026/suggest?q=75011", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("suggest 75011 expected 200, got %d", rec.Code)
	}
	sugResp.Items = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &sugResp); err != nil {
		t.Fatalf("unmarshal suggest 75011: %v", err)
	}
	if len(sugResp.Items) != 1 || sugResp.Items[0].Insee5 != "75056" {
		t.Fatalf("expected Paris for postcode 75011, got %+v", sugResp.Items)
	}
}

func TestPostcodesLookup(t *testing.T) {
	contains := func(list []string, target string) bool {
		for _, v := range list {
			if v == target {
				return true
			}
		}
		return false
	}

	if cps := postcodesForInsee("75056"); !contains(cps, "75011") {
		t.Fatalf("expected 75011 in postcodesForInsee(75056), got %v", cps)
	}
	if insees := inseesForPostcodePrefix("59000", 10); !contains(insees, "59350") {
		t.Fatalf("expected Lille (59350) for 59000, got %v", insees)
	}
	if insees := inseesForPostcodePrefix("93100", 10); !contains(insees, "93048") {
		t.Fatalf("expected Montreuil (93048) for 93100, got %v", insees)
	}
	if insees := inseesForPostcodePrefix("75011", 10); !contains(insees, "75056") {
		t.Fatalf("expected Paris (75056) for 75011, got %v", insees)
	}
}
