package store

func (c *Client) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS daemon_signals (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			raw_data TEXT,
			final_draft TEXT,
			tags TEXT DEFAULT '[]',
			status TEXT NOT NULL DEFAULT 'INGESTED',
			taxonomy TEXT,
			geo TEXT,
			image_url TEXT,
			published_at TEXT,
			parent_signal_id INTEGER,
			is_update INTEGER DEFAULT 0,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_dsignals_status ON daemon_signals(status)`,
		`CREATE TABLE IF NOT EXISTS daemon_seen_urls (
			url TEXT PRIMARY KEY,
			content_hash TEXT,
			etag TEXT,
			last_modified TEXT,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE TABLE IF NOT EXISTS daemon_publications (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			topic_id INTEGER NOT NULL,
			platform TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'PENDING',
			scheduled_at TEXT NOT NULL,
			published_at TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_dpubs_due ON daemon_publications(status, scheduled_at)`,
		`CREATE TABLE IF NOT EXISTS daemon_source_health (
			url TEXT PRIMARY KEY,
			type TEXT NOT NULL DEFAULT 'RSS',
			source_name TEXT,
			consecutive_failures INTEGER NOT NULL DEFAULT 0,
			last_status TEXT,
			last_error TEXT,
			status TEXT NOT NULL DEFAULT 'HEALTHY',
			last_ok_at TEXT,
			last_check_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE TABLE IF NOT EXISTS daemon_cycles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			started_at TEXT NOT NULL,
			ended_at TEXT,
			duration_ms INTEGER NOT NULL DEFAULT 0,
			source TEXT NOT NULL DEFAULT 'pipeline',
			error TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_dcycles_id ON daemon_cycles(id DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_cycle_steps (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cycle_id INTEGER NOT NULL,
			type TEXT NOT NULL,
			label TEXT NOT NULL,
			status TEXT NOT NULL,
			duration_ms INTEGER NOT NULL DEFAULT 0,
			error TEXT,
			detail TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_dcsteps_cycle ON daemon_cycle_steps(cycle_id)`,
		// Mémoire éditoriale : ce qu'on a publié les N derniers jours (injecté
		// dans l'orchestrateur et la rédaction pour les contradictions/suites).
		`CREATE TABLE IF NOT EXISTS daemon_memoire (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			signal_id INTEGER NOT NULL,
			headline TEXT,
			body TEXT,
			tags TEXT DEFAULT '[]',
			geo TEXT,
			taxonomy TEXT,
			published_at TEXT,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_memoire_pub ON daemon_memoire(published_at)`,
		// Agenda du jour : les décisions de l'orchestrateur à chaque cycle
		// (visibles et contrôlables dans le studio).
		`CREATE TABLE IF NOT EXISTS daemon_orchestration (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cycle_id INTEGER NOT NULL DEFAULT 0,
			signal_id INTEGER NOT NULL,
			decision TEXT NOT NULL,
			taxonomy TEXT,
			geo TEXT,
			angle TEXT,
			reason TEXT,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_orchestration_cycle ON daemon_orchestration(cycle_id)`,
		// Conversations IA persistantes en base (multi-conversations + historique)
		`CREATE TABLE IF NOT EXISTS daemon_chat_sessions (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL DEFAULT 'Nouvelle discussion',
			pipeline_id TEXT NOT NULL DEFAULT 'principal',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE TABLE IF NOT EXISTS daemon_chat_messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			role TEXT NOT NULL,
			content TEXT NOT NULL,
			action TEXT,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_chat_msgs_session ON daemon_chat_messages(session_id, id ASC)`,
		// Dossiers vivants (Story Threads) pour dédoublonnage sémantique + cooldown anti-spam.
		`CREATE TABLE IF NOT EXISTS daemon_story_threads (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			canonical_title TEXT NOT NULL,
			summary TEXT DEFAULT '',
			entities_json TEXT DEFAULT '[]',
			embedding BLOB,
			source_count INTEGER NOT NULL DEFAULT 1,
			distinct_source_count INTEGER NOT NULL DEFAULT 1,
			post_count INTEGER NOT NULL DEFAULT 0,
			event_cluster_id INTEGER,
			last_published_at TEXT,
			cooldown_until TEXT,
			status TEXT NOT NULL DEFAULT 'ACTIVE',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_threads_status ON daemon_story_threads(status, updated_at DESC)`,
		// Méga-événements (Niveau 2 : regroupement de plusieurs threads sous un même événement <= 36h).
		`CREATE TABLE IF NOT EXISTS daemon_event_clusters (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			canonical_title TEXT NOT NULL,
			centroid BLOB,
			article_count INTEGER NOT NULL DEFAULT 0,
			thread_count INTEGER NOT NULL DEFAULT 0,
			draft_count INTEGER NOT NULL DEFAULT 0,
			first_seen_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			last_seen_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			last_draft_at TEXT,
			status TEXT NOT NULL DEFAULT 'ACTIVE',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_event_clusters_status ON daemon_event_clusters(status, last_seen_at DESC)`,
		// Articles individuels rattachés à chaque dossier (comptage réel des médias distincts + fusion/split).
		`CREATE TABLE IF NOT EXISTS daemon_thread_articles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			thread_id INTEGER NOT NULL,
			signal_id INTEGER,
			article_hash TEXT,
			url TEXT,
			source_domain TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL,
			summary TEXT DEFAULT '',
			published_at TEXT,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			FOREIGN KEY (thread_id) REFERENCES daemon_story_threads(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_thread_articles_thread ON daemon_thread_articles(thread_id)`,
		`CREATE INDEX IF NOT EXISTS idx_thread_articles_domain ON daemon_thread_articles(thread_id, source_domain)`,
		`CREATE INDEX IF NOT EXISTS idx_thread_articles_signal ON daemon_thread_articles(signal_id)`,
		// Suivi persistant des quotas quotidiens Gemini par (jour Pacific Time, clé #i, modèle).
		`CREATE TABLE IF NOT EXISTS daemon_quota_usage (
			day TEXT NOT NULL,
			key_index INTEGER NOT NULL,
			model TEXT NOT NULL,
			count INTEGER NOT NULL DEFAULT 0,
			updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			PRIMARY KEY (day, key_index, model)
		)`,
		// Journal structuré unifié des erreurs & anomalies du pipeline (dédupliqué par fingerprint).
		`CREATE TABLE IF NOT EXISTS daemon_errors (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			fingerprint TEXT NOT NULL,
			severity TEXT NOT NULL DEFAULT 'error',
			component TEXT NOT NULL,
			operation TEXT NOT NULL,
			signal_id INTEGER DEFAULT 0,
			model TEXT DEFAULT '',
			key_index INTEGER DEFAULT 0,
			http_status INTEGER DEFAULT 0,
			message TEXT NOT NULL,
			detail TEXT DEFAULT '',
			occurrences INTEGER NOT NULL DEFAULT 1,
			first_seen_at TEXT NOT NULL,
			last_seen_at TEXT NOT NULL,
			resolved INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE INDEX IF NOT EXISTS idx_daemon_errors_open ON daemon_errors(resolved, last_seen_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_daemon_errors_fp ON daemon_errors(fingerprint, resolved, last_seen_at DESC)`,
	}
	for _, s := range stmts {
		if _, err := c.db.Exec(s); err != nil {
			return err
		}
	}
	if err := c.initPersonaBrainSchema(); err != nil {
		return err
	}
	// Fusion des statuts (9 → 5) : VALIDATED est absorbé par DRAFTED, APPROVED
	// par QUEUED, IGNORED rejoint REJECTED. Idempotent (plus de lignes
	// concernées après la première passe).
	for _, s := range []string{
		`UPDATE daemon_signals SET status='DRAFTED' WHERE status='VALIDATED'`,
		`UPDATE daemon_signals SET status='QUEUED' WHERE status='APPROVED'`,
		`UPDATE daemon_signals SET status='REJECTED' WHERE status='IGNORED'`,
		`ALTER TABLE daemon_signals ADD COLUMN parent_signal_id INTEGER`,
		`ALTER TABLE daemon_signals ADD COLUMN is_update INTEGER DEFAULT 0`,
		`ALTER TABLE daemon_seen_urls ADD COLUMN content_hash TEXT`,
		`ALTER TABLE daemon_seen_urls ADD COLUMN etag TEXT`,
		`ALTER TABLE daemon_seen_urls ADD COLUMN last_modified TEXT`,
		`ALTER TABLE daemon_publications ADD COLUMN external_id TEXT`,
		`ALTER TABLE daemon_memoire ADD COLUMN embedding BLOB`,
		`ALTER TABLE daemon_memoire ADD COLUMN thread_id INTEGER`,
		`ALTER TABLE daemon_signals ADD COLUMN thread_id INTEGER`,
		`ALTER TABLE daemon_signals ADD COLUMN triage_action TEXT`,
		`ALTER TABLE daemon_signals ADD COLUMN triage_score REAL DEFAULT 0`,
		`ALTER TABLE daemon_signals ADD COLUMN source_count INTEGER DEFAULT 1`,
		`ALTER TABLE daemon_story_threads ADD COLUMN event_cluster_id INTEGER`,
		`ALTER TABLE daemon_story_threads ADD COLUMN distinct_source_count INTEGER NOT NULL DEFAULT 1`,
		`CREATE INDEX IF NOT EXISTS idx_threads_event_cluster ON daemon_story_threads(event_cluster_id)`,
		`CREATE INDEX IF NOT EXISTS idx_dsignals_thread ON daemon_signals(thread_id)`,
	} {
		// Ignore les erreurs d'ALTER TABLE si les colonnes existent déjà
		_, _ = c.db.Exec(s)
	}
	return nil
}
