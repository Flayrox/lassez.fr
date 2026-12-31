package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const (
	exactDuplicateThreshold    = 0.94
	exactDuplicateMinLex       = 0.25
	threadAttachThreshold      = 0.91
	threadAttachMinLex         = 0.12
	eventClusterThreshold      = 0.91
	eventClusterWindow         = 36 * time.Hour
	eventClusterMaxDrafts24h   = 2
	defaultStagingWindow       = 10 * time.Minute
	stagingFastTrackScore      = 82.0
	stagingFastTrackMinOutlets = 2
	autoPublishMinScore        = 88.0
	autoPublishMinSources      = 2
	draftCooldownDuration      = 2 * time.Hour
	defaultCooldownDuration    = 12 * time.Hour
)

type mergedTopic struct {
	ClusterTitle   string            `json:"clusterTitle"`
	Articles       []IngestedArticle `json:"articles"`
	AggregatedBias []string          `json:"aggregatedBias"`
	Date           time.Time         `json:"date"`
}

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

// TriageResult résume le passage d'une dépêche dans l'entonnoir temps réel.
type TriageResult struct {
	Action           string  `json:"action"`
	ThreadID         int64   `json:"thread_id"`
	EventClusterID   int64   `json:"event_cluster_id,omitempty"`
	SignalID         int64   `json:"signal_id,omitempty"`
	SourceCount      int     `json:"source_count"`
	Score            float64 `json:"score"`
	AutoPublish      bool    `json:"auto_publish"`
	Staged           bool    `json:"staged,omitempty"`
	HasContradiction bool    `json:"has_contradiction"`
	ModelUsed        string  `json:"model_used,omitempty"`
	Reason           string  `json:"reason"`
}

