package api

import (
	"database/sql"
	"math"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	electionDeptRe    = regexp.MustCompile(`^(?:[0-9]{2,3}|2[AB])$`)
	overviewCacheMu   sync.Mutex
	overviewCacheData = map[string]electionOverviewCacheEntry{}
	overviewCacheTTL  = 10 * time.Minute
)

type electionOverviewCacheEntry struct {
	modTime   time.Time
	expiresAt time.Time
	payload   electionOverviewResponse
}

func clearElectionOverviewCache() {
	overviewCacheMu.Lock()
	overviewCacheData = map[string]electionOverviewCacheEntry{}
	overviewCacheMu.Unlock()
}

func normalizeInsee5(codeInsee, codeDept string) string {
	code := strings.ToUpper(strings.TrimSpace(codeInsee))
	dept := strings.ToUpper(strings.TrimSpace(codeDept))
	if len(code) > 5 && dept != "" && strings.HasPrefix(code, dept) {
		trimmed := code[len(dept):]
		if len(trimmed) == 5 {
			return trimmed
		}
	}
	if len(code) > 5 {
		return code[len(code)-5:]
	}
	return code
}

func foldFrenchASCII(s string) string {
	replacer := strings.NewReplacer(
		"à", "a", "â", "a", "ä", "a", "á", "a",
		"ç", "c",
		"è", "e", "é", "e", "ê", "e", "ë", "e",
		"î", "i", "ï", "i", "í", "i",
		"ô", "o", "ö", "o", "ò", "o", "ó", "o",
		"ù", "u", "û", "u", "ü", "u", "ú", "u",
		"ÿ", "y", "ý", "y", "ñ", "n",
		"œ", "oe", "æ", "ae",
	)
	lower := replacer.Replace(strings.ToLower(strings.TrimSpace(s)))
	var b strings.Builder
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func firstLetterASCII(villeNorm, ville string) string {
	s := foldFrenchASCII(villeNorm)
	if s == "" {
		s = foldFrenchASCII(ville)
	}
	if s == "" {
		return ""
	}
	ch := s[0]
	if ch >= 'a' && ch <= 'z' {
		return strings.ToUpper(string(ch))
	}
	return ""
}

type electionCandidateLite struct {
	Candidat string  `json:"candidat"`
	Nuance   string  `json:"nuance,omitempty"`
	Pct      float64 `json:"pct"`
	Voix     int     `json:"voix"`
}

type electionCityCard struct {
	Ville           string                  `json:"ville"`
	CodeDepartement string                  `json:"codeDepartement"`
	CodeInsee       string                  `json:"codeInsee"`
	Insee5          string                  `json:"insee5"`
	MaxTour         int                     `json:"maxTour"`
	TotalVoix       int                     `json:"totalVoix"`
	TopCandidates   []electionCandidateLite `json:"topCandidates"`
}

type electionDeptStat struct {
	Code          string  `json:"code"`
	Communes      int     `json:"communes"`
	Tour2Communes int     `json:"tour2Communes"`
	NuancedVotes  int     `json:"nuancedVotes"`
	DominantBlock string  `json:"dominantBlock,omitempty"`
	LeftPct       float64 `json:"leftPct"`
	LfiPct        float64 `json:"lfiPct"`
	CenterPct     float64 `json:"centerPct"`
	RightPct      float64 `json:"rightPct"`
	FarRightPct   float64 `json:"farRightPct"`
}

type electionBlockStat struct {
	Key      string  `json:"key"`
	Label    string  `json:"label"`
	Communes int     `json:"communes"`
	Votes    int     `json:"votes"`
	PctVotes float64 `json:"pctVotes"`
}

type electionBlockSummary struct {
	NuancedCommunes int                 `json:"nuancedCommunes"`
	NuancedVotesT1  int                 `json:"nuancedVotesT1"`
	Blocks          []electionBlockStat `json:"blocks"`
}

func classifyNuanceBlock(nuance string) string {
	switch strings.ToUpper(strings.TrimSpace(nuance)) {
	case "":
		return ""
	case "LFI", "LUG", "LSOC", "LCOM", "LDVG", "LEXG", "LVEC", "LECO":
		return "left"
	case "LUC", "LDVC", "LUDI", "LMDM", "LHOR", "LENS", "LREN":
		return "center"
	case "LLR", "LUD", "LDVD":
		return "right"
	case "LRN", "LUDR", "LUXD", "LEXD", "LREC":
		return "far_right"
	default:
		return "other"
	}
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

type electionOverviewResponse struct {
	Slug            string               `json:"slug"`
	Label           string               `json:"label"`
	Available       bool                 `json:"available"`
	Communes        int                  `json:"communes"`
	Departments     int                  `json:"departments"`
	Tour2Communes   int                  `json:"tour2Communes"`
	TotalRows       int                  `json:"totalRows"`
	LastSync        string               `json:"lastSync"`
	BlockSummary    electionBlockSummary `json:"blockSummary"`
	TopCities       []electionCityCard   `json:"topCities"`
	DepartmentStats []electionDeptStat   `json:"departmentStats"`
}

type electionCommuneSummaryRow struct {
	Ville           string                `json:"ville"`
	CodeDepartement string                `json:"codeDepartement"`
	CodeInsee       string                `json:"codeInsee"`
	Insee5          string                `json:"insee5"`
	MaxTour         int                   `json:"maxTour"`
	TotalVoix       int                   `json:"totalVoix"`
	Winner          electionCandidateLite `json:"winner"`
}

type electionCommuneLink struct {
	Ville           string `json:"ville"`
	CodeDepartement string `json:"codeDepartement"`
	CodeInsee       string `json:"codeInsee"`
	Insee5          string `json:"insee5"`
}

type electionRoundCandidate struct {
	Rank     int     `json:"rank"`
	Candidat string  `json:"candidat"`
	Nuance   string  `json:"nuance,omitempty"`
	Pct      float64 `json:"pct"`
	Voix     int     `json:"voix"`
	Statut   string  `json:"statut,omitempty"`
	IsWinner bool    `json:"isWinner"`
}

type electionRoundDetail struct {
	Tour       int                      `json:"tour"`
	TotalVoix  int                      `json:"totalVoix"`
	Candidates []electionRoundCandidate `json:"candidates"`
}

type electionSuggestItem struct {
	Ville           string   `json:"ville"`
	CodeDepartement string   `json:"codeDepartement"`
	CodeInsee       string   `json:"codeInsee"`
	Insee5          string   `json:"insee5"`
	CodesPostaux    []string `json:"codesPostaux,omitempty"`
	MaxTour         int      `json:"maxTour"`
	TotalVoix       int      `json:"totalVoix"`
	WinnerPct       float64  `json:"winnerPct"`
	WinnerName      string   `json:"winnerName"`
	WinnerNuance    string   `json:"winnerNuance,omitempty"`
}

func (srv *Server) validateRegisteredElection(w http.ResponseWriter, slug string) (string, string, bool) {
	clean := strings.TrimSpace(strings.ToLower(slug))
	path, err := srv.electionDbPath(clean)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return "", "", false
	}
	reg := srv.readRegistry()
	if !isRegisteredElection(reg, clean) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "scrutin introuvable"})
		return "", "", false
	}
	return clean, path, true
}

