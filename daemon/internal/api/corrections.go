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

	ec := store.EditorialCorrection{
		SignalID:       req.SignalID,
		BeforeHeadline: beforeHeadline,
		AfterHeadline:  afterHeadline,
		BeforeBody:     beforeBody,
		AfterBody:      afterBody,
		Reason:         strings.TrimSpace(req.Reason),
	}
	ec.Embedding = srv.embedCorrection(r.Context(), ec)

	id, insErr := srv.Client.InsertEditorialCorrection(ec)
	if insErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": insErr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true,
		"id": id,
	})
}

// embedCorrection calcule le vecteur d'une correction via le texte canonique
// partagé (nodes.CorrectionEmbeddingText). Retourne nil si aucune clé/échec.
func (srv *Server) embedCorrection(ctx context.Context, ec store.EditorialCorrection) []byte {
	text := nodes.CorrectionEmbeddingText(ec)
	if text == "" || srv.Resolver == nil {
		return nil
	}
	keyPool := nodes.GeminiAPIKeyPool(srv.Resolver, "editor")
	if len(keyPool) == 0 {
		return nil
	}
	embCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	vec, embErr := nodes.ComputeEmbeddingPool(embCtx, keyPool, text)
	if embErr != nil || len(vec) == 0 {
		return nil
	}
	return nodes.EncodeFloat32(vec)
}

type editorialCorrectionCreateRequest struct {
	SignalID       int64  `json:"signal_id"`
	BeforeHeadline string `json:"before_headline"`
	AfterHeadline  string `json:"after_headline"`
	BeforeBody     string `json:"before_body"`
	AfterBody      string `json:"after_body"`
	Reason         string `json:"reason"`
}

// POST /api/brain/corrections — crée une règle éditoriale à la main depuis La Planque.
func (srv *Server) createEditorialCorrection(w http.ResponseWriter, r *http.Request) {
	if srv.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "base de données indisponible"})
		return
	}
	var req editorialCorrectionCreateRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
		return
	}
	ec := store.EditorialCorrection{
		SignalID:       req.SignalID,
		BeforeHeadline: strings.TrimSpace(req.BeforeHeadline),
		AfterHeadline:  strings.TrimSpace(req.AfterHeadline),
		BeforeBody:     strings.TrimSpace(req.BeforeBody),
		AfterBody:      strings.TrimSpace(req.AfterBody),
		Reason:         strings.TrimSpace(req.Reason),
	}
	if ec.Reason == "" && ec.AfterHeadline == "" && ec.AfterBody == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "reason ou after_headline/after_body requis"})
		return
	}
	// Pour une règle sans nouveau titre, le libellé sert aussi de titre « après ».
	if ec.AfterHeadline == "" && ec.BeforeHeadline != "" {
		ec.AfterHeadline = ec.BeforeHeadline
	}
	ec.Embedding = srv.embedCorrection(r.Context(), ec)
	id, err := srv.Client.InsertEditorialCorrection(ec)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

type editorialCorrectionPatchRequest struct {
	ID             int64   `json:"id"`
	BeforeHeadline *string `json:"before_headline"`
	AfterHeadline  *string `json:"after_headline"`
	BeforeBody     *string `json:"before_body"`
	AfterBody      *string `json:"after_body"`
	Reason         *string `json:"reason"`
}

// PATCH /api/brain/corrections — modifie une correction (libellé, raison…) et
// recalcule son vecteur pour que l'apprentissage reste à jour.
func (srv *Server) updateEditorialCorrection(w http.ResponseWriter, r *http.Request) {
	if srv.Client == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "base de données indisponible"})
		return
	}
	var req editorialCorrectionPatchRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON invalide"})
		return
	}
	if req.ID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id requis"})
		return
	}
	ec, err := srv.Client.GetEditorialCorrection(req.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if ec == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "correction introuvable"})
		return
	}
	oldBefore, oldAfter := ec.BeforeHeadline, ec.AfterHeadline
	if req.BeforeHeadline != nil {
		ec.BeforeHeadline = strings.TrimSpace(*req.BeforeHeadline)
	}
	if req.AfterHeadline != nil {
		ec.AfterHeadline = strings.TrimSpace(*req.AfterHeadline)
	}
	if req.BeforeBody != nil {
		ec.BeforeBody = strings.TrimSpace(*req.BeforeBody)
	}
	if req.AfterBody != nil {
		ec.AfterBody = strings.TrimSpace(*req.AfterBody)
	}
	if req.Reason != nil {
		ec.Reason = strings.TrimSpace(*req.Reason)
	}
	// Libellé modifié seul sur une règle sans nouveau titre : garder après = avant.
	if req.BeforeHeadline != nil && req.AfterHeadline == nil && oldAfter == oldBefore {
		ec.AfterHeadline = ec.BeforeHeadline
	}
	if ec.AfterHeadline == "" && ec.BeforeHeadline != "" {
		ec.AfterHeadline = ec.BeforeHeadline
	}
	if ec.Reason == "" && ec.AfterHeadline == "" && ec.AfterBody == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "reason ou after_headline/after_body requis"})
		return
	}
	if emb := srv.embedCorrection(r.Context(), *ec); len(emb) > 0 {
		ec.Embedding = emb
	}
	if err := srv.Client.UpdateEditorialCorrection(req.ID, *ec); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "item": ec})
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
