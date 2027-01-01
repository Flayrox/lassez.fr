// Package api — petit serveur HTTP du daemon : le studio (studio.lassez.fr) lui parle.
// Stdlib net/http uniquement. Routes :
//
//	GET  /api/healthz          → vivant
//	GET  /api/signals          → ?status=PENDING (ou liste virgule : PENDING,QUEUED)&geo=...&q=...&limit=100
//	PATCH /api/signals         → {"ids":[1,2],"status":"QUEUED"} ou {"ids":[..],"delete":true}
//	POST /api/scan             → déclenche un cycle de pipeline immédiat (scan manuel)
//	GET  /api/system-health    → télémétrie des briques + compteurs + infos daemon
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/assistant"
	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const maxRequestBodyBytes int64 = 2 << 20 // 2 MiB

type Server struct {
	Client         *store.Client // daemon_signals : signaux réels du pipeline + santé
	Mux            *http.ServeMux
	ConfigPath     string                // config/config.yaml — édité par le studio
	Resolver       *config.Resolver      // invalidé après chaque écriture
	Trigger        chan struct{}         // POST /api/scan → réveille la boucle principale (nil = scan désactivé)
	PublishTrigger chan struct{}         // Entonnoir v2 → réveille immédiatement la boucle publisher
	Events         *EventHub             // Flux SSE temps réel vers La Planque
	LogPath        string                // logs/daemon-<id>.log — lu pour le panneau de logs du studio
	Pipelines      []config.PipelineMeta // registre multi-instances (GET /api/pipelines)
	RequireAuth    bool                  // fail-closed si true (production ou bind non-loopback)
}

