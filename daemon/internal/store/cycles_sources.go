package store

import (
	"fmt"
	"strings"
	"time"
)

// ── Cycles (historique « Suivi » du studio) ──────────────────────────────────

// CycleStep — une étape d'un cycle (Aspiré, Trié, Rédigé, Validé, Publié…).
type CycleStep struct {
	Type       string `json:"type"`
	Label      string `json:"label"`
	Status     string `json:"status"` // ok | error | skipped
	DurationMS int64  `json:"durationMs"`
	Error      string `json:"error,omitempty"`
	Detail     string `json:"detail,omitempty"`
}

// Cycle — un passage complet du pipeline (ou une diffusion publisher).
type Cycle struct {
	ID         int64       `json:"id"`
	StartedAt  string      `json:"started_at"`
	EndedAt    string      `json:"ended_at"`
	DurationMS int64       `json:"durationMs"`
	Source     string      `json:"source"` // pipeline | publisher
	Error      string      `json:"error,omitempty"`
	Steps      []CycleStep `json:"steps"`
}

// StartCycle — ouvre un nouveau cycle (source : pipeline | publisher).
func (c *Client) StartCycle(source string) (int64, error) {
	res, err := c.db.Exec(`INSERT INTO daemon_cycles(started_at, source) VALUES(?,?)`,
		time.Now().UTC().Format(time.RFC3339), source)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// RecordCycleStep — enregistre une étape du cycle en cours.
func (c *Client) RecordCycleStep(cycleID int64, stepType, label, status string, dur time.Duration, errMsg, detail string) error {
	if cycleID <= 0 {
		return nil
	}
	_, err := c.db.Exec(`INSERT INTO daemon_cycle_steps(cycle_id, type, label, status, duration_ms, error, detail) VALUES(?,?,?,?,?,?,?)`,
		cycleID, stepType, label, status, dur.Milliseconds(), errMsg, detail)
	return err
}

// EndCycle — clôt le cycle (durée totale + erreur globale éventuelle).
func (c *Client) EndCycle(cycleID int64, err error, dur time.Duration) error {
	if cycleID <= 0 {
		return nil
	}
	errStr := ""
	if err != nil {
		errStr = err.Error()
	}
	_, e := c.db.Exec(`UPDATE daemon_cycles SET ended_at=?, duration_ms=?, error=? WHERE id=?`,
		time.Now().UTC().Format(time.RFC3339), dur.Milliseconds(), errStr, cycleID)
	return e
}

// ListCycles — les derniers cycles, du plus récent au plus ancien, chacun
// avec ses étapes dans l'ordre d'exécution.
func (c *Client) ListCycles(limit int) ([]Cycle, error) {
	if limit <= 0 || limit > 50 {
		limit = 12
	}
	rows, err := c.db.Query(`SELECT id, COALESCE(started_at,''), COALESCE(ended_at,''), duration_ms, source, COALESCE(error,'') FROM daemon_cycles ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	var cycles []Cycle
	for rows.Next() {
		var cy Cycle
		if err := rows.Scan(&cy.ID, &cy.StartedAt, &cy.EndedAt, &cy.DurationMS, &cy.Source, &cy.Error); err != nil {
			rows.Close()
			return nil, err
		}
		cycles = append(cycles, cy)
	}
	// On ferme les lignes AVANT de relire la connexion unique (SetMaxOpenConns(1)) :
	// une requête imbriquée sur le même *sql.DB se bloquerait sinon.
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Puis on charge les étapes de chaque cycle, connexion libérée.
	for i := range cycles {
		steps, err := c.listCycleSteps(cycles[i].ID)
		if err != nil {
			return nil, err
		}
		cycles[i].Steps = steps
	}
	// Ordre chronologique pour la timeline (plus vieux en premier).
	for i, j := 0, len(cycles)-1; i < j; i, j = i+1, j-1 {
		cycles[i], cycles[j] = cycles[j], cycles[i]
	}
	return cycles, nil
}

func (c *Client) listCycleSteps(cycleID int64) ([]CycleStep, error) {
	rows, err := c.db.Query(`SELECT type, label, status, duration_ms, COALESCE(error,''), COALESCE(detail,'') FROM daemon_cycle_steps WHERE cycle_id = ? ORDER BY id ASC`, cycleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CycleStep
	for rows.Next() {
		var st CycleStep
		if err := rows.Scan(&st.Type, &st.Label, &st.Status, &st.DurationMS, &st.Error, &st.Detail); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// ── Sources (depuis le YAML) ────────────────────────────────────────────────

func (c *Client) GetActiveSources() ([]Source, error) {
	settings, err := c.GetSettings()
	if err != nil {
		return nil, err
	}
	out := []Source{}
	appendURLs := func(raw any, typ string) {
		switch v := raw.(type) {
		case []string:
			for _, url := range v {
				out = append(out, makeSource(len(out)+1, url, typ))
			}
		case []any:
			for _, item := range v {
				if u, ok := item.(string); ok {
					out = append(out, makeSource(len(out)+1, u, typ))
				}
			}
		}
	}
	if ing, ok := settings["ingestion"].(map[string]any); ok {
		if src, ok := ing["sources"].(map[string]any); ok {
			appendURLs(src["rss"], "RSS")
		}
	}
	return out, nil
}

func makeSource(n int, url, typ string) Source {
	host := url
	if u, err := parseHost(url); err == nil {
		host = u
	}
	return Source{
		ID:                ID(fmt.Sprintf("%d", n)),
		URL:               url,
		Type:              typ,
		SourceName:        host,
		SourceBias:        "Indépendant",
		TrustScore:        trustFromURL(url),
		AllowSourceImages: trustFromURL(url) >= 7,
		Active:            true,
	}
}

func parseHost(raw string) (string, error) {
	u := strings.TrimPrefix(strings.TrimPrefix(raw, "https://"), "http://")
	i := strings.IndexAny(u, "/?")
	if i >= 0 {
		u = u[:i]
	}
	if u == "" {
		return "", fmt.Errorf("host vide")
	}
	return strings.TrimPrefix(u, "www."), nil
}

// trustFromURL reproduit la source_trust_map du VPS (🟢9 · 🟡7 · 🔴3).
func trustFromURL(url string) int {
	h := strings.ToLower(url)
	high := []string{"mediapart", "humanite", "blast", "reporterre", "basta", "politis", "arretsurimages", "972mag", "amnesty", "hrw", "btselem", "fidh", "phr", "palestinechronicle", "wafa", "palinfo", "maannews"}
	medium := []string{"france24", "rfi", "francetvinfo", "lemonde", "leparisien", "lacroix", "la-croix", "rtl", "nouvelobs", "globalvoices", "thenewhumanitarian", "theconversation", "chathamhouse", "haaretz", "un.org"}
	low := []string{"lefigaro", "figaro", "cnews", "bfmtv", "freedomhouse"}
	for _, k := range high {
		if strings.Contains(h, k) {
			return 9
		}
	}
	for _, k := range medium {
		if strings.Contains(h, k) {
			return 7
		}
	}
	for _, k := range low {
		if strings.Contains(h, k) {
			return 3
		}
	}
	return 5
}

// ── Santé des sources (radar_source_health de l'ancien radar) ────────────────

type SourceHealth struct {
	URL                 string `json:"url"`
	Type                string `json:"type"`
	SourceName          string `json:"source_name"`
	ConsecutiveFailures int    `json:"consecutive_failures"`
	LastStatus          string `json:"last_status"`
	LastError           string `json:"last_error"`
	Status              string `json:"status"` // HEALTHY / DEGRADED / DISABLED
	LastOKAt            string `json:"last_ok_at"`
	LastCheckAt         string `json:"last_check_at"`
}

// RecordSourceHealth — mis à jour par le nœud ingestion à chaque aspiration.
// Un succès remet les échecs à zéro ; un échec les incrémente. Au-delà du
// seuil (5 échecs consécutifs) la source passe DISABLED (quarantaine), sinon
// DEGRADED.
func (c *Client) RecordSourceHealth(url, typ, name string, ok bool, statusText, errMsg string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if ok {
		_, err := c.db.Exec(`
			INSERT INTO daemon_source_health(url, type, source_name, consecutive_failures, last_status, last_error, status, last_ok_at, last_check_at, updated_at)
			VALUES(?,?,?,0,?,NULL,'HEALTHY',?,?,?)
			ON CONFLICT(url) DO UPDATE SET
				type=excluded.type, source_name=excluded.source_name,
				consecutive_failures=0, last_status=excluded.last_status, last_error=NULL,
				status='HEALTHY', last_ok_at=excluded.last_ok_at, last_check_at=excluded.last_check_at,
				updated_at=excluded.updated_at`,
			url, typ, name, statusText, now, now, now)
		return err
	}
	_, err := c.db.Exec(`
		INSERT INTO daemon_source_health(url, type, source_name, consecutive_failures, last_status, last_error, status, last_check_at, updated_at)
		VALUES(?,?,?,1,?,?,'DEGRADED',?,?)
		ON CONFLICT(url) DO UPDATE SET
			type=excluded.type, source_name=excluded.source_name,
			consecutive_failures=daemon_source_health.consecutive_failures+1,
			last_status=excluded.last_status, last_error=excluded.last_error,
			status=CASE WHEN daemon_source_health.consecutive_failures+1 >= 5 THEN 'DISABLED' ELSE 'DEGRADED' END,
			last_check_at=excluded.last_check_at, updated_at=excluded.updated_at`,
		url, typ, name, statusText, errMsg, now, now)
	return err
}

// GetSourceHealth — toute la table, pour GET /api/sources-health du studio.
func (c *Client) GetSourceHealth() ([]SourceHealth, error) {
	rows, err := c.db.Query(`
		SELECT url, type, COALESCE(source_name,''), consecutive_failures,
		       COALESCE(last_status,''), COALESCE(last_error,''), status,
		       COALESCE(last_ok_at,''), COALESCE(last_check_at,'')
		FROM daemon_source_health ORDER BY status DESC, consecutive_failures DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SourceHealth{}
	for rows.Next() {
		var h SourceHealth
		if err := rows.Scan(&h.URL, &h.Type, &h.SourceName, &h.ConsecutiveFailures,
			&h.LastStatus, &h.LastError, &h.Status, &h.LastOKAt, &h.LastCheckAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// ── Seen URLs ───────────────────────────────────────────────────────────────

// SeenURLInfo stocke les métadonnées de détection de mise à jour pour chaque URL.
type SeenURLInfo struct {
	URL          string
	ContentHash  string
	ETag         string
	LastModified string
}

func (c *Client) GetSeenURLsMap() (map[string]SeenURLInfo, error) {
	rows, err := c.db.Query(`SELECT url, COALESCE(content_hash, ''), COALESCE(etag, ''), COALESCE(last_modified, '') FROM daemon_seen_urls`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]SeenURLInfo)
	for rows.Next() {
		var info SeenURLInfo
		if err := rows.Scan(&info.URL, &info.ContentHash, &info.ETag, &info.LastModified); err != nil {
			return nil, err
		}
		out[info.URL] = info
	}
	return out, rows.Err()
}

func (c *Client) GetSeenURLs() ([]string, error) {
	rows, err := c.db.Query(`SELECT url FROM daemon_seen_urls`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (c *Client) UpsertSeenURLs(infos []SeenURLInfo) error {
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`
		INSERT INTO daemon_seen_urls(url, content_hash, etag, last_modified, created_at)
		VALUES(?, ?, ?, ?, strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		ON CONFLICT(url) DO UPDATE SET
			content_hash=excluded.content_hash,
			etag=excluded.etag,
			last_modified=excluded.last_modified
	`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, info := range infos {
		if _, err := stmt.Exec(info.URL, info.ContentHash, info.ETag, info.LastModified); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (c *Client) PurgeSeenURLs(before time.Time) error {
	_, err := c.db.Exec(`DELETE FROM daemon_seen_urls WHERE created_at < ?`, before.UTC().Format(time.RFC3339))
	return err
}
