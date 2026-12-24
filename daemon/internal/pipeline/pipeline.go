// Package pipeline — cœur de L'Assez : orchestre un cycle complet du pipeline
// d'automatisation (le daemon Go).
//
// Flot explicite (6 nœuds, 2 boucles) :
//
//	Boucle principale (tous les X min) : ingestion → dedup → research → editor → media
//	Boucle publisher (toutes les 2 min) : diffusion qoe.fi / Discord / X / Bluesky (hors cycle)
//
// Le graphe actif des nœuds est pilotable depuis config.yaml (section pipeline,
// éditée via le Studio) : un nœud désactivé est simplement sauté. C'est ce qui
// rend la pipeline modulaire sans redéployer. Fallback = défauts si graph vide.
package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/logger"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
	"github.com/Flayrox/lassez.fr/daemon/internal/watcher"
)

// CycleOptions relie le cycle temps réel au hub SSE et au réveil immédiat du Publisher.
type CycleOptions struct {
	PublishTrigger chan struct{}
	Emit           func(nodes.TriageEvent)
}

// NodeType — identifiant explicite d'un nœud (utilisé dans pipelineGraphJson.nodes[].type)
const (
	NodeIngestion    = "ingestion"
	NodeDedup        = "dedup"
	NodeOrchestrator = "orchestrator"
	NodeResearch     = "research"
	NodeEditor       = "editor"
	NodeMedia        = "media"
	// publisher est hors cycle (boucle séparée daemon/cmd/daemon/main.go)
)

// NodeMeta — métadonnées affichées dans le studio Vue (studio.lassez.fr)
type NodeMeta struct {
	Type        string `json:"type"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Order       int    `json:"order"`
}

var NodeCatalog = []NodeMeta{
	{Type: NodeIngestion, Label: "Ingestion", Description: "RSS conditionnel HTTP 304 (ETag / Last-Modified)", Order: 1},
	{Type: NodeDedup, Label: "Dédoublonnage", Description: "Embeddings vectoriels + regroupement par dossier (story_threads)", Order: 2},
	{Type: NodeOrchestrator, Label: "Orchestrateur", Description: "Compatibilité legacy (désactivé dans pipeline v2)", Order: 3},
	{Type: NodeResearch, Label: "Tri v2", Description: "Decision 2 + scoring calibré (seuil 46) + staging", Order: 4},
	{Type: NodeEditor, Label: "Editorialist", Description: "Rédaction Gemini (Hydrogen → Helium → 3.8 Flash) + hygiène", Order: 5},
	{Type: NodeMedia, Label: "Media", Description: "Sourcing visuel multi-sources + banque d'images + vision", Order: 6},
}

// defaultActiveNodes = graphe par défaut si aucun JSON en DB
var defaultActiveNodes = map[string]bool{
	NodeIngestion:    true,
	NodeDedup:        true,
	NodeOrchestrator: false, // opt-in : remplace le Tri quand il est activé
	NodeResearch:     true,  // repli automatique si l'orchestrateur est désactivé/échoue
	NodeEditor:       true,
	NodeMedia:        true,
}

// ActiveNodes reads the pipelineGraphJson setting and returns the set of
// enabled node types. Falls back to the defaults on missing/invalid graph.
func ActiveNodes(resolver *config.Resolver) map[string]bool {
	active := map[string]bool{}
	for k, v := range defaultActiveNodes {
		active[k] = v
	}

	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return active
	}
	graphStr, _ := settings["pipelineGraphJson"].(string)
	if strings.TrimSpace(graphStr) == "" || graphStr == "{}" || graphStr == "[]" {
		return active
	}

	var graph struct {
		Nodes []struct {
			Type    string `json:"type"`
			Enabled *bool  `json:"enabled"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(graphStr), &graph); err != nil {
		return active
	}
	if len(graph.Nodes) == 0 {
		return active
	}

	// Replace the default set with the graph's node list. Un nœud est actif
	// sauf si son champ "enabled" est explicitement à false (l'éditeur visuel
	// du graphe permet de désactiver un nœud sans perdre ses réglages).
	active = map[string]bool{}
	for _, n := range graph.Nodes {
		if n.Type == "" {
			continue
		}
		if n.Enabled != nil && !*n.Enabled {
			continue
		}
		active[n.Type] = true
	}
	return active
}

// RunCycle — exécute 1 cycle complet sans hub SSE externe (CLI -once / compat).
func RunCycle(client *store.Client, resolver *config.Resolver, log *logger.Logger) error {
	return RunCycleWithOptions(client, resolver, log, CycleOptions{})
}

