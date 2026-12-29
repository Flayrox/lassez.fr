package store

import (
	"fmt"
	"strings"
	"time"
)

// DaemonError représente une erreur ou anomalie opérationnelle structurée,
// dédupliquée par fingerprint pour éviter le spam en base et sur Discord.
type DaemonError struct {
	ID          int64  `json:"id"`
	Fingerprint string `json:"fingerprint"`
	Severity    string `json:"severity"` // "error" | "warn"
	Component   string `json:"component"`
	Operation   string `json:"operation"`
	SignalID    int64  `json:"signal_id,omitempty"`
	Model       string `json:"model,omitempty"`
	KeyIndex    int    `json:"key_index,omitempty"`
	HTTPStatus  int    `json:"http_status,omitempty"`
	Message     string `json:"message"`
	Detail      string `json:"detail,omitempty"`
	Occurrences int    `json:"occurrences"`
	FirstSeenAt string `json:"first_seen_at"`
	LastSeenAt  string `json:"last_seen_at"`
	Resolved    bool   `json:"resolved"`
}

// RecordDaemonError enregistre une erreur ou incrémente occurrences si une entrée
// non résolue portant le même fingerprint a été vue dans les 6 dernières heures.
// Retourne (id, isNew, occurrences, err).
func (c *Client) RecordDaemonError(e DaemonError) (int64, bool, int, error) {
	if c == nil || c.db == nil {
		return 0, false, 0, nil
	}
	now := time.Now().UTC()
	nowISO := now.Format(time.RFC3339)
	cutoff := now.Add(-6 * time.Hour).Format(time.RFC3339)

	sev := strings.ToLower(strings.TrimSpace(e.Severity))
	if sev != "error" && sev != "warn" {
		sev = "error"
	}
	fp := strings.TrimSpace(e.Fingerprint)
	if fp == "" {
		fp = fmt.Sprintf("%s|%s|%d|%s|%d|%d", e.Component, e.Operation, e.SignalID, e.Model, e.KeyIndex, e.HTTPStatus)
	}

	var existingID int64
	var existingCount int
	scanErr := c.db.QueryRow(
		`SELECT id, occurrences FROM daemon_errors
		 WHERE fingerprint = ? AND resolved = 0 AND last_seen_at >= ?
		 ORDER BY id DESC LIMIT 1`,
		fp, cutoff,
	).Scan(&existingID, &existingCount)

	if scanErr == nil && existingID > 0 {
		nextCount := existingCount + 1
		_, err := c.db.Exec(
			`UPDATE daemon_errors
			 SET occurrences = ?, last_seen_at = ?, message = ?, detail = ?, http_status = CASE WHEN ? > 0 THEN ? ELSE http_status END
			 WHERE id = ?`,
			nextCount, nowISO, e.Message, e.Detail, e.HTTPStatus, e.HTTPStatus, existingID,
		)
		return existingID, false, nextCount, err
	}

	res, err := c.db.Exec(
		`INSERT INTO daemon_errors
		 (fingerprint, severity, component, operation, signal_id, model, key_index, http_status, message, detail, occurrences, first_seen_at, last_seen_at, resolved)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, 0)`,
		fp, sev, e.Component, e.Operation, e.SignalID, e.Model, e.KeyIndex, e.HTTPStatus, e.Message, e.Detail, nowISO, nowISO,
	)
	if err != nil {
		return 0, false, 0, err
	}
	id, _ := res.LastInsertId()
	return id, true, 1, nil
}

// ListDaemonErrors retourne les erreurs les plus récentes (ouvertes uniquement par défaut).
func (c *Client) ListDaemonErrors(includeResolved bool, limit int) ([]DaemonError, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	query := `SELECT id, fingerprint, severity, component, operation, COALESCE(signal_id,0), COALESCE(model,''), COALESCE(key_index,0), COALESCE(http_status,0), message, COALESCE(detail,''), occurrences, first_seen_at, last_seen_at, resolved
	          FROM daemon_errors`
	if !includeResolved {
		query += ` WHERE resolved = 0`
	}
	query += ` ORDER BY last_seen_at DESC, id DESC LIMIT ?`

	rows, err := c.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []DaemonError
	for rows.Next() {
		var e DaemonError
		var resInt int
		if err := rows.Scan(
			&e.ID, &e.Fingerprint, &e.Severity, &e.Component, &e.Operation,
			&e.SignalID, &e.Model, &e.KeyIndex, &e.HTTPStatus,
			&e.Message, &e.Detail, &e.Occurrences, &e.FirstSeenAt, &e.LastSeenAt, &resInt,
		); err != nil {
			return nil, err
		}
		e.Resolved = resInt != 0
		out = append(out, e)
	}
	return out, rows.Err()
}

// ResolveDaemonError marque une erreur comme résolue.
func (c *Client) ResolveDaemonError(id int64) error {
	_, err := c.db.Exec(`UPDATE daemon_errors SET resolved = 1 WHERE id = ?`, id)
	return err
}

// PurgeOldDaemonErrors nettoie les erreurs plus vieilles que olderThanDays jours.
func (c *Client) PurgeOldDaemonErrors(olderThanDays int) error {
	if olderThanDays <= 0 {
		olderThanDays = 30
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -olderThanDays).Format(time.RFC3339)
	_, err := c.db.Exec(`DELETE FROM daemon_errors WHERE last_seen_at < ?`, cutoff)
	return err
}
