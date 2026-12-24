package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestEditorialCorrectionsFlow(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	if err := srv.Client.CreateSignals([]map[string]any{
		{
			"raw_data": `{"clusterTitle": "Mélenchon met la pression sur Nuñez"}`,
			"status":   "PUBLISHED",
			"tags":     `["LFI"]`,
		},
	}); err != nil {
		t.Fatalf("create signal: %v", err)
	}
	sigs, err := srv.Client.GetSignalsByStatus("PUBLISHED")
	if err != nil || len(sigs) == 0 {
		t.Fatalf("signal not found")
	}
	sigID := sigs[0].ID.Number()

	payload, _ := json.Marshal(map[string]any{
		"signal_id":      sigID,
		"after_headline": "Projet d'attentat contre LFI : un mois de silence de l'État",
		"after_body":     "Les responsables de LFI ont découvert la menace dans la presse.",
		"reason":         "Ne jamais reprendre un titre qui diabolise LFI",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/signals/correct", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/signals/correct: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var saveResp struct {
		OK bool  `json:"ok"`
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saveResp); err != nil {
		t.Fatalf("decode save resp: %v", err)
	}
	if !saveResp.OK || saveResp.ID <= 0 {
		t.Fatalf("unexpected save resp: %+v", saveResp)
	}

	// Verify signal final_draft updated
	updated, err := srv.Client.GetSignal(sigs[0].ID)
	if err != nil {
		t.Fatalf("get updated signal: %v", err)
	}
	var draft struct {
		Headline string `json:"headline"`
		Body     string `json:"body"`
	}
	if err := json.Unmarshal(updated.FinalDraft, &draft); err != nil {
		t.Fatalf("decode updated draft: %v", err)
	}
	if draft.Headline != "Projet d'attentat contre LFI : un mois de silence de l'État" {
		t.Fatalf("unexpected updated headline: %q", draft.Headline)
	}

	// List corrections
	getReq := httptest.NewRequest(http.MethodGet, "/api/brain/corrections?limit=10", nil)
	getRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /api/brain/corrections: expected 200, got %d", getRec.Code)
	}
	var listResp struct {
		Items []store.EditorialCorrection `json:"items"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list resp: %v", err)
	}
	if len(listResp.Items) != 1 || listResp.Items[0].Reason != "Ne jamais reprendre un titre qui diabolise LFI" {
		t.Fatalf("unexpected list resp: %+v", listResp.Items)
	}

	// Delete correction
	delReq := httptest.NewRequest(http.MethodDelete, "/api/brain/corrections?id="+strconv.FormatInt(saveResp.ID, 10), nil)
	delRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/brain/corrections: expected 200, got %d", delRec.Code)
	}

	// POST /api/brain/corrections — création manuelle depuis La Planque.
	createBody, _ := json.Marshal(map[string]any{
		"before_headline": "Chiffres officiels truqués",
		"reason":          "Confronter les chiffres du ministère de l'Intérieur au dispositif policier.",
	})
	createReq := httptest.NewRequest(http.MethodPost, "/api/brain/corrections", bytes.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusOK {
		t.Fatalf("POST /api/brain/corrections: expected 200, got %d (%s)", createRec.Code, createRec.Body.String())
	}
	var createResp struct {
		OK bool  `json:"ok"`
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &createResp); err != nil || !createResp.OK || createResp.ID <= 0 {
		t.Fatalf("unexpected create resp: %+v (err=%v)", createResp, err)
	}

	// PATCH /api/brain/corrections — modification de la raison et du libellé.
	patchBody, _ := json.Marshal(map[string]any{
		"id":              createResp.ID,
		"before_headline": "Chiffres officiels truqués (manifs)",
		"reason":          "Règle modifiée depuis le Studio.",
	})
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/brain/corrections", bytes.NewReader(patchBody))
	patchReq.Header.Set("Content-Type", "application/json")
	patchRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("PATCH /api/brain/corrections: expected 200, got %d (%s)", patchRec.Code, patchRec.Body.String())
	}
	patched, _ := srv.Client.GetEditorialCorrection(createResp.ID)
	if patched == nil || patched.Reason != "Règle modifiée depuis le Studio." || patched.BeforeHeadline != "Chiffres officiels truqués (manifs)" || patched.AfterHeadline != "Chiffres officiels truqués (manifs)" {
		t.Fatalf("unexpected patched correction: %+v", patched)
	}

	// PATCH inconnue -> 404.
	missBody, _ := json.Marshal(map[string]any{"id": 999999, "reason": "x"})
	missReq := httptest.NewRequest(http.MethodPatch, "/api/brain/corrections", bytes.NewReader(missBody))
	missReq.Header.Set("Content-Type", "application/json")
	missRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(missRec, missReq)
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("PATCH missing correction: expected 404, got %d", missRec.Code)
	}
}