// TriageOptions permet d'injecter des doubles en test ou de brancher le daemon réel.
type TriageOptions struct {
	APIKey         string
	DecisionModel  string
	PublishTrigger chan struct{}
	Emit           func(TriageEvent)
	Cooldown       time.Duration
	StagingWindow  time.Duration
	SkipEmbedding  bool
	InitialStatus  string
	EvaluateFn     func(ctx context.Context, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error)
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
// auto-publication immédiate UNIQUEMENT si score >= 88 ET >= 2 médias distincts concordants.
func ShouldAutoPublish(action string, score float64, distinctSourceCount int) bool {
	if action != "PUBLISH_NOW" && action != "UPDATE_NOW" {
		return false
	}
	return score >= autoPublishMinScore && distinctSourceCount >= autoPublishMinSources
}

func effectiveTargetStatus(opts TriageOptions) string {
	if s := strings.TrimSpace(opts.InitialStatus); s != "" {
		return s
	}
	return "PENDING"
}

// PromoteStagedThreads promeut les dossiers en tampon STAGING dès qu'ils atteignent
// >= 2 médias distincts OU que leur fenêtre de tampon (10 min) est écoulée.
func PromoteStagedThreads(client *store.Client, resolver *config.Resolver, opts TriageOptions) (int, error) {
	window := opts.StagingWindow
	if window <= 0 {
		window = defaultStagingWindow
	}
	staged, err := client.GetStagedStoryThreads(200)
	if err != nil {
		return 0, err
	}
	targetStatus := effectiveTargetStatus(opts)
	cutoff := time.Now().Add(-window)
	promoted := 0

	for _, th := range staged {
		corroborated := th.DistinctSourceCount >= stagingFastTrackMinOutlets
		aged := false
		if t, pErr := time.Parse(time.RFC3339, th.CreatedAt); pErr == nil && !t.After(cutoff) {
			aged = true
		}
		if !corroborated && !aged {
			continue
		}
		if _, err := client.PromoteThreadSignals(th.ID, targetStatus); err != nil {
			continue
		}
		promoted++
		reason := "tampon STAGING expiré (10 min)"
		if corroborated {
			reason = fmt.Sprintf("corroboré par %d médias distincts", th.DistinctSourceCount)
		}
		emitEvent(opts.Emit, TriageEvent{
			Type:        "signal_ready",
			Title:       th.CanonicalTitle,
			ThreadID:    th.ID,
			SourceCount: th.DistinctSourceCount,
			Action:      "PROMOTE_STAGING",
			Reason:      reason,
		})
	}
	return promoted, nil
}

// ProcessIncomingArticle exécute l'entonnoir temps réel en 3 étages :
//   - Étage 0 : Embedding nettoyé (taskType CLUSTERING) via pool 4 clés + matching thread (0.90 / 0.86)
//   - Étage 1 : Decision 2 (ou fallback) via pool 4 clés — création thread DIFFÉRÉE après le DROP
//   - Étage 2 : Clustering niveau 2 (EventCluster >= 0.82 / 36h, max 2 brouillons/24h)
//   - tampon STAGING 10 min (fast-track si score >= 82 ou >= 2 médias distincts).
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
	keyPool := GeminiAPIKeyPool(resolver, "research")
	if strings.TrimSpace(opts.APIKey) != "" {
		keyPool = []NamedAPIKey{{Index: 1, Key: strings.TrimSpace(opts.APIKey)}}
	}

	// Pré-filtre déterministe (0 appel IA) : intros/stubs de liveblog sans fait nouveau.
	if noisy, reason := isNoiseOrLiveblogArticle(article); noisy {
		emitEvent(opts.Emit, TriageEvent{
			Type:   "signal_dropped",
			Title:  article.Title,
			Action: "DROP",
			Reason: reason,
		})
		return &TriageResult{
			Action: "DROP",
			Reason: reason,
		}, nil
	}

	sourceDomain := store.NormalizeSourceDomain(article.URL, article.SourceName)
	cleanedContent := cleanForEmbedding(article.Content)
	articleSummary := truncateRunes(cleanedContent, 1500)
	queryText := cleanForEmbedding(article.Title + "\n" + truncateRunes(cleanedContent, 1200))
	pubISO := ""
	if !article.PubDate.IsZero() {
		pubISO = article.PubDate.UTC().Format(time.RFC3339)
	}

	// ── ÉTAGE 0 : Embeddings vectoriels / tokens via pool unifié ──
	var queryVec []float32
	if !opts.SkipEmbedding && len(keyPool) > 0 && queryText != "" {
		if v, err := ComputeEmbeddingPool(ctx, keyPool, queryText); err == nil && len(v) > 0 {
			queryVec = v
		}
	}
	queryBlob := EncodeFloat32(queryVec)

	// Recherche du dossier (story_thread) actif/staging/muté le plus proche sur 14 jours.
	// Verrou hybride : le seuil sémantique d'abord, puis un minimum de mots significatifs
	// communs avec le titre du dossier OU le titre d'un de ses articles (pour éviter les
	// trous noirs dus au plancher 0.81-0.88 sans perdre un développement du dossier
	// reformulé autrement, ex: surcoût LFI après l'annonce des dates).
	threads, _ := client.GetActiveStoryThreads(time.Now().AddDate(0, 0, -14), 500)
	matchedThread, bestSim, bestLex := findMatchingStoryThread(client, threads, queryVec, article, cleanedContent)

	// Thread muté : on ignore proprement tant que le mute court.
	if matchedThread != nil && matchedThread.Status == "MUTED" && bestSim >= threadAttachThreshold {
		if isFutureISO(matchedThread.CooldownUntil) {
			emitEvent(opts.Emit, TriageEvent{
				Type:        "thread_muted",
				Title:       article.Title,
				ThreadID:    matchedThread.ID,
				SourceCount: matchedThread.DistinctSourceCount,
				Action:      "DROP",
				Reason:      "dossier muté dans La Planque",
			})
			return &TriageResult{
				Action:      "DROP",
				ThreadID:    matchedThread.ID,
				SourceCount: matchedThread.DistinctSourceCount,
				Reason:      "dossier muté",
			}, nil
		}
	}

	// Doublon quasi-exact (>= 0.94 + recouvrement lexical >= 0.25) sans flag update explicite -> fusion silencieuse (0 appel IA).
	isExactDup := bestSim >= exactDuplicateThreshold
	if isExactDup && len(queryVec) > 0 && bestLex < exactDuplicateMinLex {
		isExactDup = false
	}
	if matchedThread != nil && isExactDup && !article.IsUpdate {
		_, distinctCount, _ := client.AddThreadArticle(store.ThreadArticle{
			ThreadID:     matchedThread.ID,
			ArticleHash:  article.ContentHash,
			URL:          article.URL,
			SourceDomain: sourceDomain,
			Title:        article.Title,
			Summary:      truncateRunes(cleanedContent, 600),
			PublishedAt:  pubISO,
		}, article.SourceName+": "+article.Title)
		// Embedding d'origine volontairement gelé pour empêcher la dérive vers un trou noir.
		// Si un dossier STAGING vient de recevoir une 2e source distincte -> promotion immédiate !
		if matchedThread.Status == "STAGING" && distinctCount >= stagingFastTrackMinOutlets {
			_, _ = client.PromoteThreadSignals(matchedThread.ID, effectiveTargetStatus(opts))
			emitEvent(opts.Emit, TriageEvent{
				Type:        "signal_ready",
				Title:       matchedThread.CanonicalTitle,
				ThreadID:    matchedThread.ID,
				SourceCount: distinctCount,
				Action:      "PROMOTE_STAGING",
				Reason:      fmt.Sprintf("corroboré par %d médias distincts", distinctCount),
			})
		}

		emitEvent(opts.Emit, TriageEvent{
			Type:        "duplicate_merged",
			Title:       article.Title,
			ThreadID:    matchedThread.ID,
			SourceCount: distinctCount,
			Action:      "MERGE_SILENT",
			Reason:      fmt.Sprintf("doublon sémantique (sim=%.2f)", bestSim),
		})
		return &TriageResult{
			Action:      "MERGE_SILENT",
			ThreadID:    matchedThread.ID,
			SourceCount: distinctCount,
			Reason:      fmt.Sprintf("doublon exact fusionné (sim=%.2f)", bestSim),
		}, nil
	}

	hasThread := matchedThread != nil && bestSim >= threadAttachThreshold
	if !hasThread {
		matchedThread = nil
	}
	hasInFlightThread := false
	if hasThread && matchedThread != nil {
		hasInFlightThread, _ = client.HasInFlightSignalForThread(matchedThread.ID)
	}
	if hasInFlightThread && !article.IsUpdate {
		_, distinctCount, _ := client.AddThreadArticle(store.ThreadArticle{
			ThreadID:     matchedThread.ID,
			ArticleHash:  article.ContentHash,
			URL:          article.URL,
			SourceDomain: sourceDomain,
			Title:        article.Title,
			Summary:      truncateRunes(cleanedContent, 600),
			PublishedAt:  pubISO,
		}, article.SourceName+": "+article.Title)
		if matchedThread.Status == "STAGING" && distinctCount >= stagingFastTrackMinOutlets {
			_, _ = client.PromoteThreadSignals(matchedThread.ID, effectiveTargetStatus(opts))
			emitEvent(opts.Emit, TriageEvent{
				Type:        "signal_ready",
				Title:       matchedThread.CanonicalTitle,
				ThreadID:    matchedThread.ID,
				SourceCount: distinctCount,
				Action:      "PROMOTE_STAGING",
				Reason:      fmt.Sprintf("corroboré par %d médias distincts", distinctCount),
			})
		}
		emitEvent(opts.Emit, TriageEvent{
			Type:        "duplicate_merged",
			Title:       article.Title,
			ThreadID:    matchedThread.ID,
			SourceCount: distinctCount,
			Action:      "MERGE_SILENT",
			Reason:      "signal déjà en cours sur ce dossier",
		})
		return &TriageResult{
			Action:      "MERGE_SILENT",
			ThreadID:    matchedThread.ID,
			SourceCount: distinctCount,
			Reason:      "signal déjà en cours sur ce dossier",
		}, nil
	}
	inCooldown := hasThread && isFutureISO(matchedThread.CooldownUntil)

	// Récupération des Top-5 souvenirs sémantiques publiés sur 90 jours.
	memEntries, _ := client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
	topMem := RankTopMemory(queryVec, queryText, memEntries, 5)

	// Boussole humaine (@xnaowb + feedback studio) : boost si proche de ce que l'humain
	// partage/valide, malus si proche d'un sujet déjà rejeté.
	personaEntries, _ := client.ListPersonaMemory(300)
	posPersonaSim, negPersonaSim, bestPersonaSnip := ComputePersonaAffinity(queryVec, personaEntries)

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
		fmt.Fprintf(&ctxBuf, "CRITÈRES DE REJET :\n%s\n\n", truncateRunes(rejectCriteria, 2500))
	}
	fmt.Fprintf(&ctxBuf, "DÉPÊCHE ENTRANTE\nTitre : %s\nSource : %s (domaine: %s, trust %d/10, biais: %s)\nContenu : %s\n",
		article.Title, article.SourceName, sourceDomain, article.TrustScore, article.SourceBias, truncateRunes(cleanedContent, 1600))
	if hasThread {
		fmt.Fprintf(&ctxBuf, "\nDOSSIER EXISTANT (#%d, %d médias distincts déjà vus, cooldown actif=%v)\nTitre : %s\nRésumé : %s\n",
			matchedThread.ID, matchedThread.DistinctSourceCount, inCooldown, matchedThread.CanonicalTitle, truncateRunes(matchedThread.Summary, 1500))
	}
	if len(topMem) > 0 {
		ctxBuf.WriteString("\nMÉMOIRE ÉDITORIALE (90 derniers jours, plus proches sémantiquement) :\n")
		for _, m := range topMem {
			fmt.Fprintf(&ctxBuf, "- [sim=%.2f | %s] %s : %s\n",
				m.Similarity, m.Entry.PublishedAt, m.Entry.Headline, truncateRunes(m.Entry.Body, 220))
		}
	}
	if posPersonaSim >= 0.72 && bestPersonaSnip != "" {
		fmt.Fprintf(&ctxBuf, "\nBOUSSOLE HUMAINE (@xnaowb, sim=%.2f) : sujet très proche de ce que la rédaction humaine relaie (%s).\n",
			posPersonaSim, bestPersonaSnip)
	}

	// Taxonomies actives.
	taxMap := map[string]string{}
	if templates, err := client.GetTaxonomyTemplates(true); err == nil {
		for _, tpl := range templates {
			taxMap[tpl.Name] = tpl.Description
		}
	}

	// ── ÉTAGE 1 : Gemini Decision 2 (0 output tokens) via pool 4 clés ──
	var decision *TriageDecision
	var err error
	if opts.EvaluateFn != nil {
		decision, err = opts.EvaluateFn(ctx, ctxBuf.String(), taxMap, hasThread, inCooldown)
	} else if len(keyPool) > 0 {
		decision, err = EvaluateArticleWithPool(ctx, keyPool, decisionModel, ctxBuf.String(), taxMap, hasThread, inCooldown)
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
	if posPersonaSim >= 0.72 {
		decision.Score += 10
		if decision.Score > 100 {
			decision.Score = 100
		}
	}
	if negPersonaSim >= 0.76 && negPersonaSim > posPersonaSim {
		decision.Score -= 12
		if decision.Score < 0 {
			decision.Score = 0
		}
	}

	// ── CONTRÔLE DROP AVANT création de thread (stoppe la pollution à la source !) ──
	urgentBreak := inCooldown && decision.BreaksCooldown && (decision.Action == "PUBLISH_NOW" || decision.Action == "UPDATE_NOW")
	belowThreshold := scoreThreshold > 0 && decision.Score < scoreThreshold && !urgentBreak
	duplicateNoThread := !hasThread && decision.IsDuplicate && decision.DuplicateProb >= 0.72 && !urgentBreak
	if !decision.FitsEditorial || decision.Action == "DROP" || belowThreshold || duplicateNoThread {
		reason := "hors ligne éditoriale"
		if duplicateNoThread && decision.FitsEditorial && decision.Action != "DROP" {
			reason = "doublon détecté par mémoire éditoriale"
		} else if belowThreshold && decision.FitsEditorial && decision.Action != "DROP" {
			reason = fmt.Sprintf("score %.0f < seuil %.0f", decision.Score, scoreThreshold)
		}
		tid := int64(0)
		sc := 0
		if hasThread {
			tid = matchedThread.ID
			sc = matchedThread.DistinctSourceCount
		}
		emitEvent(opts.Emit, TriageEvent{
			Type:        "signal_dropped",
			Title:       article.Title,
			ThreadID:    tid,
			SourceCount: sc,
			Action:      "DROP",
			Score:       decision.Score,
			Reason:      reason,
		})
		return &TriageResult{
			Action:      "DROP",
			ThreadID:    tid,
			SourceCount: sc,
			Score:       decision.Score,
			ModelUsed:   decision.ModelUsed,
			Reason:      reason,
		}, nil
	}

	// ── Clustering Niveau 2 : EventCluster (>= 0.82, fenêtre 36h, max 2 brouillons/24h) ──
	var eventClusterID int64
	if hasThread && matchedThread.EventClusterID != nil && *matchedThread.EventClusterID > 0 {
		eventClusterID = *matchedThread.EventClusterID
	} else {
		eventClusterID = findMatchingEventCluster(client, queryVec, article.Title, cleanedContent)
	}
	if eventClusterID > 0 && !urgentBreak {
		if drafts24h, cErr := client.CountEventClusterDraftsSince(eventClusterID, time.Now().Add(-24*time.Hour)); cErr == nil && drafts24h >= eventClusterMaxDrafts24h {
			tid := int64(0)
			distinctCount := 1
			if hasThread {
				tid = matchedThread.ID
				_, distinctCount, _ = client.AddThreadArticle(store.ThreadArticle{
					ThreadID:     tid,
					ArticleHash:  article.ContentHash,
					URL:          article.URL,
					SourceDomain: sourceDomain,
					Title:        article.Title,
					Summary:      truncateRunes(cleanedContent, 600),
					PublishedAt:  pubISO,
				}, article.SourceName+": "+article.Title)
			}
			emitEvent(opts.Emit, TriageEvent{
				Type:        "duplicate_merged",
				Title:       article.Title,
				ThreadID:    tid,
				SourceCount: distinctCount,
				Action:      "MERGE_SILENT",
				Score:       decision.Score,
				Reason:      fmt.Sprintf("plafond méga-événement atteint (%d brouillons/24h)", drafts24h),
			})
			return &TriageResult{
				Action:         "MERGE_SILENT",
				ThreadID:       tid,
				EventClusterID: eventClusterID,
				SourceCount:    distinctCount,
				Score:          decision.Score,
				ModelUsed:      decision.ModelUsed,
				Reason:         "plafond méga-événement atteint (2 brouillons/24h)",
			}, nil
		}
	}

	// ── Création ou mise à jour du thread (uniquement pour les dépêches admises !) ──
	var threadID int64
	distinctCount := 1
	isNewThread := !hasThread
	if hasThread {
		threadID = matchedThread.ID
		_, distinctCount, _ = client.AddThreadArticle(store.ThreadArticle{
			ThreadID:     threadID,
			ArticleHash:  article.ContentHash,
			URL:          article.URL,
			SourceDomain: sourceDomain,
			Title:        article.Title,
			Summary:      truncateRunes(cleanedContent, 600),
			PublishedAt:  pubISO,
		}, article.SourceName+": "+article.Title)
		// Embedding d'origine volontairement gelé pour empêcher la dérive vers un trou noir.
	} else {
		// Si nouveau thread, on le rattache au méga-événement ou on en crée un si embedding disponible.
		if eventClusterID == 0 && len(queryVec) > 0 {
			if ecID, ecErr := client.CreateEventCluster(article.Title, queryBlob); ecErr == nil {
				eventClusterID = ecID
			}
		} else if eventClusterID > 0 {
			if ec, ecErr := client.GetEventCluster(eventClusterID); ecErr == nil && ec != nil {
				newCentroid := UpdateCentroidL2(DecodeFloat32(ec.Centroid), queryVec, ec.ArticleCount)
				_ = client.UpdateEventClusterOnAttach(eventClusterID, EncodeFloat32(newCentroid), true)
			}
		}

		// Tampon STAGING 10 min pour les nouveaux dossiers : fast-track si score >= 82 ou mise à jour.
		initialThreadStatus := "ACTIVE"
		if decision.Score < stagingFastTrackScore && !article.IsUpdate && decision.Action != "MERGE_SILENT" {
			initialThreadStatus = "STAGING"
		}
		var ecPtr *int64
		if eventClusterID > 0 {
			ecPtr = &eventClusterID
		}
		threadID, err = client.CreateStoryThreadWithStatus(article.Title, articleSummary, nil, queryBlob, initialThreadStatus, ecPtr)
		if err != nil {
			return nil, fmt.Errorf("création thread: %w", err)
		}
		_, distinctCount, _ = client.AddThreadArticle(store.ThreadArticle{
			ThreadID:     threadID,
			ArticleHash:  article.ContentHash,
			URL:          article.URL,
			SourceDomain: sourceDomain,
			Title:        article.Title,
			Summary:      truncateRunes(cleanedContent, 600),
			PublishedAt:  pubISO,
		}, "")
	}

	if !isNewThread && eventClusterID > 0 {
		if matchedThread.EventClusterID == nil || *matchedThread.EventClusterID == 0 {
			_ = client.AttachThreadToEventCluster(threadID, eventClusterID)
		}
		if ec, ecErr := client.GetEventCluster(eventClusterID); ecErr == nil && ec != nil {
			newCentroid := UpdateCentroidL2(DecodeFloat32(ec.Centroid), queryVec, ec.ArticleCount)
			_ = client.UpdateEventClusterOnAttach(eventClusterID, EncodeFloat32(newCentroid), false)
		}
	}

	// Si un dossier STAGING atteint >= 2 médias distincts -> promotion immédiate !
	if hasThread && matchedThread.Status == "STAGING" && distinctCount >= stagingFastTrackMinOutlets {
		_, _ = client.PromoteThreadSignals(threadID, effectiveTargetStatus(opts))
	}

	// Plafond strict anti-doublon : si un signal est déjà en cours sur le dossier,
	// une mise à jour doit atteindre >= stagingFastTrackScore (82) pour ouvrir un second post.
	capInFlightDup := hasInFlightThread && decision.Score < stagingFastTrackScore
	duplicateInThread := hasThread && decision.IsDuplicate && decision.DuplicateProb >= 0.72 && !urgentBreak
	if decision.Action == "MERGE_SILENT" || (inCooldown && !decision.BreaksCooldown) || capInFlightDup || duplicateInThread {
		emitEvent(opts.Emit, TriageEvent{
			Type:        "duplicate_merged",
			Title:       article.Title,
			ThreadID:    threadID,
			SourceCount: distinctCount,
			Action:      "MERGE_SILENT",
			Score:       decision.Score,
			Reason:      "fusionné dans dossier (cooldown ou doublon)",
		})
		return &TriageResult{
			Action:         "MERGE_SILENT",
			ThreadID:       threadID,
			EventClusterID: eventClusterID,
			SourceCount:    distinctCount,
			Score:          decision.Score,
			ModelUsed:      decision.ModelUsed,
			Reason:         "fusionné silencieusement",
		}, nil
	}

	// ── ÉTAGE 2 : Création signal + Tampon STAGING / Garde-fou auto-publication ──
	staged := isNewThread && decision.Score < stagingFastTrackScore && distinctCount < stagingFastTrackMinOutlets && !article.IsUpdate
	autoPublish := false
	status := "PENDING"
	if staged {
		status = "STAGING"
	} else {
		autoPublish = ShouldAutoPublish(decision.Action, decision.Score, distinctCount)
		if strings.TrimSpace(opts.InitialStatus) != "" {
			status = strings.TrimSpace(opts.InitialStatus)
			autoPublish = false
		} else if autoPublish {
			status = "QUEUED"
		}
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
		distinctCount,
		hasThread || article.IsUpdate,
	)
	if err != nil {
		return nil, fmt.Errorf("création signal trié: %w", err)
	}
	_ = client.LinkThreadArticleSignal(threadID, sigID, article.URL, article.ContentHash)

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
			SourceCount: distinctCount,
			AutoPublish: true,
			Reason:      fmt.Sprintf("score %.0f >= 88 & %d médias distincts", decision.Score, distinctCount),
		})
	} else if staged {
		emitEvent(opts.Emit, TriageEvent{
			Type:        "signal_staged",
			Title:       article.Title,
			ThreadID:    threadID,
			SignalID:    sigID,
			Action:      "STAGING",
			Score:       decision.Score,
			SourceCount: distinctCount,
			Reason:      "tampon multi-sources (10 min ou 2e média)",
		})
	} else {
		emitEvent(opts.Emit, TriageEvent{
			Type:        "signal_ready",
			Title:       article.Title,
			ThreadID:    threadID,
			SignalID:    sigID,
			Action:      decision.Action,
			Score:       decision.Score,
			SourceCount: distinctCount,
			AutoPublish: false,
			Reason:      "prêt pour validation 1 clic dans La Planque",
		})
	}

	return &TriageResult{
		Action:           decision.Action,
		ThreadID:         threadID,
		EventClusterID:   eventClusterID,
		SignalID:         sigID,
		SourceCount:      distinctCount,
		Score:            decision.Score,
		AutoPublish:      autoPublish,
		Staged:           staged,
		HasContradiction: decision.HasContradiction,
		ModelUsed:        decision.ModelUsed,
		Reason:           status,
	}, nil
}

