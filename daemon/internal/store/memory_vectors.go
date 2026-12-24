package store

import (
	"database/sql"
	"time"
)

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

// ── Triage Signals & Memory Vectors ─────────────────────────────────────────

func (c *Client) CreateTriageSignal(rawDataJSON string, status, taxonomy, geo, triageAction string, triageScore float64, threadID int64, sourceCount int, isUpdate bool) (int64, error) {
	upd := 0
	if isUpdate {
		upd = 1
	}
	var tid any
	if threadID > 0 {
		tid = threadID
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_signals(raw_data, status, taxonomy, geo, tags, is_update, thread_id, triage_action, triage_score, source_count)
		 VALUES(?,?,?,?, '[]', ?, ?, ?, ?, ?)`,
		rawDataJSON, status, taxonomy, geo, upd, tid, triageAction, triageScore, sourceCount,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) HasMemoryForSignal(signalID int64) (int64, bool, error) {
	var id int64
	var emb []byte
	err := c.db.QueryRow(`SELECT id, embedding FROM daemon_memoire WHERE signal_id = ? LIMIT 1`, signalID).Scan(&id, &emb)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, len(emb) > 0, nil
}

func (c *Client) UpdateMemoryEmbedding(id int64, embedding []byte) error {
	if len(embedding) == 0 {
		return nil
	}
	_, err := c.db.Exec(`UPDATE daemon_memoire SET embedding = ? WHERE id = ?`, embedding, id)
	return err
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
