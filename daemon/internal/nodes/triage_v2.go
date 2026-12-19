package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const (
	exactDuplicateThreshold = 0.90
	threadAttachThreshold   = 0.78
	autoPublishMinScore     = 88.0
	autoPublishMinSources   = 2
	defaultCooldownDuration = 4 * time.Hour
)

// TriageEvent est émis vers le flux SSE de La Planque (events_sse.go).
type TriageEvent struct {
	Type        string  `json:"type"`
	Title       string  `json:"title"`
	ThreadID    int64   `json:"thread_id,omitempty"`
	SignalID    int64   `json:"signal_id,omitempty"`
	Action      string  `json:"action,omitempty"`
	Score       float64 `json:"score,omitempty"`
	SourceCount int     `json:"source_count,omitempty"`
	AutoPublish bool    `json:"auto_publish,omitempty"`
	Reason      string  `json:"reason,omitempty"`
	Timestamp   string  `json:"timestamp"`
}

// TriageResult résume le passage d'une dépêche dans l'entonnoir en 3 étages.
type TriageResult struct {
	Action           string  `json:"action"`
	ThreadID         int64   `json:"thread_id"`
	SignalID         int64   `json:"signal_id,omitempty"`
	SourceCount      int     `json:"source_count"`
	Score            float64 `json:"score"`
	AutoPublish      bool    `json:"auto_publish"`
	HasContradiction bool    `json:"has_contradiction"`
	ModelUsed        string  `json:"model_used,omitempty"`
	Reason           string  `json:"reason"`
}

// TriageOptions permet d'injecter des doubles en test ou de brancher le daemon réel.
type TriageOptions struct {
	APIKey          string
	DecisionModel   string
	PublishTrigger  chan struct{}
	Emit            func(TriageEvent)
	Cooldown        time.Duration
	SkipEmbedding   bool
	InitialStatus   string
	EvaluateFn      func(ctx context.Context, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error)
}

func emitEvent(fn func(TriageEvent), ev TriageEvent) {
	if fn == nil {
		return
	}
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	fn(ev)
}

// ShouldAutoPublish applique le garde-fou validé :
// auto-publication immédiate UNIQUEMENT si score >= 88 ET >= 2 sources concordantes.
func ShouldAutoPublish(action string, score float64, sourceCount int) bool {
	if action != "PUBLISH_NOW" && action != "UPDATE_NOW" {
		return false
	}
	return score >= autoPublishMinScore && sourceCount >= autoPublishMinSources
}

