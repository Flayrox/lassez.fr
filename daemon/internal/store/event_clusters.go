package store

import (
	"database/sql"
	"encoding/binary"
	"math"
	"strings"
	"time"
)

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