// findMatchingStoryThread sélectionne le dossier existant le plus proche d'une dépêche.
// Avec embedding : on classe les candidats au-dessus du seuil cosinus, puis on vérifie
// le verrou lexical (titre du dossier ou d'un de ses articles). Sans embedding :
// repli tokens classique sur le titre + résumé du dossier.
func findMatchingStoryThread(client *store.Client, threads []store.StoryThread, queryVec []float32, article IngestedArticle, cleanedContent string) (*store.StoryThread, float64, float64) {
	lexicalGuard := func(t *store.StoryThread, titleSim float64) (bool, float64) {
		if titleSim >= threadAttachMinLex {
			return true, titleSim
		}
		arts, err := client.GetThreadArticles(t.ID)
		if err != nil {
			return false, titleSim
		}
		maxLex := titleSim
		for _, ta := range arts {
			if s := TokenSimilarity(article.Title, ta.Title); s > maxLex {
				maxLex = s
			}
		}
		return maxLex >= threadAttachMinLex, maxLex
	}

	var matched *store.StoryThread
	bestSim := 0.0
	bestLex := 0.0

	if len(queryVec) > 0 {
		type threadCandidate struct {
			thread   *store.StoryThread
			sim      float64
			titleSim float64
		}
		var candidates []threadCandidate
		for i := range threads {
			t := &threads[i]
			if len(t.Embedding) == 0 {
				continue
			}
			sim := CosineSimilarity(queryVec, DecodeFloat32(t.Embedding))
			if sim >= threadAttachThreshold {
				candidates = append(candidates, threadCandidate{
					thread:   t,
					sim:      sim,
					titleSim: TokenSimilarity(article.Title, t.CanonicalTitle),
				})
			}
		}
		sort.Slice(candidates, func(i, j int) bool { return candidates[i].sim > candidates[j].sim })
		for _, c := range candidates {
			ok, lex := lexicalGuard(c.thread, c.titleSim)
			if !ok {
				continue
			}
			matched = c.thread
			bestSim = c.sim
			bestLex = lex
			break
		}
		if matched == nil {
			for i := range threads {
				t := &threads[i]
				if len(t.Embedding) > 0 {
					continue
				}
				titleSim := TokenSimilarity(article.Title, t.CanonicalTitle)
				fullSim := TokenSimilarity(article.Title+" "+cleanedContent, t.CanonicalTitle+" "+t.Summary)
				sim := titleSim
				if fullSim > sim {
					sim = fullSim
				}
				if sim > bestSim {
					bestSim = sim
					bestLex = titleSim
					matched = t
				}
			}
		}
		return matched, bestSim, bestLex
	}

	for i := range threads {
		t := &threads[i]
		titleSim := TokenSimilarity(article.Title, t.CanonicalTitle)
		fullSim := TokenSimilarity(article.Title+" "+cleanedContent, t.CanonicalTitle+" "+t.Summary)
		sim := titleSim
		if fullSim > sim {
			sim = fullSim
		}
		if sim > bestSim {
			bestSim = sim
			bestLex = titleSim
			matched = t
		}
	}
	return matched, bestSim, bestLex
}