func loadTopCandidatesForCity(db *sql.DB, codeInsee string, tour, limit int) []electionCandidateLite {
	rows, err := db.Query(
		`SELECT candidat, COALESCE(nuance, ''), pct, COALESCE(voix, 0)
		 FROM elections_officiel_cache
		 WHERE code_insee = ? AND tour = ?
		 ORDER BY voix DESC, pct DESC
		 LIMIT ?`,
		codeInsee, tour, limit,
	)
	if err != nil {
		return []electionCandidateLite{}
	}
	defer rows.Close()
	out := make([]electionCandidateLite, 0, limit)
	for rows.Next() {
		var c electionCandidateLite
		if err := rows.Scan(&c.Candidat, &c.Nuance, &c.Pct, &c.Voix); err == nil {
			out = append(out, c)
		}
	}
	return out
}

// getElectionOverview — GET /api/elections/{slug}/overview
func (srv *Server) getElectionOverview(w http.ResponseWriter, r *http.Request) {
	slug, path, ok := srv.validateRegisteredElection(w, r.PathValue("slug"))
	if !ok {
		return
	}
	st, statErr := os.Stat(path)
	if statErr != nil {
		writeJSON(w, http.StatusOK, electionOverviewResponse{
			Slug:            slug,
			Label:           formatElectionLabel(slug),
			Available:       false,
			TopCities:       []electionCityCard{},
			DepartmentStats: []electionDeptStat{},
		})
		return
	}

	overviewCacheMu.Lock()
	if cached, found := overviewCacheData[slug]; found && cached.modTime.Equal(st.ModTime()) && time.Now().Before(cached.expiresAt) {
		overviewCacheMu.Unlock()
		writeJSON(w, http.StatusOK, cached.payload)
		return
	}
	overviewCacheMu.Unlock()

	db, err := openElectionDBHandle(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	var communes, departments, totalRows int
	var lastSync string
	_ = db.QueryRow(`SELECT COUNT(DISTINCT code_insee), COUNT(DISTINCT code_departement), COUNT(*) FROM elections_officiel_cache`).Scan(&communes, &departments, &totalRows)
	_ = db.QueryRow(`SELECT COALESCE(last_sync, '') FROM elections_sync_status WHERE election_slug = ?`, slug).Scan(&lastSync)

	if totalRows == 0 {
		writeJSON(w, http.StatusOK, electionOverviewResponse{
			Slug:            slug,
			Label:           formatElectionLabel(slug),
			Available:       false,
			LastSync:        lastSync,
			TopCities:       []electionCityCard{},
			DepartmentStats: []electionDeptStat{},
		})
		return
	}

	var tour2Communes int
	_ = db.QueryRow(`SELECT COUNT(DISTINCT code_insee) FROM elections_officiel_cache WHERE tour >= 2`).Scan(&tour2Communes)

	deptRows, err := db.Query(`
		SELECT code_departement,
		       COUNT(DISTINCT code_insee) AS communes,
		       COUNT(DISTINCT CASE WHEN tour >= 2 THEN code_insee END) AS tour2_communes
		FROM elections_officiel_cache
		WHERE code_departement IS NOT NULL AND code_departement != ''
		GROUP BY code_departement
		ORDER BY code_departement ASC
	`)
	deptStats := make([]electionDeptStat, 0, 105)
	if err == nil {
		defer deptRows.Close()
		for deptRows.Next() {
			var ds electionDeptStat
			if err := deptRows.Scan(&ds.Code, &ds.Communes, &ds.Tour2Communes); err == nil {
				deptStats = append(deptStats, ds)
			}
		}
	}

	// Agrégation des voix nuancées du 1er tour par département et au national
	type deptVoteAgg struct {
		left, lfi, center, right, farRight, other, total int
	}
	deptVotes := map[string]*deptVoteAgg{}
	natVotes := map[string]int{}
	natTotalVotes := 0
	if vRows, vErr := db.Query(`
		SELECT UPPER(COALESCE(code_departement, '')), UPPER(COALESCE(nuance, '')), SUM(COALESCE(voix, 0))
		FROM elections_officiel_cache
		WHERE tour = 1 AND nuance IS NOT NULL AND nuance != ''
		GROUP BY UPPER(COALESCE(code_departement, '')), UPPER(COALESCE(nuance, ''))
	`); vErr == nil {
		defer vRows.Close()
		for vRows.Next() {
			var cd, nuance string
			var voix int
			if err := vRows.Scan(&cd, &nuance, &voix); err != nil || cd == "" || voix <= 0 {
				continue
			}
			block := classifyNuanceBlock(nuance)
			if block == "" {
				continue
			}
			agg := deptVotes[cd]
			if agg == nil {
				agg = &deptVoteAgg{}
				deptVotes[cd] = agg
			}
			agg.total += voix
			natTotalVotes += voix
			natVotes[block] += voix
			switch block {
			case "left":
				agg.left += voix
				if nuance == "LFI" {
					agg.lfi += voix
				}
			case "center":
				agg.center += voix
			case "right":
				agg.right += voix
			case "far_right":
				agg.farRight += voix
			default:
				agg.other += voix
			}
		}
	}

	for i := range deptStats {
		agg := deptVotes[strings.ToUpper(deptStats[i].Code)]
		if agg == nil || agg.total <= 0 {
			continue
		}
		denom := float64(agg.total)
		deptStats[i].NuancedVotes = agg.total
		deptStats[i].LeftPct = round1(float64(agg.left) * 100 / denom)
		deptStats[i].LfiPct = round1(float64(agg.lfi) * 100 / denom)
		deptStats[i].CenterPct = round1(float64(agg.center) * 100 / denom)
		deptStats[i].RightPct = round1(float64(agg.right) * 100 / denom)
		deptStats[i].FarRightPct = round1(float64(agg.farRight) * 100 / denom)

		bestKey := "other"
		bestVotes := agg.other
		for _, cand := range []struct {
			k string
			v int
		}{
			{"left", agg.left},
			{"center", agg.center},
			{"right", agg.right},
			{"far_right", agg.farRight},
		} {
			if cand.v > bestVotes {
				bestVotes = cand.v
				bestKey = cand.k
			}
		}
		if bestVotes > 0 {
			deptStats[i].DominantBlock = bestKey
		}
	}

	// Communes nuancées remportées par bloc (dernier tour)
	natCommunes := map[string]int{}
	nuancedCommunesTotal := 0
	if cRows, cErr := db.Query(`
		WITH latest AS (
			SELECT code_insee, MAX(tour) AS max_tour
			FROM elections_officiel_cache
			GROUP BY code_insee
		),
		ranked AS (
			SELECT e.code_insee, UPPER(COALESCE(e.nuance, '')) AS nuance,
			       ROW_NUMBER() OVER (PARTITION BY e.code_insee ORDER BY COALESCE(e.voix, 0) DESC, e.pct DESC) AS rn
			FROM elections_officiel_cache e
			JOIN latest l ON e.code_insee = l.code_insee AND e.tour = l.max_tour
		)
		SELECT nuance, COUNT(*)
		FROM ranked
		WHERE rn = 1 AND nuance != ''
		GROUP BY nuance
	`); cErr == nil {
		defer cRows.Close()
		for cRows.Next() {
			var nuance string
			var cnt int
			if err := cRows.Scan(&nuance, &cnt); err != nil {
				continue
			}
			block := classifyNuanceBlock(nuance)
			if block == "" {
				continue
			}
			natCommunes[block] += cnt
			nuancedCommunesTotal += cnt
		}
	}

	blockOrder := []struct {
		key, label string
	}{
		{"left", "Gauche & Écologistes"},
		{"center", "Centre"},
		{"right", "Droite"},
		{"far_right", "Extrême droite"},
		{"other", "Divers & Régionalistes"},
	}
	blockStats := make([]electionBlockStat, 0, len(blockOrder))
	for _, b := range blockOrder {
		v := natVotes[b.key]
		pct := 0.0
		if natTotalVotes > 0 {
			pct = round1(float64(v) * 100 / float64(natTotalVotes))
		}
		blockStats = append(blockStats, electionBlockStat{
			Key:      b.key,
			Label:    b.label,
			Communes: natCommunes[b.key],
			Votes:    v,
			PctVotes: pct,
		})
	}
	blockSummary := electionBlockSummary{
		NuancedCommunes: nuancedCommunesTotal,
		NuancedVotesT1:  natTotalVotes,
		Blocks:          blockStats,
	}

	topRows, err := db.Query(`
		WITH latest AS (
			SELECT code_insee, MAX(tour) AS max_tour
			FROM elections_officiel_cache
			GROUP BY code_insee
		)
		SELECT e.ville, COALESCE(e.code_departement, ''), e.code_insee, l.max_tour, SUM(COALESCE(e.voix, 0)) AS total_voix
		FROM elections_officiel_cache e
		JOIN latest l ON e.code_insee = l.code_insee AND e.tour = l.max_tour
		GROUP BY e.code_insee
		ORDER BY total_voix DESC
		LIMIT 24
	`)
	topCities := make([]electionCityCard, 0, 24)
	if err == nil {
		type rawCity struct {
			ville, dept, insee string
			maxTour, totalVoix int
		}
		var raws []rawCity
		for topRows.Next() {
			var rc rawCity
			if err := topRows.Scan(&rc.ville, &rc.dept, &rc.insee, &rc.maxTour, &rc.totalVoix); err == nil {
				raws = append(raws, rc)
			}
		}
		_ = topRows.Close()
		for _, rc := range raws {
			topCities = append(topCities, electionCityCard{
				Ville:           rc.ville,
				CodeDepartement: rc.dept,
				CodeInsee:       rc.insee,
				Insee5:          normalizeInsee5(rc.insee, rc.dept),
				MaxTour:         rc.maxTour,
				TotalVoix:       rc.totalVoix,
				TopCandidates:   loadTopCandidatesForCity(db, rc.insee, rc.maxTour, 2),
			})
		}
	}

	payload := electionOverviewResponse{
		Slug:            slug,
		Label:           formatElectionLabel(slug),
		Available:       true,
		Communes:        communes,
		Departments:     departments,
		Tour2Communes:   tour2Communes,
		TotalRows:       totalRows,
		LastSync:        lastSync,
		BlockSummary:    blockSummary,
		TopCities:       topCities,
		DepartmentStats: deptStats,
	}

	overviewCacheMu.Lock()
	overviewCacheData[slug] = electionOverviewCacheEntry{
		modTime:   st.ModTime(),
		expiresAt: time.Now().Add(overviewCacheTTL),
		payload:   payload,
	}
	overviewCacheMu.Unlock()

	writeJSON(w, http.StatusOK, payload)
}

// getElectionDepartment — GET /api/elections/{slug}/departments/{dept}?q=&letter=&page=1&limit=100
func (srv *Server) getElectionDepartment(w http.ResponseWriter, r *http.Request) {
	slug, path, ok := srv.validateRegisteredElection(w, r.PathValue("slug"))
	if !ok {
		return
	}
	dept := strings.ToUpper(strings.TrimSpace(r.PathValue("dept")))
	if !electionDeptRe.MatchString(dept) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "département invalide"})
		return
	}
	if _, err := os.Stat(path); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "base introuvable"})
		return
	}
	db, err := openElectionDBHandle(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	var lastSync string
	_ = db.QueryRow(`SELECT COALESCE(last_sync, '') FROM elections_sync_status WHERE election_slug = ?`, slug).Scan(&lastSync)

	rows, err := db.Query(`
		WITH dept_rows AS (
			SELECT ville, COALESCE(ville_norm, '') AS ville_norm, COALESCE(code_departement, '') AS code_departement,
			       code_insee, tour, candidat, COALESCE(nuance, '') AS nuance, pct, COALESCE(voix, 0) AS voix
			FROM elections_officiel_cache
			WHERE UPPER(code_departement) = ?
		),
		latest AS (
			SELECT code_insee, MAX(tour) AS max_tour
			FROM dept_rows
			GROUP BY code_insee
		)
		SELECT d.ville, d.ville_norm, d.code_departement, d.code_insee, l.max_tour,
		       d.candidat, d.nuance, d.pct, d.voix
		FROM dept_rows d
		JOIN latest l ON d.code_insee = l.code_insee AND d.tour = l.max_tour
		ORDER BY d.code_insee, d.voix DESC, d.pct DESC
	`, dept)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer rows.Close()

	type communeAgg struct {
		ville      string
		villeNorm  string
		dept       string
		insee      string
		insee5     string
		maxTour    int
		totalVoix  int
		candidates []electionCandidateLite
	}
	byInsee := map[string]*communeAgg{}
	order := make([]string, 0, 512)
	for rows.Next() {
		var ville, villeNorm, cd, insee, cand, nuance string
		var maxTour, voix int
		var pct float64
		if err := rows.Scan(&ville, &villeNorm, &cd, &insee, &maxTour, &cand, &nuance, &pct, &voix); err != nil {
			continue
		}
		agg, exists := byInsee[insee]
		if !exists {
			agg = &communeAgg{
				ville:      ville,
				villeNorm:  foldFrenchASCII(villeNorm),
				dept:       cd,
				insee:      insee,
				insee5:     normalizeInsee5(insee, cd),
				maxTour:    maxTour,
				candidates: make([]electionCandidateLite, 0, 4),
			}
			if agg.villeNorm == "" {
				agg.villeNorm = foldFrenchASCII(ville)
			}
			byInsee[insee] = agg
			order = append(order, insee)
		}
		agg.totalVoix += voix
		if len(agg.candidates) < 2 {
			agg.candidates = append(agg.candidates, electionCandidateLite{
				Candidat: cand,
				Nuance:   nuance,
				Pct:      pct,
				Voix:     voix,
			})
		}
	}

	if len(order) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "aucun résultat pour ce département"})
		return
	}

	all := make([]*communeAgg, 0, len(order))
	letterSet := map[string]bool{}
	tour2Count := 0
	for _, id := range order {
		c := byInsee[id]
		all = append(all, c)
		if c.maxTour >= 2 {
			tour2Count++
		}
		if l := firstLetterASCII(c.villeNorm, c.ville); l != "" {
			letterSet[l] = true
		}
	}
	letters := make([]string, 0, len(letterSet))
	for l := range letterSet {
		letters = append(letters, l)
	}
	sort.Strings(letters)

	// Top 12 communes par participation
	byVotes := make([]*communeAgg, len(all))
	copy(byVotes, all)
	sort.Slice(byVotes, func(i, j int) bool {
		if byVotes[i].totalVoix != byVotes[j].totalVoix {
			return byVotes[i].totalVoix > byVotes[j].totalVoix
		}
		return byVotes[i].villeNorm < byVotes[j].villeNorm
	})
	topLimit := 12
	if len(byVotes) < topLimit {
		topLimit = len(byVotes)
	}
	topCities := make([]electionCityCard, 0, topLimit)
	for _, c := range byVotes[:topLimit] {
		topCities = append(topCities, electionCityCard{
			Ville:           c.ville,
			CodeDepartement: c.dept,
			CodeInsee:       c.insee,
			Insee5:          c.insee5,
			MaxTour:         c.maxTour,
			TotalVoix:       c.totalVoix,
			TopCandidates:   c.candidates,
		})
	}

	// Filtrage q / letter
	qRaw := strings.TrimSpace(r.URL.Query().Get("q"))
	qNorm := foldFrenchASCII(qRaw)
	letter := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("letter")))
	if len(letter) > 1 {
		letter = letter[:1]
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 100
	}
	if limit > 200 {
		limit = 200
	}

	filtered := make([]*communeAgg, 0, len(all))
	for _, c := range all {
		if letter != "" && firstLetterASCII(c.villeNorm, c.ville) != letter {
			continue
		}
		if qNorm != "" {
			if !strings.Contains(c.villeNorm, qNorm) && !strings.Contains(strings.ToLower(c.insee5), qNorm) && !strings.Contains(strings.ToLower(c.insee), qNorm) {
				continue
			}
		}
		filtered = append(filtered, c)
	}

	if qNorm != "" {
		sort.Slice(filtered, func(i, j int) bool {
			pi := strings.HasPrefix(filtered[i].villeNorm, qNorm)
			pj := strings.HasPrefix(filtered[j].villeNorm, qNorm)
			if pi != pj {
				return pi
			}
			if filtered[i].totalVoix != filtered[j].totalVoix {
				return filtered[i].totalVoix > filtered[j].totalVoix
			}
			return filtered[i].villeNorm < filtered[j].villeNorm
		})
	} else {
		sort.Slice(filtered, func(i, j int) bool {
			if filtered[i].villeNorm != filtered[j].villeNorm {
				return filtered[i].villeNorm < filtered[j].villeNorm
			}
			return filtered[i].insee5 < filtered[j].insee5
		})
	}

	totalFiltered := len(filtered)
	totalPages := (totalFiltered + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * limit
	end := start + limit
	if end > totalFiltered {
		end = totalFiltered
	}

	communes := make([]electionCommuneSummaryRow, 0, end-start)
	for _, c := range filtered[start:end] {
		var wCand electionCandidateLite
		if len(c.candidates) > 0 {
			wCand = c.candidates[0]
		}
		communes = append(communes, electionCommuneSummaryRow{
			Ville:           c.ville,
			CodeDepartement: c.dept,
			CodeInsee:       c.insee,
			Insee5:          c.insee5,
			MaxTour:         c.maxTour,
			TotalVoix:       c.totalVoix,
			Winner:          wCand,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"slug":          slug,
		"label":         formatElectionLabel(slug),
		"dept":          dept,
		"communesCount": len(all),
		"tour2Count":    tour2Count,
		"lastSync":      lastSync,
		"letters":       letters,
		"topCities":     topCities,
		"totalFiltered": totalFiltered,
		"page":          page,
		"limit":         limit,
		"totalPages":    totalPages,
		"communes":      communes,
	})
}

// getElectionDepartmentSlugs — GET /api/elections/{slug}/departments/{dept}/slugs
func (srv *Server) getElectionDepartmentSlugs(w http.ResponseWriter, r *http.Request) {
	slug, path, ok := srv.validateRegisteredElection(w, r.PathValue("slug"))
	if !ok {
		return
	}
	dept := strings.ToUpper(strings.TrimSpace(r.PathValue("dept")))
	if !electionDeptRe.MatchString(dept) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "département invalide"})
		return
	}
	if _, err := os.Stat(path); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "base introuvable"})
		return
	}
	db, err := openElectionDBHandle(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	var lastSync string
	_ = db.QueryRow(`SELECT COALESCE(last_sync, '') FROM elections_sync_status WHERE election_slug = ?`, slug).Scan(&lastSync)

	rows, err := db.Query(`
		SELECT DISTINCT ville, COALESCE(code_departement, ''), code_insee
		FROM elections_officiel_cache
		WHERE UPPER(code_departement) = ?
		ORDER BY ville_norm ASC, code_insee ASC
	`, dept)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer rows.Close()

	type slugEntry struct {
		Ville     string `json:"ville"`
		CodeInsee string `json:"codeInsee"`
		Insee5    string `json:"insee5"`
	}
	out := make([]slugEntry, 0, 500)
	for rows.Next() {
		var ville, cd, insee string
		if err := rows.Scan(&ville, &cd, &insee); err == nil {
			out = append(out, slugEntry{
				Ville:     ville,
				CodeInsee: insee,
				Insee5:    normalizeInsee5(insee, cd),
			})
		}
	}
	if len(out) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "aucun résultat pour ce département"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"slug":     slug,
		"dept":     dept,
		"lastSync": lastSync,
		"communes": out,
	})
}

