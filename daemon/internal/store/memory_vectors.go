package store

import (
	"database/sql"
	"encoding/json"
	"time"
)

// StoryThread représente un dossier éditorial vivant regroupant plusieurs
// dépêches ou sources autour d'un même événement.
type StoryThread struct {
	ID              int64    `json:"id"`
	CanonicalTitle  string   `json:"canonical_title"`
	Summary         string   `json:"summary"`
	Entities        []string `json:"entities"`
	Embedding       []byte   `json:"-"`
	SourceCount     int      `json:"source_count"`
	PostCount       int      `json:"post_count"`
	LastPublishedAt string   `json:"last_published_at,omitempty"`
	CooldownUntil   string   `json:"cooldown_until,omitempty"`
	Status          string   `json:"status"` // ACTIVE | MUTED | ARCHIVED
	CreatedAt       string   `json:"created_at"`
	UpdatedAt       string   `json:"updated_at"`
}

// MemoryVectorEntry enrichit MemoryEntry avec son embedding et son dossier.
type MemoryVectorEntry struct {
	MemoryEntry
	ThreadID  *int64 `json:"thread_id,omitempty"`
	Embedding []byte `json:"-"`
}

// SeenURLHeader mémorise les en-têtes HTTP conditionnels d'un flux RSS.
type SeenURLHeader struct {
	URL          string
	ContentHash  string
	ETag         string
	LastModified string
}

