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
