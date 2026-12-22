package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Flayrox/lassez.fr/daemon/internal/api"
)

func TestQuoteSignalSaveAndLiveFeedParentLink(t *testing.T) {
	srv, cleanup := setupTestServer(t)
	defer cleanup()

	if err := srv.Client.CreateSignals([]map[string]any{
		{
			"raw_data": `{"clusterTitle": "Mistral AI : l'État garantit 114,5 millions d'euros de dette privée"}`,
			"status":   "PUBLISHED",
			"tags":     `["Mistral"]`,
		},
	}); err != nil {
		t.Fatalf("create parent: %v", err)
	}
	parents, err := srv.Client.GetSignalsByStatus("PUBLISHED")
	if err != nil || len(parents) == 0 {
		t.Fatalf("parent signal missing")
	}
	parentID := parents[0].ID.Number()

	payload, _ := json.Marshal(map[string]any{
		"parent_id": parentID,
		"angle":     "garantie sans capital, syndrome Doliprane",
		"save":      true,
		"headline":  "Garantie publique sans capital : le risque pour l'État, les gains pour le privé",
		"body":      "L'État couvre les banques en cas de défaut sans entrer au capital ni obtenir de droit de veto face à une revente.",
		"tags":      []string{"Mistral", "Économie"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/signals/quote", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/signals/quote save=true: expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}

	var saveResp struct {
		OK       bool  `json:"ok"`
		ID       int64 `json:"id"`
		ParentID int64 `json:"parent_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saveResp); err != nil {
		t.Fatalf("decode quote resp: %v", err)
	}
	if !saveResp.OK || saveResp.ID <= 0 || saveResp.ParentID != parentID {
		t.Fatalf("unexpected quote resp: %+v", saveResp)
	}

	feedReq := httptest.NewRequest(http.MethodGet, "/api/site/live-feed?type=analyse&limit=10", nil)
	feedRec := httptest.NewRecorder()
	srv.Mux.ServeHTTP(feedRec, feedReq)
	if feedRec.Code != http.StatusOK {
		t.Fatalf("GET /api/site/live-feed?type=analyse: expected 200, got %d (%s)", feedRec.Code, feedRec.Body.String())
	}
	var feedResp struct {
		Items []api.LiveFeedItem `json:"items"`
	}
	if err := json.Unmarshal(feedRec.Body.Bytes(), &feedResp); err != nil {
		t.Fatalf("decode live-feed: %v", err)
	}
	if len(feedResp.Items) != 1 {
		t.Fatalf("expected 1 ANALYSE item, got %d", len(feedResp.Items))
	}
	item := feedResp.Items[0]
	if item.Taxonomy != "ANALYSE" || item.ParentID == "" || item.ParentTitle == "" {
		t.Fatalf("expected parent link populated, got %+v", item)
	}
}
