// Command daemon is the Go rewrite of the pipeline automation daemon.
//
// It replaces radar_lassez/ (TypeScript). The main pipeline loop runs the
// active nodes continuously (polling interval, default 60s), the publisher loop
// checks due publications every 2 minutes, and an optional weeklyannex loop
// fires only if extra weeklySlots are configured.
//
// Multi-pipeline : le registre daemon/config/pipelines.yaml déclare plusieurs
// instances (chacune avec sa config YAML, sa base SQLite, son port API et son
// planning). Une goroutine par instance = une boucle pipeline + une boucle
// publisher indépendantes, qui peuvent tourner en parallèle.
package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "modernc.org/sqlite"

	"github.com/Flayrox/lassez.fr/daemon/internal/api"
	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/discordbot"
	"github.com/Flayrox/lassez.fr/daemon/internal/logger"
	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"github.com/Flayrox/lassez.fr/daemon/internal/pipeline"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
	"github.com/Flayrox/lassez.fr/daemon/internal/weeklyannex"
)

func main() {
	// -once : exécute un cycle complet (pipeline + publisher) de chaque
	// instance active puis sort. -config : chemin du YAML de configuration
	// (n'agit que sur l'instance unique historique).
	once := flag.Bool("once", false, "exécuter un seul cycle et sortir")
	configPath := flag.String("config", "config/config.yaml", "chemin du fichier de configuration YAML")
	flag.Parse()

	// Chemins canoniques : tout est résolu depuis le dossier du daemon
	// (détecté via le binaire ou $DAEMON_ROOT), indépendant du répertoire
	// de lancement — config, données, logs et .env pointent toujours au bon
	// endroit, qu'on démarre de la racine du repo ou de daemon/.
	daemonRoot := daemonDir()
	repoRoot := filepath.Dir(daemonRoot)
	logDir := filepath.Join(daemonRoot, "logs")

	loadEnv(repoRoot)

	// ── Registre multi-instances ──
	pipelinesPath := resolvePath(daemonRoot, "config/pipelines.yaml")
	metas, err := config.LoadPipelines(pipelinesPath)
	if err != nil {
		log.Fatalf("[Daemon] 💥 Registre pipelines illisible : %v", err)
	}
	// Compat : -config ne s'applique qu'à l'instance unique historique.
	if len(metas) == 1 && *configPath != "config/config.yaml" {
		metas[0].ConfigPath = *configPath
	}

	// Logger global : les log.Printf des nœuds (process-wide) fan-out vers
	// toutes les instances pour que chaque fichier daemon-<id>.log soit complet.
	fan := &logFan{}

	if *once {
		for _, m := range metas {
			if !m.Enabled {
				continue
			}
			inst := newInstance(m, metas, daemonRoot, repoRoot, logDir, fan)
			if err := inst.runCycle(); err != nil {
				fmt.Printf("[%s] ❌ Erreur critique pipeline : %v\n", m.Name, err)
			}
			recordPublisherRun(inst.client, time.Now())
			inst.close()
		}
		return
	}

	// Arrêt propre sur SIGTERM/SIGINT (PM2).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// Une goroutine par instance active — les pipelines tournent en parallèle.
	var instances []*instance
	for _, m := range metas {
		if !m.Enabled {
			continue
		}
		inst := newInstance(m, metas, daemonRoot, repoRoot, logDir, fan)
		instances = append(instances, inst)
		inst.run(ctx)
	}

	<-ctx.Done()
	log.Println("🛑 Signal reçu, arrêt propre du démon...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for _, inst := range instances {
		inst.shutdown(shutdownCtx)
	}
	api.CloseCachedDBs()
	fan.closeAll()
}

// ── Une instance de pipeline ────────────────────────────────────────────────

type instance struct {
	meta           config.PipelineMeta
	dbPath         string
	client         *store.Client
	resolver       *config.Resolver
	log            *logger.Logger
	httpServer     *http.Server
	trigger        chan struct{}
	publishTrigger chan struct{}
	events         *api.EventHub
}

