package store

import (
	"database/sql"
	"strings"
	"time"
)

// PersonaMemoryEntry représente un élément du goût / radar humain
// (tweet, RT, réponse, citation, like, feedback positif/négatif de modération).
type PersonaMemoryEntry struct {
	ID           int64  `json:"id"`
	Source       string `json:"source"`        // "x_radar" | "x_archive" | "manual" | "feedback"
	Kind         string `json:"kind"`          // "tweet" | "rt" | "reply" | "quote" | "like" | "positive" | "negative"
	Author       string `json:"author"`        // ex: "xnaowb", "AlertesInfos"
	ExternalID   string `json:"external_id"`   // dédoublonnage strict
	Content      string `json:"content"`       // texte principal enrichi ([CITATION], [SCÈNE VISUELLE])
	QuotedAuthor string `json:"quoted_author"` // auteur du tweet cité si quote-tweet
	QuotedText   string `json:"quoted_text"`   // texte du tweet cité
	MediaURLs    string `json:"media_urls"`    // JSON array d'URLs images/posters vidéo
	MediaCaption string `json:"media_caption"` // description factuelle multimodale (Gemini Vision)
	URL          string `json:"url"`
	PublishedAt  string `json:"published_at"`
	CreatedAt    string `json:"created_at"`
	Embedding    []byte `json:"-"`
}

// Actor représente un compte politique, militant, journaliste, média ou ONG connu du desk.
type Actor struct {
	ID           int64  `json:"id"`
	Handle       string `json:"handle"`
	DisplayName  string `json:"display_name"`
	Role         string `json:"role"` // "député", "ministre", "militant", "journaliste", "média", "ong", "breaking", "boussole"
	Camp         string `json:"camp"` // "gauche_sociale", "macronie_etat", "droite", "extreme_droite", "independant", "ong_syndicat"
	Notes        string `json:"notes"`
	MentionCount int    `json:"mention_count"`
	UpdatedAt    string `json:"updated_at"`
}

// EditorialNote représente une observation méta du Cerveau de Desk réflexif
// (ou le profil éditorial synthétisé de la persona).
type EditorialNote struct {
	ID         int64   `json:"id"`
	Kind       string  `json:"kind"` // "observation" | "persona_profile"
	Title      string  `json:"title"`
	Content    string  `json:"content"`
	Confidence float64 `json:"confidence"`
	CreatedAt  string  `json:"created_at"`
	ExpiresAt  string  `json:"expires_at"`
}

// WatchTask représente une tâche de veille auto-programmée par le Cerveau de Desk.
type WatchTask struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	SearchQuery  string `json:"search_query"`
	Rationale    string `json:"rationale"`
	Status       string `json:"status"` // "ACTIVE" | "DONE" | "EXPIRED"
	Priority     int    `json:"priority"`
	LastRunAt    string `json:"last_run_at"`
	LastFindings string `json:"last_findings"`
	CreatedAt    string `json:"created_at"`
	ExpiresAt    string `json:"expires_at"`
}

// EditorialCorrection représente une correction humaine « Avant / Après »
// utilisée en RAG léger (Top-2 par similarité) pour que le bot apprenne de ses erreurs.
type EditorialCorrection struct {
	ID             int64  `json:"id"`
	SignalID       int64  `json:"signal_id"`
	BeforeHeadline string `json:"before_headline"`
	AfterHeadline  string `json:"after_headline"`
	BeforeBody     string `json:"before_body"`
	AfterBody      string `json:"after_body"`
	Reason         string `json:"reason"`
	Embedding      []byte `json:"-"`
	CreatedAt      string `json:"created_at"`
}

// PositiveExample représente un post validé « ⭐ Post modèle » sur Discord,
// utilisé en Dynamic Few-Shot (Top-2 du même format) pour guider le style du rédacteur.
type PositiveExample struct {
	ID        int64  `json:"id"`
	SignalID  int64  `json:"signal_id"`
	Taxonomy  string `json:"taxonomy"`
	Headline  string `json:"headline"`
	Body      string `json:"body"`
	Embedding []byte `json:"-"`
	CreatedAt string `json:"created_at"`
}

// MediaBankItem représente une image locale vérifiée (uploadée via Discord ou thread dédié)
// utilisée comme source d'illustration prioritaire et réutilisable par le bot.
type MediaBankItem struct {
	ID           int64  `json:"id"`
	Subject      string `json:"subject"`
	Camp         string `json:"camp"`         // "ally" | "opponent" | "neutral"
	ContextTags  string `json:"context_tags"` // tags libres (ex: "meeting foule", "assemblée")
	Mood         string `json:"mood"`         // ex: "souriant", "digne", "crispé", "vide"
	LocalPath    string `json:"local_path"`
	PublicURL    string `json:"public_url"`
	SourceThread string `json:"source_thread"`
	CreatedAt    string `json:"created_at"`
}

