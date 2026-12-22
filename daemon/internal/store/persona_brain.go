package store

import (
	"database/sql"
	"strings"
	"time"
)

// PersonaMemoryEntry représente un élément du goût / radar humain
// (tweet, RT, réponse, like, feedback positif/négatif de modération).
type PersonaMemoryEntry struct {
	ID          int64  `json:"id"`
	Source      string `json:"source"`      // "x_radar" | "x_archive" | "manual" | "feedback"
	Kind        string `json:"kind"`        // "tweet" | "rt" | "reply" | "like" | "positive" | "negative"
	Author      string `json:"author"`      // ex: "xnaowb", "AlertesInfos"
	ExternalID  string `json:"external_id"` // dédoublonnage strict
	Content     string `json:"content"`
	URL         string `json:"url"`
	PublishedAt string `json:"published_at"`
	CreatedAt   string `json:"created_at"`
	Embedding   []byte `json:"-"`
}

// EditorialNote représente une observation méta du Cerveau de Desk réflexif
// (ou le profil éditorial synthétisé de la persona).
type EditorialNote struct {
	ID         int64   `json:"id"`
	Kind       string  `json:"kind"` // "observation" | "persona_profile"
	Title      string  `json:"title"`
	Content    string  `json:"content"`
	Confidence float64 `json:"confidence"`
	CreatedAt  string  `json:"created_at"`
	ExpiresAt  string  `json:"expires_at"`
}

// WatchTask représente une tâche de veille auto-programmée par le Cerveau de Desk.
type WatchTask struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	SearchQuery  string `json:"search_query"`
	Rationale    string `json:"rationale"`
	Status       string `json:"status"` // "ACTIVE" | "DONE" | "EXPIRED"
	Priority     int    `json:"priority"`
	LastRunAt    string `json:"last_run_at"`
	LastFindings string `json:"last_findings"`
	CreatedAt    string `json:"created_at"`
	ExpiresAt    string `json:"expires_at"`
}

