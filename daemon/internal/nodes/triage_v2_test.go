package nodes

import (
	"context"
	"path/filepath"
	"strconv"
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

	// 5. Unmute via MuteStoryThread avec une date passée doit restaurer status='ACTIVE'.
	if err := client.MuteStoryThread(res1.ThreadID, time.Now().Add(-time.Minute)); err != nil {
		t.Fatalf("unmute failed: %v", err)
	}
	unmuted, err := client.GetStoryThread(res1.ThreadID)
	if err != nil || unmuted == nil || unmuted.Status != "ACTIVE" {
		t.Fatalf("expected status=ACTIVE after unmute, got %+v (err=%v)", unmuted, err)
	}
}

func TestDropDefersThreadCreationAndNoMemoryStub(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) { return map[string]any{}, nil })
	if err != nil {
		t.Fatalf("NewLocal failed: %v", err)
	}
	defer client.Close()

	// DROP -> aucun thread créé, aucune entrée daemon_memoire.
	resDrop, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Résultats du match de tennis local",
		Content:    "Une rencontre sportive amicale sans intérêt politique.",
		URL:        "https://sport.example/tennis",
		SourceName: "Sport",
		PubDate:    time.Now().UTC(),
	}, TriageOptions{
		SkipEmbedding: true,
		EvaluateFn: func(ctx context.Context, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
			return &TriageDecision{FitsEditorial: false, Score: 10, Action: "DROP", ModelUsed: "mock"}, nil
		},
	})
	if err != nil {
		t.Fatalf("DROP error: %v", err)
	}
	if resDrop.Action != "DROP" || resDrop.ThreadID != 0 {
		t.Fatalf("expected DROP with ThreadID=0, got %+v", resDrop)
	}
	threads, _ := client.ListStoryThreads(50)
	if len(threads) != 0 {
		t.Fatalf("dropped article must NOT create a story thread, got %d", len(threads))
	}

	// Article admis (score 65 < 82, 1 média) -> STAGING, et AUCUN stub dans daemon_memoire !
	resStaged, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Nouveau rapport sur les inégalités salariales dans le secteur privé",
		Content:    "Une étude indépendante mesure un écart persistant entre dirigeants et salariés.",
		URL:        "https://www.mediapart.fr/journal/inegalites-1",
		SourceName: "Mediapart",
		PubDate:    time.Now().UTC(),
	}, TriageOptions{
		SkipEmbedding: true,
		InitialStatus: "RESEARCHED",
		EvaluateFn: func(ctx context.Context, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
			return &TriageDecision{FitsEditorial: true, Score: 65, Action: "QUEUE_SCHEDULE", Geo: "france", Taxonomy: "FLASH", ModelUsed: "mock"}, nil
		},
	})
	if err != nil {
		t.Fatalf("STAGING error: %v", err)
	}
	if !resStaged.Staged || resStaged.Reason != "STAGING" {
		t.Fatalf("expected STAGING status for score 65 single outlet, got %+v", resStaged)
	}
	mem, _ := client.GetMemoryWithEmbeddings(30, 100)
	if len(mem) != 0 {
		t.Fatalf("triage must NOT insert unpublished RSS stubs into daemon_memoire, got %d", len(mem))
	}

	// Deuxième article du MÊME domaine -> distinct_source_count reste 1, toujours STAGING.
	resSameOutlet, _ := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Nouveau rapport sur les inégalités salariales dans le secteur privé",
		Content:    "Mise à jour de l'article avec un graphique supplémentaire.",
		URL:        "https://www.mediapart.fr/journal/inegalites-1?edit=2",
		SourceName: "Mediapart",
		PubDate:    time.Now().UTC(),
	}, TriageOptions{SkipEmbedding: true, InitialStatus: "RESEARCHED"})
	if resSameOutlet.SourceCount != 1 {
		t.Fatalf("same outlet must count as 1 distinct source, got %d", resSameOutlet.SourceCount)
	}

	// Deuxième média DISTINCT -> promotion immédiate de STAGING vers RESEARCHED !
	resSecondOutlet, _ := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Nouveau rapport sur les inégalités salariales dans le secteur privé",
		Content:    "Confirmation du rapport par la presse nationale.",
		URL:        "https://www.humanite.fr/social/inegalites-rapport",
		SourceName: "Humanité",
		PubDate:    time.Now().UTC(),
	}, TriageOptions{SkipEmbedding: true, InitialStatus: "RESEARCHED"})
	if resSecondOutlet.SourceCount != 2 {
		t.Fatalf("expected 2 distinct sources, got %d", resSecondOutlet.SourceCount)
	}
	th, _ := client.GetStoryThread(resStaged.ThreadID)
	if th == nil || th.Status != "ACTIVE" {
		t.Fatalf("expected STAGING thread promoted to ACTIVE with 2 distinct outlets, got %+v", th)
	}
	sig, _ := client.GetSignal(store.ID(itoa64(resStaged.SignalID)))
	if sig == nil || sig.Status != "RESEARCHED" {
		t.Fatalf("expected staged signal promoted to RESEARCHED, got %+v", sig)
	}
}