var defaultSeedActors = []Actor{
	{Handle: "xnaowb", DisplayName: "Fondateur L'Assez", Role: "boussole", Camp: "gauche_sociale", Notes: "Compte personnel de référence éditoriale"},
	{Handle: "alertesinfos", DisplayName: "AlertesInfos", Role: "breaking", Camp: "independant", Notes: "Compte breaking viral à suivre pour le rythme et la réactivité"},
	{Handle: "mediapart", DisplayName: "Mediapart", Role: "média", Camp: "independant", Notes: "Enquêtes indépendantes, source haute confiance"},
	{Handle: "humanite_fr", DisplayName: "L'Humanité", Role: "média", Camp: "gauche_sociale", Notes: "Quotidien social et politique, source haute confiance"},
	{Handle: "bastamedia", DisplayName: "Basta!", Role: "média", Camp: "independant", Notes: "Média indépendant enquêtes sociales et écologiques"},
	{Handle: "streetpress", DisplayName: "StreetPress", Role: "média", Camp: "independant", Notes: "Enquêtes extrême droite et violences policières"},
	{Handle: "ldh_fr", DisplayName: "LDH", Role: "ong", Camp: "ong_syndicat", Notes: "Ligue des droits de l'Homme, observateurs manifestations"},
	{Handle: "amnestyfrance", DisplayName: "Amnesty France", Role: "ong", Camp: "ong_syndicat", Notes: "Rapports indépendants droits humains et maintien de l'ordre"},
	{Handle: "jlmelenchon", DisplayName: "Jean-Luc Mélenchon", Role: "leader_politique", Camp: "gauche_sociale", Notes: "Figure centrale de La France Insoumise"},
	{Handle: "mathildepanot", DisplayName: "Mathilde Panot", Role: "députée", Camp: "gauche_sociale", Notes: "Présidente du groupe LFI à l'Assemblée"},
	{Handle: "manonaubryfr", DisplayName: "Manon Aubry", Role: "eurodéputée", Camp: "gauche_sociale", Notes: "Eurodéputée LFI"},
	{Handle: "mbompard", DisplayName: "Manuel Bompard", Role: "député", Camp: "gauche_sociale", Notes: "Coordinateur national LFI"},
	{Handle: "emmanuelmacron", DisplayName: "Emmanuel Macron", Role: "président", Camp: "macronie_etat", Notes: "Exécutif"},
	{Handle: "laurentnunez", DisplayName: "Laurent Nuñez", Role: "ministre", Camp: "macronie_etat", Notes: "Intérieur, parole officielle à recouper systématiquement"},
	{Handle: "j_bardella", DisplayName: "Jordan Bardella", Role: "leader_politique", Camp: "extreme_droite", Notes: "Président du RN"},
	{Handle: "mlp_officiel", DisplayName: "Marine Le Pen", Role: "députée", Camp: "extreme_droite", Notes: "Rassemblement National"},
	{Handle: "cnews", DisplayName: "CNews", Role: "média", Camp: "extreme_droite", Notes: "Chaîne Bolloré, quarantaine factuelle (citer uniquement pour démonter)"},
}

