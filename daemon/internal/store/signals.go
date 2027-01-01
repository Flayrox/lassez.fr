package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ── Signaux ─────────────────────────────────────────────────────────────────

const signalCols = `id, raw_data, final_draft, tags, status, taxonomy, geo, image_url, parent_signal_id, thread_id, is_update, COALESCE(triage_score, 0), created_at`

func scanSignal(row interface{ Scan(...any) error }) (Signal, error) {
	var sig Signal
	var id int64
	var rawData, finalDraft, tags, createdAt sql.NullString
	var taxonomy, geo, imageURL sql.NullString
	var parentID, threadID sql.NullInt64
	var isUpdate sql.NullInt64
	var triageScore sql.NullFloat64
	err := row.Scan(&id, &rawData, &finalDraft, &tags, &sig.Status, &taxonomy, &geo, &imageURL, &parentID, &threadID, &isUpdate, &triageScore, &createdAt)
	sig.ID = ID(strconv.FormatInt(id, 10))
	sig.RawData = json.RawMessage(fromNull(rawData))
	sig.FinalDraft = json.RawMessage(fromNull(finalDraft))
	sig.Tags = json.RawMessage(fromNull(tags))
	sig.Taxonomy = fromNull(taxonomy)
	sig.Geo = fromNull(geo)
	sig.ImageURL = fromNull(imageURL)
	if triageScore.Valid {
		sig.TriageScore = triageScore.Float64
	}
	if parentID.Valid {
		p := parentID.Int64
		sig.ParentSignalID = &p
	}
	if threadID.Valid {
		tid := threadID.Int64
		sig.ThreadID = &tid
	}
	sig.IsUpdate = isUpdate.Valid && isUpdate.Int64 == 1
	sig.CreatedAt = fromNull(createdAt)
	return sig, err
}

func fromNull(v sql.NullString) string {
	if v.Valid {
		return v.String
	}
	return ""
}

const signalSelect = `SELECT ` + signalCols + ` FROM daemon_signals`

func (c *Client) GetSignalsByStatus(status string) ([]Signal, error) {
	rows, err := c.db.Query(signalSelect+` WHERE status = ? ORDER BY id DESC`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Signal
	for rows.Next() {
		sig, err := scanSignal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sig)
	}
	return out, rows.Err()
}

func (c *Client) GetSignalsSince(after time.Time) ([]Signal, error) {
	rows, err := c.db.Query(signalSelect+` WHERE created_at >= ? ORDER BY id DESC`, after.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Signal
	for rows.Next() {
		sig, err := scanSignal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sig)
	}
	return out, rows.Err()
}

func (c *Client) GetSignal(id ID) (*Signal, error) {
	row := c.db.QueryRow(signalSelect+` WHERE id = ?`, id.Number())
	sig, err := scanSignal(row)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("signal %s introuvable", id)
	}
	if err != nil {
		return nil, err
	}
	return &sig, nil
}