func (c *Client) CreateStoryThread(canonicalTitle, summary string, entities []string, embedding []byte) (int64, error) {
	if entities == nil {
		entities = []string{}
	}
	entJSON, _ := json.Marshal(entities)
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := c.db.Exec(
		`INSERT INTO daemon_story_threads(canonical_title, summary, entities_json, embedding, source_count, post_count, status, created_at, updated_at)
		 VALUES(?,?,?,?,1,0,'ACTIVE',?,?)`,
		canonicalTitle, summary, string(entJSON), embedding, now, now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) GetStoryThread(id int64) (*StoryThread, error) {
	row := c.db.QueryRow(
		`SELECT id, canonical_title, COALESCE(summary,''), COALESCE(entities_json,'[]'), embedding,
		        COALESCE(source_count,1), COALESCE(post_count,0), COALESCE(last_published_at,''),
		        COALESCE(cooldown_until,''), COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_story_threads WHERE id = ?`, id,
	)
	return scanStoryThread(row)
}

func (c *Client) GetActiveStoryThreads(since time.Time, limit int) ([]StoryThread, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := c.db.Query(
		`SELECT id, canonical_title, COALESCE(summary,''), COALESCE(entities_json,'[]'), embedding,
		        COALESCE(source_count,1), COALESCE(post_count,0), COALESCE(last_published_at,''),
		        COALESCE(cooldown_until,''), COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_story_threads
		 WHERE status IN ('ACTIVE','MUTED') AND updated_at >= ?
		 ORDER BY updated_at DESC LIMIT ?`,
		since.UTC().Format(time.RFC3339), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoryThread
	for rows.Next() {
		t, err := scanStoryThreadRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (c *Client) ListStoryThreads(limit int) ([]StoryThread, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := c.db.Query(
		`SELECT id, canonical_title, COALESCE(summary,''), COALESCE(entities_json,'[]'), NULL,
		        COALESCE(source_count,1), COALESCE(post_count,0), COALESCE(last_published_at,''),
		        COALESCE(cooldown_until,''), COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_story_threads ORDER BY updated_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StoryThread
	for rows.Next() {
		t, err := scanStoryThreadRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (c *Client) IncrementThreadSource(id int64, extraSummary string) (int, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if extraSummary != "" {
		_, err := c.db.Exec(
			`UPDATE daemon_story_threads
			 SET source_count = source_count + 1,
			     summary = CASE WHEN length(summary) < 600 THEN summary || char(10) || ? ELSE summary END,
			     updated_at = ?
			 WHERE id = ?`,
			extraSummary, now, id,
		)
		if err != nil {
			return 0, err
		}
	} else {
		_, err := c.db.Exec(
			`UPDATE daemon_story_threads SET source_count = source_count + 1, updated_at = ? WHERE id = ?`,
			now, id,
		)
		if err != nil {
			return 0, err
		}
	}
	var count int
	_ = c.db.QueryRow(`SELECT COALESCE(source_count, 1) FROM daemon_story_threads WHERE id = ?`, id).Scan(&count)
	return count, nil
}

func (c *Client) MarkThreadPublished(id int64, cooldownUntil time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := c.db.Exec(
		`UPDATE daemon_story_threads
		 SET post_count = post_count + 1,
		     last_published_at = ?,
		     cooldown_until = ?,
		     updated_at = ?
		 WHERE id = ?`,
		now, cooldownUntil.UTC().Format(time.RFC3339), now, id,
	)
	return err
}

func (c *Client) MuteStoryThread(id int64, until time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := c.db.Exec(
		`UPDATE daemon_story_threads SET status = 'MUTED', cooldown_until = ?, updated_at = ? WHERE id = ?`,
		until.UTC().Format(time.RFC3339), now, id,
	)
	return err
}

func (c *Client) CreateTriageSignal(rawDataJSON string, status, taxonomy, geo, triageAction string, triageScore float64, threadID int64, sourceCount int, isUpdate bool) (int64, error) {
	upd := 0
	if isUpdate {
		upd = 1
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_signals(raw_data, status, taxonomy, geo, tags, is_update, thread_id, triage_action, triage_score, source_count)
		 VALUES(?,?,?,?, '[]', ?, ?, ?, ?, ?)`,
		rawDataJSON, status, taxonomy, geo, upd, threadID, triageAction, triageScore, sourceCount,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) AddMemoryWithEmbedding(e MemoryEntry, embedding []byte, threadID *int64) error {
	pubAt := e.PublishedAt
	if pubAt == "" {
		pubAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := c.db.Exec(
		`INSERT INTO daemon_memoire(signal_id, headline, body, tags, geo, taxonomy, published_at, embedding, thread_id)
		 VALUES(?,?,?,?,?,?,?,?,?)`,
		e.SignalID, e.Headline, e.Body, e.Tags, e.Geo, e.Taxonomy, pubAt, embedding, threadID,
	)
	return err
}

func (c *Client) GetMemoryWithEmbeddings(windowDays, limit int) ([]MemoryVectorEntry, error) {
	if windowDays <= 0 {
		windowDays = 90
	}
	if limit <= 0 {
		limit = 2000
	}
	cutoff := time.Now().AddDate(0, 0, -windowDays).UTC().Format(time.RFC3339)
	rows, err := c.db.Query(
		`SELECT id, signal_id, COALESCE(headline,''), COALESCE(body,''), COALESCE(tags,'[]'),
		        COALESCE(geo,''), COALESCE(taxonomy,''), COALESCE(published_at,''), thread_id, embedding
		 FROM daemon_memoire
		 WHERE published_at >= ? OR published_at IS NULL OR published_at = ''
		 ORDER BY id DESC LIMIT ?`, cutoff, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemoryVectorEntry
	for rows.Next() {
		var m MemoryVectorEntry
		var tid sql.NullInt64
		if err := rows.Scan(&m.ID, &m.SignalID, &m.Headline, &m.Body, &m.Tags, &m.Geo, &m.Taxonomy, &m.PublishedAt, &tid, &m.Embedding); err != nil {
			return nil, err
		}
		if tid.Valid {
			v := tid.Int64
			m.ThreadID = &v
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (c *Client) GetSeenURLHeader(url string) (*SeenURLHeader, error) {
	var h SeenURLHeader
	var hash, etag, lm sql.NullString
	err := c.db.QueryRow(
		`SELECT url, content_hash, etag, last_modified FROM daemon_seen_urls WHERE url = ?`, url,
	).Scan(&h.URL, &hash, &etag, &lm)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	h.ContentHash = fromNull(hash)
	h.ETag = fromNull(etag)
	h.LastModified = fromNull(lm)
	return &h, nil
}

func (c *Client) UpsertSeenURLWithHeaders(url, contentHash, etag, lastModified string) error {
	_, err := c.db.Exec(
		`INSERT INTO daemon_seen_urls(url, content_hash, etag, last_modified)
		 VALUES(?,?,?,?)
		 ON CONFLICT(url) DO UPDATE SET
		   content_hash = excluded.content_hash,
		   etag = excluded.etag,
		   last_modified = excluded.last_modified`,
		url, contentHash, etag, lastModified,
	)
	return err
}

func scanStoryThread(row *sql.Row) (*StoryThread, error) {
	var t StoryThread
	var entJSON string
	if err := row.Scan(&t.ID, &t.CanonicalTitle, &t.Summary, &entJSON, &t.Embedding,
		&t.SourceCount, &t.PostCount, &t.LastPublishedAt, &t.CooldownUntil, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(entJSON), &t.Entities)
	return &t, nil
}

func scanStoryThreadRows(rows *sql.Rows) (StoryThread, error) {
	var t StoryThread
	var entJSON string
	if err := rows.Scan(&t.ID, &t.CanonicalTitle, &t.Summary, &entJSON, &t.Embedding,
		&t.SourceCount, &t.PostCount, &t.LastPublishedAt, &t.CooldownUntil, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return t, err
	}
	_ = json.Unmarshal([]byte(entJSON), &t.Entities)
	return t, nil
}
