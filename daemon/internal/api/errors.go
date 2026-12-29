package api

import (
	"net/http"
	"strconv"
	"strings"
)

func (srv *Server) listErrors(w http.ResponseWriter, r *http.Request) {
	includeResolved := strings.EqualFold(r.URL.Query().Get("resolved"), "true") || r.URL.Query().Get("resolved") == "1"
	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	items, err := srv.Client.ListDaemonErrors(includeResolved, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	byComp := map[string]int{}
	errCount := 0
	warnCount := 0
	openCount := 0
	for _, it := range items {
		if !it.Resolved {
			openCount++
		}
		if it.Severity == "warn" {
			warnCount++
		} else {
			errCount++
		}
		byComp[it.Component]++
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"summary": map[string]any{
			"open_count":   openCount,
			"error_count":  errCount,
			"warn_count":   warnCount,
			"by_component": byComp,
		},
	})
}

func (srv *Server) resolveError(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimSpace(r.PathValue("id"))
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id invalide"})
		return
	}
	if err := srv.Client.ResolveDaemonError(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}