// ProcessIncomingArticle exécute l'entonnoir temps réel en 3 étages pour une dépêche.
func ProcessIncomingArticle(
	ctx context.Context,
	client *store.Client,
	resolver *config.Resolver,
	article IngestedArticle,
	opts TriageOptions,
) (*TriageResult, error) {
	cooldown := opts.Cooldown
	if cooldown <= 0 {
		cooldown = defaultCooldownDuration
	}
	apiKey := opts.APIKey
	if apiKey == "" && resolver != nil {
		apiKey = GeminiAPIKey(resolver, "research")
	}

	queryText := strings.TrimSpace(article.Title + "\n" + truncateRunes(article.Content, 800))

	// ── ÉTAGE 0 : Embeddings vectoriels / tokens (0 € si cache ou fallback) ──
	var queryVec []float32
	if !opts.SkipEmbedding && apiKey != "" {
		if v, err := ComputeEmbedding(ctx, apiKey, queryText); err == nil && len(v) > 0 {
			queryVec = v
		}
	}
	queryBlob := EncodeFloat32(queryVec)

	// Recherche du dossier (story_thread) actif le plus proche sur 14 jours.
	threads, _ := client.GetActiveStoryThreads(time.Now().AddDate(0, 0, -14), 500)
	var matchedThread *store.StoryThread
	bestSim := 0.0
	for i := range threads {
		t := &threads[i]
		var sim float64
		if len(queryVec) > 0 && len(t.Embedding) > 0 {
			sim = CosineSimilarity(queryVec, DecodeFloat32(t.Embedding))
		} else {
			titleSim := TokenSimilarity(article.Title, t.CanonicalTitle)
			fullSim := TokenSimilarity(article.Title+" "+article.Content, t.CanonicalTitle+" "+t.Summary)
			if titleSim > fullSim {
				sim = titleSim
			} else {
				sim = fullSim
			}
		}
		if sim > bestSim {
			bestSim = sim
			matchedThread = t
		}
	}

	// Thread muté : on ignore proprement tant que le mute court.
	if matchedThread != nil && matchedThread.Status == "MUTED" && bestSim >= threadAttachThreshold {
		if isFutureISO(matchedThread.CooldownUntil) {
			emitEvent(opts.Emit, TriageEvent{
				Type:        "thread_muted",
				Title:       article.Title,
				ThreadID:    matchedThread.ID,
				SourceCount: matchedThread.SourceCount,
				Action:      "DROP",
				Reason:      "dossier muté dans La Planque",
			})
			return &TriageResult{
				Action:      "DROP",
				ThreadID:    matchedThread.ID,
				SourceCount: matchedThread.SourceCount,
				Reason:      "dossier muté",
			}, nil
		}
	}

	// Doublon quasi-exact (>= 0.90) sans flag update explicite -> fusion silencieuse (0 appel IA).
	if matchedThread != nil && bestSim >= exactDuplicateThreshold && !article.IsUpdate {
		newCount, _ := client.IncrementThreadSource(matchedThread.ID, article.SourceName+": "+article.Title)
		emitEvent(opts.Emit, TriageEvent{
			Type:        "duplicate_merged",
			Title:       article.Title,
			ThreadID:    matchedThread.ID,
			SourceCount: newCount,
			Action:      "MERGE_SILENT",
			Reason:      fmt.Sprintf("doublon sémantique (sim=%.2f)", bestSim),
		})
		return &TriageResult{
			Action:      "MERGE_SILENT",
			ThreadID:    matchedThread.ID,
			SourceCount: newCount,
			Reason:      fmt.Sprintf("doublon exact fusionné (sim=%.2f)", bestSim),
		}, nil
	}

	hasThread := matchedThread != nil && bestSim >= threadAttachThreshold
	if !hasThread {
		matchedThread = nil
	}
	inCooldown := hasThread && isFutureISO(matchedThread.CooldownUntil)

	// Récupération des Top-5 souvenirs sémantiques sur 90 jours.
	memEntries, _ := client.GetMemoryWithEmbeddings(90, 2000)
	topMem := RankTopMemory(queryVec, queryText, memEntries, 5)

	decisionModel := strings.TrimSpace(opts.DecisionModel)
	if decisionModel == "" && resolver != nil {
		if v := resolver.GetEffectiveParam("research", "aiModelFlash", defaultDecisionModel); v != nil {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				decisionModel = strings.TrimSpace(s)
			}
		}
	}
	if decisionModel == "" {
		decisionModel = defaultDecisionModel
	}
	scoreThreshold := 50.0
	if resolver != nil {
		if v := resolver.GetEffectiveParam("research", "scoreThreshold", float64(50)); v != nil {
			scoreThreshold = toFloat64(v, 50)
		}
	}
	var editorialFilter, rejectCriteria string
	if resolver != nil {
		if settings, err := resolver.Settings(); err == nil && settings != nil {
			if s, ok := settings["researcherSystemPrompt"].(string); ok {
				editorialFilter = strings.TrimSpace(s)
			}
			if s, ok := settings["researcherRejectCriteria"].(string); ok {
				rejectCriteria = strings.TrimSpace(s)
			}
		}
	}

	// Construction du contexte enrichi pour Gemini Decision 2.
	var ctxBuf strings.Builder
	if editorialFilter != "" {
		fmt.Fprintf(&ctxBuf, "LIGNE ÉDITORIALE :\n%s\n\n", truncateRunes(editorialFilter, 1800))
	}
	if rejectCriteria != "" {
		fmt.Fprintf(&ctxBuf, "CRITÈRES DE REJET :\n%s\n\n", truncateRunes(rejectCriteria, 1000))
	}
	fmt.Fprintf(&ctxBuf, "DÉPÊCHE ENTRANTE\nTitre : %s\nSource : %s (trust %d/10, biais: %s)\nContenu : %s\n",
		article.Title, article.SourceName, article.TrustScore, article.SourceBias, truncateRunes(article.Content, 1600))
	if hasThread {
		fmt.Fprintf(&ctxBuf, "\nDOSSIER EXISTANT (#%d, %d sources déjà vues, cooldown actif=%v)\nTitre : %s\nRésumé : %s\n",
			matchedThread.ID, matchedThread.SourceCount, inCooldown, matchedThread.CanonicalTitle, truncateRunes(matchedThread.Summary, 600))
	}
	if len(topMem) > 0 {
		ctxBuf.WriteString("\nMÉMOIRE ÉDITORIALE (90 derniers jours, plus proches sémantiquement) :\n")
		for _, m := range topMem {
			fmt.Fprintf(&ctxBuf, "- [sim=%.2f | %s] %s : %s\n",
				m.Similarity, m.Entry.PublishedAt, m.Entry.Headline, truncateRunes(m.Entry.Body, 220))
		}
	}

	// Taxonomies actives.
	taxMap := map[string]string{}
	if templates, err := client.GetTaxonomyTemplates(true); err == nil {
		for _, tpl := range templates {
			taxMap[tpl.Name] = tpl.Description
		}
	}

	// ── ÉTAGE 1 : Gemini Decision 2 (0 output tokens) ──
	var decision *TriageDecision
	var err error
	if opts.EvaluateFn != nil {
		decision, err = opts.EvaluateFn(ctx, ctxBuf.String(), taxMap, hasThread, inCooldown)
	} else if apiKey != "" {
		decision, err = EvaluateArticleWithDecision2(ctx, apiKey, decisionModel, ctxBuf.String(), taxMap, hasThread, inCooldown)
	} else {
		// Mode dégradé local sans clé API : rattachement + mise en attente manuelle.
		decision = &TriageDecision{
			FitsEditorial: true,
			FitsProb:      0.6,
			Score:         55,
			Action:        "QUEUE_SCHEDULE",
			Geo:           "france",
			Taxonomy:      "FLASH",
			ModelUsed:     "local-fallback",
		}
	}
	if err != nil {
		return nil, fmt.Errorf("étage 1 triage: %w", err)
	}

	// Assure l'existence du thread et incrémente source_count si rattaché.
	var threadID int64
	sourceCount := 1
	if hasThread {
		threadID = matchedThread.ID
		sourceCount, _ = client.IncrementThreadSource(threadID, article.SourceName+": "+article.Title)
	} else {
		threadID, err = client.CreateStoryThread(article.Title, truncateRunes(article.Content, 300), nil, queryBlob)
		if err != nil {
			return nil, fmt.Errorf("création thread: %w", err)
		}
		sourceCount = 1
	}

	// Rejet (hors ligne, action DROP ou score sous le seuil configuré sauf rebondissement cassant le cooldown).
	urgentBreak := inCooldown && decision.BreaksCooldown && (decision.Action == "PUBLISH_NOW" || decision.Action == "UPDATE_NOW")
	belowThreshold := scoreThreshold > 0 && decision.Score < scoreThreshold && !urgentBreak
	if !decision.FitsEditorial || decision.Action == "DROP" || belowThreshold {
		reason := "hors ligne éditoriale"
		if belowThreshold && decision.FitsEditorial && decision.Action != "DROP" {
			reason = fmt.Sprintf("score %.0f < seuil %.0f", decision.Score, scoreThreshold)
		}
		emitEvent(opts.Emit, TriageEvent{
			Type:        "signal_dropped",
			Title:       article.Title,
			ThreadID:    threadID,
			SourceCount: sourceCount,
			Action:      "DROP",
			Score:       decision.Score,
			Reason:      reason,
		})
		return &TriageResult{
			Action:      "DROP",
			ThreadID:    threadID,
			SourceCount: sourceCount,
			Score:       decision.Score,
			ModelUsed:   decision.ModelUsed,
			Reason:      reason,
		}, nil
	}

	if decision.Action == "MERGE_SILENT" || (inCooldown && !decision.BreaksCooldown) {
		emitEvent(opts.Emit, TriageEvent{
			Type:        "duplicate_merged",
			Title:       article.Title,
			ThreadID:    threadID,
			SourceCount: sourceCount,
			Action:      "MERGE_SILENT",
			Score:       decision.Score,
			Reason:      "fusionné dans dossier (cooldown ou doublon)",
		})
		return &TriageResult{
			Action:      "MERGE_SILENT",
			ThreadID:    threadID,
			SourceCount: sourceCount,
			Score:       decision.Score,
			ModelUsed:   decision.ModelUsed,
			Reason:      "fusionné silencieusement",
		}, nil
	}

	// ── ÉTAGE 2 : Création signal + Garde-fou auto-publication ──
	autoPublish := ShouldAutoPublish(decision.Action, decision.Score, sourceCount)
	status := "PENDING"
	if strings.TrimSpace(opts.InitialStatus) != "" {
		// Cycle complet : passe par la rédaction (RESEARCHED → DRAFTED → PENDING)
		// avant publication.
		status = strings.TrimSpace(opts.InitialStatus)
		autoPublish = false
	} else if autoPublish {
		status = "QUEUED"
	}

	cluster := mergedTopic{
		ClusterTitle:   article.Title,
		Articles:       []IngestedArticle{article},
		AggregatedBias: []string{article.SourceBias},
		Date:           article.PubDate,
	}
	if cluster.Date.IsZero() {
		cluster.Date = time.Now().UTC()
	}
	rawJSON, _ := json.Marshal(cluster)

	sigID, err := client.CreateTriageSignal(
		string(rawJSON),
		status,
		decision.Taxonomy,
		decision.Geo,
		decision.Action,
		decision.Score,
		threadID,
		sourceCount,
		hasThread || article.IsUpdate,
	)
	if err != nil {
		return nil, fmt.Errorf("création signal trié: %w", err)
	}

	// Enregistre en mémoire vectorielle pour la dédup future et les contradictions.
	_ = client.AddMemoryWithEmbedding(store.MemoryEntry{
		SignalID:    sigID,
		Headline:    article.Title,
		Body:        truncateRunes(article.Content, 500),
		Tags:        "[]",
		Geo:         decision.Geo,
		Taxonomy:    decision.Taxonomy,
		PublishedAt: time.Now().UTC().Format(time.RFC3339),
	}, queryBlob, &threadID)

	if autoPublish {
		_ = client.MarkThreadPublished(threadID, time.Now().Add(cooldown))
		if opts.PublishTrigger != nil {
			select {
			case opts.PublishTrigger <- struct{}{}:
			default:
			}
		}
		emitEvent(opts.Emit, TriageEvent{
			Type:        "signal_auto_published",
			Title:       article.Title,
			ThreadID:    threadID,
			SignalID:    sigID,
			Action:      decision.Action,
			Score:       decision.Score,
			SourceCount: sourceCount,
			AutoPublish: true,
			Reason:      fmt.Sprintf("score %.0f >= 88 & %d sources", decision.Score, sourceCount),
		})
	} else {
		emitEvent(opts.Emit, TriageEvent{
			Type:        "signal_ready",
			Title:       article.Title,
			ThreadID:    threadID,
			SignalID:    sigID,
			Action:      decision.Action,
			Score:       decision.Score,
			SourceCount: sourceCount,
			AutoPublish: false,
			Reason:      "prêt pour validation 1 clic dans La Planque",
		})
	}

	return &TriageResult{
		Action:           decision.Action,
		ThreadID:         threadID,
		SignalID:         sigID,
		SourceCount:      sourceCount,
		Score:            decision.Score,
		AutoPublish:      autoPublish,
		HasContradiction: decision.HasContradiction,
		ModelUsed:        decision.ModelUsed,
		Reason:           status,
	}, nil
}

func isFutureISO(iso string) bool {
	if strings.TrimSpace(iso) == "" {
		return false
	}
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return false
	}
	return time.Now().Before(t)
}
