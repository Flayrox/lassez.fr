package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

var (
	electionDBsMu sync.Mutex
	electionDBs   = map[string]*sql.DB{}
)

func openElectionDBHandle(path string) (*sql.DB, error) {
	electionDBsMu.Lock()
	defer electionDBsMu.Unlock()
	if db, ok := electionDBs[path]; ok {
		return db, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	electionDBs[path] = db
	return db, nil
}

func evictElectionDBHandle(path string) {
	electionDBsMu.Lock()
	defer electionDBsMu.Unlock()
	if db, ok := electionDBs[path]; ok {
		_ = db.Close()
		delete(electionDBs, path)
	}
	clearElectionOverviewCache()
}

// CloseCachedDBs ferme proprement les connexions SQLite mises en cache (élections + templates).
func CloseCachedDBs() {
	electionDBsMu.Lock()
	for p, db := range electionDBs {
		_ = db.Close()
		delete(electionDBs, p)
	}
	electionDBsMu.Unlock()

	slideTemplatesDBsMu.Lock()
	for p, db := range slideTemplatesDBs {
		_ = db.Close()
		delete(slideTemplatesDBs, p)
	}
	slideTemplatesDBsMu.Unlock()
}

// Élections — registre des scrutins (data/elections/).
//
// Depuis le refactor des bases : UN fichier SQLite par élection
// (data/elections/{slug}.db) + un registre JSON (registry.json) qui liste les
// scrutins affichés et la cible. Ces endpoints permettent au studio de gérer le
// registre sans toucher au front : lister, créer un scrutin (fichier + entrée
// registre), changer la cible/affichage, supprimer.

var electionSlugRe = regexp.MustCompile(`^[a-zA-Z0-9-]{3,40}$`)

type electionInfo struct {
	Slug        string `json:"slug"`
	Label       string `json:"label"`
	Displayed   bool   `json:"displayed"`
	InSitemap   bool   `json:"inSitemap"`
	IsTarget    bool   `json:"isTarget"`
	FileExists  bool   `json:"fileExists"`
	FileSizeKB  int64  `json:"fileSizeKb"`
	Communes    int    `json:"communes"`
	Departments int    `json:"departments"`
}

func formatElectionLabel(slug string) string {
	labels := map[string]string{
		"municipales":     "Municipales",
		"presidentielle":  "Présidentielle",
		"presidentielles": "Présidentielles",
		"legislatives":    "Législatives",
		"europeennes":     "Européennes",
		"regionales":      "Régionales",
		"departementales": "Départementales",
		"cantonales":      "Cantonales",
		"referendums":     "Référendums",
	}
	parts := strings.Split(slug, "-")
	for i, p := range parts {
		if p == "" {
			continue
		}
		if mapped, ok := labels[strings.ToLower(p)]; ok {
			parts[i] = mapped
		} else if len(p) > 0 && !(len(p) == 4 && p[0] >= '0' && p[0] <= '9') {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

// electionsDir — dossier des bases par élection, dérivé du dossier de la base
// pipeline (data/pipeline.db → data/elections/). Défaut relatif si PIPELINE_DB_PATH absent.
func (srv *Server) electionsDir() string {
	// On dérive du chemin de la base pipeline (même dossier).
	dir := filepath.Dir(srv.Client.DBPath())
	return filepath.Join(dir, "elections")
}

func (srv *Server) registryPath() string {
	return filepath.Join(srv.electionsDir(), "registry.json")
}

type electionsRegistry struct {
	DisplaySlugs []string `json:"displaySlugs"`
	SitemapSlugs []string `json:"sitemapSlugs"`
	TargetSlug   string   `json:"targetSlug"`
}

func (srv *Server) readRegistry() electionsRegistry {
	reg := electionsRegistry{
		DisplaySlugs: []string{},
		SitemapSlugs: nil,
		TargetSlug:   "",
	}
	raw, err := os.ReadFile(srv.registryPath())
	if err == nil {
		_ = json.Unmarshal(raw, &reg)
	}
	if reg.DisplaySlugs == nil {
		reg.DisplaySlugs = []string{}
	}
	// Rétrocompatibilité : si registry.json ne contenait pas encore sitemapSlugs,
	// les scrutins affichés sont inclus par défaut dans le sitemap.
	if reg.SitemapSlugs == nil {
		reg.SitemapSlugs = append([]string{}, reg.DisplaySlugs...)
	}
	return reg
}

func (srv *Server) writeRegistry(reg electionsRegistry) error {
	b, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(srv.registryPath(), b, 0o644)
}

// electionDbPath — chemin du fichier d'une élection (slug validé).
func (srv *Server) electionDbPath(slug string) (string, error) {
	if !electionSlugRe.MatchString(slug) {
		return "", fmt.Errorf("slug invalide : %q (attendu lettres/chiffres/tirets, 3-40 chars)", slug)
	}
	return filepath.Join(srv.electionsDir(), slug+".db"), nil
}

// createElectionDb — crée un fichier SQLite vide avec le schéma élection.
func createElectionDb(path string) error {
	db, err := openElectionDBHandle(path)
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS elections_officiel_cache (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			election_slug TEXT NOT NULL,
			code_departement TEXT,
			code_insee TEXT,
			ville TEXT NOT NULL,
			ville_norm TEXT,
			tour INTEGER NOT NULL,
			candidat TEXT NOT NULL,
			nuance TEXT,
			pct REAL NOT NULL,
			voix INTEGER,
			statut TEXT,
			updated_at TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS elections_resultats (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			election_slug TEXT NOT NULL DEFAULT 'municipales-2026',
			ville TEXT NOT NULL,
			tour INTEGER NOT NULL DEFAULT 1,
			candidat TEXT NOT NULL,
			nuance TEXT,
			pct REAL NOT NULL DEFAULT 0,
			voix INTEGER DEFAULT 0,
			statut TEXT DEFAULT 'elimine' CHECK(statut IN ('elu', 'qualifie', 'elimine', 'retrait')),
			active INTEGER DEFAULT 1,
			updated_at TEXT DEFAULT (datetime('now')),
			UNIQUE(election_slug, ville, tour, candidat)
		)`,
		`CREATE TABLE IF NOT EXISTS elections_sync_status (
			election_slug TEXT PRIMARY KEY,
			last_sync TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS election_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// electionStats — compteurs (communes, départements) depuis une base élection.
func electionStats(path string) (communes, departments int) {
	if _, err := os.Stat(path); err != nil {
		return 0, 0
	}
	db, err := openElectionDBHandle(path)
	if err != nil {
		return 0, 0
	}
	_ = db.QueryRow(`SELECT COUNT(DISTINCT code_insee), COUNT(DISTINCT code_departement) FROM elections_officiel_cache`).Scan(&communes, &departments)
	return
}

func isRegisteredElection(reg electionsRegistry, slug string) bool {
	if slug == "" {
		return false
	}
	return reg.TargetSlug == slug || contains(reg.DisplaySlugs, slug) || contains(reg.SitemapSlugs, slug)
}

// listElections — GET /api/elections → registre + infos de chaque scrutin.
func (srv *Server) listElections(w http.ResponseWriter, r *http.Request) {
	reg := srv.readRegistry()
	dir := srv.electionsDir()
	target := reg.TargetSlug
	displayed := map[string]bool{}
	for _, s := range reg.DisplaySlugs {
		displayed[s] = true
	}
	inSitemap := map[string]bool{}
	for _, s := range reg.SitemapSlugs {
		inSitemap[s] = true
	}

	// Union : scrutins du registre + fichiers .db présents sur disque (admin uniquement).
	bySlug := map[string]bool{}
	for _, s := range reg.DisplaySlugs {
		bySlug[s] = true
	}
	for _, s := range reg.SitemapSlugs {
		bySlug[s] = true
	}
	if target != "" {
		bySlug[target] = true
	}
	if srv.hasValidAdminToken(r) {
		if entries, err := os.ReadDir(dir); err == nil {
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".db") {
					bySlug[strings.TrimSuffix(e.Name(), ".db")] = true
				}
			}
		}
	}

	slugs := make([]string, 0, len(bySlug))
	for s := range bySlug {
		slugs = append(slugs, s)
	}
	sort.Strings(slugs)

	out := make([]electionInfo, 0, len(slugs))
	for _, s := range slugs {
		path, err := srv.electionDbPath(s)
		info := electionInfo{
			Slug:      s,
			Label:     formatElectionLabel(s),
			Displayed: displayed[s],
			InSitemap: inSitemap[s],
			IsTarget:  s == target,
		}
		if err == nil {
			if st, err := os.Stat(path); err == nil {
				info.FileExists = true
				info.FileSizeKB = st.Size() / 1024
			}
			info.Communes, info.Departments = electionStats(path)
		}
		out = append(out, info)
	}

	writeJSON(w, 200, map[string]any{
		"registry":  reg,
		"elections": out,
	})
}

// createElection — POST /api/elections {slug, display?} → crée le fichier
// {slug}.db + l'ajoute au registre (affiché si display != false).
func (srv *Server) createElection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Slug    string `json:"slug"`
		Display *bool  `json:"display"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "corps JSON invalide : " + err.Error()})
		return
	}
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if !electionSlugRe.MatchString(req.Slug) {
		writeJSON(w, 400, map[string]any{"error": "slug invalide (lettres/chiffres/tirets, 3-40 chars)"})
		return
	}
	path, err := srv.electionDbPath(req.Slug)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}

	display := true
	if req.Display != nil {
		display = *req.Display
	}

	reg := srv.readRegistry()
	// Le premier scrutin créé devient la cible s'il n'y en a pas encore.
	if reg.TargetSlug == "" {
		reg.TargetSlug = req.Slug
	}

	// Création du fichier (ne réécrase pas un fichier existant avec des données).
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := createElectionDb(path); err != nil {
			writeJSON(w, 500, map[string]any{"error": "création de la base : " + err.Error()})
			return
		}
	}

	if display && !contains(reg.DisplaySlugs, req.Slug) {
		reg.DisplaySlugs = append(reg.DisplaySlugs, req.Slug)
	}
	if display && !contains(reg.SitemapSlugs, req.Slug) {
		reg.SitemapSlugs = append(reg.SitemapSlugs, req.Slug)
	}
	if err := srv.writeRegistry(reg); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "slug": req.Slug, "registry": reg})
}

// updateElection — PATCH /api/elections {slug, display?, inSitemap?, target?} → afficher/
// masquer un scrutin, activer/retirer du sitemap ou le définir comme cible.
func (srv *Server) updateElection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Slug      string `json:"slug"`
		Display   *bool  `json:"display"`
		InSitemap *bool  `json:"inSitemap"`
		Target    *bool  `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "corps JSON invalide : " + err.Error()})
		return
	}
	req.Slug = strings.TrimSpace(strings.ToLower(req.Slug))
	if !electionSlugRe.MatchString(req.Slug) {
		writeJSON(w, 400, map[string]any{"error": "slug invalide"})
		return
	}

	reg := srv.readRegistry()

	if req.Display != nil {
		if *req.Display {
			if !contains(reg.DisplaySlugs, req.Slug) {
				reg.DisplaySlugs = append(reg.DisplaySlugs, req.Slug)
			}
		} else {
			reg.DisplaySlugs = remove(reg.DisplaySlugs, req.Slug)
		}
	}
	if req.InSitemap != nil {
		if *req.InSitemap {
			if !contains(reg.SitemapSlugs, req.Slug) {
				reg.SitemapSlugs = append(reg.SitemapSlugs, req.Slug)
			}
		} else {
			reg.SitemapSlugs = remove(reg.SitemapSlugs, req.Slug)
		}
	}
	if req.Target != nil && *req.Target {
		reg.TargetSlug = req.Slug
	}
	if err := srv.writeRegistry(reg); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "registry": reg})
}