// getElectionCommune — GET /api/elections/{slug}/communes/{insee}
func (srv *Server) getElectionCommune(w http.ResponseWriter, r *http.Request) {
	slug, path, ok := srv.validateRegisteredElection(w, r.PathValue("slug"))
	if !ok {
		return
	}
	inseeParam := strings.ToUpper(strings.TrimSpace(r.PathValue("insee")))
	if len(inseeParam) < 4 || len(inseeParam) > 10 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "code INSEE invalide"})
		return
	}
	for _, ch := range inseeParam {
		if !((ch >= '0' && ch <= '9') || (ch >= 'A' && ch <= 'Z')) {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "code INSEE invalide"})
			return
		}
	}
	if _, err := os.Stat(path); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "base introuvable"})
		return
	}
	db, err := openElectionDBHandle(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	rows, err := db.Query(`
		SELECT ville, COALESCE(ville_norm, ''), COALESCE(code_departement, ''), code_insee,
		       tour, candidat, COALESCE(nuance, ''), pct, COALESCE(voix, 0), COALESCE(statut, '')
		FROM elections_officiel_cache
		WHERE UPPER(code_insee) = ?
		   OR (LENGTH(code_insee) > 5 AND UPPER(SUBSTR(code_insee, LENGTH(code_insee) - 4)) = ?)
		ORDER BY tour DESC, voix DESC, pct DESC
	`, inseeParam, inseeParam)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	defer rows.Close()

	var ville, villeNorm, dept, rawInsee string
	roundMap := map[int]*electionRoundDetail{}
	var roundOrder []int
	maxTour := 0

	for rows.Next() {
		var v, vn, cd, ci, cand, nuance, statut string
		var tour, voix int
		var pct float64
		if err := rows.Scan(&v, &vn, &cd, &ci, &tour, &cand, &nuance, &pct, &voix, &statut); err != nil {
			continue
		}
		if rawInsee == "" {
			ville = v
			villeNorm = vn
			dept = cd
			rawInsee = ci
		} else if ci != rawInsee {
			// Ne mélanger que la commune exactement correspondante (évite toute collision).
			continue
		}
		if tour > maxTour {
			maxTour = tour
		}
		rd, exists := roundMap[tour]
		if !exists {
			rd = &electionRoundDetail{Tour: tour, Candidates: []electionRoundCandidate{}}
			roundMap[tour] = rd
			roundOrder = append(roundOrder, tour)
		}
		rd.TotalVoix += voix
		rd.Candidates = append(rd.Candidates, electionRoundCandidate{
			Rank:     len(rd.Candidates) + 1,
			Candidat: cand,
			Nuance:   nuance,
			Pct:      pct,
			Voix:     voix,
			Statut:   statut,
		})
	}

	if rawInsee == "" {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "commune introuvable"})
		return
	}

	sort.Sort(sort.Reverse(sort.IntSlice(roundOrder)))
	rounds := make([]electionRoundDetail, 0, len(roundOrder))
	for _, t := range roundOrder {
		rd := roundMap[t]
		for i := range rd.Candidates {
			if t == maxTour && rd.Candidates[i].Rank == 1 {
				rd.Candidates[i].IsWinner = true
			}
		}
		rounds = append(rounds, *rd)
	}

	var lastSync string
	_ = db.QueryRow(`SELECT COALESCE(last_sync, '') FROM elections_sync_status WHERE election_slug = ?`, slug).Scan(&lastSync)

	// Maillage interne : top 12 villes du département (hors commune courante)
	deptTopCities := make([]electionCommuneSummaryRow, 0, 12)
	topRows, topErr := db.Query(`
		WITH dept_rows AS (
			SELECT ville, COALESCE(code_departement, '') AS code_departement, code_insee,
			       tour, candidat, COALESCE(nuance, '') AS nuance, pct, COALESCE(voix, 0) AS voix
			FROM elections_officiel_cache
			WHERE UPPER(code_departement) = ? AND code_insee != ?
		),
		latest AS (
			SELECT code_insee, MAX(tour) AS max_tour FROM dept_rows GROUP BY code_insee
		)
		SELECT d.ville, d.code_departement, d.code_insee, l.max_tour,
		       SUM(d.voix) AS total_voix
		FROM dept_rows d
		JOIN latest l ON d.code_insee = l.code_insee AND d.tour = l.max_tour
		GROUP BY d.code_insee
		ORDER BY total_voix DESC
		LIMIT 12
	`, strings.ToUpper(dept), rawInsee)
	if topErr == nil {
		type rawTop struct {
			ville, cd, ci      string
			maxTour, totalVoix int
		}
		var raws []rawTop
		for topRows.Next() {
			var rt rawTop
			if err := topRows.Scan(&rt.ville, &rt.cd, &rt.ci, &rt.maxTour, &rt.totalVoix); err == nil {
				raws = append(raws, rt)
			}
		}
		_ = topRows.Close()
		for _, rt := range raws {
			cands := loadTopCandidatesForCity(db, rt.ci, rt.maxTour, 1)
			var wCand electionCandidateLite
			if len(cands) > 0 {
				wCand = cands[0]
			}
			deptTopCities = append(deptTopCities, electionCommuneSummaryRow{
				Ville:           rt.ville,
				CodeDepartement: rt.cd,
				CodeInsee:       rt.ci,
				Insee5:          normalizeInsee5(rt.ci, rt.cd),
				MaxTour:         rt.maxTour,
				TotalVoix:       rt.totalVoix,
				Winner:          wCand,
			})
		}
	}

	// Maillage interne : 12 communes voisines alphabétiques (6 avant + 6 après)
	neighbors := make([]electionCommuneLink, 0, 12)
	scanNeighbors := func(query string, args ...any) []electionCommuneLink {
		nr, nErr := db.Query(query, args...)
		if nErr != nil {
			return nil
		}
		defer nr.Close()
		var out []electionCommuneLink
		for nr.Next() {
			var v, cd, ci string
			if err := nr.Scan(&v, &cd, &ci); err == nil {
				out = append(out, electionCommuneLink{
					Ville:           v,
					CodeDepartement: cd,
					CodeInsee:       ci,
					Insee5:          normalizeInsee5(ci, cd),
				})
			}
		}
		return out
	}
	before := scanNeighbors(`
		SELECT DISTINCT ville, COALESCE(code_departement, ''), code_insee
		FROM elections_officiel_cache
		WHERE UPPER(code_departement) = ? AND ville_norm < ? AND code_insee != ?
		ORDER BY ville_norm DESC
		LIMIT 6
	`, strings.ToUpper(dept), villeNorm, rawInsee)
	for i := len(before) - 1; i >= 0; i-- {
		neighbors = append(neighbors, before[i])
	}
	after := scanNeighbors(`
		SELECT DISTINCT ville, COALESCE(code_departement, ''), code_insee
		FROM elections_officiel_cache
		WHERE UPPER(code_departement) = ? AND ville_norm > ? AND code_insee != ?
		ORDER BY ville_norm ASC
		LIMIT 6
	`, strings.ToUpper(dept), villeNorm, rawInsee)
	neighbors = append(neighbors, after...)

	writeJSON(w, http.StatusOK, map[string]any{
		"slug":             slug,
		"label":            formatElectionLabel(slug),
		"ville":            ville,
		"codeDepartement":  dept,
		"codeInsee":        rawInsee,
		"insee5":           normalizeInsee5(rawInsee, dept),
		"codesPostaux":     postcodesForInsee(normalizeInsee5(rawInsee, dept)),
		"maxTour":          maxTour,
		"lastSync":         lastSync,
		"rounds":           rounds,
		"deptTopCities":    deptTopCities,
		"neighborCommunes": neighbors,
	})
}

