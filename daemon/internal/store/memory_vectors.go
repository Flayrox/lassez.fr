package store

import (
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"sort"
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

// EventCluster représente un méga-événement (Niveau 2) fédérant plusieurs
// story_threads proches sémantiquement (>= 0.72) sur une fenêtre de 36h.
type EventCluster struct {
	ID             int64  `json:"id"`
	CanonicalTitle string `json:"canonical_title"`
	Centroid       []byte `json:"-"`
	ArticleCount   int    `json:"article_count"`
	ThreadCount    int    `json:"thread_count"`
	DraftCount     int    `json:"draft_count"`
	FirstSeenAt    string `json:"first_seen_at"`
	LastSeenAt     string `json:"last_seen_at"`
	LastDraftAt    string `json:"last_draft_at,omitempty"`
	Status         string `json:"status"` // ACTIVE | ARCHIVED
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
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

func (c *Client) CreateEventCluster(canonicalTitle string, centroid []byte) (int64, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := c.db.Exec(
		`INSERT INTO daemon_event_clusters(canonical_title, centroid, article_count, thread_count, draft_count, first_seen_at, last_seen_at, status, created_at, updated_at)
		 VALUES(?,?,1,1,0,?,?,'ACTIVE',?,?)`,
		strings.TrimSpace(canonicalTitle), centroid, now, now, now, now,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) GetEventCluster(id int64) (*EventCluster, error) {
	row := c.db.QueryRow(
		`SELECT id, canonical_title, centroid, COALESCE(article_count,0), COALESCE(thread_count,0),
		        COALESCE(draft_count,0), COALESCE(first_seen_at,''), COALESCE(last_seen_at,''),
		        COALESCE(last_draft_at,''), COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_event_clusters WHERE id = ?`, id,
	)
	return scanEventCluster(row)
}

func (c *Client) GetActiveEventClusters(since time.Time, limit int) ([]EventCluster, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := c.db.Query(
		`SELECT id, canonical_title, centroid, COALESCE(article_count,0), COALESCE(thread_count,0),
		        COALESCE(draft_count,0), COALESCE(first_seen_at,''), COALESCE(last_seen_at,''),
		        COALESCE(last_draft_at,''), COALESCE(status,'ACTIVE'), COALESCE(created_at,''), COALESCE(updated_at,'')
		 FROM daemon_event_clusters
		 WHERE status = 'ACTIVE' AND last_seen_at >= ?
		 ORDER BY last_seen_at DESC LIMIT ?`,
		since.UTC().Format(time.RFC3339), limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EventCluster
	for rows.Next() {
		ec, err := scanEventClusterRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ec)
	}
	return out, rows.Err()
}

func (c *Client) UpdateEventClusterOnAttach(id int64, centroid []byte, newThread bool) error {
	now := time.Now().UTC().Format(time.RFC3339)
	tInc := 0
	if newThread {
		tInc = 1
	}
	if len(centroid) > 0 {
		_, err := c.db.Exec(
			`UPDATE daemon_event_clusters
			 SET centroid = ?, article_count = article_count + 1, thread_count = thread_count + ?,
			     last_seen_at = ?, updated_at = ?
			 WHERE id = ?`,
			centroid, tInc, now, now, id,
		)
		return err
	}
	_, err := c.db.Exec(
		`UPDATE daemon_event_clusters
		 SET article_count = article_count + 1, thread_count = thread_count + ?,
		     last_seen_at = ?, updated_at = ?
		 WHERE id = ?`,
		tInc, now, now, id,
	)
	return err
}

// CountEventClusterDraftsSince compte les signaux/brouillons actifs rattachés à
// ce méga-événement créés depuis `since` (fenêtre glissante 24h).
func (c *Client) CountEventClusterDraftsSince(clusterID int64, since time.Time) (int, error) {
	var n int
	err := c.db.QueryRow(
		`SELECT COUNT(*) FROM daemon_signals s
		 JOIN daemon_story_threads t ON t.id = s.thread_id
		 WHERE t.event_cluster_id = ?
		   AND s.status NOT IN ('REJECTED','STAGING')
		   AND s.created_at >= ?`,
		clusterID, since.UTC().Format(time.RFC3339),
	).Scan(&n)
	return n, err
}

func (c *Client) MarkEventClusterDrafted(clusterID int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := c.db.Exec(
		`UPDATE daemon_event_clusters SET draft_count = draft_count + 1, last_draft_at = ?, updated_at = ? WHERE id = ?`,
		now, now, clusterID,
	)
	return err
}

// ── Thread Details, Merge & Split (API La Planque) ──────────────────────────

// GetThreadDetails charge un dossier complet : metadata, articles rattachés,
// signaux liés, event cluster parent et top-10 dossiers voisins par cosinus.
func (c *Client) GetThreadDetails(id int64) (*ThreadDetails, error) {
	thread, err := c.GetStoryThread(id)
	if err != nil || thread == nil {
		return nil, err
	}
	articles, err := c.GetThreadArticles(id)
	if err != nil {
		return nil, err
	}

	// Signaux liés au thread.
	sigRows, err := c.db.Query(
		`SELECT id, raw_data, final_draft, tags, status, COALESCE(geo,'france'), COALESCE(taxonomy,''),
		        parent_signal_id, COALESCE(is_update,0), thread_id, COALESCE(triage_action,''),
		        COALESCE(triage_score,0), COALESCE(source_count,1), created_at
		 FROM daemon_signals WHERE thread_id = ? ORDER BY id DESC`, id,
	)
	if err != nil {
		return nil, err
	}
	signals := []StudioSignal{}
	for sigRows.Next() {
		var ls StudioSignal
		var rawData, finalDraft, tags, createdAt sql.NullString
		var parentID, tid sql.NullInt64
		var isUpdate int
		if err := sigRows.Scan(&ls.ID, &rawData, &finalDraft, &tags, &ls.Status, &ls.Geo, &ls.TypeOuverture,
			&parentID, &isUpdate, &tid, &ls.TriageAction, &ls.TriageScore, &ls.SourceCount, &createdAt); err != nil {
			sigRows.Close()
			return nil, err
		}
		if parentID.Valid {
			p := parentID.Int64
			ls.ParentSignalID = &p
		}
		if tid.Valid {
			v := tid.Int64
			ls.ThreadID = &v
		}
		ls.IsUpdate = isUpdate == 1
		ls = deriveStudioSignal(ls, rawData, finalDraft, tags)
		ls.CreatedAt = fromNull(createdAt)
		signals = append(signals, ls)
	}
	if err := sigRows.Close(); err != nil {
		return nil, err
	}

	var eventCluster *EventCluster
	if thread.EventClusterID != nil && *thread.EventClusterID > 0 {
		eventCluster, _ = c.GetEventCluster(*thread.EventClusterID)
	}

	// Voisins cosinus les plus proches parmi les autres dossiers non fusionnés.
	neighbors := []ThreadNeighbor{}
	if len(thread.Embedding) > 0 {
		baseVec := decodeFloat32Store(thread.Embedding)
		nRows, err := c.db.Query(
			`SELECT id, canonical_title, status, COALESCE(source_count,1), COALESCE(distinct_source_count, COALESCE(source_count,1)),
			        embedding, COALESCE(updated_at,'')
			 FROM daemon_story_threads
			 WHERE id != ? AND status != 'MERGED' AND embedding IS NOT NULL
			 ORDER BY updated_at DESC LIMIT 300`, id,
		)
		if err == nil {
			for nRows.Next() {
				var nb ThreadNeighbor
				var blob []byte
				if err := nRows.Scan(&nb.ID, &nb.CanonicalTitle, &nb.Status, &nb.SourceCount, &nb.DistinctSourceCount, &blob, &nb.UpdatedAt); err != nil {
					continue
				}
				sim := cosineSimFloat32(baseVec, decodeFloat32Store(blob))
				if sim > 0.35 {
					nb.Similarity = math.Round(sim*1000) / 1000
					neighbors = append(neighbors, nb)
				}
			}
			nRows.Close()
			sort.Slice(neighbors, func(i, j int) bool {
				return neighbors[i].Similarity > neighbors[j].Similarity
			})
			if len(neighbors) > 10 {
				neighbors = neighbors[:10]
			}
		}
	}

	return &ThreadDetails{
		Thread:       *thread,
		Articles:     articles,
		Signals:      signals,
		Neighbors:    neighbors,
		EventCluster: eventCluster,
	}, nil
}

// MergeStoryThreads fusionne transactionnellement les dossiers sourceIDs dans targetID :
// déplace articles/signaux/mémoires, recalcule distinct_source_count, source_count,
// post_count et centroïde L2, puis marque les sources en status='MERGED'.
func (c *Client) MergeStoryThreads(sourceIDs []int64, targetID int64) (*StoryThread, error) {
	if targetID <= 0 {
		return nil, fmt.Errorf("target_id invalide")
	}
	seen := map[int64]bool{targetID: true}
	filtered := make([]int64, 0, len(sourceIDs))
	for _, sid := range sourceIDs {
		if sid <= 0 || seen[sid] {
			continue
		}
		seen[sid] = true
		filtered = append(filtered, sid)
	}
	if len(filtered) == 0 {
		return nil, fmt.Errorf("aucun dossier source valide à fusionner")
	}

	tx, err := c.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var targetEmb []byte
	var targetSourceCount int
	var targetLastPub, targetCooldown string
	err = tx.QueryRow(
		`SELECT embedding, COALESCE(source_count,1), COALESCE(last_published_at,''), COALESCE(cooldown_until,'')
		 FROM daemon_story_threads WHERE id = ?`, targetID,
	).Scan(&targetEmb, &targetSourceCount, &targetLastPub, &targetCooldown)
	if err != nil {
		return nil, fmt.Errorf("dossier cible #%d introuvable: %w", targetID, err)
	}

	centroid := decodeFloat32Store(targetEmb)
	weightSum := targetSourceCount
	if weightSum < 1 {
		weightSum = 1
	}
	now := time.Now().UTC().Format(time.RFC3339)

	for _, sid := range filtered {
		var sEmb []byte
		var sCount int
		var sLastPub, sCooldown string
		sErr := tx.QueryRow(
			`SELECT embedding, COALESCE(source_count,1), COALESCE(last_published_at,''), COALESCE(cooldown_until,'')
			 FROM daemon_story_threads WHERE id = ?`, sid,
		).Scan(&sEmb, &sCount, &sLastPub, &sCooldown)
		if sErr != nil {
			continue
		}
		if sCount < 1 {
			sCount = 1
		}
		if sVec := decodeFloat32Store(sEmb); len(sVec) > 0 {
			centroid = mergeCentroidsL2(centroid, weightSum, sVec, sCount)
			weightSum += sCount
		}
		if sLastPub > targetLastPub {
			targetLastPub = sLastPub
		}
		if sCooldown > targetCooldown {
			targetCooldown = sCooldown
		}

		if _, err = tx.Exec(`UPDATE daemon_thread_articles SET thread_id = ? WHERE thread_id = ?`, targetID, sid); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(`UPDATE daemon_signals SET thread_id = ? WHERE thread_id = ?`, targetID, sid); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(`UPDATE daemon_memoire SET thread_id = ? WHERE thread_id = ?`, targetID, sid); err != nil {
			return nil, err
		}
		if _, err = tx.Exec(`UPDATE daemon_story_threads SET status = 'MERGED', updated_at = ? WHERE id = ?`, now, sid); err != nil {
			return nil, err
		}
	}

	if _, _, err = c.recountThreadSourcesExec(tx, targetID, now); err != nil {
		return nil, err
	}
	var postCount int
	_ = tx.QueryRow(
		`SELECT COUNT(*) FROM daemon_signals WHERE thread_id = ? AND status IN ('DRAFTED','PENDING','QUEUED','PUBLISHED')`,
		targetID,
	).Scan(&postCount)

	newEmb := encodeFloat32Store(centroid)
	if len(newEmb) > 0 {
		_, err = tx.Exec(
			`UPDATE daemon_story_threads SET embedding = ?, post_count = ?, last_published_at = ?, cooldown_until = ?, updated_at = ? WHERE id = ?`,
			newEmb, postCount, targetLastPub, targetCooldown, now, targetID,
		)
	} else {
		_, err = tx.Exec(
			`UPDATE daemon_story_threads SET post_count = ?, last_published_at = ?, cooldown_until = ?, updated_at = ? WHERE id = ?`,
			postCount, targetLastPub, targetCooldown, now, targetID,
		)
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return c.GetStoryThread(targetID)
}

// SplitSignalToNewThread extrait un signal vers un tout nouveau dossier ACTIVE,
// déplace ses articles et mémoires liés, puis recalcule compteurs sur l'ancien et le nouveau dossier.
func (c *Client) SplitSignalToNewThread(signalID int64) (*StoryThread, error) {
	if signalID <= 0 {
		return nil, fmt.Errorf("signal_id invalide")
	}
	tx, err := c.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var rawData, finalDraft sql.NullString
	var oldThreadID sql.NullInt64
	err = tx.QueryRow(
		`SELECT raw_data, final_draft, thread_id FROM daemon_signals WHERE id = ?`, signalID,
	).Scan(&rawData, &finalDraft, &oldThreadID)
	if err != nil {
		return nil, fmt.Errorf("signal #%d introuvable: %w", signalID, err)
	}

	var raw struct {
		ClusterTitle string `json:"clusterTitle"`
		Articles     []struct {
			Title   string `json:"title"`
			URL     string `json:"url"`
			Content string `json:"content"`
		} `json:"articles"`
	}
	_ = json.Unmarshal([]byte(fromNull(rawData)), &raw)
	var draft struct {
		Headline string `json:"headline"`
		Body     string `json:"body"`
	}
	_ = json.Unmarshal([]byte(fromNull(finalDraft)), &draft)

	title := strings.TrimSpace(raw.ClusterTitle)
	if title == "" {
		title = strings.TrimSpace(draft.Headline)
	}
	if title == "" && len(raw.Articles) > 0 {
		title = strings.TrimSpace(raw.Articles[0].Title)
	}
	if title == "" {
		title = fmt.Sprintf("Dossier extrait du signal #%d", signalID)
	}
	summary := strings.TrimSpace(draft.Body)
	if summary == "" && len(raw.Articles) > 0 {
		summary = strings.TrimSpace(raw.Articles[0].Content)
	}
	if r := []rune(summary); len(r) > 1500 {
		summary = string(r[:1500])
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(
		`INSERT INTO daemon_story_threads(canonical_title, summary, entities_json, source_count, distinct_source_count, post_count, status, created_at, updated_at)
		 VALUES(?,?,'[]',1,1,0,'ACTIVE',?,?)`,
		title, summary, now, now,
	)
	if err != nil {
		return nil, err
	}
	newThreadID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	if _, err = tx.Exec(`UPDATE daemon_signals SET thread_id = ? WHERE id = ?`, newThreadID, signalID); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(`UPDATE daemon_thread_articles SET thread_id = ? WHERE signal_id = ?`, newThreadID, signalID); err != nil {
		return nil, err
	}
	if len(raw.Articles) > 0 && strings.TrimSpace(raw.Articles[0].URL) != "" {
		_, _ = tx.Exec(
			`UPDATE daemon_thread_articles SET thread_id = ?, signal_id = ? WHERE url = ? AND (signal_id IS NULL OR signal_id = ?)`,
			newThreadID, signalID, strings.TrimSpace(raw.Articles[0].URL), signalID,
		)
	}
	if _, err = tx.Exec(`UPDATE daemon_memoire SET thread_id = ? WHERE signal_id = ?`, newThreadID, signalID); err != nil {
		return nil, err
	}

	if _, _, err = c.recountThreadSourcesExec(tx, newThreadID, now); err != nil {
		return nil, err
	}
	var newPosts int
	_ = tx.QueryRow(`SELECT COUNT(*) FROM daemon_signals WHERE thread_id = ? AND status IN ('DRAFTED','PENDING','QUEUED','PUBLISHED')`, newThreadID).Scan(&newPosts)
	_, _ = tx.Exec(`UPDATE daemon_story_threads SET post_count = ? WHERE id = ?`, newPosts, newThreadID)

	if oldThreadID.Valid && oldThreadID.Int64 > 0 && oldThreadID.Int64 != newThreadID {
		oldID := oldThreadID.Int64
		if _, _, err = c.recountThreadSourcesExec(tx, oldID, now); err != nil {
			return nil, err
		}
		var oldPosts int
		_ = tx.QueryRow(`SELECT COUNT(*) FROM daemon_signals WHERE thread_id = ? AND status IN ('DRAFTED','PENDING','QUEUED','PUBLISHED')`, oldID).Scan(&oldPosts)
		_, _ = tx.Exec(`UPDATE daemon_story_threads SET post_count = ? WHERE id = ?`, oldPosts, oldID)
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return c.GetStoryThread(newThreadID)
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

// ── Scanners & Vector Helpers ───────────────────────────────────────────────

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

func scanEventCluster(row *sql.Row) (*EventCluster, error) {
	var ec EventCluster
	if err := row.Scan(&ec.ID, &ec.CanonicalTitle, &ec.Centroid, &ec.ArticleCount, &ec.ThreadCount,
		&ec.DraftCount, &ec.FirstSeenAt, &ec.LastSeenAt, &ec.LastDraftAt, &ec.Status,
		&ec.CreatedAt, &ec.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &ec, nil
}

func scanEventClusterRows(rows *sql.Rows) (EventCluster, error) {
	var ec EventCluster
	if err := rows.Scan(&ec.ID, &ec.CanonicalTitle, &ec.Centroid, &ec.ArticleCount, &ec.ThreadCount,
		&ec.DraftCount, &ec.FirstSeenAt, &ec.LastSeenAt, &ec.LastDraftAt, &ec.Status,
		&ec.CreatedAt, &ec.UpdatedAt); err != nil {
		return ec, err
	}
	return ec, nil
}

func decodeFloat32Store(blob []byte) []float32 {
	if len(blob) == 0 || len(blob)%4 != 0 {
		return nil
	}
	n := len(blob) / 4
	out := make([]float32, n)
	for i := 0; i < n; i++ {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(blob[i*4:]))
	}
	return out
}

func encodeFloat32Store(vec []float32) []byte {
	if len(vec) == 0 {
		return nil
	}
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	return buf
}

func cosineSimFloat32(a, b []float32) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		dot += fa * fb
		na += fa * fa
		nb += fb * fb
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func mergeCentroidsL2(a []float32, wa int, b []float32, wb int) []float32 {
	if len(a) == 0 || len(a) != len(b) {
		return normalizeL2Store(b)
	}
	if wa <= 0 {
		wa = 1
	}
	if wb <= 0 {
		wb = 1
	}
	denom := float64(wa + wb)
	out := make([]float32, len(a))
	for i := range a {
		out[i] = float32((float64(a[i])*float64(wa) + float64(b[i])*float64(wb)) / denom)
	}
	return normalizeL2Store(out)
}

func normalizeL2Store(vec []float32) []float32 {
	var sum float64
	for _, v := range vec {
		sum += float64(v) * float64(v)
	}
	if sum == 0 {
		return vec
	}
	n := float32(math.Sqrt(sum))
	out := make([]float32, len(vec))
	for i, v := range vec {
		out[i] = v / n
	}
	return out
}
