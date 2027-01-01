// Package store — stockage local du pipeline (SQLite + settings YAML).
//
// Anciennement un client REST vers le CMS ; depuis le pivot local, ce
// fichier implémente l'API du pipeline avec un stockage 100% local :
//   - signaux, seen-urls et publications → SQLite (data/pipeline.db, tables daemon_*)
//   - settings → config/config.yaml aplati en map (clés historiques préservées)
//
// Les nœuds du pipeline ne changent pas : ils continuent d'appeler
// client.GetSignalsByStatus / UpdateSignal / CreateSignals / etc.
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Client struct {
	db       *sql.DB
	settings func() (map[string]any, error)
	dbPath   string
}

// ID — identifiant de signal/publication (entier sérialisé en chaîne).
type ID string

// Number convertit l'ID en entier si possible.
func (id ID) Number() int64 {
	n, _ := strconv.ParseInt(string(id), 10, 64)
	return n
}

// Signal — document du pipeline (miroir de l'ancienne collection CMS).
type Signal struct {
	ID             ID              `json:"id"`
	RawData        json.RawMessage `json:"raw_data"`
	FinalDraft     json.RawMessage `json:"final_draft"`
	Tags           json.RawMessage `json:"tags"`
	Status         string          `json:"status"`
	Taxonomy       string          `json:"taxonomy"`
	Geo            string          `json:"geo"`
	ImageURL       string          `json:"image_url"`
	ParentSignalID *int64          `json:"parent_signal_id,omitempty"`
	ThreadID       *int64          `json:"thread_id,omitempty"`
	IsUpdate       bool            `json:"is_update"`
	TriageAction   string          `json:"triage_action,omitempty"`
	TriageScore    float64         `json:"triage_score,omitempty"`
	SourceCount    int             `json:"source_count,omitempty"`
	CreatedAt      string          `json:"created_at"`
}

// StudioSignal — vue de daemon_signals pour la page Signaux du studio (même
// forme que l'ancienne table radar_posts : source_title, flash_content…).
type StudioSignal struct {
	ID             int64   `json:"id"`
	SourceTitle    string  `json:"source_title"`
	FlashContent   string  `json:"flash_content"`
	SourceURL      string  `json:"source_url"`
	Status         string  `json:"status"`
	Geo            string  `json:"geo"`
	TypeOuverture  string  `json:"type_ouverture"`
	Fiabilite      string  `json:"fiabilite"`
	Tags           string  `json:"tags"`
	ParentSignalID *int64  `json:"parent_signal_id,omitempty"`
	IsUpdate       bool    `json:"is_update"`
	ThreadID       *int64  `json:"thread_id,omitempty"`
	TriageAction   string  `json:"triage_action,omitempty"`
	TriageScore    float64 `json:"triage_score,omitempty"`
	SourceCount    int     `json:"source_count,omitempty"`
	CreatedAt      string  `json:"created_at"`
}

type TaxonomyTemplate struct {
	Name         string   `json:"name"`                // clé système (FLASH, ALERTE…) — utilisée pour matcher
	DisplayName  string   `json:"display_name"`        // nom affiché (🚨 FLASH)
	PromptText   string   `json:"format_instructions"` // consigne / formatInstructions envoyée à l'IA
	Examples     []string `json:"examples"`            // few-shot learning — posts d'exemple
	OutputSchema string   `json:"output_schema"`       // schéma JSON de sortie attendu
	Description  string   `json:"description"`         // quand utiliser ce format (pour le Researcher)
	Active       bool     `json:"active"`
	SortOrder    int      `json:"sort_order"`
}

type Source struct {
	ID                ID     `json:"id"`
	URL               string `json:"url"`
	Type              string `json:"type"`
	SourceName        string `json:"source_name"`
	SourceBias        string `json:"source_bias"`
	TrustScore        int    `json:"trust_score"`
	AllowSourceImages bool   `json:"allow_source_images"`
	Active            bool   `json:"active"`
}

type Publication struct {
	ID          ID              `json:"id"`
	Signal      json.RawMessage `json:"signal"`
	Platform    string          `json:"platform"`
	Status      string          `json:"status"`
	ScheduledAt time.Time       `json:"scheduled_at"`
	PublishedAt *time.Time      `json:"published_at"`
}

func (p *Publication) TopicID() (ID, bool) {
	if len(p.Signal) == 0 {
		return "", false
	}
	var s string
	if err := json.Unmarshal(p.Signal, &s); err == nil {
		return ID(s), true
	}
	var obj struct {
		ID ID `json:"id"`
	}
	if err := json.Unmarshal(p.Signal, &obj); err == nil && obj.ID != "" {
		return obj.ID, true
	}
	return "", false
}

func (p *Publication) Topic() (*Signal, bool) {
	var sig Signal
	if err := json.Unmarshal(p.Signal, &sig); err == nil && sig.ID != "" {
		return &sig, true
	}
	return nil, false
}

