package nodes

import (
	"testing"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

func TestDeduplicatorWithUpdates(t *testing.T) {
	client, err := store.NewLocal(":memory:", func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatalf("sqlite memory err: %v", err)
	}
	defer client.Close()

	resolver := config.NewResolverFromProvider(func() (map[string]any, error) {
		return map[string]any{
			"dedup": map[string]any{
				"similarityThreshold": 0.45,
				"dedupLookbackHours":  48,
			},
		}, nil
	})

	// 1. Ingestion d'un premier article
	articlesBatch1 := []IngestedArticle{
		{
			Title:       "Frappes massives sur Beyrouth : au moins 10 morts",
			URL:         "https://example.com/art1",
			Content:     "Bilan provisoire de 10 morts selon le ministère.",
			PubDate:     time.Now().Add(-2 * time.Hour),
			SourceName:  "AFP",
			TrustScore:  9,
			ContentHash: "hash1",
		},
	}
	if err := RunDeduplicator(client, resolver, articlesBatch1); err != nil {
		t.Fatalf("batch 1 failed: %v", err)
	}

	signals, err := client.ListSignals("", "", "", 10)
	if err != nil || len(signals) != 1 {
		t.Fatalf("expected 1 signal, got %d (err: %v)", len(signals), err)
	}
	firstSignalID := signals[0].ID
	if signals[0].IsUpdate {
		t.Fatalf("first signal should not be marked as update")
	}

	// 2. Ingestion d'une MISE À JOUR (même sujet, nouveaux faits / titre enrichi)
	articlesBatch2 := []IngestedArticle{
		{
			Title:       "Frappes massives sur Beyrouth : le bilan s'alourdit à 35 morts et des dizaines de blessés",
			URL:         "https://example.com/art1",
			Content:     "Le bilan s'alourdit considérablement avec 35 morts désormais confirmés.",
			PubDate:     time.Now(),
			SourceName:  "AFP",
			TrustScore:  9,
			IsUpdate:    true,
			ContentHash: "hash2",
		},
	}
	if err := RunDeduplicator(client, resolver, articlesBatch2); err != nil {
		t.Fatalf("batch 2 failed: %v", err)
	}

	allSignals, err := client.ListSignals("", "", "", 10)
	if err != nil {
		t.Fatalf("listSignals failed: %v", err)
	}
	if len(allSignals) != 2 {
		t.Fatalf("expected 2 signals after update, got %d", len(allSignals))
	}

	// Le plus récent (en tête de liste ID DESC) doit être une mise à jour
	latest := allSignals[0]
	if !latest.IsUpdate {
		t.Errorf("latest signal should be marked as update")
	}
	if latest.ParentSignalID == nil || *latest.ParentSignalID != firstSignalID {
		t.Errorf("latest signal parent should be %d, got %v", firstSignalID, latest.ParentSignalID)
	}
}
