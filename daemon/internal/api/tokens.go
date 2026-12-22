package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
)

func (srv *Server) getTokensHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	statuses := nodes.CheckAllTokens(ctx, srv.Resolver)
	writeJSON(w, http.StatusOK, map[string]any{"data": statuses})
}

func (srv *Server) updateToken(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "body JSON invalide : {key, value}"})
		return
	}
	k := strings.TrimSpace(body.Key)
	if _, ok := nodes.IsManagedTokenAllowed(k); !ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "clé de token non autorisée"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	st, err := nodes.UpdateManagedToken(ctx, srv.Resolver, k, body.Value)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "token": st})
}
