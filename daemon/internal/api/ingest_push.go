package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
)

// POST /api/ingest/push — point d'entrée temps réel (WebSub, webhooks, ajout manuel La Planque).
// Fait passer chaque dépêche immédiatement dans l'entonnoir en 3 étages.
func (srv *Server) ingestPush(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Articles []nodes.IngestedArticle `json:"articles"`
		// Raccourci pratique pour envoyer un seul article directement.
		Title      string `json:"title"`
		URL        string `json:"url"`
		Content    string `json:"content"`
		SourceName string `json:"source_name"`
		SourceBias string `json:"source_bias"`
		TrustScore int    `json:"trust_score"`
		IsUpdate   bool   `json:"is_update"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "JSON invalide : " + err.Error()})
		return
	}

	items := body.Articles
	if len(items) == 0 && strings.TrimSpace(body.Title) != "" {
		trust := body.TrustScore
		if trust <= 0 {
			trust = 8
		}
		items = []nodes.IngestedArticle{{
			Title:      strings.TrimSpace(body.Title),
			URL:        strings.TrimSpace(body.URL),
			Content:    strings.TrimSpace(body.Content),
			PubDate:    time.Now().UTC(),
			SourceName: strings.TrimSpace(body.SourceName),
			SourceBias: strings.TrimSpace(body.SourceBias),
			TrustScore: trust,
			IsUpdate:   body.IsUpdate,
		}}
	}
	if len(items) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "aucun article fourni"})
		return
	}

	var results []*nodes.TriageResult
	for _, art := range items {
		res, err := nodes.ProcessIncomingArticle(r.Context(), srv.Client, srv.Resolver, art, nodes.TriageOptions{
			PublishTrigger: srv.PublishTrigger,
			Emit: func(ev nodes.TriageEvent) {
				if srv.Events != nil {
					srv.Events.Publish(ev)
				}
			},
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		results = append(results, res)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"count":   len(results),
		"results": results,
	})
}

// GET /api/threads — liste les dossiers vivants (story threads) et leur compteur de sources.
func (srv *Server) listThreads(w http.ResponseWriter, r *http.Request) {
	threads, err := srv.Client.ListStoryThreads(100)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": threads})
}

// POST /api/threads/mute — mute (défaut 24h) ou réactive (unmute: true) un dossier vivant.
func (srv *Server) muteThread(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID     int64 `json:"id"`
		Hours  int   `json:"hours"`
		Unmute bool  `json:"unmute"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id de dossier valide requis"})
		return
	}
	if body.ID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id de dossier valide requis"})
		return
	}
	var until time.Time
	reason := "muté depuis La Planque"
	if body.Unmute {
		until = time.Now().UTC().Add(-time.Minute)
		reason = "réactivé depuis La Planque"
	} else {
		if body.Hours <= 0 {
			body.Hours = 24
		}
		until = time.Now().UTC().Add(time.Duration(body.Hours) * time.Hour)
	}
	if err := srv.Client.MuteStoryThread(body.ID, until); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if srv.Events != nil {
		srv.Events.Publish(nodes.TriageEvent{
			Type:     "thread_muted",
			ThreadID: body.ID,
			Reason:   reason,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"id":             body.ID,
		"unmuted":        body.Unmute,
		"cooldown_until": until.Format(time.RFC3339),
	})
}

// GET /api/threads/{id} — détail enrichi d'un dossier (articles, signaux, voisins cosinus, méga-événement).
func (srv *Server) getThreadDetails(w http.ResponseWriter, r *http.Request) {
	rawID := strings.TrimSpace(r.PathValue("id"))
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id de dossier invalide"})
		return
	}
	details, err := srv.Client.GetThreadDetails(id)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "no rows") || strings.Contains(strings.ToLower(err.Error()), "introuvable") {
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "dossier introuvable"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	clusterLabel := ""
	if details.EventCluster != nil {
		clusterLabel = details.EventCluster.CanonicalTitle
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{
			"thread":        details.Thread,
			"articles":      details.Articles,
			"signals":       details.Signals,
			"neighbors":     details.Neighbors,
			"event_cluster": details.EventCluster,
			"cluster_label": clusterLabel,
		},
	})
}