func TestThreadDetailsMergeSplitAndEventClusterCap(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) { return map[string]any{}, nil })
	if err != nil {
		t.Fatalf("NewLocal failed: %v", err)
	}
	defer client.Close()

	emb := EncodeFloat32(normalizeL2([]float32{1, 0, 0, 0}))
	t1, _ := client.CreateStoryThreadWithStatus("Loi retraites A", "résumé A", nil, emb, "ACTIVE", nil)
	t2, _ := client.CreateStoryThreadWithStatus("Loi retraites B", "résumé B", nil, emb, "ACTIVE", nil)

	_, _, _ = client.AddThreadArticle(store.ThreadArticle{ThreadID: t1, URL: "https://www.mediapart.fr/a", SourceDomain: "mediapart.fr", Title: "A"}, "")
	_, _, _ = client.AddThreadArticle(store.ThreadArticle{ThreadID: t2, URL: "https://www.lemonde.fr/b", SourceDomain: "lemonde.fr", Title: "B"}, "")

	sig1, _ := client.CreateTriageSignal(`{"clusterTitle":"Loi retraites A","articles":[{"title":"A","url":"https://www.mediapart.fr/a"}]}`, "DRAFTED", "FLASH", "france", "PUBLISH_NOW", 85, t1, 1, false)
	sig2, _ := client.CreateTriageSignal(`{"clusterTitle":"Loi retraites B","articles":[{"title":"B","url":"https://www.lemonde.fr/b"}]}`, "PUBLISHED", "ALERTE", "france", "PUBLISH_NOW", 90, t2, 1, false)
	_ = client.LinkThreadArticleSignal(t1, sig1, "https://www.mediapart.fr/a", "")
	_ = client.LinkThreadArticleSignal(t2, sig2, "https://www.lemonde.fr/b", "")

	// Cooldown + post_count exact (ne double-compte pas).
	_ = client.MarkThreadPublished(t1, time.Now().Add(2*time.Hour))
	_ = client.MarkThreadPublished(t1, time.Now().Add(4*time.Hour))
	th1, _ := client.GetStoryThread(t1)
	if th1.PostCount != 1 {
		t.Fatalf("expected exact post_count=1 without double-count, got %d", th1.PostCount)
	}

	// GetThreadDetails inclut voisin cosinus t2.
	details, err := client.GetThreadDetails(t1)
	if err != nil || len(details.Neighbors) == 0 || details.Neighbors[0].ID != t2 {
		t.Fatalf("expected neighbor thread %d, got %+v (err=%v)", t2, details, err)
	}

	// MergeStoryThreads fusionne t2 dans t1.
	merged, err := client.MergeStoryThreads([]int64{t2}, t1)
	if err != nil {
		t.Fatalf("MergeStoryThreads failed: %v", err)
	}
	if merged.DistinctSourceCount != 2 || merged.PostCount != 2 {
		t.Fatalf("expected 2 distinct sources and 2 posts after merge, got %+v", merged)
	}

	// SplitSignalToNewThread extrait sig2 dans un nouveau dossier.
	splitThread, err := client.SplitSignalToNewThread(sig2)
	if err != nil {
		t.Fatalf("SplitSignalToNewThread failed: %v", err)
	}
	if splitThread.ID == t1 || splitThread.DistinctSourceCount != 1 || splitThread.PostCount != 1 {
		t.Fatalf("unexpected split thread: %+v", splitThread)
	}
	reloadedT1, _ := client.GetStoryThread(t1)
	if reloadedT1.DistinctSourceCount != 1 || reloadedT1.PostCount != 1 {
		t.Fatalf("expected t1 recounted to 1 source / 1 post after split, got %+v", reloadedT1)
	}

	// Test plafond EventCluster : max 2 brouillons / 24h.
	ecID, _ := client.CreateEventCluster("Mega Event Retraites", emb)
	_ = client.AttachThreadToEventCluster(t1, ecID)
	_ = client.AttachThreadToEventCluster(splitThread.ID, ecID)
	count24h, err := client.CountEventClusterDraftsSince(ecID, time.Now().Add(-24*time.Hour))
	if err != nil || count24h != 2 {
		t.Fatalf("expected 2 drafts in last 24h for event cluster, got %d (err=%v)", count24h, err)
	}
}

