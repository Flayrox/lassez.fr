package nodes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCallGeminiDecision2Mock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/decisions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-goog-api-key") != "test-key" {
			t.Fatalf("missing x-goog-api-key header")
		}
		var req DecisionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode req: %v", err)
		}
		if req.Model != "gemini-decision-2" {
			t.Fatalf("expected gemini-decision-2, got %q", req.Model)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(DecisionResponse{
			Answers: map[string]DecisionAnswer{
				"fits_editorial":    {Type: "noul", Noul: 0.94, Confidence: 0.94},
				"is_duplicate":      {Type: "noul", Noul: 0.12, Confidence: 0.88},
				"has_contradiction": {Type: "noul", Noul: 0.78, Confidence: 0.78},
				"breaks_cooldown":   {Type: "noul", Noul: 0.82, Confidence: 0.82},
				"impact_score":      {Type: "score", Score: 3.72, Confidence: 0.89},
				"action":            {Type: "choice", Choice: "PUBLISH_NOW", Confidence: 0.91},
				"geo":               {Type: "choice", Choice: "france", Confidence: 0.99},
				"taxonomy":          {Type: "choice", Choice: "FLASH", Confidence: 0.93},
			},
		})
	}))
	defer srv.Close()

	prev := DecisionsEndpointBase
	DecisionsEndpointBase = srv.URL
	defer func() { DecisionsEndpointBase = prev }()

	dec, err := EvaluateArticleWithDecision2(
		context.Background(),
		"test-key",
		"gemini-decision-2",
		"Nouvelle hausse des péages ferroviaires annoncée ce matin",
		map[string]string{"FLASH": "Actu chaude"},
		true,
		true,
	)
	if err != nil {
		t.Fatalf("EvaluateArticleWithDecision2 failed: %v", err)
	}
	if !dec.FitsEditorial || dec.Action != "PUBLISH_NOW" || !dec.HasContradiction || !dec.BreaksCooldown {
		t.Fatalf("unexpected decision: %+v", dec)
	}
	if dec.Score < 92 || dec.Score > 94 {
		t.Fatalf("expected calibrated score ~93, got %f", dec.Score)
	}
	if ShouldAutoPublish(dec.Action, dec.Score, 1) {
		t.Fatalf("must NOT auto-publish with only 1 source")
	}
	if !ShouldAutoPublish(dec.Action, dec.Score, 2) {
		t.Fatalf("MUST auto-publish with score >= 88 and >= 2 sources")
	}
}

func TestBuildTriageQuestionsNoulHasNoCriteria(t *testing.T) {
	questions := BuildTriageQuestions(map[string]string{"FLASH": "Actu chaude"}, true, true)
	for key, q := range questions {
		if q.Type == "noul" && q.Criteria != nil {
			t.Fatalf("noul question %q must NOT include criteria (v1beta/decisions contract), got %#v", key, q.Criteria)
		}
	}
}

func TestEvaluateArticleWithPoolRotatesOn429(t *testing.T) {
	var seenKeys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("x-goog-api-key")
		seenKeys = append(seenKeys, key)
		w.Header().Set("Content-Type", "application/json")
		if key == "dec-1" {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":429,"message":"rate limit per minute"}}`))
			return
		}
		_ = json.NewEncoder(w).Encode(DecisionResponse{
			Answers: map[string]DecisionAnswer{
				"fits_editorial":    {Type: "noul", Noul: 0.91},
				"is_duplicate":      {Type: "noul", Noul: 0.05},
				"has_contradiction": {Type: "noul", Noul: 0.10},
				"impact_score":      {Type: "score", Score: 3.2, Confidence: 0.9},
				"action":            {Type: "choice", Choice: "QUEUE_SCHEDULE"},
				"geo":               {Type: "choice", Choice: "france"},
				"taxonomy":          {Type: "choice", Choice: "FLASH"},
			},
		})
	}))
	defer srv.Close()

	prev := DecisionsEndpointBase
	DecisionsEndpointBase = srv.URL
	defer func() { DecisionsEndpointBase = prev }()

	dec, err := EvaluateArticleWithPool(
		context.Background(),
		[]NamedAPIKey{{Index: 71, Key: "dec-1"}, {Index: 72, Key: "dec-2"}},
		"gemini-decision-2",
		"Grève générale dans les transports",
		map[string]string{"FLASH": "Actu chaude"},
		false,
		false,
	)
	if err != nil {
		t.Fatalf("EvaluateArticleWithPool failed: %v", err)
	}
	if len(seenKeys) != 2 || seenKeys[0] != "dec-1" || seenKeys[1] != "dec-2" {
		t.Fatalf("expected key rotation dec-1 -> dec-2, got %v", seenKeys)
	}
	if !dec.FitsEditorial || dec.Action != "QUEUE_SCHEDULE" || dec.Score < 79 || dec.Score > 81 {
		t.Fatalf("unexpected decision: %+v", dec)
	}
}
