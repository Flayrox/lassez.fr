package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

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

// ── Scanners & Vector Helpers ───────────────────────────────────────────────