func TestTriageThresholdsAboveNoiseFloor(t *testing.T) {
	if threadAttachThreshold < 0.90 {
		t.Fatalf("threadAttachThreshold=%.2f too low (noise floor ~0.88)", threadAttachThreshold)
	}
	if exactDuplicateThreshold < 0.94 {
		t.Fatalf("exactDuplicateThreshold=%.2f too low (noise floor ~0.88)", exactDuplicateThreshold)
	}
	if eventClusterThreshold < 0.90 {
		t.Fatalf("eventClusterThreshold=%.2f too low (noise floor ~0.88)", eventClusterThreshold)
	}
	if threadAttachMinLex <= 0 || exactDuplicateMinLex < threadAttachMinLex {
		t.Fatalf("invalid lexical guards: attach=%.2f dup=%.2f", threadAttachMinLex, exactDuplicateMinLex)
	}
}

func TestBlackHoleLexicalGuardPreventsFalseMerge(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	// Thread existant LDH avec vecteur synthétique
	vec := make([]float32, 768)
	vec[0] = 1.0
	emb := EncodeFloat32(vec)
	tLDH, err := client.CreateStoryThread("Ramassis de gauchistes : Marine Le Pen attaque la LDH", "adhésions", nil, emb)
	if err != nil {
		t.Fatal(err)
	}

	// Le verrou lexical bloque même si le vecteur cosinus est à 1.00 !
	if TokenSimilarity("Lycéen éborgné à Tours : les parents portent plainte", "Ramassis de gauchistes : Marine Le Pen attaque la LDH") >= threadAttachMinLex {
		t.Fatalf("expected low lexical overlap between unrelated headlines")
	}

	res, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Lycéen éborgné à Tours : les parents portent plainte",
		Content:    "Les parents de Maël dénoncent une attitude indigne.",
		SourceName: "Humanite",
		TrustScore: 9,
		PubDate:    time.Now().UTC(),
	}, TriageOptions{
		SkipEmbedding: true,
		EvaluateFn: func(ctx context.Context, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
			if hasThread {
				t.Fatalf("unrelated article must NOT attach to LDH thread")
			}
			return &TriageDecision{
				FitsEditorial: true,
				FitsProb:      0.9,
				Score:         85,
				Action:        "PUBLISH_NOW",
				Geo:           "france",
				Taxonomy:      "ALERTE",
				ModelUsed:     "mock",
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ThreadID == tLDH {
		t.Fatalf("unrelated article merged into LDH thread #%d", tLDH)
	}
}

func TestFindMatchingStoryThreadUsesThreadArticleTitlesForLexicalGuard(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	vec := make([]float32, 768)
	vec[0] = 1.0
	emb := EncodeFloat32(vec)
	threadID, err := client.CreateStoryThread(
		"Présidentielle 2027 : le premier tour de l'élection avancé au 11 avril et le second tour au 25 avril",
		"récapitulatif des dates",
		nil, emb,
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := client.AddThreadArticle(store.ThreadArticle{
		ThreadID:     threadID,
		ArticleHash:  "hash-direct-melenchon",
		URL:          "https://www.leparisien.fr/direct-presidentielle-2027",
		SourceDomain: "leparisien.fr",
		Title:        "DIRECT. Présidentielle 2027 : les dates du scrutin avancées, Jean-Luc Mélenchon fustige une situation insupportable",
		Summary:      "Réactions politiques après l'annonce des nouvelles dates.",
	}, ""); err != nil {
		t.Fatal(err)
	}
	threads, err := client.GetActiveStoryThreads(time.Now().AddDate(0, 0, -14), 500)
	if err != nil {
		t.Fatal(err)
	}

	article := IngestedArticle{
		Title:      "La France insoumise estime que la modification des dates de la présidentielle engendra un surcoût de 1,4 à 2 millions d'euros pour la campagne de Jean-Luc Mélenchon",
		SourceName: "Franceinfo",
	}
	// Le titre du dossier ne partage presque rien avec l'article (sous le verrou 0.12),
	// mais un article du dossier (le direct Mélenchon) oui : le dossier doit matcher.
	if TokenSimilarity(article.Title, threads[0].CanonicalTitle) >= threadAttachMinLex {
		t.Fatalf("expected low overlap with canonical title")
	}
	matched, sim, lex := findMatchingStoryThread(client, threads, vec, article, "")
	if matched == nil || matched.ID != threadID || sim < threadAttachThreshold || lex < threadAttachMinLex {
		t.Fatalf("expected match on thread #%d via article title, got matched=%+v sim=%.3f lex=%.3f", threadID, matched, sim, lex)
	}

	// Trous noirs : un dossier sans aucun article proche du titre reste rejeté malgré cosinus 1.0.
	unrelated := IngestedArticle{Title: "Lycéen éborgné à Tours : les parents portent plainte", SourceName: "Humanite"}
	if matched, _, _ := findMatchingStoryThread(client, threads, vec, unrelated, ""); matched != nil {
		t.Fatalf("unrelated article must not attach to thread #%d", threadID)
	}
}

func TestIsNoiseOrLiveblogArticle(t *testing.T) {
	dropCases := []IngestedArticle{
		{Title: "Bienvenue sur ce direct", URL: "https://www.humanite.fr/-/-/bienvenue-sur-ce-direct-27"},
		{Title: "Suivez notre direct sur Cuba", URL: "https://www.humanite.fr/-/-/direct-cuba"},
		{Title: "Fin de ce direct", URL: "https://www.lemonde.fr/live"},
		{Title: "En direct", URL: "https://www.humanite.fr/-/-/en-direct-28"},
		{Title: "   ", URL: "https://www.lemonde.fr/x"},
	}
	for _, a := range dropCases {
		if noisy, _ := isNoiseOrLiveblogArticle(a); !noisy {
			t.Fatalf("expected liveblog/noise drop for %+v", a)
		}
	}
	keepCases := []IngestedArticle{
		{Title: "8 agressions en deux ans sous Trump, 30 en Amérique latine depuis 180 ans", URL: "https://www.humanite.fr/-/-/8-agressions-en-deux-ans-sous-trump"},
		{Title: "La CGT invite à participer aux rassemblements", URL: "https://www.humanite.fr/-/-/la-cgt-invite-a-participer-aux-rassemblements"},
		{Title: "Antonio Guterres dénonce une violation du droit international", URL: "https://www.humanite.fr/-/-/une-violation-du-droit-international-antonio-guterres-onu"},
	}
	for _, a := range keepCases {
		if noisy, reason := isNoiseOrLiveblogArticle(a); noisy {
			t.Fatalf("expected keep for %+v, got dropped (%s)", a, reason)
		}
	}
}

func TestDecisionDuplicateEnforced(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) {
		return map[string]any{}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	res, err := ProcessIncomingArticle(context.Background(), client, nil, IngestedArticle{
		Title:      "Deuxième dépêche sur les jets privés des milliardaires",
		Content:    "Un nouvel article reprend le même angle fiscal déjà couvert ce matin.",
		SourceName: "Humanite",
		TrustScore: 9,
		PubDate:    time.Now().UTC(),
	}, TriageOptions{
		SkipEmbedding: true,
		EvaluateFn: func(ctx context.Context, input string, taxonomies map[string]string, hasThread, inCooldown bool) (*TriageDecision, error) {
			return &TriageDecision{
				FitsEditorial: true,
				FitsProb:      0.9,
				IsDuplicate:   true,
				DuplicateProb: 0.85,
				Score:         75,
				Action:        "QUEUE_SCHEDULE",
				Geo:           "france",
				Taxonomy:      "FLASH",
				ModelUsed:     "mock",
			}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != "DROP" || res.ThreadID != 0 {
		t.Fatalf("expected DROP with ThreadID=0 for high-confidence duplicate, got %+v", res)
	}
}

func itoa64(v int64) string {
	return strconv.FormatInt(v, 10)
}