// electionResultRow représente une ligne de résultat officiel ou vérifié.
type electionResultRow struct {
	Ville           string  `json:"ville"`
	CodeDepartement string  `json:"codeDepartement,omitempty"`
	CodeInsee       string  `json:"codeInsee,omitempty"`
	Tour            int     `json:"tour"`
	Candidat        string  `json:"candidat"`
	Nuance          string  `json:"nuance,omitempty"`
	Pct             float64 `json:"pct"`
	Voix            int     `json:"voix"`
	Statut          string  `json:"statut,omitempty"`
}

// getElectionSummary — GET /api/elections/{slug}/summary
// Lecture seule hybride : renvoie les compteurs et résultats si {slug}.db contient des données,
// sinon available: false sans erreur 500 pour laisser Astro afficher un état éditorial propre.
func (srv *Server) getElectionSummary(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(strings.ToLower(r.PathValue("slug")))
	path, err := srv.electionDbPath(slug)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	reg := srv.readRegistry()
	if !isRegisteredElection(reg, slug) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "scrutin introuvable"})
		return
	}
	displayed := contains(reg.DisplaySlugs, slug)
	inSitemap := contains(reg.SitemapSlugs, slug)

	base := map[string]any{
		"slug":        slug,
		"label":       formatElectionLabel(slug),
		"displayed":   displayed,
		"inSitemap":   inSitemap,
		"isTarget":    reg.TargetSlug == slug,
		"available":   false,
		"communes":    0,
		"departments": 0,
		"lastSync":    "",
		"sample":      []electionResultRow{},
	}

	if _, statErr := os.Stat(path); statErr != nil {
		base["reason"] = "no_db"
		writeJSON(w, 200, base)
		return
	}

	db, err := openElectionDBHandle(path)
	if err != nil {
		base["reason"] = "db_open_error"
		writeJSON(w, 200, base)
		return
	}

	var communes, departments, rowCount int
	var lastSync string
	_ = db.QueryRow(`SELECT COUNT(DISTINCT code_insee), COUNT(DISTINCT code_departement), COUNT(*) FROM elections_officiel_cache`).Scan(&communes, &departments, &rowCount)
	_ = db.QueryRow(`SELECT COALESCE(last_sync, '') FROM elections_sync_status WHERE election_slug = ?`, slug).Scan(&lastSync)

	if rowCount == 0 {
		_ = db.QueryRow(`SELECT COUNT(*) FROM elections_resultats WHERE active = 1`).Scan(&rowCount)
	}
	if rowCount == 0 {
		base["reason"] = "empty_db"
		base["lastSync"] = lastSync
		writeJSON(w, 200, base)
		return
	}

	sample := queryElectionResults(db, slug, "", "", 0, 120)
	base["available"] = true
	base["communes"] = communes
	base["departments"] = departments
	base["totalRows"] = rowCount
	base["lastSync"] = lastSync
	base["sample"] = sample
	writeJSON(w, 200, base)
}

