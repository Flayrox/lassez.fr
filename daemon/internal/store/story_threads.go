package store

import (
	"database/sql"
	"encoding/json"
	"net/url"
	"strings"
	"time"
)

// StoryThread représente un dossier éditorial vivant regroupant plusieurs
// dépêches ou sources autour d'un même événement.
type StoryThread struct {
	ID                  int64    `json:"id"`
	CanonicalTitle      string   `json:"canonical_title"`
	Summary             string   `json:"summary"`
	Entities            []string `json:"entities"`
	Embedding           []byte   `json:"-"`
	SourceCount         int      `json:"source_count"`
	DistinctSourceCount int      `json:"distinct_source_count"`
	PostCount           int      `json:"post_count"`
	EventClusterID      *int64   `json:"event_cluster_id,omitempty"`
	LastPublishedAt     string   `json:"last_published_at,omitempty"`
	CooldownUntil       string   `json:"cooldown_until,omitempty"`
	Status              string   `json:"status"` // STAGING | ACTIVE | MUTED | MERGED | ARCHIVED
	CreatedAt           string   `json:"created_at"`
	UpdatedAt           string   `json:"updated_at"`
}

// ThreadArticle représente une dépêche individuelle rattachée à un dossier.
type ThreadArticle struct {
	ID           int64  `json:"id"`
	ThreadID     int64  `json:"thread_id"`
	SignalID     *int64 `json:"signal_id,omitempty"`
	ArticleHash  string `json:"article_hash,omitempty"`
	URL          string `json:"url,omitempty"`
	SourceDomain string `json:"source_domain"`
	Title        string `json:"title"`
	Summary      string `json:"summary,omitempty"`
	PublishedAt  string `json:"published_at,omitempty"`
	CreatedAt    string `json:"created_at"`
}

// ThreadNeighbor présente un dossier proche sémantiquement (cosine similarity).
type ThreadNeighbor struct {
	ID                  int64   `json:"id"`
	CanonicalTitle      string  `json:"canonical_title"`
	Status              string  `json:"status"`
	SourceCount         int     `json:"source_count"`
	DistinctSourceCount int     `json:"distinct_source_count"`
	Similarity          float64 `json:"similarity"`
	UpdatedAt           string  `json:"updated_at"`
}

// ThreadDetails agrège la vue complète d'un dossier pour La Planque.
type ThreadDetails struct {
	Thread       StoryThread      `json:"thread"`
	Articles     []ThreadArticle  `json:"articles"`
	Signals      []StudioSignal   `json:"signals"`
	Neighbors    []ThreadNeighbor `json:"neighbors"`
	EventCluster *EventCluster    `json:"event_cluster,omitempty"`
}

// NormalizeSourceDomain extrait un nom de domaine normalisé unique par média
// afin de compter les sources distinctes (et non les simples re-fetchs RSS).
func NormalizeSourceDomain(rawURL, fallbackName string) string {
	candidate := strings.TrimSpace(rawURL)
	if candidate != "" {
		if u, err := url.Parse(candidate); err == nil && u.Hostname() != "" {
			host := strings.ToLower(u.Hostname())
			host = strings.TrimPrefix(host, "www.")
			host = strings.TrimPrefix(host, "feeds.")
			host = strings.TrimPrefix(host, "rss.")
			host = strings.TrimPrefix(host, "amp.")
			host = strings.TrimPrefix(host, "m.")
			if host != "" {
				return host
			}
		}
	}
	name := strings.ToLower(strings.TrimSpace(fallbackName))
	name = strings.TrimPrefix(name, "www.")
	name = strings.TrimPrefix(name, "feeds.")
	name = strings.TrimPrefix(name, "rss.")
	return name
}

// ── Story Threads ───────────────────────────────────────────────────────────

func (c *Client) CreateStoryThread(canonicalTitle, summary string, entities []string, embedding []byte) (int64, error) {
	return c.CreateStoryThreadWithStatus(canonicalTitle, summary, entities, embedding, "ACTIVE", nil)
}

