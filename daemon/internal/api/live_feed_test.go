package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func seedPublishedSignal(t *testing.T, client *store.Client, key, headline, body, taxonomy string, tags []string) {
	t.Helper()
	draft, _ := json.Marshal(map[string]any{
		"headline":  headline,
		"body":      body,
		"taxonomie": taxonomy,
		"geo":       "monde",
		"tags":      tags,
	})
	rawData, _ := json.Marshal(map[string]any{
		"clusterTitle": headline,
		"clusterKey":   key,
	})
	tagsJSON, _ := json.Marshal(tags)
	err := client.InsertRawSignal(&store.Signal{
		RawData:    rawData,
		FinalDraft: draft,
		Tags:       tagsJSON,
		Status:     "PUBLISHED",
		Taxonomy:   taxonomy,
		Geo:        "monde",
	})
	if err != nil {
		t.Fatalf("InsertRawSignal(%s): %v", key, err)
	}
}

func TestLiveFeedPaginationAndSearch(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	seedPublishedSignal(t, srv.Client, "k1", "Cuba dénonce le siège pétrolier", "La Havane subit des coupures d'électricité.", "ALERTE", []string{"cuba", "usa"})
	seedPublishedSignal(t, srv.Client, "k2", "Mélenchon interpelle le gouvernement", "Discours devant l'Assemblée.", "FLASH", []string{"politique"})
	seedPublishedSignal(t, srv.Client, "k3", "Gaza : alerte de l'UNICEF", "Les enfants sont privés d'eau potable.", "ALERTE", []string{"palestine", "gaza"})
	seedPublishedSignal(t, srv.Client, "k4", "Grève nationale dans les transports", "Perturbations attendues sur le réseau.", "FLASH", []string{"social"})
	seedPublishedSignal(t, srv.Client, "k5", "Rapport sur les violences policières", "Plusieurs blessés recensés.", "ANALYSE", []string{"police"})

	handler := srv.Handler()

	type liveResp struct {
		Items   []map[string]any `json:"items"`
		Count   int              `json:"count"`
		Total   int              `json:"total"`
		Offset  int              `json:"offset"`
		Limit   int              `json:"limit"`
		HasMore bool             `json:"hasMore"`
	}

	fetch := func(target string) liveResp {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s => %d: %s", target, rec.Code, rec.Body.String())
		}
		var out liveResp
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode %s: %v", target, err)
		}
		return out
	}

	p1 := fetch("/api/site/live-feed?limit=2&offset=0")
	if p1.Count != 2 || p1.Total != 5 || !p1.HasMore || p1.Offset != 0 {
		t.Fatalf("page 1 mismatch: %+v", p1)
	}

	p3 := fetch("/api/site/live-feed?limit=2&offset=4")
	if p3.Count != 1 || p3.Total != 5 || p3.HasMore || p3.Offset != 4 {
		t.Fatalf("page 3 mismatch: %+v", p3)
	}

	beyond := fetch("/api/site/live-feed?limit=2&offset=99")
	if beyond.Count != 0 || beyond.Total != 5 || beyond.HasMore || beyond.Items == nil {
		t.Fatalf("beyond offset mismatch: %+v", beyond)
	}

	qAccent := fetch("/api/site/live-feed?q=melenchon")
	if qAccent.Total != 1 || qAccent.Count != 1 {
		t.Fatalf("accent-insensitive search mismatch: %+v", qAccent)
	}

	qMulti := fetch("/api/site/live-feed?q=gaza+unicef")
	if qMulti.Total != 1 || qMulti.Count != 1 {
		t.Fatalf("multi-token search mismatch: %+v", qMulti)
	}

	qBody := fetch("/api/site/live-feed?q=havane")
	if qBody.Total != 1 || qBody.Count != 1 {
		t.Fatalf("body search mismatch: %+v", qBody)
	}

	qAny := fetch("/api/site/live-feed?any=cuba,gaza")
	if qAny.Total != 2 || qAny.Count != 2 {
		t.Fatalf("OR dossier filter mismatch: %+v", qAny)
	}

	// Single item endpoint through full handler (tests auth allowlist too):
	// public signal returns 200, non-public/unknown/invalid return 404.
	if err := srv.Client.InsertRawSignal(&store.Signal{
		RawData:    []byte(`{"clusterTitle":"Brouillon privé"}`),
		FinalDraft: []byte(`{"headline":"Brouillon privé","body":"Ne doit jamais fuiter."}`),
		Status:     "DRAFTED",
		Taxonomy:   "FLASH",
	}); err != nil {
		t.Fatalf("InsertRawSignal(DRAFTED): %v", err)
	}
	draftedList, err := srv.Client.GetSignalsByStatus("DRAFTED")
	if err != nil || len(draftedList) != 1 {
		t.Fatalf("expected 1 drafted signal, got %d (%v)", len(draftedList), err)
	}
	pubList, err := srv.Client.GetSignalsByStatus("PUBLISHED")
	if err != nil || len(pubList) == 0 {
		t.Fatalf("expected at least 1 published signal, got %d (%v)", len(pubList), err)
	}

	pubID := string(pubList[0].ID)
	reqOK := httptest.NewRequest(http.MethodGet, "/api/site/live-feed/"+pubID, nil)
	recOK := httptest.NewRecorder()
	handler.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("GET /api/site/live-feed/%s: expected 200, got %d (%s)", pubID, recOK.Code, recOK.Body.String())
	}
	var itemResp struct {
		Item map[string]any `json:"item"`
	}
	if err := json.Unmarshal(recOK.Body.Bytes(), &itemResp); err != nil {
		t.Fatalf("decode itemResp: %v", err)
	}
	if itemResp.Item["id"] != pubID || itemResp.Item["headline"] == "" {
		t.Fatalf("unexpected itemResp: %+v", itemResp)
	}

	for _, bad := range []string{string(draftedList[0].ID), "999999", "abc"} {
		req := httptest.NewRequest(http.MethodGet, "/api/site/live-feed/"+bad, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /api/site/live-feed/%s: expected 404, got %d (%s)", bad, rec.Code, rec.Body.String())
		}
	}
}