// getElectionResults — GET /api/elections/{slug}/results?q=&dept=&tour=&limit=
func (srv *Server) getElectionResults(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(strings.ToLower(r.PathValue("slug")))
	path, err := srv.electionDbPath(slug)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": err.Error()})
		return
	}
	reg := srv.readRegistry()
	if !isRegisteredElection(reg, slug) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "scrutin introuvable"})
		return
	}
	if _, statErr := os.Stat(path); statErr != nil {
		writeJSON(w, 200, map[string]any{"slug": slug, "available": false, "items": []electionResultRow{}})
		return
	}
	db, err := openElectionDBHandle(path)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	dept := strings.TrimSpace(r.URL.Query().Get("dept"))
	tour, _ := strconv.Atoi(r.URL.Query().Get("tour"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	items := queryElectionResults(db, slug, q, dept, tour, limit)
	writeJSON(w, 200, map[string]any{
		"slug":      slug,
		"available": len(items) > 0,
		"items":     items,
	})
}

func queryElectionResults(db *sql.DB, slug, q, dept string, tour, limit int) []electionResultRow {
	var conds []string
	var args []any

	if q != "" {
		like := "%" + strings.ToLower(q) + "%"
		conds = append(conds, `(LOWER(ville) LIKE ? OR LOWER(candidat) LIKE ?)`)
		args = append(args, like, like)
	}
	if dept != "" {
		conds = append(conds, `code_departement = ?`)
		args = append(args, dept)
	}
	if tour > 0 {
		conds = append(conds, `tour = ?`)
		args = append(args, tour)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	sqlQuery := fmt.Sprintf(`SELECT ville, COALESCE(code_departement, ''), COALESCE(code_insee, ''), tour, candidat, COALESCE(nuance, ''), pct, COALESCE(voix, 0), COALESCE(statut, '') FROM elections_officiel_cache %s ORDER BY tour DESC, voix DESC, pct DESC LIMIT ?`, where)
	args = append(args, limit)

	rows, err := db.Query(sqlQuery, args...)
	out := make([]electionResultRow, 0)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item electionResultRow
			if scanErr := rows.Scan(&item.Ville, &item.CodeDepartement, &item.CodeInsee, &item.Tour, &item.Candidat, &item.Nuance, &item.Pct, &item.Voix, &item.Statut); scanErr == nil {
				out = append(out, item)
			}
		}
	}
	if len(out) > 0 {
		return out
	}

	// Repli sur elections_resultats si le cache officiel est vide.
	var rConds []string
	var rArgs []any
	rConds = append(rConds, `active = 1`)
	if slug != "" {
		rConds = append(rConds, `election_slug = ?`)
		rArgs = append(rArgs, slug)
	}
	if q != "" {
		like := "%" + strings.ToLower(q) + "%"
		rConds = append(rConds, `(LOWER(ville) LIKE ? OR LOWER(candidat) LIKE ?)`)
		rArgs = append(rArgs, like, like)
	}
	if tour > 0 {
		rConds = append(rConds, `tour = ?`)
		rArgs = append(rArgs, tour)
	}
	rQuery := fmt.Sprintf(`SELECT ville, tour, candidat, COALESCE(nuance, ''), pct, COALESCE(voix, 0), COALESCE(statut, '') FROM elections_resultats WHERE %s ORDER BY tour DESC, voix DESC, pct DESC LIMIT ?`, strings.Join(rConds, " AND "))
	rArgs = append(rArgs, limit)
	rRows, rErr := db.Query(rQuery, rArgs...)
	if rErr == nil {
		defer rRows.Close()
		for rRows.Next() {
			var item electionResultRow
			if scanErr := rRows.Scan(&item.Ville, &item.Tour, &item.Candidat, &item.Nuance, &item.Pct, &item.Voix, &item.Statut); scanErr == nil {
				out = append(out, item)
			}
		}
	}
	return out
}