func newInstance(m config.PipelineMeta, all []config.PipelineMeta, daemonRoot, repoRoot, logDir string, fan *logFan) *instance {
	cfgPath := resolvePath(daemonRoot, m.ConfigPath)

	// Resolver : chaque instance lit SA config YAML.
	resolver := config.NewResolverFromProvider(config.FileProvider(cfgPath))

	// Base SQLite : chaque instance a SA base. dbPath est relatif au dossier
	// du daemon (../data/pipeline.db = <projet>/data/pipeline.db).
	dbPath := m.DBPath
	if dbPath == "" {
		dbPath = "../data/pipeline.db"
	}
	if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join(daemonRoot, dbPath)
	}
	if p := os.Getenv("PIPELINE_DB_PATH"); p != "" && (m.ID == "principal" || m.Port == 4406 || m.Port == 0) {
		dbPath = p
	}
	client, err := store.NewLocal(dbPath, func() (map[string]any, error) {
		return resolver.Settings()
	})
	if err != nil {
		log.Fatalf("[Daemon:%s] 💥 SQLite indisponible (%s) : %v", m.ID, dbPath, err)
	}
	nodes.AttachQuotaStore(client)
	nodes.AttachErrorStore(client)

	// Logger : fichier dédié par instance (logs/daemon-<id>.log).
	resolver.Invalidate()
	settings, _ := resolver.Settings()
	logOpts := logger.Options{
		Level:    settingString(settings, "logLevel", "INFO"),
		Filename: "daemon-" + m.ID + ".log",
	}
	instanceLogger, err := logger.New(logDir, logOpts)
	if err != nil {
		log.Printf("[Daemon:%s] ⚠️ Logger fichier indisponible: %v", m.ID, err)
	}
	fan.add(instanceLogger)
	log.SetOutput(fan)
	log.SetFlags(0)

	inst := &instance{
		meta:           m,
		dbPath:         dbPath,
		client:         client,
		resolver:       resolver,
		log:            instanceLogger,
		trigger:        make(chan struct{}, 1),
		publishTrigger: make(chan struct{}, 1),
	}

	// API HTTP de La Planque : un port par instance.
	{
		addr := listenAddr(m.Port)
		requireAuth := isNonLoopbackAddr(addr) || isProductionEnv()
		if requireAuth && strings.TrimSpace(os.Getenv("DAEMON_API_TOKEN")) == "" {
			log.Fatalf("[Daemon:%s] 💥 Refus de démarrer : bind non-loopback ou production (%s) sans DAEMON_API_TOKEN.", m.ID, addr)
		}
		srv := api.New(client, cfgPath, resolver)
		srv.Trigger = inst.trigger
		srv.PublishTrigger = inst.publishTrigger
		srv.LogPath = filepath.Join(logDir, "daemon-"+m.ID+".log")
		srv.Pipelines = all
		srv.RequireAuth = requireAuth
		inst.events = srv.Events
		httpSrv := &http.Server{
			Addr:              addr,
			Handler:           srv.Handler(),
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       30 * time.Second,
			WriteTimeout:      0, // SSE-safe
			IdleTimeout:       120 * time.Second,
		}
		inst.httpServer = httpSrv
		go func() {
			log.Printf("[Daemon:%s] API studio sur %s (signaux : %s)", m.ID, addr, dbPath)
			if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("[Daemon:%s] 💥 Impossible de joindre le studio : écoute sur %s échouée (%v).", m.ID, addr, err)
			}
		}()
	}

	instanceLogger.Info("Daemon", "==========================================")
	instanceLogger.Info("Daemon", "   L'ASSEZ — PIPELINE "+strings.ToUpper(m.Name)+" (Go)")
	instanceLogger.Info("Daemon", "==========================================")
	instanceLogger.Info("Daemon", "[Daemon] Stockage : "+client.BaseURL())
	instanceLogger.Info("Daemon", "[Daemon] Journalisation : niveau="+logOpts.Level+" (daemon-"+m.ID+".log)")

	return inst
}