// HasInFlightSignalForThread signale si un autre article du même dossier est
// déjà en attente de rédaction, en review ou en file de publication.
func (c *Client) HasInFlightSignalForThread(threadID int64) (bool, error) {
	if threadID <= 0 {
		return false, nil
	}
	var dummy int
	err := c.db.QueryRow(
		`SELECT 1 FROM daemon_signals s WHERE s.thread_id = ? AND s.status IN ('STAGING','RESEARCHED','DRAFTED','PENDING','QUEUED','REVIEW')
		 AND NOT EXISTS (SELECT 1 FROM daemon_publications p WHERE p.topic_id = s.id AND p.status = 'PUBLISHED') LIMIT 1`,
		threadID,
	).Scan(&dummy)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (c *Client) CreateSignals(rows []map[string]any) error {
	tx, err := c.db.Begin()
	if err != nil {
		return err
	}
	for _, r := range rows {
		var parentID any = nil
		if p, ok := r["parent_signal_id"]; ok && p != nil {
			parentID = p
		}
		isUpdate := 0
		if u, ok := r["is_update"].(bool); ok && u {
			isUpdate = 1
		} else if u, ok := r["is_update"].(int); ok && u == 1 {
			isUpdate = 1
		}
		if _, err := tx.Exec(
			`INSERT INTO daemon_signals(raw_data, status, tags, parent_signal_id, is_update) VALUES(?,?,COALESCE(?,'[]'),?,?)`,
			strVal(r["raw_data"]), strVal(r["status"]), strVal(r["tags"]), parentID, isUpdate,
		); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// InsertRawSignal — insère un signal complet provenant d'un autre pipeline (routage)
func (c *Client) InsertRawSignal(sig *Signal) error {
	isUpdate := 0
	if sig.IsUpdate {
		isUpdate = 1
	}
	var threadID any
	if sig.ThreadID != nil && *sig.ThreadID > 0 {
		threadID = *sig.ThreadID
	}
	var triageAction any
	if strings.TrimSpace(sig.TriageAction) != "" {
		triageAction = strings.TrimSpace(sig.TriageAction)
	}
	_, err := c.db.Exec(`
		INSERT INTO daemon_signals(raw_data, final_draft, tags, status, taxonomy, geo, image_url, is_update, thread_id, triage_action, triage_score, source_count)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(sig.RawData), string(sig.FinalDraft), string(sig.Tags), sig.Status, sig.Taxonomy, sig.Geo, sig.ImageURL, isUpdate, threadID, triageAction, sig.TriageScore, sig.SourceCount)
	return err
}

// InsertChildSignal insère un signal enfant lié par parent_signal_id (ex: Quote-Analyse)
// et retourne son ID SQLite.
func (c *Client) InsertChildSignal(sig *Signal) (int64, error) {
	var parentID any
	if sig.ParentSignalID != nil && *sig.ParentSignalID > 0 {
		parentID = *sig.ParentSignalID
	}
	isUpdate := 0
	if sig.IsUpdate {
		isUpdate = 1
	}
	var threadID any
	if sig.ThreadID != nil && *sig.ThreadID > 0 {
		threadID = *sig.ThreadID
	}
	var triageAction any
	if strings.TrimSpace(sig.TriageAction) != "" {
		triageAction = strings.TrimSpace(sig.TriageAction)
	}
	res, err := c.db.Exec(`
		INSERT INTO daemon_signals(raw_data, final_draft, tags, status, taxonomy, geo, image_url, parent_signal_id, is_update, thread_id, triage_action, triage_score, source_count)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(sig.RawData), string(sig.FinalDraft), string(sig.Tags), sig.Status, sig.Taxonomy, sig.Geo, sig.ImageURL, parentID, isUpdate, threadID, triageAction, sig.TriageScore, sig.SourceCount)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

var signalFieldCols = map[string]string{
	"status":           "status",
	"taxonomy":         "taxonomy",
	"geo":              "geo",
	"image_url":        "image_url",
	"raw_data":         "raw_data",
	"final_draft":      "final_draft",
	"tags":             "tags",
	"publishedAt":      "published_at",
	"parent_signal_id": "parent_signal_id",
	"thread_id":        "thread_id",
	"is_update":        "is_update",
	"triage_score":     "triage_score",
	"triage_action":    "triage_action",
}

func (c *Client) UpdateSignal(id ID, data map[string]any) error {
	sets := []string{}
	args := []any{}
	for k, v := range data {
		col, ok := signalFieldCols[k]
		if !ok {
			continue
		}
		val := v
		switch tv := v.(type) {
		case time.Time:
			val = tv.UTC().Format(time.RFC3339)
		case bool:
			if tv {
				val = 1
			} else {
				val = 0
			}
		case int, int64, float64, string, nil:
			val = tv
		default:
			b, _ := json.Marshal(val)
			val = string(b)
		}
		sets = append(sets, col+" = ?")
		args = append(args, val)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id.Number())
	_, err := c.db.Exec(`UPDATE daemon_signals SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	return err
}

func (c *Client) UpdateManySignals(ids []ID, data map[string]any) error {
	for _, id := range ids {
		if err := c.UpdateSignal(id, data); err != nil {
			return err
		}
	}
	return nil
}

// ── Taxonomy templates (depuis les formats YAML) ────────────────────────────

func (c *Client) GetTaxonomyTemplates(activeOnly bool) ([]TaxonomyTemplate, error) {
	settings, err := c.GetSettings()
	if err != nil {
		return nil, err
	}
	out := []TaxonomyTemplate{}
	formats, _ := settings["formats"].([]any)
	for i, f := range formats {
		m, ok := f.(map[string]any)
		if !ok {
			continue
		}
		active := boolVal(m["actif"], m["active"])
		if activeOnly && !active {
			continue
		}
		id := strVal(m["id"], m["name"], m["nom"])
		name := strVal(m["nom"])
		out = append(out, TaxonomyTemplate{
			Name:         id,
			DisplayName:  name,
			PromptText:   strVal(m["consigne"], m["formatInstructions"]),
			Examples:     stringSlice(m["exemples"], m["examples"]),
			OutputSchema: strVal(m["schema"], m["outputSchemaJson"]),
			Description:  strVal(m["description"]),
			Active:       active,
			SortOrder:    i,
		})
	}
	return out, nil
}

// stringSlice convertit une liste YAML/JSON ([]any) en []string.
func stringSlice(vs ...any) []string {
	for _, v := range vs {
		switch arr := v.(type) {
		case []any:
			out := []string{}
			for _, item := range arr {
				if s, ok := item.(string); ok {
					out = append(out, s)
				}
			}
			return out
		case []string:
			return arr
		}
	}
	return nil
}

// ── Signaux pour le studio (page Signaux, forme radar_posts) ────────────────

// ListSignals — daemon_signals filtré (status/geo/q) + compteurs par statut.
func (c *Client) ListSignals(status, geo, q string, limit int) ([]StudioSignal, error) {
	where := []string{"1=1"}
	args := []any{}
	if status != "" && status != "ALL" {
		// status accepte une liste séparée par des virgules (ex: "PENDING,QUEUED")
		// pour les onglets regroupés du studio.
		statuses := []string{}
		for _, s := range strings.Split(status, ",") {
			if s = strings.TrimSpace(s); s != "" {
				statuses = append(statuses, s)
			}
		}
		if len(statuses) == 1 {
			where = append(where, "status = ?")
			args = append(args, statuses[0])
		} else if len(statuses) > 1 {
			ph := strings.TrimRight(strings.Repeat("?,", len(statuses)), ",")
			where = append(where, "status IN ("+ph+")")
			for _, s := range statuses {
				args = append(args, s)
			}
		}
	}
	if geo != "" && geo != "all" {
		where = append(where, "geo = ?")
		args = append(args, geo)
	}
	if strings.TrimSpace(q) != "" {
		where = append(where, "(raw_data LIKE ? OR final_draft LIKE ? OR tags LIKE ?)")
		pat := "%" + q + "%"
		args = append(args, pat, pat, pat)
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	args = append(args, limit)
	rows, err := c.db.Query(
		`SELECT id, raw_data, final_draft, tags, status, COALESCE(geo,'france'), COALESCE(taxonomy,''), parent_signal_id, COALESCE(is_update, 0), thread_id, COALESCE(triage_action,''), COALESCE(triage_score,0), COALESCE(source_count,1), created_at
		 FROM daemon_signals WHERE `+strings.Join(where, " AND ")+
			` ORDER BY id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StudioSignal
	for rows.Next() {
		var ls StudioSignal
		var rawData, finalDraft, tags, createdAt sql.NullString
		var parentID, threadID sql.NullInt64
		var isUpdate int
		if err := rows.Scan(&ls.ID, &rawData, &finalDraft, &tags, &ls.Status, &ls.Geo, &ls.TypeOuverture, &parentID, &isUpdate, &threadID, &ls.TriageAction, &ls.TriageScore, &ls.SourceCount, &createdAt); err != nil {
			return nil, err
		}
		if parentID.Valid {
			p := parentID.Int64
			ls.ParentSignalID = &p
		}
		if threadID.Valid {
			tid := threadID.Int64
			ls.ThreadID = &tid
		}
		ls.IsUpdate = isUpdate == 1
		ls = deriveStudioSignal(ls, rawData, finalDraft, tags)
		ls.CreatedAt = fromNull(createdAt)
		out = append(out, ls)
	}
	return out, rows.Err()
}

// deriveStudioSignal reconstruit source_title/url/contenu/fiabilité depuis
// raw_data (mergedTopic JSON), le brouillon final (final_draft.body) et tags.
func deriveStudioSignal(ls StudioSignal, rawData, finalDraft, tags sql.NullString) StudioSignal {
	var raw struct {
		ClusterTitle string            `json:"clusterTitle"`
		Articles     []json.RawMessage `json:"articles"`
	}
	_ = json.Unmarshal([]byte(fromNull(rawData)), &raw)
	ls.SourceTitle = raw.ClusterTitle
	if len(raw.Articles) > 0 {
		var art struct {
			URL        string `json:"url"`
			Content    string `json:"content"`
			SourceName string `json:"source_name"`
			TrustScore int    `json:"trust_score"`
		}
		_ = json.Unmarshal(raw.Articles[0], &art)
		if ls.SourceTitle == "" {
			ls.SourceTitle = art.SourceName
		}
		ls.SourceURL = art.URL
		ls.FlashContent = art.Content
		switch {
		case art.TrustScore >= 8:
			ls.Fiabilite = "haute"
		case art.TrustScore >= 6:
			ls.Fiabilite = "moyenne"
		default:
			ls.Fiabilite = "faible"
		}
	}
	// Le brouillon final prime : c'est lui qui sera publié.
	var draft struct {
		Body string `json:"body"`
	}
	_ = json.Unmarshal([]byte(fromNull(finalDraft)), &draft)
	if draft.Body != "" {
		ls.FlashContent = draft.Body
	}
	if ls.TypeOuverture == "" {
		ls.TypeOuverture = "📌 LE FAIT DU JOUR"
	}
	if ls.Fiabilite == "" {
		ls.Fiabilite = "moyenne"
	}
	var tagList []string
	_ = json.Unmarshal([]byte(fromNull(tags)), &tagList)
	ls.Tags = strings.Join(tagList, ",")
	return ls
}

// CountSignals — compteurs par statut pour les tabs du studio.
func (c *Client) CountSignals() (map[string]int64, error) {
	rows, err := c.db.Query(`SELECT status, COUNT(*) FROM daemon_signals GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var st string
		var n int64
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[st] = n
	}
	return out, rows.Err()
}

// DeleteSignals — suppression définitive depuis le studio.
func (c *Client) DeleteSignals(ids []ID) error {
	if len(ids) == 0 {
		return nil
	}
	ph := strings.TrimRight(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id.Number())
	}
	_, err := c.db.Exec(`DELETE FROM daemon_signals WHERE id IN (`+ph+`)`, args...)
	return err
}

// ── Mémoire éditoriale (Palier 1) ─────────────────────────────────────────

// MemoryEntry — une publication archivée dans la mémoire éditoriale.
type MemoryEntry struct {
	ID          int64  `json:"id"`
	SignalID    int64  `json:"signal_id"`
	Headline    string `json:"headline"`
	Body        string `json:"body"`
	Tags        string `json:"tags"`
	Geo         string `json:"geo"`
	Taxonomy    string `json:"taxonomy"`
	PublishedAt string `json:"published_at"`
}

// AddMemoryEntry — archive une publication dans la mémoire éditoriale.
func (c *Client) AddMemoryEntry(e MemoryEntry) error {
	_, err := c.db.Exec(`INSERT INTO daemon_memoire(signal_id, headline, body, tags, geo, taxonomy, published_at) VALUES(?,?,?,?,?,?,?)`,
		e.SignalID, e.Headline, e.Body, e.Tags, e.Geo, e.Taxonomy, e.PublishedAt)
	return err
}

// GetMemory — les entrées de mémoire des N derniers jours (les plus récentes
// d'abord, plafonnées à 100 pour borner le prompt).
func (c *Client) GetMemory(windowDays int) ([]MemoryEntry, error) {
	if windowDays <= 0 {
		windowDays = 30
	}
	cutoff := time.Now().AddDate(0, 0, -windowDays).UTC().Format(time.RFC3339)
	rows, err := c.db.Query(`SELECT id, signal_id, COALESCE(headline,''), COALESCE(body,''),
		COALESCE(tags,'[]'), COALESCE(geo,''), COALESCE(taxonomy,''), COALESCE(published_at,'')
		FROM daemon_memoire WHERE published_at >= ? ORDER BY published_at DESC LIMIT 100`, cutoff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemoryEntry
	for rows.Next() {
		var e MemoryEntry
		if err := rows.Scan(&e.ID, &e.SignalID, &e.Headline, &e.Body, &e.Tags, &e.Geo, &e.Taxonomy, &e.PublishedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ── Agenda du jour (décisions de l'orchestrateur) ─────────────────────────

// OrchestrationDecision — une décision du chef de desk à un cycle donné.
type OrchestrationDecision struct {
	ID          int64  `json:"id"`
	CycleID     int64  `json:"cycle_id"`
	SignalID    int64  `json:"signal_id"`
	SourceTitle string `json:"source_title"`
	Decision    string `json:"decision"`
	Taxonomy    string `json:"taxonomy"`
	Geo         string `json:"geo"`
	Angle       string `json:"angle"`
	Reason      string `json:"reason"`
	CreatedAt   string `json:"created_at"`
}

// RecordOrchestration — enregistre une décision de l'orchestrateur.
func (c *Client) RecordOrchestration(d OrchestrationDecision) error {
	_, err := c.db.Exec(`INSERT INTO daemon_orchestration(cycle_id, signal_id, decision, taxonomy, geo, angle, reason) VALUES(?,?,?,?,?,?,?)`,
		d.CycleID, d.SignalID, d.Decision, d.Taxonomy, d.Geo, d.Angle, d.Reason)
	return err
}

// GetOrchestration — les dernières décisions de l'orchestrateur, avec le
// titre du sujet (jointure daemon_signals) pour l'Agenda du jour du studio.
func (c *Client) GetOrchestration(limit int) ([]OrchestrationDecision, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := c.db.Query(`SELECT o.id, o.cycle_id, o.signal_id, o.decision,
		COALESCE(o.taxonomy,''), COALESCE(o.geo,''), COALESCE(o.angle,''), COALESCE(o.reason,''),
		o.created_at, COALESCE(s.raw_data,'')
		FROM daemon_orchestration o LEFT JOIN daemon_signals s ON s.id = o.signal_id
		ORDER BY o.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OrchestrationDecision
	for rows.Next() {
		var d OrchestrationDecision
		var raw string
		if err := rows.Scan(&d.ID, &d.CycleID, &d.SignalID, &d.Decision, &d.Taxonomy, &d.Geo, &d.Angle, &d.Reason, &d.CreatedAt, &raw); err != nil {
			return nil, err
		}
		var r struct {
			ClusterTitle string `json:"clusterTitle"`
		}
		_ = json.Unmarshal([]byte(raw), &r)
		d.SourceTitle = r.ClusterTitle
		out = append(out, d)
	}
	return out, rows.Err()
}

// ── Publications (file de diffusion locale) ─────────────────────────────────