// RunCycleWithOptions — moteur temps réel v2 :
//  1. Collecte conditionnelle HTTP 304 (watcher.FetchFeedConditional)
//  2. Entonnoir v2 (embeddings SQLite + story_threads + Decision 2 / fallback)
//  3. Rédaction (RESEARCHED → DRAFTED)
//  4. Visuels (DRAFTED → PENDING) + réveil Publisher
func RunCycleWithOptions(client *store.Client, resolver *config.Resolver, log *logger.Logger, opts CycleOptions) error {
	active := ActiveNodes(resolver)
	log.Info("Daemon", "🚀 Démarrage cycle pipeline v2 — actifs: "+strings.Join(activeList(active), ", "))

	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return fmt.Errorf("les paramètres globaux sont introuvables")
	}

	modelFlash := strVal(settings["aiModelFlash"], "gemini-decision-2")
	modelPro := strVal(settings["aiModelPro"], "gemini-4-hydrogen")
	log.Info("Daemon", fmt.Sprintf("🧠 Modèles IA : %s (Tri v2) / %s (Rédaction)", modelFlash, modelPro))

	cycleStart := time.Now()
	cycleID, _ := client.StartCycle("pipeline-v2")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	var articles []nodes.IngestedArticle
	if active["ingestion"] {
		log.Info("Node 1", "📡 Veille RSS conditionnelle (ETag / HTTP 304)...")
		start := time.Now()
		fetched, notMod, fetchErr := fetchConditionalRSS(ctx, client, resolver)
		nodes.RecordBrickRun(NodeIngestion, "Ingestion v2", fetchErr, time.Since(start))
		client.RecordCycleStep(cycleID, NodeIngestion, "Aspiré", stepStatus(fetchErr), time.Since(start), errMsg(fetchErr),
			fmt.Sprintf("%d nouveau%s (%d en 304)", len(fetched), plural(len(fetched)), notMod))
		if fetchErr != nil {
			log.Error("Node 1", "❌ Erreur veille RSS: "+fetchErr.Error())
		}
		articles = fetched
	} else {
		client.RecordCycleStep(cycleID, NodeIngestion, "Aspiré", "skipped", 0, "", "étape désactivée")
		log.Info("Daemon", "⏭️ Nœud Collecte désactivé. Étape ignorée.")
	}

	keptCount := 0
	initialStatus := ""
	if active["editor"] {
		initialStatus = "RESEARCHED"
	}
	if len(articles) > 0 {
		log.Info("Node 1", fmt.Sprintf("%d nouvelle(s) dépêche(s) détectée(s).", len(articles)))
		if active["dedup"] || active["research"] {
			log.Info("Node 2", "🧠 Entonnoir temps réel v2 (vecteurs + Decision 2 + Sujets suivis)...")
			start := time.Now()
			var triageErr error
			dropped, merged, staged := 0, 0, 0
			for _, art := range articles {
				res, err := nodes.ProcessIncomingArticle(ctx, client, resolver, art, nodes.TriageOptions{
					DecisionModel:  modelFlash,
					PublishTrigger: opts.PublishTrigger,
					Emit:           opts.Emit,
					InitialStatus:  initialStatus,
				})
				if err != nil {
					triageErr = err
					log.Error("Node 3", fmt.Sprintf("❌ Tri v2 « %s » : %v", art.Title, err))
					continue
				}
				switch res.Action {
				case "DROP":
					dropped++
				case "MERGE_SILENT":
					merged++
				default:
					if res.Staged {
						staged++
					} else {
						keptCount++
					}
				}
			}
			nodes.RecordBrickRun(NodeResearch, "Tri v2", triageErr, time.Since(start))
			summary := fmt.Sprintf("%d gardé%s · %d staging · %d doublon%s · %d écarté%s",
				keptCount, plural(keptCount), staged, merged, plural(merged), dropped, plural(dropped))
			client.RecordCycleStep(cycleID, NodeResearch, "Trié", stepStatus(triageErr), time.Since(start), errMsg(triageErr), summary)
			log.Info("Node 3", "✅ "+summary)
		}
	} else if active["ingestion"] {
		log.Info("Node 1", "ℹ️ Aucune nouvelle dépêche (flux inchangés / 304).")
	}

	// Passe de promotion STAGING (dossiers >= 2 médias distincts ou >= 10 min).
	if promoted, pErr := nodes.PromoteStagedThreads(client, resolver, nodes.TriageOptions{
		InitialStatus:  initialStatus,
		PublishTrigger: opts.PublishTrigger,
		Emit:           opts.Emit,
	}); pErr != nil {
		log.Error("Node 3", "❌ Promotion STAGING: "+pErr.Error())
	} else if promoted > 0 {
		keptCount += promoted
		log.Info("Node 3", fmt.Sprintf("⏩ %d dossier%s STAGING promu%s vers %s.", promoted, plural(promoted), plural(promoted), map[bool]string{true: initialStatus, false: "PENDING"}[initialStatus != ""]))
	}

	if active["editor"] {
		log.Info("Node 4", "✍️ Rédaction (Editorialist)...")
		start := time.Now()
		err := nodes.RunEditorialist(client, resolver)
		nodes.RecordBrickRun(NodeEditor, "Editorialist", err, time.Since(start))
		client.RecordCycleStep(cycleID, NodeEditor, "Rédigé", stepStatus(err), time.Since(start), errMsg(err), "articles rédigés")
		if err != nil {
			log.Error("Node 4", "❌ Erreur rédaction: "+err.Error())
		}
	}

	if active["media"] {
		log.Info("Node 5", "📸 Assignation visuelle (Media)...")
		start := time.Now()
		err := nodes.RunMedia(client, resolver)
		nodes.RecordBrickRun(NodeMedia, "Média", err, time.Since(start))
		client.RecordCycleStep(cycleID, NodeMedia, "Illustré", stepStatus(err), time.Since(start), errMsg(err), "visuels assignés")
		if err != nil {
			log.Error("Node 5", "❌ Erreur media: "+err.Error())
		}
	}

	if keptCount > 0 && opts.PublishTrigger != nil {
		select {
		case opts.PublishTrigger <- struct{}{}:
		default:
		}
	}

	nodes.RecordCycleDone(nil, time.Since(cycleStart))
	client.EndCycle(cycleID, nil, time.Since(cycleStart))
	log.Success("Daemon", "✅ Cycle pipeline v2 terminé.")
	return nil
}