// run — les boucles autonomes de l'instance (pipeline + publisher + maintenance).
func (inst *instance) run(ctx context.Context) {
	// Purge périodique des vieux journaux (rétention système).
	go safeRun("pruneLogsLoop:"+inst.meta.ID, inst.log, func() {
		pruneLogsLoop(ctx, inst.client, inst.dbPath, inst.resolver, inst.log)
	})

	// Sauvegarde quotidienne à chaud SQLite (VACUUM INTO, 7 derniers jours).
	go safeRun("backupLoop:"+inst.meta.ID, inst.log, func() {
		backupLoop(ctx, inst.dbPath, inst.log)
	})

	// 1. Boucle principale (ingestion réactive & détection d'actualités/updates).
	//    Un scan manuel (POST /api/scan du studio) réveille l'attente immédiatement.
	go safeRun("pipelineLoop:"+inst.meta.ID, inst.log, func() {
		for {
			settings, _ := inst.resolver.Settings()
			pollDelay, label := computePollDelay(settings, time.Now())
			inst.log.Info("Daemon", label)

			timer := time.NewTimer(pollDelay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-inst.trigger:
				timer.Stop()
				inst.log.Info("Daemon", "⚡ Scan manuel demandé par le studio — cycle immédiat.")
			case <-timer.C:
			}

			if err := inst.runCycle(); err != nil {
				inst.log.Error("Daemon", "❌ Erreur critique dans le pipeline : "+err.Error())
				nodes.ReportError(nodes.ErrorEvent{
					Severity:  "error",
					Component: "pipeline",
					Operation: "cycle_error",
					Err:       err,
				})
			}
		}
	})

	// 1b. Pipeline annexe optionnelle (weeklySlots) — complètement séparée
	//     du cycle principal. Inerte tant que weeklySlots est vide.
	go safeRun("weeklyAnnex:"+inst.meta.ID, inst.log, func() {
		weeklyannex.Start(ctx, inst.resolver, inst.log, func(label string) {
			inst.log.Info("Annexe", "📅 Déclenchement créneau annexe : "+label)
			select {
			case inst.trigger <- struct{}{}:
			default:
			}
		})
	})

	// 1c. Backfill des embeddings manquants (corrections & posts modèles), bot Discord et santé des tokens.
	go safeRun("correctionsBackfill:"+inst.meta.ID, inst.log, func() {
		if n, err := nodes.BackfillMissingCorrectionEmbeddings(ctx, inst.client, inst.resolver); err != nil {
			inst.log.Warn("Corrections", "⚠️ Backfill embeddings : "+err.Error())
		} else if n > 0 {
			inst.log.Info("Corrections", fmt.Sprintf("🧠 %d vecteur(s) manquant(s) calculé(s).", n))
		}
		if n, err := nodes.BackfillMissingPositiveExampleEmbeddings(ctx, inst.client, inst.resolver); err != nil {
			inst.log.Warn("Modèles", "⚠️ Backfill embeddings : "+err.Error())
		} else if n > 0 {
			inst.log.Info("Modèles", fmt.Sprintf("⭐ %d post(s) modèle(s) vectorisé(s).", n))
		}
	})
	if tok := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN")); tok != "" {
		go safeRun("discordBot:"+inst.meta.ID, inst.log, func() {
			err := discordbot.Start(ctx, discordbot.Config{
				Token:          tok,
				FeedChannelID:  strings.TrimSpace(os.Getenv("DISCORD_CHANNEL_ID")),
				DeskChannelID:  strings.TrimSpace(os.Getenv("DISCORD_DESK_CHANNEL_ID")),
				TechChannelID:      strings.TrimSpace(os.Getenv("DISCORD_TECH_CHANNEL_ID")),
				MediaBankChannelID: strings.TrimSpace(os.Getenv("DISCORD_MEDIA_BANK_CHANNEL_ID")),
				Trigger:            inst.trigger,
				PublishTrigger: inst.publishTrigger,
			}, inst.client, inst.resolver)
			if err != nil {
				inst.log.Warn("DiscordBot", "⚠️ "+err.Error())
			}
		})
	}
	go safeRun("tokenHealthMonitor:"+inst.meta.ID, inst.log, func() {
		nodes.RunTokenHealthMonitor(ctx, inst.resolver)
	})
	go safeRun("radarBrainLoop:"+inst.meta.ID, inst.log, func() {
		lastBrain := time.Time{}
		for {
			radarMins := 30
			brainMins := 120
			if v := inst.resolver.GetEffectiveParam("radar", "intervalMinutes", float64(30)); v != nil {
				if n, ok := v.(float64); ok && n >= 2 {
					radarMins = int(n)
				}
			}
			if v := inst.resolver.GetEffectiveParam("radar", "brainIntervalMinutes", float64(120)); v != nil {
				if n, ok := v.(float64); ok && n >= 15 {
					brainMins = int(n)
				}
			}
			func() {
				defer recoverAndLog("radarTick:"+inst.meta.ID, inst.log)
				if _, err := nodes.RunRadarIngestion(ctx, inst.client, inst.resolver); err != nil {
					inst.log.Warn("Radar", "⚠️ "+err.Error())
				}
				if lastBrain.IsZero() || time.Since(lastBrain) >= time.Duration(brainMins)*time.Minute {
					lastBrain = time.Now()
					if rep, err := nodes.RunDeskBrain(ctx, inst.client, inst.resolver); err != nil {
						inst.log.Warn("DeskBrain", "⚠️ "+err.Error())
					} else if rep != nil {
						inst.log.Info("DeskBrain", fmt.Sprintf("🧠 %d obs · %d nouvelle(s) tâche(s) · %d exécutée(s)",
							len(rep.Observations), len(rep.NewWatchTasks), rep.TasksExecuted))
					}
				}
			}()
			// Jitter aléatoire ±25% (ex: 23 à 37 min pour 30 min) pour éviter les appels mécaniques.
			baseWait := time.Duration(radarMins) * time.Minute
			jitterSpan := baseWait / 2
			jitterOffset := time.Duration(rand.Int63n(int64(jitterSpan)+1)) - (baseWait / 4)
			t := time.NewTimer(baseWait + jitterOffset)
			select {
			case <-ctx.Done():
				t.Stop()
				return
			case <-t.C:
			}
		}
	})

	// 2. Boucle publisher (tour de contrôle) toutes les 2 minutes + heartbeat.
	go safeRun("publisherLoop:"+inst.meta.ID, inst.log, func() {
		for {
			func() {
				defer recoverAndLog("publisherCycle:"+inst.meta.ID, inst.log)
				pubStart := time.Now()
				pubErr := nodes.RunPublisher(inst.client, inst.resolver)
				nodes.RecordBrickRun("publisher", "Publisher", pubErr, time.Since(pubStart))
				recordPublisherRun(inst.client, pubStart)
				if pubErr != nil {
					inst.log.Error("Daemon", "❌ Erreur dans la boucle Publisher : "+pubErr.Error())
				}

				// Heartbeat : rafraîchit updatedAt.
				if err := inst.client.UpdateSettings(map[string]any{"updatedAt": time.Now().UTC().Format(time.RFC3339)}); err != nil {
					inst.log.Warn("Daemon", "⚠️ Heartbeat updatedAt : "+err.Error())
				}
				inst.resolver.Invalidate()
			}()

			timer := time.NewTimer(2 * time.Minute)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-inst.publishTrigger:
				timer.Stop()
				inst.log.Info("Daemon", "⚡ Réveil immédiat Publisher (breaking news validée).")
			case <-timer.C:
			}
		}
	})
}

