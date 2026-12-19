package store

import "fmt"

// GetQuotaUsage charge les compteurs quotidiens persistés pour un jour donné
// (format YYYY-MM-DD en heure du Pacifique America/Los_Angeles).
func (c *Client) GetQuotaUsage(day string) (map[string]int, error) {
	rows, err := c.db.Query(
		`SELECT key_index, model, count FROM daemon_quota_usage WHERE day = ?`,
		day,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var keyIdx, count int
		var model string
		if err := rows.Scan(&keyIdx, &model, &count); err != nil {
			return nil, err
		}
		out[fmt.Sprintf("%d:%s", keyIdx, model)] = count
	}
	return out, rows.Err()
}

// SetQuotaUsage enregistre de façon atomique le compteur d'appels d'un couple (clé, modèle).
func (c *Client) SetQuotaUsage(day string, keyIndex int, model string, count int) error {
	_, err := c.db.Exec(
		`INSERT INTO daemon_quota_usage(day, key_index, model, count, updated_at)
		 VALUES(?, ?, ?, ?, strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		 ON CONFLICT(day, key_index, model) DO UPDATE SET
		   count = excluded.count,
		   updated_at = strftime('%Y-%m-%dT%H:%M:%fZ','now')`,
		day, keyIndex, model, count,
	)
	return err
}