// fetchConditionalRSS interroge les sources actives en parallèle avec ETag / HTTP 304.
func fetchConditionalRSS(ctx context.Context, client *store.Client, resolver *config.Resolver) ([]nodes.IngestedArticle, int, error) {
	sources, err := client.GetActiveSources()
	if err != nil {
		return nil, 0, err
	}
	if len(sources) == 0 {
		return nil, 0, nil
	}

	lookbackHours := 12.0
	if v, ok := resolver.GetEffectiveParam("ingestion", "rss_lookback_hours", float64(12)).(float64); ok && v > 0 {
		lookbackHours = v
	}
	maxArticles := 30
	if v, ok := resolver.GetEffectiveParam("ingestion", "maxArticles", nil).(float64); ok && v > 0 {
		maxArticles = int(v)
	} else if v, ok := resolver.GetEffectiveParam("ingestion", "max_articles_per_scan", nil).(float64); ok && v > 0 {
		maxArticles = int(v)
	} else if settings, sErr := resolver.Settings(); sErr == nil && settings != nil {
		if v, ok := settings["maxArticles"].(float64); ok && v > 0 {
			maxArticles = int(v)
		}
	}
	concurrency := 5
	if v, ok := resolver.GetEffectiveParam("ingestion", "concurrency", float64(5)).(float64); ok && v > 0 {
		concurrency = int(v)
	}
	cutoff := time.Now().Add(-time.Duration(lookbackHours) * time.Hour)

	var (
		mu          sync.Mutex
		wg          sync.WaitGroup
		sem         = make(chan struct{}, concurrency)
		out         []nodes.IngestedArticle
		notModified int
		firstErr    error
	)

	for _, src := range sources {
		src := src
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			res, err := watcher.FetchFeedConditional(ctx, client, src, nil)
			if err != nil {
				_ = client.RecordSourceHealth(src.URL, src.Type, src.SourceName, false, "ERR", err.Error())
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			statusCode := "200"
			if res.NotModified {
				statusCode = "304"
			}
			_ = client.RecordSourceHealth(src.URL, src.Type, src.SourceName, true, statusCode, "")

			mu.Lock()
			defer mu.Unlock()
			if res.NotModified {
				notModified++
				return
			}
			for _, art := range res.Articles {
				if !art.PubDate.IsZero() && art.PubDate.Before(cutoff) {
					continue
				}
				if len(out) >= maxArticles {
					break
				}
				out = append(out, art)
			}
		}()
	}
	wg.Wait()
	return out, notModified, firstErr
}

func stepStatus(err error) string {
	if err != nil {
		return "error"
	}
	return "ok"
}

func errMsg(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func plural(n int) string {
	if n > 1 {
		return "s"
	}
	return ""
}

func strVal(v any, def string) string {
	if s, ok := v.(string); ok && s != "" {
		return s
	}
	return def
}

// activeList — liste ordonnée des nœuds actifs pour le log
func activeList(active map[string]bool) []string {
	order := []string{NodeIngestion, NodeDedup, NodeOrchestrator, NodeResearch, NodeEditor, NodeMedia}
	var out []string
	for _, n := range order {
		if active[n] {
			out = append(out, n)
		}
	}
	return out
}
