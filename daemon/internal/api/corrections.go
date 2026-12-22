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

type correctSignalRequest struct {
	SignalID      int64  `json:"signal_id"`
	AfterHeadline string `json:"after_headline"`
	AfterBody     string `json:"after_body"`
	Reason        string `json:"reason"`
}

// POST /api/signals/correct — enregistre une correction humaine « Avant / Après »
// (avec embedding non bloquant) et met à jour final_draft du signal en base.
func (srv *Server) correctSignal(w http.ResponseWriter, r *http.Request) {
	if srv.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "base de données indisponible"})
		return
	}
	var req correctSignalRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
		return
	}
	if req.SignalID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "signal_id requis"})
		return
	}
	afterHeadline := strings.TrimSpace(req.AfterHeadline)
	afterBody := strings.TrimSpace(req.AfterBody)
	if afterHeadline == "" && afterBody == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "after_headline ou after_body requis"})
		return
	}

	sigID := store.ID(strconv.FormatInt(req.SignalID, 10))
	sig, err := srv.Client.GetSignal(sigID)
	if err != nil || sig == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "signal introuvable"})
		return
	}
	beforeHeadline, beforeBody := extractSignalHeadlineAndBody(sig)
	if afterHeadline == "" {
		afterHeadline = beforeHeadline
	}
	if afterBody == "" {
		afterBody = beforeBody
	}

	// Préserve les champs existants de final_draft (taxonomie, geo, tags, image_search_queries, metadata).
	draftMap := map[string]any{}
	if len(sig.FinalDraft) > 0 {
		_ = json.Unmarshal(sig.FinalDraft, &draftMap)
	}
	draftMap["headline"] = afterHeadline
	draftMap["body"] = afterBody
	if _, ok := draftMap["taxonomie"]; !ok && strings.TrimSpace(sig.Taxonomy) != "" {
		draftMap["taxonomie"] = sig.Taxonomy
	}
	if _, ok := draftMap["geo"]; !ok && strings.TrimSpace(sig.Geo) != "" {
		draftMap["geo"] = sig.Geo
	}
	updatedDraft, _ := json.Marshal(draftMap)
	if err := srv.Client.UpdateSignal(sigID, map[string]any{"final_draft": string(updatedDraft)}); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	var embBlob []byte
	if keyPool := nodes.GeminiAPIKeyPool(srv.Resolver, "editor"); len(keyPool) > 0 {
		embedText := strings.TrimSpace(beforeHeadline + "\n" + afterHeadline + "\n" + req.Reason)
		if embedText != "" {
			embCtx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			if vec, embErr := nodes.ComputeEmbeddingPool(embCtx, keyPool, embedText); embErr == nil && len(vec) > 0 {
				embBlob = nodes.EncodeFloat32(vec)
			}
			cancel()
		}
	}

	id, insErr := srv.Client.InsertEditorialCorrection(store.EditorialCorrection{
		SignalID:       req.SignalID,
		BeforeHeadline: beforeHeadline,
		AfterHeadline:  afterHeadline,
		BeforeBody:     beforeBody,
		AfterBody:      afterBody,
		Reason:         strings.TrimSpace(req.Reason),
		Embedding:      embBlob,
	})
	if insErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": insErr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"id": id,
	})
}

// GET /api/brain/corrections — liste les dernières corrections éditoriales.
func (srv *Server) listEditorialCorrections(w http.ResponseWriter, r *http.Request) {
	if srv.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "base de données indisponible"})
		return
	}
	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	items, err := srv.Client.ListEditorialCorrections(limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "items": items})
}

// DELETE /api/brain/corrections?id=... — supprime une correction.
func (srv *Server) deleteEditorialCorrection(w http.ResponseWriter, r *http.Request) {
	if srv.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "base de données indisponible"})
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("id")), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id invalide"})
		return
	}
	if err := srv.Client.DeleteEditorialCorrection(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
