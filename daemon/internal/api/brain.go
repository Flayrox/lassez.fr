package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func (srv *Server) getBrainOverview(w http.ResponseWriter, r *http.Request) {
	notes, _ := srv.Client.ListActiveEditorialNotes(12)
	tasks, _ := srv.Client.ListWatchTasks("", 20)
	profile, _ := srv.Client.GetLatestPersonaProfile()
	personaCount, _ := srv.Client.CountPersonaMemory()
	recentPersona, _ := srv.Client.ListPersonaMemory(12)
	actors, _ := srv.Client.ListActors(30)

	radarFeeds := []string{}
	personaHandle := "xnaowb"
	if srv.Resolver != nil {
		if settings, err := srv.Resolver.Settings(); err == nil && settings != nil {
			if h, ok := settings["radar.personaHandle"].(string); ok && strings.TrimSpace(h) != "" {
				personaHandle = strings.TrimSpace(h)
			}
			if raw, ok := settings["radar.feeds"].([]any); ok {
				for _, item := range raw {
					if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
						radarFeeds = append(radarFeeds, strings.TrimSpace(s))
					}
				}
			}
		}
	}

	writeJSON(w, 200, map[string]any{
		"personaHandle":  personaHandle,
		"personaCount":   personaCount,
		"personaProfile": profile,
		"recentPersona":  recentPersona,
		"radarFeeds":     radarFeeds,
		"notes":          notes,
		"watchTasks":     tasks,
		"actors":         actors,
	})
}

func (srv *Server) upsertBrainActor(w http.ResponseWriter, r *http.Request) {
	var a store.Actor
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		writeJSON(w, 400, map[string]any{"error": "body JSON invalide"})
		return
	}
	if strings.TrimSpace(a.Handle) == "" {
		writeJSON(w, 400, map[string]any{"error": "handle requis"})
		return
	}
	if err := srv.Client.UpsertActor(a); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (srv *Server) runBrainNow(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	rep, err := nodes.RunDeskBrain(ctx, srv.Client, srv.Resolver)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "report": rep})
}

func (srv *Server) createBrainTask(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title       string `json:"title"`
		SearchQuery string `json:"search_query"`
		Rationale   string `json:"rationale"`
		TTLHours    int    `json:"ttl_hours"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, 400, map[string]any{"error": "body JSON invalide"})
		return
	}
	if strings.TrimSpace(body.Title) == "" || strings.TrimSpace(body.SearchQuery) == "" {
		writeJSON(w, 400, map[string]any{"error": "title et search_query requis"})
		return
	}
	ttl := body.TTLHours
	if ttl <= 0 || ttl > 720 {
		ttl = 72
	}
	id, err := srv.Client.CreateWatchTask(store.WatchTask{
		Title:       body.Title,
		SearchQuery: body.SearchQuery,
		Rationale:   body.Rationale,
		Status:      "ACTIVE",
		Priority:    8,
		ExpiresAt:   time.Now().UTC().Add(time.Duration(ttl) * time.Hour).Format(time.RFC3339),
	})
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "id": id})
}

func (srv *Server) deleteBrainTask(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(r.URL.Query().Get("id"))
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, 400, map[string]any{"error": "id invalide"})
		return
	}
	if err := srv.Client.DeleteWatchTask(id); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (srv *Server) importPersona(w http.ResponseWriter, r *http.Request) {
	var req nodes.PersonaImportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, 400, map[string]any{"error": "body JSON invalide"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()
	res, err := nodes.ImportPersonaItems(ctx, srv.Client, srv.Resolver, req)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "result": res})
}
