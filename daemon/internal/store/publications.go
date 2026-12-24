package store

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// GetApprovableSignals — file de publication : les sujets prêts à être
// programmés. C'est la porte de modération du pipeline.
//   - autoApprove=false (défaut) : seul QUEUED (approuvé dans le studio)
//   - autoApprove=true  : DRAFTED et QUEUED sont approuvés d'office
func (c *Client) GetApprovableSignals(autoApprove bool) ([]Signal, error) {
	statuses := "('QUEUED')"
	if autoApprove {
		statuses = "('DRAFTED','QUEUED')"
	}
	rows, err := c.db.Query(signalSelect + ` WHERE status IN ` + statuses + `
		AND id NOT IN (SELECT topic_id FROM daemon_publications)
		ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Signal
	for rows.Next() {
		sig, err := scanSignal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sig)
	}
	return out, rows.Err()
}

func (c *Client) CreatePublications(rows []PublicationInput) error {
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := tx.Exec(
			`INSERT INTO daemon_publications(topic_id, platform, status, scheduled_at) VALUES(?,?,?,?)`,
			row.TopicID.Number(), row.Platform, row.Status, row.ScheduledAt.UTC().Format(time.RFC3339),
		); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// GetDuePublications — missions PENDING arrivées à échéance, signal embarqué
// (JSON complet dans Publication.Signal pour Topic()/TopicID()).
func (c *Client) GetDuePublications(limit int) ([]Publication, error) {
	rows, err := c.db.Query(`
		SELECT p.id, p.platform, p.status, p.scheduled_at, p.published_at, p.topic_id
		FROM daemon_publications p
		WHERE p.status = 'PENDING' AND p.scheduled_at <= ?
		ORDER BY p.scheduled_at ASC LIMIT ?`,
		time.Now().UTC().Format(time.RFC3339), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// Deux passes obligatoires : le store est en MaxOpenConns(1), une requête
	// imbriquée pendant l'itération des rows (GetSignal ci-dessous) se bloquerait
	// sur la même connexion SQLite — deadlock. On lit d'abord tout, on ferme,
	// puis on enrichit avec le signal.
	type row struct {
		id       int64
		topicID  int64
		platform string
		status   string
		schedStr sql.NullString
		pubStr   sql.NullString
	}
	var collected []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.platform, &r.status, &r.schedStr, &r.pubStr, &r.topicID); err != nil {
			return nil, err
		}
		collected = append(collected, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []Publication
	for _, r := range collected {
		pub := Publication{
			ID:       ID(strconv.FormatInt(r.id, 10)),
			Platform: r.platform,
			Status:   r.status,
		}
		if r.schedStr.Valid && r.schedStr.String != "" {
			if t, err := time.Parse(time.RFC3339, r.schedStr.String); err == nil {
				pub.ScheduledAt = t
			}
		}
		if r.pubStr.Valid && r.pubStr.String != "" {
			if t, err := time.Parse(time.RFC3339, r.pubStr.String); err == nil {
				pub.PublishedAt = &t
			}
		}
		if sig, err := c.GetSignal(ID(strconv.FormatInt(r.topicID, 10))); err == nil {
			if b, err := json.Marshal(sig); err == nil {
				pub.Signal = b
			}
		}
		out = append(out, pub)
	}
	return out, nil
}

// ListPublications — publications programmées ou passées (pour le calendrier
// « Emploi du temps » du studio), de la plus proche à la plus lointaine.
func (c *Client) ListPublications(limit int) ([]Publication, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := c.db.Query(`
		SELECT p.id, p.platform, p.status, p.scheduled_at, p.published_at, p.topic_id
		FROM daemon_publications p
		ORDER BY p.scheduled_at ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type row struct {
		id       int64
		topicID  int64
		platform string
		status   string
		schedStr sql.NullString
		pubStr   sql.NullString
	}
	var collected []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.platform, &r.status, &r.schedStr, &r.pubStr, &r.topicID); err != nil {
			return nil, err
		}
		collected = append(collected, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []Publication
	for _, r := range collected {
		pub := Publication{
			ID:       ID(strconv.FormatInt(r.id, 10)),
			Platform: r.platform,
			Status:   r.status,
		}
		if r.schedStr.Valid && r.schedStr.String != "" {
			if t, err := time.Parse(time.RFC3339, r.schedStr.String); err == nil {
				pub.ScheduledAt = t
			}
		}
		if r.pubStr.Valid && r.pubStr.String != "" {
			if t, err := time.Parse(time.RFC3339, r.pubStr.String); err == nil {
				pub.PublishedAt = &t
			}
		}
		if sig, err := c.GetSignal(ID(strconv.FormatInt(r.topicID, 10))); err == nil {
			if b, err := json.Marshal(sig); err == nil {
				pub.Signal = b
			}
		}
		out = append(out, pub)
	}
	if out == nil {
		out = []Publication{}
	}
	return out, nil
}

func (c *Client) GetLastScheduledPublication(platform string) (*Publication, error) {
	row := c.db.QueryRow(`
		SELECT id, platform, status, scheduled_at, published_at
		FROM daemon_publications WHERE platform = ? AND scheduled_at > ?
		ORDER BY scheduled_at DESC LIMIT 1`, platform, time.Now().UTC().Format(time.RFC3339))
	var pub Publication
	var id int64
	var scheduledAt, publishedAt sql.NullString
	err := row.Scan(&id, &pub.Platform, &pub.Status, &scheduledAt, &publishedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	pub.ID = ID(strconv.FormatInt(id, 10))
	if scheduledAt.Valid && scheduledAt.String != "" {
		if t, err := time.Parse(time.RFC3339, scheduledAt.String); err == nil {
			pub.ScheduledAt = t
		}
	}
	if publishedAt.Valid && publishedAt.String != "" {
		if t, err := time.Parse(time.RFC3339, publishedAt.String); err == nil {
			pub.PublishedAt = &t
		}
	}
	return &pub, nil
}

func (c *Client) UpdatePublication(id ID, data map[string]any) error {
	sets, args := []string{}, []any{}
	if st, ok := data["status"].(string); ok {
		sets, args = append(sets, "status = ?"), append(args, st)
	}
	if sa, ok := data["scheduledAt"].(time.Time); ok {
		sets, args = append(sets, "scheduled_at = ?"), append(args, sa.UTC().Format(time.RFC3339))
	}
	if pt, ok := data["publishedAt"].(time.Time); ok {
		sets, args = append(sets, "published_at = ?"), append(args, pt.UTC().Format(time.RFC3339))
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id.Number())
	_, err := c.db.Exec(`UPDATE daemon_publications SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	return err
}

func (c *Client) DeletePublication(id ID) error {
	_, err := c.db.Exec(`DELETE FROM daemon_publications WHERE id = ?`, id.Number())
	return err
}

func (c *Client) CountPendingPublications(topicID ID) (int, error) {
	var n int
	err := c.db.QueryRow(
		`SELECT COUNT(*) FROM daemon_publications WHERE topic_id = ? AND status = 'PENDING'`,
		topicID.Number()).Scan(&n)
	return n, err
}