func New(client *store.Client, cfgPath string, resolver *config.Resolver) *Server {
	srv := &Server{Client: client, Mux: http.NewServeMux(), ConfigPath: cfgPath, Resolver: resolver, Events: NewEventHub()}
	if cfgPath != "" {
		nodes.SetSecretsFile(srv.secretsPath())
	}
	srv.Mux.HandleFunc("GET /api/healthz", srv.healthz)
	srv.Mux.HandleFunc("GET /api/signals", srv.listSignals)
	srv.Mux.HandleFunc("PATCH /api/signals", srv.patchSignals)
	srv.Mux.HandleFunc("GET /api/config", srv.getConfig)
	srv.Mux.HandleFunc("PATCH /api/config", srv.patchConfig)
	srv.Mux.HandleFunc("GET /api/secrets", srv.getSecrets)
	srv.Mux.HandleFunc("PATCH /api/secrets", srv.patchSecrets)
	srv.Mux.HandleFunc("GET /api/sources-health", srv.listSourceHealth)
	srv.Mux.HandleFunc("POST /api/sources/test", srv.testSource)
	srv.Mux.HandleFunc("GET /api/elections", srv.listElections)
	srv.Mux.HandleFunc("GET /api/elections/{slug}/summary", srv.getElectionSummary)
	srv.Mux.HandleFunc("GET /api/elections/{slug}/results", srv.getElectionResults)
	srv.Mux.HandleFunc("GET /api/elections/{slug}/overview", srv.getElectionOverview)
	srv.Mux.HandleFunc("GET /api/elections/{slug}/departments/{dept}", srv.getElectionDepartment)
	srv.Mux.HandleFunc("GET /api/elections/{slug}/departments/{dept}/slugs", srv.getElectionDepartmentSlugs)
	srv.Mux.HandleFunc("GET /api/elections/{slug}/communes/{insee}", srv.getElectionCommune)
	srv.Mux.HandleFunc("GET /api/elections/{slug}/suggest", srv.suggestElectionCommunes)
	srv.Mux.HandleFunc("POST /api/elections", srv.createElection)
	srv.Mux.HandleFunc("PATCH /api/elections", srv.updateElection)
	srv.Mux.HandleFunc("DELETE /api/elections", srv.deleteElection)
	srv.Mux.HandleFunc("POST /api/gemini/test", srv.testGemini)
	srv.Mux.HandleFunc("POST /api/vertex/test", srv.testVertex)
	srv.Mux.HandleFunc("POST /api/scan", srv.triggerScan)
	srv.Mux.HandleFunc("GET /api/system-health", srv.systemHealth)
	srv.Mux.HandleFunc("GET /api/cycles", srv.listCycles)
	srv.Mux.HandleFunc("GET /api/logs", srv.listLogs)
	srv.Mux.HandleFunc("GET /api/orchestration", srv.listOrchestration)
	srv.Mux.HandleFunc("GET /api/pipelines", srv.listPipelines)
	srv.Mux.HandleFunc("GET /api/publications", srv.listPublications)
	srv.Mux.HandleFunc("PATCH /api/publications", srv.patchPublications)
	srv.Mux.HandleFunc("POST /api/assistant/chat", srv.assistantChat)
	srv.Mux.HandleFunc("GET /api/assistant/sessions", srv.listAssistantSessions)
	srv.Mux.HandleFunc("GET /api/assistant/history", srv.getAssistantHistory)
	srv.Mux.HandleFunc("DELETE /api/assistant/sessions", srv.deleteAssistantSession)
	srv.Mux.HandleFunc("POST /api/signals/route", srv.routeSignal)
	srv.Mux.HandleFunc("POST /api/signals/schedule", srv.scheduleSignal)
	srv.Mux.HandleFunc("POST /api/signals/quote", srv.quoteSignal)
	srv.Mux.HandleFunc("POST /api/signals/correct", srv.correctSignal)
	srv.Mux.HandleFunc("GET /api/brain/corrections", srv.listEditorialCorrections)
	srv.Mux.HandleFunc("POST /api/brain/corrections", srv.createEditorialCorrection)
	srv.Mux.HandleFunc("PATCH /api/brain/corrections", srv.updateEditorialCorrection)
	srv.Mux.HandleFunc("DELETE /api/brain/corrections", srv.deleteEditorialCorrection)
	srv.Mux.HandleFunc("GET /api/media/proxy", srv.mediaProxy)
	srv.Mux.HandleFunc("GET /media-bank/{file}", srv.serveMediaBankFile)
	srv.Mux.HandleFunc("GET /api/slide-templates", srv.listSlideTemplates)
	srv.Mux.HandleFunc("POST /api/slide-templates", srv.upsertSlideTemplate)
	srv.Mux.HandleFunc("DELETE /api/slide-templates", srv.deleteSlideTemplate)
	srv.Mux.HandleFunc("POST /api/oauth/token", srv.oauthToken)
	srv.Mux.HandleFunc("GET /api/oauth/userinfo", srv.oauthUserInfo)
	srv.Mux.HandleFunc("GET /api/site/settings", srv.getSiteSettings)
	srv.Mux.HandleFunc("PATCH /api/site/settings", srv.patchSiteSettings)
	srv.Mux.HandleFunc("GET /api/site/live-feed", srv.getLiveFeed)
	srv.Mux.HandleFunc("GET /api/site/live-feed/{id}", srv.getLiveFeedItem)
	srv.Mux.HandleFunc("GET /api/qoe/catalog", srv.getQoeCatalog)
	srv.Mux.HandleFunc("GET /api/events", srv.streamEvents)
	srv.Mux.HandleFunc("POST /api/ingest/push", srv.ingestPush)
	srv.Mux.HandleFunc("GET /api/threads", srv.listThreads)
	srv.Mux.HandleFunc("GET /api/threads/{id}", srv.getThreadDetails)
	srv.Mux.HandleFunc("POST /api/threads/mute", srv.muteThread)
	srv.Mux.HandleFunc("POST /api/threads/merge", srv.mergeThreads)
	srv.Mux.HandleFunc("POST /api/threads/split", srv.splitThreadSignal)
	srv.Mux.HandleFunc("GET /api/quotas", srv.getQuotas)
	srv.Mux.HandleFunc("GET /api/tokens/health", srv.getTokensHealth)
	srv.Mux.HandleFunc("POST /api/tokens/update", srv.updateToken)
	srv.Mux.HandleFunc("GET /api/errors", srv.listErrors)
	srv.Mux.HandleFunc("POST /api/errors/{id}/resolve", srv.resolveError)
	srv.Mux.HandleFunc("GET /api/brain/overview", srv.getBrainOverview)
	srv.Mux.HandleFunc("POST /api/brain/run", srv.runBrainNow)
	srv.Mux.HandleFunc("POST /api/brain/tasks", srv.createBrainTask)
	srv.Mux.HandleFunc("DELETE /api/brain/tasks", srv.deleteBrainTask)
	srv.Mux.HandleFunc("POST /api/brain/actors", srv.upsertBrainActor)
	srv.Mux.HandleFunc("POST /api/persona/import", srv.importPersona)
	return srv
}