func computePollDelay(settings map[string]any, _ time.Time) (time.Duration, string) {
	pollDelay := 60 * time.Second
	if settings != nil {
		if v, ok := settings["scrapingInterval"].(float64); ok && v > 0 {
			pollDelay = time.Duration(v * float64(time.Minute))
			if pollDelay < 10*time.Second {
				pollDelay = 10 * time.Second
			}
		}
	}
	return pollDelay, fmt.Sprintf("⚡ Veille continue active — cycle toutes les %v.", pollDelay)
}

func safeRun(label string, logInst *logger.Logger, fn func()) {
	defer recoverAndLog(label, logInst)
	fn()
}

func recoverAndLog(label string, logInst *logger.Logger) {
	if r := recover(); r != nil {
		msg := fmt.Sprintf("💥 Panic récupérée dans %s : %v\n%s", label, r, debug.Stack())
		if logInst != nil {
			logInst.Error("Daemon", msg)
		} else {
			log.Println(msg)
		}
	}
}

// runCycle — un passage complet du moteur temps réel v2 de l'instance.
func (inst *instance) runCycle() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic dans runCycle (%s) : %v", inst.meta.ID, r)
			if inst.log != nil {
				inst.log.Error("Daemon", fmt.Sprintf("💥 %v\n%s", err, debug.Stack()))
			}
		}
	}()
	var emitFn func(nodes.TriageEvent)
	if inst.events != nil {
		emitFn = inst.events.Publish
	}
	return pipeline.RunCycleWithOptions(inst.client, inst.resolver, inst.log, pipeline.CycleOptions{
		PublishTrigger: inst.publishTrigger,
		Emit:           emitFn,
	})
}