func (c *Client) initPersonaBrainSchema() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS daemon_persona_memory (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source TEXT NOT NULL DEFAULT 'manual',
			kind TEXT NOT NULL DEFAULT 'tweet',
			author TEXT DEFAULT '',
			external_id TEXT UNIQUE,
			content TEXT NOT NULL,
			url TEXT DEFAULT '',
			published_at TEXT DEFAULT '',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			embedding BLOB
		)`,
		`CREATE INDEX IF NOT EXISTS idx_persona_kind_created ON daemon_persona_memory(kind, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_editorial_notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			kind TEXT NOT NULL DEFAULT 'observation',
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			confidence REAL NOT NULL DEFAULT 0.7,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			expires_at TEXT DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_editorial_notes_kind ON daemon_editorial_notes(kind, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_watch_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			search_query TEXT NOT NULL,
			rationale TEXT DEFAULT '',
			status TEXT NOT NULL DEFAULT 'ACTIVE',
			priority INTEGER NOT NULL DEFAULT 5,
			last_run_at TEXT DEFAULT '',
			last_findings TEXT DEFAULT '',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			expires_at TEXT DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_watch_tasks_status ON daemon_watch_tasks(status, priority DESC, id DESC)`,
	}
	for _, s := range stmts {
		if _, err := c.db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

// InsertPersonaMemory insère une entrée idempotente (INSERT OR IGNORE sur external_id).
// Retourne true si une nouvelle ligne a été créée.
func (c *Client) InsertPersonaMemory(e PersonaMemoryEntry) (bool, error) {
	if strings.TrimSpace(e.Content) == "" {
		return false, nil
	}
	if e.Source == "" {
		e.Source = "manual"
	}
	if e.Kind == "" {
		e.Kind = "tweet"
	}
	res, err := c.db.Exec(
		`INSERT OR IGNORE INTO daemon_persona_memory
		 (source, kind, author, external_id, content, url, published_at, embedding)
		 VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?)`,
		e.Source, e.Kind, e.Author, strings.TrimSpace(e.ExternalID),
		strings.TrimSpace(e.Content), strings.TrimSpace(e.URL),
		strings.TrimSpace(e.PublishedAt), e.Embedding,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (c *Client) CountPersonaMemory() (int, error) {
	var n int
	err := c.db.QueryRow(`SELECT COUNT(*) FROM daemon_persona_memory`).Scan(&n)
	return n, err
}

func (c *Client) ListPersonaMemory(limit int) ([]PersonaMemoryEntry, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := c.db.Query(
		`SELECT id, COALESCE(source,''), COALESCE(kind,''), COALESCE(author,''),
		        COALESCE(external_id,''), COALESCE(content,''), COALESCE(url,''),
		        COALESCE(published_at,''), COALESCE(created_at,''), embedding
		 FROM daemon_persona_memory
		 ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PersonaMemoryEntry{}
	for rows.Next() {
		var e PersonaMemoryEntry
		if err := rows.Scan(&e.ID, &e.Source, &e.Kind, &e.Author, &e.ExternalID, &e.Content, &e.URL, &e.PublishedAt, &e.CreatedAt, &e.Embedding); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (c *Client) InsertEditorialNote(n EditorialNote) (int64, error) {
	if n.Kind == "" {
		n.Kind = "observation"
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_editorial_notes (kind, title, content, confidence, expires_at)
		 VALUES (?, ?, ?, ?, ?)`,
		n.Kind, strings.TrimSpace(n.Title), strings.TrimSpace(n.Content), n.Confidence, strings.TrimSpace(n.ExpiresAt),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) ListActiveEditorialNotes(limit int) ([]EditorialNote, error) {
	if limit <= 0 {
		limit = 10
	}
	now := time.Now().UTC().Format(time.RFC3339)
	rows, err := c.db.Query(
		`SELECT id, COALESCE(kind,'observation'), COALESCE(title,''), COALESCE(content,''),
		        confidence, COALESCE(created_at,''), COALESCE(expires_at,'')
		 FROM daemon_editorial_notes
		 WHERE kind = 'observation' AND (expires_at = '' OR expires_at > ?)
		 ORDER BY id DESC LIMIT ?`, now, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EditorialNote{}
	for rows.Next() {
		var n EditorialNote
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &n.Confidence, &n.CreatedAt, &n.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (c *Client) GetLatestPersonaProfile() (*EditorialNote, error) {
	var n EditorialNote
	err := c.db.QueryRow(
		`SELECT id, COALESCE(kind,'persona_profile'), COALESCE(title,''), COALESCE(content,''),
		        confidence, COALESCE(created_at,''), COALESCE(expires_at,'')
		 FROM daemon_editorial_notes
		 WHERE kind = 'persona_profile'
		 ORDER BY id DESC LIMIT 1`,
	).Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &n.Confidence, &n.CreatedAt, &n.ExpiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (c *Client) CreateWatchTask(t WatchTask) (int64, error) {
	if t.Status == "" {
		t.Status = "ACTIVE"
	}
	if t.Priority <= 0 {
		t.Priority = 5
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_watch_tasks (title, search_query, rationale, status, priority, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(t.Title), strings.TrimSpace(t.SearchQuery), strings.TrimSpace(t.Rationale),
		t.Status, t.Priority, strings.TrimSpace(t.ExpiresAt),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) ListWatchTasks(status string, limit int) ([]WatchTask, error) {
	if limit <= 0 {
		limit = 20
	}
	var (
		rows *sql.Rows
		err  error
	)
	if strings.TrimSpace(status) != "" {
		rows, err = c.db.Query(
			`SELECT id, COALESCE(title,''), COALESCE(search_query,''), COALESCE(rationale,''),
			        COALESCE(status,'ACTIVE'), priority, COALESCE(last_run_at,''), COALESCE(last_findings,''),
			        COALESCE(created_at,''), COALESCE(expires_at,'')
			 FROM daemon_watch_tasks WHERE status = ?
			 ORDER BY priority DESC, id DESC LIMIT ?`, strings.TrimSpace(status), limit,
		)
	} else {
		rows, err = c.db.Query(
			`SELECT id, COALESCE(title,''), COALESCE(search_query,''), COALESCE(rationale,''),
			        COALESCE(status,'ACTIVE'), priority, COALESCE(last_run_at,''), COALESCE(last_findings,''),
			        COALESCE(created_at,''), COALESCE(expires_at,'')
			 FROM daemon_watch_tasks
			 ORDER BY CASE status WHEN 'ACTIVE' THEN 0 ELSE 1 END, priority DESC, id DESC LIMIT ?`, limit,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WatchTask{}
	for rows.Next() {
		var t WatchTask
		if err := rows.Scan(&t.ID, &t.Title, &t.SearchQuery, &t.Rationale, &t.Status, &t.Priority, &t.LastRunAt, &t.LastFindings, &t.CreatedAt, &t.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (c *Client) UpdateWatchTask(id int64, status, findings string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(status) == "" {
		_, err := c.db.Exec(
			`UPDATE daemon_watch_tasks SET last_run_at = ?, last_findings = ? WHERE id = ?`,
			now, strings.TrimSpace(findings), id,
		)
		return err
	}
	_, err := c.db.Exec(
		`UPDATE daemon_watch_tasks SET status = ?, last_run_at = ?, last_findings = ? WHERE id = ?`,
		strings.TrimSpace(status), now, strings.TrimSpace(findings), id,
	)
	return err
}

func (c *Client) DeleteWatchTask(id int64) error {
	_, err := c.db.Exec(`DELETE FROM daemon_watch_tasks WHERE id = ?`, id)
	return err
}