func (srv *Server) listAssistantSessions(w http.ResponseWriter, r *http.Request) {
	pid := r.URL.Query().Get("pipeline_id")
	sessions, err := srv.Client.ListChatSessions(pid)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"data": sessions})
}

func (srv *Server) getAssistantHistory(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("session_id")
	if sid == "" {
		writeJSON(w, 400, map[string]any{"error": "session_id requis"})
		return
	}
	msgs, err := srv.Client.GetChatMessages(sid)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"data": msgs})
}

func (srv *Server) deleteAssistantSession(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("session_id")
	if sid == "" {
		writeJSON(w, 400, map[string]any{"error": "session_id requis"})
		return
	}
	if err := srv.Client.DeleteChatSession(sid); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (srv *Server) assistantChat(w http.ResponseWriter, r *http.Request) {
	var req assistant.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, 400, map[string]any{"error": "message requis"})
		return
	}
	if req.Message == "" {
		writeJSON(w, 400, map[string]any{"error": "message requis"})
		return
	}
	engine := assistant.NewAssistantEngine(srv.Client, srv.Resolver, srv.ConfigPath, srv.Pipelines)
	resp, err := engine.ProcessChat(r.Context(), req)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, resp)
}

// routeSignal — Déplace/route un signal vers la base de données d'un autre pipeline
func (srv *Server) routeSignal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SignalID         int64  `json:"signal_id"`
		TargetPipelineID string `json:"target_pipeline_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SignalID == 0 || body.TargetPipelineID == "" {
		writeJSON(w, 400, map[string]any{"error": "signal_id et target_pipeline_id requis"})
		return
	}

	sig, err := srv.Client.GetSignal(store.ID(strconv.FormatInt(body.SignalID, 10)))
	if err != nil || sig == nil {
		writeJSON(w, 404, map[string]any{"error": "signal introuvable"})
		return
	}

	// Trouver le chemin DB de la cible
	targetDB := ""
	for _, p := range srv.Pipelines {
		if p.ID == body.TargetPipelineID {
			targetDB = p.DBPath
			break
		}
	}
	if targetDB == "" {
		if body.TargetPipelineID == "flash" {
			targetDB = "../data/pipeline-flash.db"
		} else {
			targetDB = "../data/pipeline.db"
		}
	}

	targetClient, err := store.NewLocal(targetDB, func() (map[string]any, error) { return map[string]any{}, nil })
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": fmt.Sprintf("connexion db cible %s : %v", targetDB, err)})
		return
	}
	defer targetClient.Close()

	// Insérer dans la base cible
	if err := targetClient.InsertRawSignal(sig); err != nil {
		writeJSON(w, 500, map[string]any{"error": fmt.Sprintf("insertion db cible : %v", err)})
		return
	}

	// Marquer comme routé dans la base source
	_ = srv.Client.UpdateSignal(sig.ID, map[string]any{"status": "ROUTED_TO_" + strings.ToUpper(body.TargetPipelineID)})

	writeJSON(w, 200, map[string]any{"ok": true, "routed_to": body.TargetPipelineID})
}

// listPipelines — le registre des instances (chaque daemon répond avec la
// même liste) : le studio s'en sert pour basculer d'un pipeline à l'autre.
func (srv *Server) listPipelines(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"data": srv.Pipelines})
}

// listPublications — publications programmées/passées (calendrier Emploi du temps).
func (srv *Server) listPublications(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	pubs, err := srv.Client.ListPublications(limit)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"data": pubs})
}

// patchPublications — reprogrammer ou annuler une publication :
// {"id": 12, "scheduled_at": "2026-08-31T09:00:00Z"} ou {"id": 12, "delete": true}.
func (srv *Server) patchPublications(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID          store.ID `json:"id"`
		ScheduledAt string   `json:"scheduled_at"`
		Delete      bool     `json:"delete"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.ID == "" {
		writeJSON(w, 400, map[string]any{"error": "body invalide : {id, scheduled_at?|delete?}"})
		return
	}
	if body.Delete {
		if err := srv.Client.DeletePublication(body.ID); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
		return
	}
	when, err := time.Parse(time.RFC3339, strings.TrimSpace(body.ScheduledAt))
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": "scheduled_at invalide (RFC3339 attendu)"})
		return
	}
	if err := srv.Client.UpdatePublication(body.ID, map[string]any{"scheduledAt": when}); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// scheduleSignal — programmer un signal pour une date/heure précise.