func findMatchingEventCluster(client *store.Client, queryVec []float32, title, content string) int64 {
	clusters, err := client.GetActiveEventClusters(time.Now().Add(-eventClusterWindow), 200)
	if err != nil || len(clusters) == 0 {
		return 0
	}
	var bestID int64
	bestSim := 0.0
	for _, ec := range clusters {
		var sim float64
		if len(queryVec) > 0 && len(ec.Centroid) > 0 {
			if TokenSimilarity(title, ec.CanonicalTitle) < threadAttachMinLex {
				continue
			}
			sim = CosineSimilarity(queryVec, DecodeFloat32(ec.Centroid))
		} else {
			sim = TokenSimilarity(title+" "+content, ec.CanonicalTitle)
		}
		if sim >= eventClusterThreshold && sim > bestSim {
			bestSim = sim
			bestID = ec.ID
		}
	}
	return bestID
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

// isNoiseOrLiveblogArticle écarte avant tout appel IA les intros/stubs de liveblog
// et titres vides génériques sans supprimer les vraies mises à jour de fond
// (ex: dépêches humanite.fr/-/-/ portant un fait nouveau concret).
func isNoiseOrLiveblogArticle(article IngestedArticle) (bool, string) {
	title := strings.ToLower(strings.TrimSpace(article.Title))
	if title == "" {
		return true, "titre vide"
	}
	introPhrases := []string{
		"bienvenue sur ce direct",
		"suivez notre direct",
		"notre direct est terminé",
		"fin de ce direct",
		"merci d'avoir suivi ce direct",
		"merci d’avoir suivi ce direct",
		"ce direct est désormais terminé",
		"retrouvez l'ensemble de notre direct",
		"retrouvez l’ensemble de notre direct",
	}
	for _, p := range introPhrases {
		if strings.Contains(title, p) {
			return true, "intro/clôture de liveblog"
		}
	}
	// Citation pure ou micro-stub sans verbe d'action sur un liveblog /-/–/
	urlLower := strings.ToLower(strings.TrimSpace(article.URL))
	if strings.Contains(urlLower, "/-/-/") && len([]rune(title)) < 24 {
		return true, "micro-brève de liveblog trop courte"
	}
	return false, ""
}