func (inst *instance) shutdown(ctx context.Context) {
	if inst.httpServer != nil {
		if err := inst.httpServer.Shutdown(ctx); err != nil && inst.log != nil {
			inst.log.Warn("Daemon", "⚠️ Arrêt HTTP : "+err.Error())
		}
	}
	inst.close()
}

func (inst *instance) close() {
	if inst.client != nil {
		_ = inst.client.Close()
	}
	if inst.log != nil {
		inst.log.Close()
	}
}

func isProductionEnv() bool {
	for _, key := range []string{"APP_ENV", "LASSEZ_ENV"} {
		if strings.EqualFold(strings.TrimSpace(os.Getenv(key)), "production") {
			return true
		}
	}
	return false
}

func isNonLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return true
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return true // ":4406" binds all interfaces
	}
	if strings.EqualFold(host, "localhost") {
		return false
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		return true
	}
	return !ip.IsLoopback()
}

// listenAddr — port de l'API de l'instance. Défaut strictement loopback (127.0.0.1).
// Pour l'instance historique :4406, on respecte STUDIO_API_ADDR / DAEMON_PORT.
func listenAddr(port int) string {
	if port == 0 || port == 4406 {
		if addr := os.Getenv("STUDIO_API_ADDR"); addr != "" {
			return addr
		}
		if p := os.Getenv("DAEMON_PORT"); p != "" {
			return "127.0.0.1:" + p
		}
		return "127.0.0.1:4406"
	}
	return "127.0.0.1:" + strconv.Itoa(port)
}

// ── Fan-out des log.Printf des nœuds vers tous les logger d'instances ──────

type logFan struct {
	mu      sync.Mutex
	loggers []*logger.Logger
}

func (f *logFan) add(l *logger.Logger) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if l != nil {
		f.loggers = append(f.loggers, l)
	}
}

// Write (io.Writer) — chaque ligne log.Printf est dupliquée vers toutes les
// instances : chaque daemon-<id>.log garde la trace complète de ses nœuds.
func (f *logFan) Write(p []byte) (int, error) {
	line := strings.TrimRight(string(p), "\n")
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, l := range f.loggers {
		if line != "" {
			l.Stdout(line)
		}
	}
	return len(p), nil
}

func (f *logFan) closeAll() {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, l := range f.loggers {
		l.Close()
	}
	f.loggers = nil
}

var _ io.Writer = (*logFan)(nil)

// ── Helpers partagés ────────────────────────────────────────────────────────

// formatMinutes affiche un délai en minutes (arrondi à la minute).
func formatMinutes(d time.Duration) string {
	return fmt.Sprintf("%d", int(d.Minutes()))
}

// recordPublisherRun — enregistre une diffusion publisher comme un cycle à
// part (étape unique « Publié ») pour l'historique « Suivi » du studio.
func recordPublisherRun(client *store.Client, start time.Time) {
	cycleID, err := client.StartCycle("publisher")
	if err != nil {
		return
	}
	dur := time.Since(start)
	client.RecordCycleStep(cycleID, "publisher", "Publié", "ok", dur, "", "diffusion qoe.fi / Discord / X")
	client.EndCycle(cycleID, nil, dur)
}

// pruneLogsLoop supprime périodiquement les vieux journaux (plus vieux que
// logRetentionDays, 0 = jamais). Lit les réglages à chaque passage pour
// prendre en compte un changement sans redémarrage.
func pruneLogsLoop(ctx context.Context, client *store.Client, dbPath string, resolver *config.Resolver, loggerInstance *logger.Logger) {
	prune := func() {
		settings, err := resolver.Settings()
		if err != nil || settings == nil {
			return
		}
		days := int(toFloat(settings["logRetentionDays"]))
		if days <= 0 {
			return
		}
		cutoff := time.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour)
		if err := client.PruneLogs(cutoff); err != nil {
			loggerInstance.Warn("Daemon", "⚠️ Purge des logs échouée : "+err.Error())
		}
		if dbPath != "" {
			if err := pruneOldSQLiteRows(dbPath, cutoff); err != nil {
				loggerInstance.Warn("Daemon", "⚠️ Purge SQLite échouée : "+err.Error())
			} else {
				loggerInstance.Info("Daemon", fmt.Sprintf("🧹 Purge des journaux antérieurs à %s effectuée.", cutoff.Format("2006-01-02")))
			}
		}
		resolver.Invalidate()
	}

	// Première purge au démarrage, puis toutes les 6 heures.
	prune()
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			prune()
		}
	}
}