type PublicationInput struct {
	TopicID     ID
	Platform    string
	Status      string
	ScheduledAt time.Time
}

// ── Construction ────────────────────────────────────────────────────────────

// NewLocal ouvre le SQLite local (tables daemon_*) et branche le provider
// de settings (config YAML aplatie). WAL activé : lectures du studio pendant
// que le daemon écrit.
func NewLocal(dbPath string, settingsProvider func() (map[string]any, error)) (*Client, error) {
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}
	db, err := sql.Open("sqlite", dbPath+"?mode=rwc")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, pragma := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := db.Exec(pragma); err != nil {
			log.Printf("[store-local] pragma %q : %v", pragma, err)
		}
	}
	c := &Client{db: db, settings: settingsProvider, dbPath: dbPath}
	if err := c.migrate(); err != nil {
		return nil, fmt.Errorf("migration daemon_* : %w", err)
	}
	return c, nil
}

// DBPath — chemin du fichier SQLite (utilisé pour dériver le dossier des
// bases par élection : data/pipeline.db → data/elections/).
func (c *Client) DBPath() string { return c.dbPath }

func (c *Client) Close() error { return c.db.Close() }

// BaseURL — identité locale (les nœuds l'affichent au démarrage).
func (c *Client) BaseURL() string { return "local://sqlite" }

// ── Settings (YAML) ─────────────────────────────────────────────────────────

func (c *Client) GetSettings() (map[string]any, error) {
	if c.settings == nil {
		return map[string]any{}, nil
	}
	return c.settings()
}

func (c *Client) EnsureSettings() error { return nil } // plus de global à créer

func (c *Client) UpdateSettings(map[string]any) error { return nil } // heartbeat = no-op

// AppendLog — no-op conservé pour compat ; le fichier daemon.log suffit.
func (c *Client) AppendLog(string, string, string) {}

func (c *Client) PruneLogs(time.Time) error { return nil }

// ── helpers ─────────────────────────────────────────────────────────────────

func strVal(v ...any) string {
	for _, x := range v {
		if s, ok := x.(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func boolVal(vs ...any) bool {
	for _, v := range vs {
		switch b := v.(type) {
		case bool:
			return b
		case string:
			return strings.EqualFold(b, "true")
		}
	}
	return false
}

// ── Chat IA & Conversations persistantes ──────────────────────────────────────

type ChatSession struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	PipelineID string `json:"pipeline_id"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type ChatMessageRecord struct {
	ID        int64  `json:"id"`
	SessionID string `json:"session_id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Action    string `json:"action"`
	CreatedAt string `json:"created_at"`
}

func (c *Client) ListChatSessions(pipelineID string) ([]ChatSession, error) {
	query := `SELECT id, title, pipeline_id, created_at, updated_at FROM daemon_chat_sessions`
	var args []any
	if pipelineID != "" && pipelineID != "ALL" {
		query += ` WHERE pipeline_id = ?`
		args = append(args, pipelineID)
	}
	query += ` ORDER BY updated_at DESC LIMIT 50`

	rows, err := c.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []ChatSession
	for rows.Next() {
		var cs ChatSession
		if err := rows.Scan(&cs.ID, &cs.Title, &cs.PipelineID, &cs.CreatedAt, &cs.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, cs)
	}
	return list, rows.Err()
}

func (c *Client) GetChatMessages(sessionID string) ([]ChatMessageRecord, error) {
	rows, err := c.db.Query(`SELECT id, session_id, role, content, COALESCE(action, ''), created_at FROM daemon_chat_messages WHERE session_id = ? ORDER BY id ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []ChatMessageRecord
	for rows.Next() {
		var m ChatMessageRecord
		if err := rows.Scan(&m.ID, &m.SessionID, &m.Role, &m.Content, &m.Action, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func (c *Client) SaveChatMessage(sessionID, role, content, action, pipelineID string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	title := content
	r := []rune(content)
	if len(r) > 40 {
		title = string(r[:40]) + "…"
	}

	_, err := c.db.Exec(`INSERT INTO daemon_chat_sessions (id, title, pipeline_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET updated_at = excluded.updated_at`,
		sessionID, title, pipelineID, now, now)
	if err != nil {
		return err
	}

	_, err = c.db.Exec(`INSERT INTO daemon_chat_messages (session_id, role, content, action, created_at) VALUES (?, ?, ?, ?, ?)`,
		sessionID, role, content, action, now)
	return err
}

func (c *Client) DeleteChatSession(sessionID string) error {
	_, _ = c.db.Exec(`DELETE FROM daemon_chat_messages WHERE session_id = ?`, sessionID)
	_, err := c.db.Exec(`DELETE FROM daemon_chat_sessions WHERE id = ?`, sessionID)
	return err
}
