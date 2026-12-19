package api

import (
	"encoding/json"
	"net/http"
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
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID <= 0 {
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