// POST /api/threads/merge — fusionne plusieurs dossiers sources dans un dossier cible.
func (srv *Server) mergeThreads(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SourceIDs []int64 `json:"source_ids"`
		TargetID  int64   `json:"target_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "JSON invalide"})
		return
	}
	if body.TargetID <= 0 || len(body.SourceIDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "source_ids et target_id requis"})
		return
	}
	merged, err := srv.Client.MergeStoryThreads(body.SourceIDs, body.TargetID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if srv.Events != nil {
		srv.Events.Publish(nodes.TriageEvent{
			Type:     "thread_merged",
			ThreadID: merged.ID,
			Reason:   fmt.Sprintf("%d dossier(s) fusionné(s) dans #%d", len(body.SourceIDs), merged.ID),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "data": merged})
}

// POST /api/threads/split — détache un signal dans un nouveau dossier vivant.
func (srv *Server) splitThreadSignal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SignalID int64 `json:"signal_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "JSON invalide"})
		return
	}
	if body.SignalID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "signal_id valide requis"})
		return
	}
	created, err := srv.Client.SplitSignalToNewThread(body.SignalID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	if srv.Events != nil {
		srv.Events.Publish(nodes.TriageEvent{
			Type:     "thread_split",
			ThreadID: created.ID,
			Reason:   fmt.Sprintf("signal #%d détaché dans #%d", body.SignalID, created.ID),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "data": created})
}

// GET /api/quotas — instantané temps réel de la matrice 4 clés × 6 modèles.
func (srv *Server) getQuotas(w http.ResponseWriter, _ *http.Request) {
	snap := nodes.GlobalQuotaSnapshot(srv.Resolver)

	type quotaKeyModel struct {
		Model         string `json:"model"`
		Label         string `json:"label"`
		Role          string `json:"role"`
		Used          int    `json:"used"`
		Limit         int    `json:"limit"`
		Remaining     int    `json:"remaining"`
		Exhausted     bool   `json:"exhausted"`
		InCooldown    bool   `json:"in_cooldown"`
		CooldownUntil string `json:"cooldown_until,omitempty"`
	}
	type quotaKeyRow struct {
		KeyID    string          `json:"key_id"`
		Label    string          `json:"label"`
		Provider string          `json:"provider"`
		Models   []quotaKeyModel `json:"models"`
	}

	grouped := map[int][]quotaKeyModel{}
	keyOrder := make([]int, 0)
	for _, sl := range snap.Slots {
		if _, exists := grouped[sl.KeyIndex]; !exists {
			keyOrder = append(keyOrder, sl.KeyIndex)
		}
		grouped[sl.KeyIndex] = append(grouped[sl.KeyIndex], quotaKeyModel{
			Model:         sl.Model,
			Label:         sl.Label,
			Role:          sl.Role,
			Used:          sl.Used,
			Limit:         sl.Limit,
			Remaining:     sl.Remaining,
			Exhausted:     sl.Exhausted,
			InCooldown:    sl.InCooldown,
			CooldownUntil: sl.CooldownUntil,
		})
	}
	sort.Ints(keyOrder)
	keys := make([]quotaKeyRow, 0, len(keyOrder))
	for _, idx := range keyOrder {
		keys = append(keys, quotaKeyRow{
			KeyID:    fmt.Sprintf("key-%d", idx),
			Label:    fmt.Sprintf("Clé #%d", idx),
			Provider: "ai-studio",
			Models:   grouped[idx],
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": map[string]any{
			"day":         snap.Day,
			"reset_at":    snap.ResetAt,
			"reset_at_pt": snap.ResetAt,
			"key_count":   snap.KeyCount,
			"models":      snap.Models,
			"keys":        keys,
			"slots":       snap.Slots,
			"totals":      snap.Totals,
			"editorial":   snap.Editorial,
			"updated_at":  time.Now().UTC().Format(time.RFC3339),
		},
	})
}