func (c *Client) initPersonaBrainSchema() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS daemon_persona_memory (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			source TEXT NOT NULL DEFAULT 'manual',
			kind TEXT NOT NULL DEFAULT 'tweet',
			author TEXT DEFAULT '',
			external_id TEXT UNIQUE,
			content TEXT NOT NULL,
			quoted_author TEXT DEFAULT '',
			quoted_text TEXT DEFAULT '',
			media_urls TEXT DEFAULT '[]',
			media_caption TEXT DEFAULT '',
			url TEXT DEFAULT '',
			published_at TEXT DEFAULT '',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			embedding BLOB
		)`,
		`CREATE INDEX IF NOT EXISTS idx_persona_kind_created ON daemon_persona_memory(kind, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_actors (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			handle TEXT UNIQUE NOT NULL,
			display_name TEXT DEFAULT '',
			role TEXT DEFAULT '',
			camp TEXT DEFAULT '',
			notes TEXT DEFAULT '',
			mention_count INTEGER NOT NULL DEFAULT 1,
			updated_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_actors_mentions ON daemon_actors(mention_count DESC, updated_at DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_editorial_notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			kind TEXT NOT NULL DEFAULT 'observation',
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			confidence REAL NOT NULL DEFAULT 0.7,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			expires_at TEXT DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_editorial_notes_kind ON daemon_editorial_notes(kind, created_at DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_watch_tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			search_query TEXT NOT NULL,
			rationale TEXT DEFAULT '',
			status TEXT NOT NULL DEFAULT 'ACTIVE',
			priority INTEGER NOT NULL DEFAULT 5,
			last_run_at TEXT DEFAULT '',
			last_findings TEXT DEFAULT '',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
			expires_at TEXT DEFAULT ''
		)`,
		`CREATE INDEX IF NOT EXISTS idx_watch_tasks_status ON daemon_watch_tasks(status, priority DESC, id DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_editorial_corrections (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			signal_id INTEGER NOT NULL DEFAULT 0,
			before_headline TEXT DEFAULT '',
			after_headline TEXT NOT NULL,
			before_body TEXT DEFAULT '',
			after_body TEXT DEFAULT '',
			reason TEXT DEFAULT '',
			embedding BLOB,
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_editorial_corrections_created ON daemon_editorial_corrections(id DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_media_bank (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			subject TEXT NOT NULL,
			camp TEXT NOT NULL DEFAULT 'neutral',
			context_tags TEXT DEFAULT '',
			mood TEXT DEFAULT '',
			local_path TEXT NOT NULL,
			public_url TEXT NOT NULL,
			source_thread TEXT DEFAULT '',
			created_at TEXT DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_media_bank_subject ON daemon_media_bank(subject COLLATE NOCASE)`,
		`CREATE INDEX IF NOT EXISTS idx_media_bank_camp ON daemon_media_bank(camp, id DESC)`,
		`CREATE TABLE IF NOT EXISTS daemon_positive_examples (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			signal_id INTEGER DEFAULT 0,
			taxonomy TEXT NOT NULL DEFAULT 'FLASH',
			headline TEXT NOT NULL,
			body TEXT NOT NULL,
			embedding BLOB,
			created_at TEXT NOT NULL
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_positive_examples_signal_id
			ON daemon_positive_examples(signal_id) WHERE signal_id > 0`,
	}
	for _, s := range stmts {
		if _, err := c.db.Exec(s); err != nil {
			return err
		}
	}
	// Migrations idempotentes sur bases déjà créées.
	for _, alter := range []string{
		`ALTER TABLE daemon_persona_memory ADD COLUMN quoted_author TEXT DEFAULT ''`,
		`ALTER TABLE daemon_persona_memory ADD COLUMN quoted_text TEXT DEFAULT ''`,
		`ALTER TABLE daemon_persona_memory ADD COLUMN media_urls TEXT DEFAULT '[]'`,
		`ALTER TABLE daemon_persona_memory ADD COLUMN media_caption TEXT DEFAULT ''`,
	} {
		_, _ = c.db.Exec(alter) // ignore "duplicate column name"
	}
	// Seed initial idempotent des comptes clés.
	for _, a := range defaultSeedActors {
		_, _ = c.db.Exec(
			`INSERT OR IGNORE INTO daemon_actors (handle, display_name, role, camp, notes, mention_count)
			 VALUES (?, ?, ?, ?, ?, 1)`,
			normalizeActorHandle(a.Handle), a.DisplayName, a.Role, a.Camp, a.Notes,
		)
	}
	return nil
}

func normalizeActorHandle(h string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(h), "@"))
}

// UpsertActor insère ou met à jour un acteur connu en incrémentant mention_count.
func (c *Client) UpsertActor(a Actor) error {
	h := normalizeActorHandle(a.Handle)
	if h == "" {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := c.db.Exec(
		`INSERT INTO daemon_actors (handle, display_name, role, camp, notes, mention_count, updated_at)
		 VALUES (?, ?, ?, ?, ?, 1, ?)
		 ON CONFLICT(handle) DO UPDATE SET
			display_name = CASE WHEN excluded.display_name != '' THEN excluded.display_name ELSE daemon_actors.display_name END,
			role = CASE WHEN excluded.role != '' THEN excluded.role ELSE daemon_actors.role END,
			camp = CASE WHEN excluded.camp != '' THEN excluded.camp ELSE daemon_actors.camp END,
			notes = CASE WHEN excluded.notes != '' THEN excluded.notes ELSE daemon_actors.notes END,
			mention_count = daemon_actors.mention_count + 1,
			updated_at = excluded.updated_at`,
		h, strings.TrimSpace(a.DisplayName), strings.TrimSpace(a.Role),
		strings.TrimSpace(a.Camp), strings.TrimSpace(a.Notes), now,
	)
	return err
}

func (c *Client) ListActors(limit int) ([]Actor, error) {
	if limit <= 0 {
		limit = 40
	}
	rows, err := c.db.Query(
		`SELECT id, handle, COALESCE(display_name,''), COALESCE(role,''), COALESCE(camp,''),
		        COALESCE(notes,''), mention_count, COALESCE(updated_at,'')
		 FROM daemon_actors
		 ORDER BY mention_count DESC, updated_at DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Actor{}
	for rows.Next() {
		var a Actor
		if err := rows.Scan(&a.ID, &a.Handle, &a.DisplayName, &a.Role, &a.Camp, &a.Notes, &a.MentionCount, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (c *Client) GetActorsByHandles(handles []string) (map[string]Actor, error) {
	out := map[string]Actor{}
	if len(handles) == 0 {
		return out, nil
	}
	for _, raw := range handles {
		h := normalizeActorHandle(raw)
		if h == "" {
			continue
		}
		var a Actor
		err := c.db.QueryRow(
			`SELECT id, handle, COALESCE(display_name,''), COALESCE(role,''), COALESCE(camp,''),
			        COALESCE(notes,''), mention_count, COALESCE(updated_at,'')
			 FROM daemon_actors WHERE handle = ?`, h,
		).Scan(&a.ID, &a.Handle, &a.DisplayName, &a.Role, &a.Camp, &a.Notes, &a.MentionCount, &a.UpdatedAt)
		if err == nil {
			out[h] = a
		}
	}
	return out, nil
}

// InsertPersonaMemory insère une entrée idempotente (INSERT OR IGNORE sur external_id).
// Retourne true si une nouvelle ligne a été créée.
func (c *Client) InsertPersonaMemory(e PersonaMemoryEntry) (bool, error) {
	if strings.TrimSpace(e.Content) == "" {
		return false, nil
	}
	if e.Source == "" {
		e.Source = "manual"
	}
	if e.Kind == "" {
		e.Kind = "tweet"
	}
	if strings.TrimSpace(e.MediaURLs) == "" {
		e.MediaURLs = "[]"
	}
	res, err := c.db.Exec(
		`INSERT OR IGNORE INTO daemon_persona_memory
		 (source, kind, author, external_id, content, quoted_author, quoted_text, media_urls, media_caption, url, published_at, embedding)
		 VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.Source, e.Kind, e.Author, strings.TrimSpace(e.ExternalID),
		strings.TrimSpace(e.Content), strings.TrimSpace(e.QuotedAuthor), strings.TrimSpace(e.QuotedText),
		strings.TrimSpace(e.MediaURLs), strings.TrimSpace(e.MediaCaption),
		strings.TrimSpace(e.URL), strings.TrimSpace(e.PublishedAt), e.Embedding,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (c *Client) CountPersonaMemory() (int, error) {
	var n int
	err := c.db.QueryRow(`SELECT COUNT(*) FROM daemon_persona_memory`).Scan(&n)
	return n, err
}

func (c *Client) ListPersonaMemory(limit int) ([]PersonaMemoryEntry, error) {
	if limit <= 0 {
		limit = 200
	}
	rows, err := c.db.Query(
		`SELECT id, COALESCE(source,''), COALESCE(kind,''), COALESCE(author,''),
		        COALESCE(external_id,''), COALESCE(content,''), COALESCE(quoted_author,''),
		        COALESCE(quoted_text,''), COALESCE(media_urls,'[]'), COALESCE(media_caption,''),
		        COALESCE(url,''), COALESCE(published_at,''), COALESCE(created_at,''), embedding
		 FROM daemon_persona_memory
		 ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PersonaMemoryEntry{}
	for rows.Next() {
		var e PersonaMemoryEntry
		if err := rows.Scan(&e.ID, &e.Source, &e.Kind, &e.Author, &e.ExternalID, &e.Content,
			&e.QuotedAuthor, &e.QuotedText, &e.MediaURLs, &e.MediaCaption,
			&e.URL, &e.PublishedAt, &e.CreatedAt, &e.Embedding); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (c *Client) InsertEditorialNote(n EditorialNote) (int64, error) {
	if n.Kind == "" {
		n.Kind = "observation"
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_editorial_notes (kind, title, content, confidence, expires_at)
		 VALUES (?, ?, ?, ?, ?)`,
		n.Kind, strings.TrimSpace(n.Title), strings.TrimSpace(n.Content), n.Confidence, strings.TrimSpace(n.ExpiresAt),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) ListActiveEditorialNotes(limit int) ([]EditorialNote, error) {
	if limit <= 0 {
		limit = 10
	}
	now := time.Now().UTC().Format(time.RFC3339)
	rows, err := c.db.Query(
		`SELECT id, COALESCE(kind,'observation'), COALESCE(title,''), COALESCE(content,''),
		        confidence, COALESCE(created_at,''), COALESCE(expires_at,'')
		 FROM daemon_editorial_notes
		 WHERE kind = 'observation' AND (expires_at = '' OR expires_at > ?)
		 ORDER BY id DESC LIMIT ?`, now, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EditorialNote{}
	for rows.Next() {
		var n EditorialNote
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &n.Confidence, &n.CreatedAt, &n.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// ListActiveHotContext retourne les notes d'actu chaude (expires_at +7j) encore actives.
func (c *Client) ListActiveHotContext(limit int) ([]EditorialNote, error) {
	if limit <= 0 {
		limit = 6
	}
	now := time.Now().UTC().Format(time.RFC3339)
	rows, err := c.db.Query(
		`SELECT id, COALESCE(kind,'hot_context'), COALESCE(title,''), COALESCE(content,''),
		        confidence, COALESCE(created_at,''), COALESCE(expires_at,'')
		 FROM daemon_editorial_notes
		 WHERE kind = 'hot_context' AND (expires_at = '' OR expires_at > ?)
		 ORDER BY id DESC LIMIT ?`, now, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EditorialNote{}
	for rows.Next() {
		var n EditorialNote
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &n.Confidence, &n.CreatedAt, &n.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (c *Client) GetLatestPersonaProfile() (*EditorialNote, error) {
	var n EditorialNote
	err := c.db.QueryRow(
		`SELECT id, COALESCE(kind,'persona_profile'), COALESCE(title,''), COALESCE(content,''),
		        confidence, COALESCE(created_at,''), COALESCE(expires_at,'')
		 FROM daemon_editorial_notes
		 WHERE kind = 'persona_profile'
		 ORDER BY id DESC LIMIT 1`,
	).Scan(&n.ID, &n.Kind, &n.Title, &n.Content, &n.Confidence, &n.CreatedAt, &n.ExpiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (c *Client) CreateWatchTask(t WatchTask) (int64, error) {
	if t.Status == "" {
		t.Status = "ACTIVE"
	}
	if t.Priority <= 0 {
		t.Priority = 5
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_watch_tasks (title, search_query, rationale, status, priority, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(t.Title), strings.TrimSpace(t.SearchQuery), strings.TrimSpace(t.Rationale),
		t.Status, t.Priority, strings.TrimSpace(t.ExpiresAt),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (c *Client) ListWatchTasks(status string, limit int) ([]WatchTask, error) {
	if limit <= 0 {
		limit = 20
	}
	var (
		rows *sql.Rows
		err  error
	)
	if strings.TrimSpace(status) != "" {
		rows, err = c.db.Query(
			`SELECT id, COALESCE(title,''), COALESCE(search_query,''), COALESCE(rationale,''),
			        COALESCE(status,'ACTIVE'), priority, COALESCE(last_run_at,''), COALESCE(last_findings,''),
			        COALESCE(created_at,''), COALESCE(expires_at,'')
			 FROM daemon_watch_tasks WHERE status = ?
			 ORDER BY priority DESC, id DESC LIMIT ?`, strings.TrimSpace(status), limit,
		)
	} else {
		rows, err = c.db.Query(
			`SELECT id, COALESCE(title,''), COALESCE(search_query,''), COALESCE(rationale,''),
			        COALESCE(status,'ACTIVE'), priority, COALESCE(last_run_at,''), COALESCE(last_findings,''),
			        COALESCE(created_at,''), COALESCE(expires_at,'')
			 FROM daemon_watch_tasks
			 ORDER BY CASE status WHEN 'ACTIVE' THEN 0 ELSE 1 END, priority DESC, id DESC LIMIT ?`, limit,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WatchTask{}
	for rows.Next() {
		var t WatchTask
		if err := rows.Scan(&t.ID, &t.Title, &t.SearchQuery, &t.Rationale, &t.Status, &t.Priority, &t.LastRunAt, &t.LastFindings, &t.CreatedAt, &t.ExpiresAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (c *Client) UpdateWatchTask(id int64, status, findings string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if strings.TrimSpace(status) == "" {
		_, err := c.db.Exec(
			`UPDATE daemon_watch_tasks SET last_run_at = ?, last_findings = ? WHERE id = ?`,
			now, strings.TrimSpace(findings), id,
		)
		return err
	}
	_, err := c.db.Exec(
		`UPDATE daemon_watch_tasks SET status = ?, last_run_at = ?, last_findings = ? WHERE id = ?`,
		strings.TrimSpace(status), now, strings.TrimSpace(findings), id,
	)
	return err
}

func (c *Client) DeleteWatchTask(id int64) error {
	_, err := c.db.Exec(`DELETE FROM daemon_watch_tasks WHERE id = ?`, id)
	return err
}

// InsertEditorialCorrection enregistre une correction humaine « Avant / Après ».
func (c *Client) InsertEditorialCorrection(ec EditorialCorrection) (int64, error) {
	var emb any
	if len(ec.Embedding) > 0 {
		emb = ec.Embedding
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_editorial_corrections
		 (signal_id, before_headline, after_headline, before_body, after_body, reason, embedding)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ec.SignalID,
		strings.TrimSpace(ec.BeforeHeadline),
		strings.TrimSpace(ec.AfterHeadline),
		strings.TrimSpace(ec.BeforeBody),
		strings.TrimSpace(ec.AfterBody),
		strings.TrimSpace(ec.Reason),
		emb,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListEditorialCorrections retourne les dernières corrections humaines.
func (c *Client) ListEditorialCorrections(limit int) ([]EditorialCorrection, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := c.db.Query(
		`SELECT id, signal_id, COALESCE(before_headline,''), COALESCE(after_headline,''),
		        COALESCE(before_body,''), COALESCE(after_body,''), COALESCE(reason,''),
		        embedding, COALESCE(created_at,'')
		 FROM daemon_editorial_corrections
		 ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EditorialCorrection{}
	for rows.Next() {
		var ec EditorialCorrection
		if err := rows.Scan(
			&ec.ID, &ec.SignalID, &ec.BeforeHeadline, &ec.AfterHeadline,
			&ec.BeforeBody, &ec.AfterBody, &ec.Reason, &ec.Embedding, &ec.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, ec)
	}
	return out, rows.Err()
}

// DeleteEditorialCorrection supprime une correction du cahier.
func (c *Client) DeleteEditorialCorrection(id int64) error {
	_, err := c.db.Exec(`DELETE FROM daemon_editorial_corrections WHERE id = ?`, id)
	return err
}

// GetEditorialCorrection retourne une correction par id.
func (c *Client) GetEditorialCorrection(id int64) (*EditorialCorrection, error) {
	var ec EditorialCorrection
	err := c.db.QueryRow(
		`SELECT id, signal_id, COALESCE(before_headline,''), COALESCE(after_headline,''),
		        COALESCE(before_body,''), COALESCE(after_body,''), COALESCE(reason,''),
		        embedding, COALESCE(created_at,'')
		 FROM daemon_editorial_corrections WHERE id = ?`, id,
	).Scan(&ec.ID, &ec.SignalID, &ec.BeforeHeadline, &ec.AfterHeadline,
		&ec.BeforeBody, &ec.AfterBody, &ec.Reason, &ec.Embedding, &ec.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ec, nil
}

// UpdateEditorialCorrection modifie le contenu d'une correction existante ;
// le vecteur n'est remplacé que s'il est fourni (non vide).
func (c *Client) UpdateEditorialCorrection(id int64, ec EditorialCorrection) error {
	var emb any
	if len(ec.Embedding) > 0 {
		emb = ec.Embedding
	}
	res, err := c.db.Exec(
		`UPDATE daemon_editorial_corrections
		 SET before_headline = ?, after_headline = ?, before_body = ?, after_body = ?, reason = ?,
		     embedding = COALESCE(?, embedding)
		 WHERE id = ?`,
		strings.TrimSpace(ec.BeforeHeadline),
		strings.TrimSpace(ec.AfterHeadline),
		strings.TrimSpace(ec.BeforeBody),
		strings.TrimSpace(ec.AfterBody),
		strings.TrimSpace(ec.Reason),
		emb,
		id,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// UpdateEditorialCorrectionEmbedding met à jour le vecteur d'une correction déjà enregistrée.
func (c *Client) UpdateEditorialCorrectionEmbedding(id int64, emb []byte) error {
	if len(emb) == 0 {
		return nil
	}
	_, err := c.db.Exec(`UPDATE daemon_editorial_corrections SET embedding = ? WHERE id = ?`, emb, id)
	return err
}

// ListCorrectionsMissingEmbeddings retourne les corrections dont le vecteur n'a pas encore été calculé.
func (c *Client) ListCorrectionsMissingEmbeddings(limit int) ([]EditorialCorrection, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := c.db.Query(
		`SELECT id, signal_id, COALESCE(before_headline,''), COALESCE(after_headline,''),
		        COALESCE(before_body,''), COALESCE(after_body,''), COALESCE(reason,''),
		        embedding, COALESCE(created_at,'')
		 FROM daemon_editorial_corrections
		 WHERE embedding IS NULL OR length(embedding) = 0
		 ORDER BY id ASC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EditorialCorrection{}
	for rows.Next() {
		var ec EditorialCorrection
		if err := rows.Scan(
			&ec.ID, &ec.SignalID, &ec.BeforeHeadline, &ec.AfterHeadline,
			&ec.BeforeBody, &ec.AfterBody, &ec.Reason, &ec.Embedding, &ec.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, ec)
	}
	return out, rows.Err()
}

// UpsertPositiveExample insère ou met à jour un post modèle validé (dédup par signal_id > 0).
func (c *Client) UpsertPositiveExample(ex PositiveExample) (int64, error) {
	tax := strings.ToUpper(strings.TrimSpace(ex.Taxonomy))
	if tax == "" {
		tax = "FLASH"
	}
	headline := strings.TrimSpace(ex.Headline)
	body := strings.TrimSpace(ex.Body)
	createdAt := strings.TrimSpace(ex.CreatedAt)
	if createdAt == "" {
		createdAt = time.Now().UTC().Format(time.RFC3339)
	}
	if ex.SignalID > 0 {
		var existingID int64
		err := c.db.QueryRow(`SELECT id FROM daemon_positive_examples WHERE signal_id = ?`, ex.SignalID).Scan(&existingID)
		if err == nil && existingID > 0 {
			if len(ex.Embedding) > 0 {
				_, uErr := c.db.Exec(
					`UPDATE daemon_positive_examples SET taxonomy = ?, headline = ?, body = ?, embedding = ?, created_at = ? WHERE id = ?`,
					tax, headline, body, ex.Embedding, createdAt, existingID,
				)
				return existingID, uErr
			}
			_, uErr := c.db.Exec(
				`UPDATE daemon_positive_examples SET taxonomy = ?, headline = ?, body = ?, created_at = ? WHERE id = ?`,
				tax, headline, body, createdAt, existingID,
			)
			return existingID, uErr
		}
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_positive_examples (signal_id, taxonomy, headline, body, embedding, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		ex.SignalID, tax, headline, body, ex.Embedding, createdAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListPositiveExamples retourne les posts modèles validés (filtrés optionnellement par format).
func (c *Client) ListPositiveExamples(taxonomy string, limit int) ([]PositiveExample, error) {
	if limit <= 0 {
		limit = 100
	}
	var (
		rows *sql.Rows
		err  error
	)
	if t := strings.ToUpper(strings.TrimSpace(taxonomy)); t != "" {
		rows, err = c.db.Query(
			`SELECT id, signal_id, taxonomy, headline, body, embedding, created_at
			 FROM daemon_positive_examples
			 WHERE UPPER(taxonomy) = ?
			 ORDER BY id DESC LIMIT ?`, t, limit,
		)
	} else {
		rows, err = c.db.Query(
			`SELECT id, signal_id, taxonomy, headline, body, embedding, created_at
			 FROM daemon_positive_examples
			 ORDER BY id DESC LIMIT ?`, limit,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PositiveExample{}
	for rows.Next() {
		var ex PositiveExample
		if err := rows.Scan(&ex.ID, &ex.SignalID, &ex.Taxonomy, &ex.Headline, &ex.Body, &ex.Embedding, &ex.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ex)
	}
	return out, rows.Err()
}

// UpdatePositiveExampleEmbedding met à jour le vecteur d'un post modèle validé.
func (c *Client) UpdatePositiveExampleEmbedding(id int64, emb []byte) error {
	if len(emb) == 0 {
		return nil
	}
	_, err := c.db.Exec(`UPDATE daemon_positive_examples SET embedding = ? WHERE id = ?`, emb, id)
	return err
}

// ListPositiveExamplesWithoutEmbedding retourne les posts modèles dont le vecteur manque encore.
func (c *Client) ListPositiveExamplesWithoutEmbedding(limit int) ([]PositiveExample, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := c.db.Query(
		`SELECT id, signal_id, taxonomy, headline, body, embedding, created_at
		 FROM daemon_positive_examples
		 WHERE embedding IS NULL OR length(embedding) = 0
		 ORDER BY id ASC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PositiveExample{}
	for rows.Next() {
		var ex PositiveExample
		if err := rows.Scan(&ex.ID, &ex.SignalID, &ex.Taxonomy, &ex.Headline, &ex.Body, &ex.Embedding, &ex.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ex)
	}
	return out, rows.Err()
}

// InsertMediaBankItem enregistre une image dans la banque locale.
func (c *Client) InsertMediaBankItem(item MediaBankItem) (int64, error) {
	camp := strings.TrimSpace(item.Camp)
	if camp == "" {
		camp = "neutral"
	}
	res, err := c.db.Exec(
		`INSERT INTO daemon_media_bank
		 (subject, camp, context_tags, mood, local_path, public_url, source_thread)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(item.Subject), camp,
		strings.TrimSpace(item.ContextTags), strings.TrimSpace(item.Mood),
		strings.TrimSpace(item.LocalPath), strings.TrimSpace(item.PublicURL),
		strings.TrimSpace(item.SourceThread),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListMediaBank retourne les dernières images enregistrées dans la banque locale.
func (c *Client) ListMediaBank(limit int) ([]MediaBankItem, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := c.db.Query(
		`SELECT id, subject, COALESCE(camp,'neutral'), COALESCE(context_tags,''), COALESCE(mood,''),
		        local_path, public_url, COALESCE(source_thread,''), COALESCE(created_at,'')
		 FROM daemon_media_bank ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MediaBankItem{}
	for rows.Next() {
		var m MediaBankItem
		if err := rows.Scan(&m.ID, &m.Subject, &m.Camp, &m.ContextTags, &m.Mood, &m.LocalPath, &m.PublicURL, &m.SourceThread, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SearchMediaBank retrouve les images locales correspondant le mieux à un sujet/texte
// en priorisant les correspondances exactes de nom propre (ex: "manuel bompard").
func (c *Client) SearchMediaBank(queryText string, limit int) ([]MediaBankItem, error) {
	if limit <= 0 {
		limit = 3
	}
	all, err := c.ListMediaBank(200)
	if err != nil || len(all) == 0 {
		return nil, err
	}
	lowQuery := strings.ToLower(strings.TrimSpace(queryText))
	if lowQuery == "" {
		return nil, nil
	}
	queryTokens := map[string]bool{}
	for _, tok := range strings.FieldsFunc(lowQuery, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r >= 'à' && r <= 'ÿ')
	}) {
		if len([]rune(tok)) >= 4 {
			queryTokens[tok] = true
		}
	}
	type scored struct {
		item  MediaBankItem
		score int
	}
	var hits []scored
	for _, m := range all {
		score := 0
		subLow := strings.ToLower(strings.TrimSpace(m.Subject))
		if subLow != "" && strings.Contains(lowQuery, subLow) {
			score += 10
		}
		docLow := subLow + " " + strings.ToLower(m.ContextTags) + " " + strings.ToLower(m.Mood)
		for _, tok := range strings.FieldsFunc(docLow, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r >= 'à' && r <= 'ÿ')
		}) {
			if len([]rune(tok)) >= 4 && queryTokens[tok] {
				score += 3
			}
		}
		if score >= 3 {
			hits = append(hits, scored{item: m, score: score})
		}
	}
	if len(hits) == 0 {
		return nil, nil
	}
	// Tri simple par score décroissant puis id décroissant.
	for i := 0; i < len(hits); i++ {
		for j := i + 1; j < len(hits); j++ {
			if hits[j].score > hits[i].score || (hits[j].score == hits[i].score && hits[j].item.ID > hits[i].item.ID) {
				hits[i], hits[j] = hits[j], hits[i]
			}
		}
	}
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]MediaBankItem, len(hits))
	for i, h := range hits {
		out[i] = h.item
	}
	return out, nil
}

// DeleteMediaBankItem supprime une entrée de la banque locale.
func (c *Client) DeleteMediaBankItem(id int64) error {
	_, err := c.db.Exec(`DELETE FROM daemon_media_bank WHERE id = ?`, id)
	return err
}

// GetRecentImageURLs retourne les URLs d'images des N derniers signaux pour éviter les répétitions.
func (c *Client) GetRecentImageURLs(limit int) ([]string, error) {
	if limit <= 0 {
		limit = 15
	}
	rows, err := c.db.Query(
		`SELECT image_url FROM daemon_signals
		 WHERE image_url LIKE 'http%'
		 ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err == nil && strings.TrimSpace(u) != "" {
			out = append(out, strings.TrimSpace(u))
		}
	}
	return out, rows.Err()
}