// {"signal_id": 12, "scheduled_at": "2026-12-20T08:30:00Z", "platforms": ["QOE"]}.
func (srv *Server) scheduleSignal(w http.ResponseWriter, r *http.Request) {
	var body struct {
		SignalID    int64    `json:"signal_id"`
		ScheduledAt string   `json:"scheduled_at"`
		Platforms   []string `json:"platforms"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SignalID <= 0 {
		writeJSON(w, 400, map[string]any{"error": "body invalide : {signal_id, scheduled_at, platforms?}"})
		return
	}
	when, err := time.Parse(time.RFC3339, strings.TrimSpace(body.ScheduledAt))
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": "scheduled_at invalide (RFC3339 attendu)"})
		return
	}

	var platforms []string
	for _, p := range body.Platforms {
		p = strings.ToUpper(strings.TrimSpace(p))
		if p != "" {
			platforms = append(platforms, p)
		}
	}
	if len(platforms) == 0 && srv.Resolver != nil {
		if settings, err := srv.Resolver.Settings(); err == nil {
			for _, pair := range []struct {
				key  string
				name string
			}{
				{"enableQoe", "QOE"},
				{"enableDiscord", "DISCORD"},
				{"enableX", "X"},
				{"enableBluesky", "BLUESKY"},
				{"enableMastodon", "MASTODON"},
			} {
				if enabled, ok := settings[pair.key].(bool); ok && enabled {
					platforms = append(platforms, pair.name)
				}
			}
		}
	}
	if len(platforms) == 0 {
		platforms = []string{"QOE"}
	}

	topicID := store.ID(strconv.FormatInt(body.SignalID, 10))
	missions := make([]store.PublicationInput, 0, len(platforms))
	for _, p := range platforms {
		missions = append(missions, store.PublicationInput{
			TopicID:     topicID,
			Platform:    p,
			Status:      "PENDING",
			ScheduledAt: when.UTC(),
		})
	}
	if err := srv.Client.CreatePublications(missions); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if err := srv.Client.UpdateManySignals([]store.ID{topicID}, map[string]any{"status": "QUEUED"}); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if srv.Events != nil {
		srv.Events.Publish(nodes.TriageEvent{
			Type:   "signal_scheduled",
			Reason: when.UTC().Format(time.RFC3339),
		})
	}
	writeJSON(w, 200, map[string]any{"ok": true, "scheduled": len(missions)})
}

// listOrchestration — l'Agenda du jour : les dernières décisions de
// l'orchestrateur (gardés / écartés avec format, zone, angle et raison).
func (srv *Server) listOrchestration(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	decisions, err := srv.Client.GetOrchestration(limit)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"data": decisions})
}

// listCycles — historique des cycles du pipeline (mode « Suivi » du studio).
func (srv *Server) listCycles(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	cycles, err := srv.Client.ListCycles(limit)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"data": cycles})
}

// LogEntry — une ligne du journal daemon (logs/daemon.log).
type LogEntry struct {
	Ts      string `json:"ts"`
	Level   string `json:"level"`
	Node    string `json:"node"`
	Message string `json:"message"`
}

// listLogs — les dernières lignes du journal du daemon, du plus vieux au plus
// récent. Format fichier : [ts] [LEVEL] [Node] message.
func (srv *Server) listLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	path := srv.LogPath
	if path == "" {
		path = filepath.Join(".", "logs", "daemon.log")
	}
	entries, err := readLogTail(path, limit)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, 200, map[string]any{"data": []LogEntry{}, "file": path})
			return
		}
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"data": entries, "file": path})
}

// readLogTail lit la fin du fichier de log (derniers ~256 Ko), coupe au début
// d'une ligne complète, puis parse chaque ligne.
func readLogTail(path string, limit int) ([]LogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	const chunk = 256 * 1024
	start := st.Size() - chunk
	if start < 0 {
		start = 0
	}
	buf := make([]byte, st.Size()-start)
	if _, err := f.ReadAt(buf, start); err != nil && err != io.EOF {
		return nil, err
	}
	text := string(buf)
	// On coupe au premier retour ligne complet pour ne pas lire une ligne coupée.
	if i := strings.IndexByte(text, '\n'); i >= 0 && start > 0 {
		text = text[i+1:]
	}

	var out []LogEntry
	for _, ln := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		e := LogEntry{Node: "SYSTEM", Level: "INFO"}
		rest := ln
		if strings.HasPrefix(rest, "[") {
			if i := strings.Index(rest, "]"); i > 0 {
				e.Ts = rest[1:i]
				rest = strings.TrimSpace(rest[i+1:])
			}
		}
		if strings.HasPrefix(rest, "[") {
			if i := strings.Index(rest, "]"); i > 0 {
				e.Level = strings.ToUpper(rest[1:i])
				rest = strings.TrimSpace(rest[i+1:])
			}
		}
		if strings.HasPrefix(rest, "[") {
			if i := strings.Index(rest, "]"); i > 0 {
				e.Node = rest[1:i]
				rest = strings.TrimSpace(rest[i+1:])
			}
		}
		e.Message = rest
		out = append(out, e)
	}
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out, nil
}

// triggerScan — scan manuel : réveille la boucle principale du daemon.
func (srv *Server) triggerScan(w http.ResponseWriter, _ *http.Request) {
	if srv.Trigger != nil {
		select {
		case srv.Trigger <- struct{}{}:
		default:
			// Un scan est déjà en attente — le studio n'a pas besoin de le savoir.
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true, "message": "scan déclenché"})
}

// systemHealth — télémétrie temps réel des briques + compteurs + infos daemon.
func (srv *Server) systemHealth(w http.ResponseWriter, _ *http.Request) {
	bricks, info := nodes.TelemetrySnapshot()
	// La brique API est saine par définition (la requête a abouti).
	bricks = append(bricks, nodes.Brick{Type: "api", Label: "API studio", Status: "ok", LastRun: time.Now()})

	if srv.Resolver != nil {
		if settings, err := srv.Resolver.Settings(); err == nil && settings != nil {
			if mock, ok := settings["qoeMockEnabled"].(bool); ok {
				info.QoeMock = mock
			} else {
				info.QoeMock = true // défaut : mode test
			}
			info.QoePublicationID, _ = settings["qoePublicationId"].(string)
		}
	}

	counts, _ := srv.Client.CountSignals()
	writeJSON(w, 200, map[string]any{
		"data": map[string]any{
			"bricks": bricks,
			"daemon": info,
			"counts": counts,
		},
	})
}

// listSourceHealth — santé réelle des sources enregistrée par l'ingestion.
func (srv *Server) listSourceHealth(w http.ResponseWriter, _ *http.Request) {
	if srv.Client == nil {
		writeJSON(w, 200, map[string]any{"data": []any{}})
		return
	}
	health, err := srv.Client.GetSourceHealth()
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"data": health})
}

// testSource — « tester ce flux » : parse isolément une URL RSS et renvoie
// les derniers articles. Aucun effet de bord (pas de santé, pas de seen
// URLs, pas de pipeline). Retourne 200 même en cas d'échec d'aspiration,
// avec ok:false + error.
func (srv *Server) testSource(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]any{"error": "corps JSON invalide : " + err.Error()})
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if req.URL == "" {
		writeJSON(w, 400, map[string]any{"error": "url manquante"})
		return
	}
	result, err := nodes.TestSource(req.URL)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "url": req.URL, "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "result": result})
}

func (srv *Server) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"ok": true})
}

// listSignals — signaux réels du pipeline (daemon_signals), même forme que
// l'ancienne table radar_posts (héritage du premier radar).
func (srv *Server) listSignals(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	signals, err := srv.Client.ListSignals(q.Get("status"), q.Get("geo"), q.Get("q"), limit)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	counts, _ := srv.Client.CountSignals()
	writeJSON(w, 200, map[string]any{"data": signals, "counts": counts})
}

// patchSignals — actions de modération du studio sur daemon_signals :
// {ids, status?, taxonomy?} (PENDING→QUEUED, →REJECTED, changement de format…) ou {ids, delete:true}.
func (srv *Server) patchSignals(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs      []int64 `json:"ids"`
		Status   string  `json:"status"`
		Taxonomy string  `json:"taxonomy"`
		Delete   bool    `json:"delete"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, 400, map[string]any{"error": "body invalide : {ids:[], status?|taxonomy?|delete?}"})
		return
	}
	if len(body.IDs) == 0 {
		writeJSON(w, 400, map[string]any{"error": "body invalide : {ids:[], status?|taxonomy?|delete?}"})
		return
	}
	ids := make([]store.ID, 0, len(body.IDs))
	for _, n := range body.IDs {
		ids = append(ids, store.ID(strconv.FormatInt(n, 10)))
	}
	var err error
	if body.Delete {
		err = srv.Client.DeleteSignals(ids)
	} else {
		updates := map[string]any{}
		if strings.TrimSpace(body.Status) != "" {
			status := strings.ToUpper(strings.TrimSpace(body.Status))
			switch status {
			case "PENDING", "QUEUED", "PUBLISHED", "REJECTED", "REJECTED_ERROR":
				updates["status"] = status
			default:
				writeJSON(w, 400, map[string]any{"error": "status invalide"})
				return
			}
		}
		if strings.TrimSpace(body.Taxonomy) != "" {
			updates["taxonomy"] = strings.ToUpper(strings.TrimSpace(body.Taxonomy))
		}
		if len(updates) == 0 {
			writeJSON(w, 400, map[string]any{"error": "aucun champ à mettre à jour (status ou taxonomy requis)"})
			return
		}
		err = srv.Client.UpdateManySignals(ids, updates)
		if err == nil {
			if st, ok := updates["status"].(string); ok && (st == "QUEUED" || st == "REJECTED") {
				fbKind := "positive"
				if st == "REJECTED" {
					fbKind = "negative"
				}
				go func(targetIDs []store.ID, kind string) {
					for _, tid := range targetIDs {
						if sig, gErr := srv.Client.GetSignal(tid); gErr == nil && sig != nil {
							nodes.RecordSignalFeedback(context.Background(), srv.Client, srv.Resolver, sig, kind)
						}
					}
				}(append([]store.ID(nil), ids...), fbKind)
			}
		}
	}
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