func (c *Client) CreateStoryThreadWithStatus(canonicalTitle, summary string, entities []string, embedding []byte, status string, eventClusterID *int64) (int64, error) {
	if entities == nil {
		entities = []string{}
	}
	if strings.TrimSpace(status) == "" {
		status = "ACTIVE"
	}
	entJSON, _ := json.Marshal(entities)
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := c.db.Exec(
		`INSERT INTO daemon_story_threads(canonical_title, summary, entities_json, embedding, source_count, distinct_source_count, post_count, event_cluster_id, status, created_at, updated_at)
		 VALUES(?,?,?,?,1,1,0,?,?,?,?)`,
		strings.TrimSpace(canonicalTitle), summary, string(entJSON), embedding, eventClusterID, status, now, now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) GetStoryThread(id int64) (*StoryThread, error) {
	row := c.db.QueryRow(
		`SELECT id, canonical_title, COALESCE(summary,''), COALESCE(entities_json,'[]'), embedding,
		        COALESCE(source_count,1), COALESCE(distinct_source_count, COALESCE(source_count,1)), COALESCE(post_count,0),
		        event_cluster_id, COALESCE(last_published_at,''), COALESCE(cooldown_until,''),
		        COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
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
		        COALESCE(source_count,1), COALESCE(distinct_source_count, COALESCE(source_count,1)), COALESCE(post_count,0),
		        event_cluster_id, COALESCE(last_published_at,''), COALESCE(cooldown_until,''),
		        COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_story_threads
		 WHERE status IN ('STAGING','ACTIVE','MUTED') AND updated_at >= ?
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

func (c *Client) GetStagedStoryThreads(limit int) ([]StoryThread, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := c.db.Query(
		`SELECT id, canonical_title, COALESCE(summary,''), COALESCE(entities_json,'[]'), embedding,
		        COALESCE(source_count,1), COALESCE(distinct_source_count, COALESCE(source_count,1)), COALESCE(post_count,0),
		        event_cluster_id, COALESCE(last_published_at,''), COALESCE(cooldown_until,''),
		        COALESCE(status,'STAGING'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_story_threads
		 WHERE status = 'STAGING'
		 ORDER BY created_at ASC LIMIT ?`, limit,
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
		        COALESCE(source_count,1), COALESCE(distinct_source_count, COALESCE(source_count,1)), COALESCE(post_count,0),
		        event_cluster_id, COALESCE(last_published_at,''), COALESCE(cooldown_until,''),
		        COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_story_threads
		 WHERE status != 'MERGED'
		 ORDER BY updated_at DESC LIMIT ?`, limit,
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

func (c *Client) UpdateThreadEmbedding(id int64, embedding []byte) error {
	if len(embedding) == 0 {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := c.db.Exec(`UPDATE daemon_story_threads SET embedding = ?, updated_at = ? WHERE id = ?`, embedding, now, id)
	return err
}

func (c *Client) UpdateThreadStatus(id int64, status string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := c.db.Exec(`UPDATE daemon_story_threads SET status = ?, updated_at = ? WHERE id = ?`, status, now, id)
	return err
}

// PromoteThreadSignals fait passer un dossier STAGING en ACTIVE et promeut ses
// signaux STAGING vers targetStatus (ex: RESEARCHED ou PENDING).
func (c *Client) PromoteThreadSignals(threadID int64, targetStatus string) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := c.db.Exec(`UPDATE daemon_story_threads SET status = 'ACTIVE', updated_at = ? WHERE id = ? AND status = 'STAGING'`, now, threadID); err != nil {
		return 0, err
	}
	res, err := c.db.Exec(`UPDATE daemon_signals SET status = ? WHERE thread_id = ? AND status = 'STAGING'`, targetStatus, threadID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (c *Client) AttachThreadToEventCluster(threadID, clusterID int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := c.db.Exec(`UPDATE daemon_story_threads SET event_cluster_id = ?, updated_at = ? WHERE id = ?`, clusterID, now, threadID)
	return err
}

func (c *Client) IncrementThreadSource(id int64, extraSummary string) (int, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if extraSummary != "" {
		_, err := c.db.Exec(
			`UPDATE daemon_story_threads
			 SET source_count = source_count + 1,
			     summary = CASE WHEN length(summary) < 2000 THEN summary || char(10) || ? ELSE summary END,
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

// MarkThreadPublished applique le cooldown et maintient post_count exact :
// si le thread a des signaux associés en base, post_count reflète le nombre réel
// de signaux DRAFTED/PENDING/QUEUED/PUBLISHED (évite le double-comptage entre
// création du brouillon et publication finale) ; sinon il incrémente post_count de 1.
func (c *Client) MarkThreadPublished(id int64, cooldownUntil time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	var signalPosts int
	_ = c.db.QueryRow(
		`SELECT COUNT(*) FROM daemon_signals
		 WHERE thread_id = ? AND status IN ('DRAFTED','PENDING','QUEUED','PUBLISHED')`,
		id,
	).Scan(&signalPosts)

	if signalPosts > 0 {
		_, err := c.db.Exec(
			`UPDATE daemon_story_threads
			 SET post_count = ?,
			     last_published_at = ?,
			     cooldown_until = ?,
			     updated_at = ?
			 WHERE id = ?`,
			signalPosts, now, cooldownUntil.UTC().Format(time.RFC3339), now, id,
		)
		return err
	}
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

// MuteStoryThread mute un dossier jusqu'à `until`, ou le réactive (`status='ACTIVE'`)
// si `until` est vide ou dans le passé.
func (c *Client) MuteStoryThread(id int64, until time.Time) error {
	muted := !until.IsZero() && until.After(time.Now())
	return c.SetStoryThreadMuted(id, muted, until)
}

// SetStoryThreadMuted mute (status='MUTED') ou réactive (status='ACTIVE') explicitement un dossier.
func (c *Client) SetStoryThreadMuted(id int64, muted bool, until time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if !muted {
		_, err := c.db.Exec(
			`UPDATE daemon_story_threads SET status = 'ACTIVE', cooldown_until = '', updated_at = ? WHERE id = ?`,
			now, id,
		)
		return err
	}
	_, err := c.db.Exec(
		`UPDATE daemon_story_threads SET status = 'MUTED', cooldown_until = ?, updated_at = ? WHERE id = ?`,
		until.UTC().Format(time.RFC3339), now, id,
	)
	return err
}

// ── Thread Articles (comptage réel des sources distinctes) ──────────────────

// AddThreadArticle enregistre un article dans daemon_thread_articles (dédupliqué
// par URL ou hash au sein du même thread), puis recalcule distinct_source_count
// sur les domaines médias uniques et source_count sur le total des articles.
func (c *Client) AddThreadArticle(a ThreadArticle, extraSummary string) (articleID int64, distinctCount int, err error) {
	now := time.Now().UTC().Format(time.RFC3339)
	domain := NormalizeSourceDomain(a.URL, a.SourceDomain)
	a.SourceDomain = domain

	// Vérifie si l'article est déjà rattaché à ce thread (même URL ou même hash).
	if strings.TrimSpace(a.URL) != "" {
		err = c.db.QueryRow(
			`SELECT id FROM daemon_thread_articles WHERE thread_id = ? AND url = ? LIMIT 1`,
			a.ThreadID, strings.TrimSpace(a.URL),
		).Scan(&articleID)
		if err == sql.ErrNoRows {
			articleID = 0
			err = nil
		}
	}
	if articleID == 0 && strings.TrimSpace(a.ArticleHash) != "" {
		err = c.db.QueryRow(
			`SELECT id FROM daemon_thread_articles WHERE thread_id = ? AND article_hash = ? LIMIT 1`,
			a.ThreadID, strings.TrimSpace(a.ArticleHash),
		).Scan(&articleID)
		if err == sql.ErrNoRows {
			articleID = 0
			err = nil
		}
	}

	if articleID == 0 {
		pubAt := a.PublishedAt
		if pubAt == "" {
			pubAt = now
		}
		res, iErr := c.db.Exec(
			`INSERT INTO daemon_thread_articles(thread_id, signal_id, article_hash, url, source_domain, title, summary, published_at, created_at)
			 VALUES(?,?,?,?,?,?,?,?,?)`,
			a.ThreadID, a.SignalID, strings.TrimSpace(a.ArticleHash), strings.TrimSpace(a.URL),
			domain, strings.TrimSpace(a.Title), a.Summary, pubAt, now,
		)
		if iErr != nil {
			return 0, 0, iErr
		}
		articleID, _ = res.LastInsertId()

		if extraSummary != "" {
			_, _ = c.db.Exec(
				`UPDATE daemon_story_threads
				 SET summary = CASE WHEN length(summary) < 2000 THEN summary || char(10) || ? ELSE summary END,
				     updated_at = ?
				 WHERE id = ?`,
				extraSummary, now, a.ThreadID,
			)
		}
	} else if a.SignalID != nil {
		_, _ = c.db.Exec(`UPDATE daemon_thread_articles SET signal_id = ? WHERE id = ? AND signal_id IS NULL`, *a.SignalID, articleID)
	}

	distinctCount, _, err = c.recountThreadSourcesExec(c.db, a.ThreadID, now)
	return articleID, distinctCount, err
}

func (c *Client) LinkThreadArticleSignal(threadID, signalID int64, rawURL, articleHash string) error {
	if strings.TrimSpace(rawURL) != "" {
		res, err := c.db.Exec(
			`UPDATE daemon_thread_articles SET signal_id = ? WHERE thread_id = ? AND url = ?`,
			signalID, threadID, strings.TrimSpace(rawURL),
		)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				return nil
			}
		}
	}
	if strings.TrimSpace(articleHash) != "" {
		_, err := c.db.Exec(
			`UPDATE daemon_thread_articles SET signal_id = ? WHERE thread_id = ? AND article_hash = ?`,
			signalID, threadID, strings.TrimSpace(articleHash),
		)
		return err
	}
	return nil
}

func (c *Client) GetThreadArticles(threadID int64) ([]ThreadArticle, error) {
	rows, err := c.db.Query(
		`SELECT id, thread_id, signal_id, COALESCE(article_hash,''), COALESCE(url,''),
		        COALESCE(source_domain,''), COALESCE(title,''), COALESCE(summary,''),
		        COALESCE(published_at,''), COALESCE(created_at,'')
		 FROM daemon_thread_articles WHERE thread_id = ? ORDER BY id ASC`, threadID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ThreadArticle{}
	for rows.Next() {
		var a ThreadArticle
		var sigID sql.NullInt64
		if err := rows.Scan(&a.ID, &a.ThreadID, &sigID, &a.ArticleHash, &a.URL, &a.SourceDomain, &a.Title, &a.Summary, &a.PublishedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		if sigID.Valid {
			v := sigID.Int64
			a.SignalID = &v
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

type sqlExecQuerier interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

func (c *Client) recountThreadSourcesExec(q sqlExecQuerier, threadID int64, now string) (distinctCount, totalCount int, err error) {
	_ = q.QueryRow(
		`SELECT COUNT(*), COUNT(DISTINCT CASE WHEN source_domain != '' THEN source_domain END)
		 FROM daemon_thread_articles WHERE thread_id = ?`, threadID,
	).Scan(&totalCount, &distinctCount)
	if totalCount == 0 {
		// Si aucun enregistrement détaillé (compat ancien thread), conserve au minimum 1.
		return 1, 1, nil
	}
	if distinctCount == 0 {
		distinctCount = 1
	}
	_, err = q.Exec(
		`UPDATE daemon_story_threads
		 SET source_count = ?, distinct_source_count = ?, updated_at = ?
		 WHERE id = ?`,
		totalCount, distinctCount, now, threadID,
	)
	return distinctCount, totalCount, err
}

// ── Event Clusters (Niveau 2 : méga-événements <= 36h) ──────────────────────

func scanStoryThread(row *sql.Row) (*StoryThread, error) {
	var t StoryThread
	var entJSON string
	var ecID sql.NullInt64
	if err := row.Scan(&t.ID, &t.CanonicalTitle, &t.Summary, &entJSON, &t.Embedding,
		&t.SourceCount, &t.DistinctSourceCount, &t.PostCount, &ecID,
		&t.LastPublishedAt, &t.CooldownUntil, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if ecID.Valid {
		v := ecID.Int64
		t.EventClusterID = &v
	}
	_ = json.Unmarshal([]byte(entJSON), &t.Entities)
	return &t, nil
}

func scanStoryThreadRows(rows *sql.Rows) (StoryThread, error) {
	var t StoryThread
	var entJSON string
	var ecID sql.NullInt64
	if err := rows.Scan(&t.ID, &t.CanonicalTitle, &t.Summary, &entJSON, &t.Embedding,
		&t.SourceCount, &t.DistinctSourceCount, &t.PostCount, &ecID,
		&t.LastPublishedAt, &t.CooldownUntil, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return t, err
	}
	if ecID.Valid {
		v := ecID.Int64
		t.EventClusterID = &v
	}
	_ = json.Unmarshal([]byte(entJSON), &t.Entities)
	return t, nil
}