// deleteElection — DELETE /api/elections?slug=xxx → retire du registre +
// supprime le fichier {slug}.db (les données officielles sont re-synchronisables).
func (srv *Server) deleteElection(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("slug")))
	if !electionSlugRe.MatchString(slug) {
		writeJSON(w, 400, map[string]any{"error": "slug invalide"})
		return
	}
	reg := srv.readRegistry()
	reg.DisplaySlugs = remove(reg.DisplaySlugs, slug)
	reg.SitemapSlugs = remove(reg.SitemapSlugs, slug)
	if reg.TargetSlug == slug {
		// La cible supprimée → le premier scrutin restant devient la cible.
		reg.TargetSlug = ""
		if len(reg.DisplaySlugs) > 0 {
			reg.TargetSlug = reg.DisplaySlugs[0]
		}
	}
	if err := srv.writeRegistry(reg); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	path, _ := srv.electionDbPath(slug)
	evictElectionDBHandle(path)
	if _, err := os.Stat(path); err == nil {
		if err := os.Remove(path); err != nil {
			writeJSON(w, 500, map[string]any{"error": "suppression du fichier : " + err.Error()})
			return
		}
	}
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
	writeJSON(w, 200, map[string]any{"ok": true, "registry": reg})
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func remove(list []string, v string) []string {
	out := list[:0]
	for _, x := range list {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}
