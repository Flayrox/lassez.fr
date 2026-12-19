package nodes

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestProcessIncomingArticleDedupAndAutoPublishGuardrail(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatalf("NewLocal failed: %v", err)
	}
	defer client.Close()

	pubTrigger := make(chan struct{}, 2)
	evalCalls := 0
	mockEval := func(ctx context.Context, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
		evalCalls++
		return &TriageDecision{
			FitsEditorial: true,
			FitsProb:      0.95,
			Score:         92,
			Action:        "PUBLISH_NOW",
			Geo:           "france",
			Taxonomy:      "FLASH",
			ModelUsed:     "mock-decision-2",
		}, nil
	}

	// 1. Première dépêche (1 seule source) -> score 92 MAIS source_count == 1 => PENDING (pas d'auto-publish).
	res1, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Hausses des péages ferroviaires confirmées pour les trains de nuit",
		Content:    "Le gestionnaire du réseau annonce une hausse tarifaire de 6 % dès janvier.",
		SourceName: "Source A",
		TrustScore: 8,
		PubDate:    time.Now().UTC(),
	}, TriageOptions{
		SkipEmbedding:  true,
		PublishTrigger: pubTrigger,
		EvaluateFn:     mockEval,
	})
	if err != nil {
		t.Fatalf("res1 error: %v", err)
	}
	if res1.AutoPublish || res1.Reason != "PENDING" || res1.SourceCount != 1 {
		t.Fatalf("expected PENDING with 1 source, got %+v", res1)
	}

	// 2. Deuxième dépêche quasi-identique -> fusion silencieuse (0 appel IA en plus) !
	res2, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Hausses des péages ferroviaires confirmées pour les trains de nuit",
		Content:    "Le gestionnaire du réseau annonce une hausse tarifaire de 6 % dès janvier.",
		SourceName: "Source B",
		TrustScore: 8,
		PubDate:    time.Now().UTC(),
	}, TriageOptions{
		SkipEmbedding:  true,
		PublishTrigger: pubTrigger,
		EvaluateFn:     mockEval,
	})
	if err != nil {
		t.Fatalf("res2 error: %v", err)
	}
	if res2.Action != "MERGE_SILENT" || res2.ThreadID != res1.ThreadID || res2.SourceCount != 2 {
		t.Fatalf("expected MERGE_SILENT on same thread with 2 sources, got %+v", res2)
	}
	if evalCalls != 1 {
		t.Fatalf("expected 0 extra AI call on exact duplicate, evalCalls=%d", evalCalls)
	}

	// 3. Troisième dépêche (mise à jour explicite, maintenant corroborée par 3 sources, score 92) -> AUTO-PUBLISH + réveil immédiat !
	res3, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Hausses des péages ferroviaires confirmées pour les trains de nuit",
		Content:    "Nouveau document publié par le ministère confirmant la hausse tarifaire de 6 %.",
		SourceName: "Source C",
		TrustScore: 9,
		IsUpdate:   true,
		PubDate:    time.Now().UTC(),
	}, TriageOptions{
		SkipEmbedding:  true,
		PublishTrigger: pubTrigger,
		EvaluateFn:     mockEval,
	})
	if err != nil {
		t.Fatalf("res3 error: %v", err)
	}
	if !res3.AutoPublish || res3.SourceCount < 2 || res3.Reason != "QUEUED" {
		t.Fatalf("expected AUTO-PUBLISH QUEUED, got %+v", res3)
	}
	select {
	case <-pubTrigger:
	default:
		t.Fatalf("expected immediate PublishTrigger signal")
	}

	// 4. Mute du dossier 24h -> dépêche suivante ignorée.
	if err := client.MuteStoryThread(res1.ThreadID, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatalf("MuteStoryThread failed: %v", err)
	}
	res4, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Hausses des péages ferroviaires confirmées pour les trains de nuit",
		Content:    "Encore une reprise sur le même sujet.",
		SourceName: "Source D",
		IsUpdate:   true,
	}, TriageOptions{
		SkipEmbedding: true,
		EvaluateFn:    mockEval,
	})
	if err != nil {
		t.Fatalf("res4 error: %v", err)
	}
	if res4.Action != "DROP" {
		t.Fatalf("expected DROP on muted thread, got %+v", res4)
	}
}