var defaultAllowedOrigins = []string{
	"http://localhost:4405",
	"http://127.0.0.1:4405",
	"http://localhost:4321",
	"http://127.0.0.1:4321",
	"http://localhost:2500",
	"https://lassez.fr",
	"https://studio.lassez.fr",
	"https://regie.lassez.fr",
}

func isAllowedOrigin(origin string) bool {
	if origin == "" {
		return false
	}
	raw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS"))
	var allow []string
	if raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if p := strings.TrimSpace(part); p != "" {
				allow = append(allow, p)
			}
		}
	} else {
		allow = defaultAllowedOrigins
	}
	for _, a := range allow {
		if a == origin {
			return true
		}
	}
	return false
}

// SecurityHeaders applique les en-têtes HTTP de base sur toutes les réponses du daemon.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

// CORS strict par allowlist (CORS_ALLOWED_ORIGINS) avec support DELETE et Authorization.
func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		w.Header().Add("Vary", "Origin")
		if isAllowedOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, If-Match")
			w.Header().Set("Access-Control-Expose-Headers", "ETag")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeMaxBytesIfTooLarge(w http.ResponseWriter, err error) bool {
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]any{"error": "corps de requête trop volumineux"})
		return true
	}
	return false
}

// MaxBodyMiddleware applique http.MaxBytesReader sur le corps de requête.
func MaxBodyMiddleware(limit int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil && r.Body != http.NoBody {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		next.ServeHTTP(w, r)
	})
}

// RecoverMiddleware capture toute panique HTTP, journalise la stack trace et renvoie 500 JSON.
func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[API] 💥 Panic sur %s %s: %v\n%s", r.Method, r.URL.Path, rec, debug.Stack())
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "erreur interne du serveur"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