func pruneOldSQLiteRows(dbPath string, cutoff time.Time) error {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	_, _ = db.Exec(`PRAGMA busy_timeout=5000;`)
	ts := cutoff.UTC().Format(time.RFC3339)
	_, _ = db.Exec(`DELETE FROM daemon_cycle_steps WHERE cycle_id IN (SELECT id FROM daemon_cycles WHERE started_at < ?)`, ts)
	_, _ = db.Exec(`DELETE FROM daemon_cycles WHERE started_at < ?`, ts)
	_, _ = db.Exec(`DELETE FROM daemon_orchestration WHERE created_at < ?`, ts)
	return nil
}

// backupLoop réalise une sauvegarde à chaud SQLite quotidienne (VACUUM INTO)
// dans <dbDir>/backups/, en conservant les 7 dernières copies.
func backupLoop(ctx context.Context, dbPath string, logInst *logger.Logger) {
	if dbPath == "" {
		return
	}
	runBackup := func() {
		if err := performSQLiteBackup(dbPath, 7); err != nil {
			if logInst != nil {
				logInst.Warn("Daemon", "⚠️ Sauvegarde SQLite échouée : "+err.Error())
			}
		} else if logInst != nil {
			logInst.Info("Daemon", "💾 Sauvegarde SQLite à chaud effectuée.")
		}
	}

	// Sauvegarde initiale au démarrage (non bloquante car dans sa goroutine).
	runBackup()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runBackup()
		}
	}
}

func performSQLiteBackup(dbPath string, keep int) error {
	if _, err := os.Stat(dbPath); err != nil {
		return err
	}
	backupDir := filepath.Join(filepath.Dir(dbPath), "backups")
	if err := os.MkdirAll(backupDir, 0o700); err != nil {
		return err
	}
	base := strings.TrimSuffix(filepath.Base(dbPath), filepath.Ext(dbPath))
	dst := filepath.Join(backupDir, fmt.Sprintf("%s-%s.db", base, time.Now().UTC().Format("2006-01-02-150405")))

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	_, _ = db.Exec(`PRAGMA busy_timeout=5000;`)
	escaped := strings.ReplaceAll(dst, "'", "''")
	if _, err := db.Exec(`VACUUM INTO '` + escaped + `'`); err != nil {
		_ = os.Remove(dst)
		return err
	}
	_ = os.Chmod(dst, 0o600)

	// Rétention : garder uniquement les `keep` sauvegardes les plus récentes.
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		return nil
	}
	prefix := base + "-"
	var matches []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), prefix) && strings.HasSuffix(e.Name(), ".db") {
			matches = append(matches, filepath.Join(backupDir, e.Name()))
		}
	}
	sort.Strings(matches)
	if len(matches) > keep {
		for _, old := range matches[:len(matches)-keep] {
			_ = os.Remove(old)
		}
	}
	return nil
}

// settingString lit une valeur texte d'un map de réglages (avec défaut).
func settingString(settings map[string]any, key, def string) string {
	if settings == nil {
		return def
	}
	if v, ok := settings[key].(string); ok && v != "" {
		return v
	}
	return def
}

// toFloat convertit une valeur numérique (int, float64, string) en float64.
func toFloat(v any) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case float32:
		return float64(n)
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case string:
		f, _ := strconv.ParseFloat(n, 64)
		return f
	default:
		return 0
	}
}

// loadEnv charge le .env à la racine du repo (les secrets y vivent :
// GEMINI_API_KEY, DISCORD_WEBHOOK_URL…).
func loadEnv(repoRoot string) {
	_ = godotenv.Load(filepath.Join(repoRoot, ".env"))
}

// daemonDir retourne le dossier canonique du daemon (celui qui contient
// config/config.yaml). Priorité : $DAEMON_ROOT, puis le dossier du binaire
// compilé (daemon/bin/daemon → daemon/), puis le répertoire courant.
func daemonDir() string {
	if r := os.Getenv("DAEMON_ROOT"); r != "" {
		return r
	}
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		candidates = append(candidates, d, filepath.Dir(d))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "config", "config.yaml")); err == nil {
			return c
		}
	}
	if len(candidates) > 0 {
		return candidates[len(candidates)-1]
	}
	return "."
}

// resolvePath rend un chemin absolu contre root quand il est relatif.
func resolvePath(root, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}