// suggestElectionCommunes — GET /api/elections/{slug}/suggest?q=&dept=&limit=10
func (srv *Server) suggestElectionCommunes(w http.ResponseWriter, r *http.Request) {
	slug, path, ok := srv.validateRegisteredElection(w, r.PathValue("slug"))
	if !ok {
		return
	}
	qRaw := strings.TrimSpace(r.URL.Query().Get("q"))
	qNorm := foldFrenchASCII(qRaw)
	if len(qNorm) < 1 {
		writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "items": []electionSuggestItem{}})
		return
	}
	dept := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("dept")))
	if dept != "" && !electionDeptRe.MatchString(dept) {
		dept = ""
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}
	if _, err := os.Stat(path); err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"slug": slug, "items": []electionSuggestItem{}})
		return
	}
	db, err := openElectionDBHandle(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	prefixPattern := qNorm + "%"
	containsPattern := "%" + qNorm + "%"
	inseePattern := strings.ToUpper(qNorm) + "%"

	var conds []string
	var args []any
	basePred := `(e.ville_norm LIKE ? OR UPPER(e.code_departement) = ? OR UPPER(e.code_insee) LIKE ? OR (LENGTH(e.code_insee) > 5 AND UPPER(SUBSTR(e.code_insee, LENGTH(e.code_insee) - 4)) LIKE ?)`
	args = append(args, containsPattern, strings.ToUpper(qNorm), inseePattern, inseePattern)
	if pcInsees := inseesForPostcodePrefix(qNorm, 60); len(pcInsees) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(pcInsees)), ",")
		basePred += ` OR UPPER(e.code_insee) IN (` + placeholders + `) OR (LENGTH(e.code_insee) > 5 AND UPPER(SUBSTR(e.code_insee, LENGTH(e.code_insee) - 4)) IN (` + placeholders + `))`
		for _, code := range pcInsees {
			args = append(args, code)
		}
		for _, code := range pcInsees {
			args = append(args, code)
		}
	}
	basePred += `)`
	conds = append(conds, basePred)
	if dept != "" {
		conds = append(conds, `UPPER(e.code_departement) = ?`)
		args = append(args, dept)
	}
	args = append(args, prefixPattern, limit)

	query := `
		WITH matched AS (
			SELECT e.code_insee, MAX(e.tour) AS max_tour
			FROM elections_officiel_cache e
			WHERE ` + strings.Join(conds, " AND ") + `
			GROUP BY e.code_insee
		)
		SELECT e.ville, COALESCE(e.code_departement, ''), e.code_insee, m.max_tour,
		       SUM(COALESCE(e.voix, 0)) AS total_voix,
		       e.ville_norm
		FROM elections_officiel_cache e
		JOIN matched m ON e.code_insee = m.code_insee AND e.tour = m.max_tour
		GROUP BY e.code_insee
		ORDER BY (CASE WHEN e.ville_norm LIKE ? THEN 0 ELSE 1 END), total_voix DESC
		LIMIT ?
	`
	rows, err := db.Query(query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	type rawMatch struct {
		ville, cd, ci, vn  string
		maxTour, totalVoix int
	}
	var raws []rawMatch
	for rows.Next() {
		var rm rawMatch
		if err := rows.Scan(&rm.ville, &rm.cd, &rm.ci, &rm.maxTour, &rm.totalVoix, &rm.vn); err == nil {
			raws = append(raws, rm)
		}
	}
	_ = rows.Close()

	items := make([]electionSuggestItem, 0, len(raws))
	for _, rm := range raws {
		cands := loadTopCandidatesForCity(db, rm.ci, rm.maxTour, 1)
		it := electionSuggestItem{
			Ville:           rm.ville,
			CodeDepartement: rm.cd,
			CodeInsee:       rm.ci,
			Insee5:          normalizeInsee5(rm.ci, rm.cd),
			CodesPostaux:    postcodesForInsee(normalizeInsee5(rm.ci, rm.cd)),
			MaxTour:         rm.maxTour,
			TotalVoix:       rm.totalVoix,
		}
		if len(cands) > 0 {
			it.WinnerPct = cands[0].Pct
			it.WinnerName = cands[0].Candidat
			it.WinnerNuance = cands[0].Nuance
		}
		items = append(items, it)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"slug":  slug,
		"items": items,
	})
}
