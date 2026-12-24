// Endpoints de configuration — le studio (studio.lassez.fr) lit et écrit
// daemon/config/config.yaml ici :
//
//	GET  /api/config  → la config actuelle en JSON (structure imbriquée = le YAML)
//	PATCH /api/config → fusionne un JSON partiel dans config.yaml et écrit
//
// La fusion se fait arbre YAML contre arbre YAML (yaml.v3) pour préserver
// les sections non gérées par le studio (trustMap, elections…) et les
// commentaires du fichier. Écriture atomique + backup .bak avant chaque
// écriture. Le resolver est invalidé pour que le daemon relise le fichier.
package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/Flayrox/lassez.fr/daemon/internal/nodes"
	"gopkg.in/yaml.v3"
)

var configWriteMu sync.Mutex

// allowedModels — liste blanche serveur des modèles IA actifs. Empêche tout
// client périmé ou patch mal formé de réintroduire un modèle mort (ex: 3.7-flash).
var allowedModels = map[string]bool{
	"gemini-decision-2":     true,
	"gemini-helium":         true,
	"gemini-4-hydrogen":     true,
	"gemini-3.8-flash":      true,
	"gemini-3.5-flash-lite": true,
	"gemini-embedding-001":  true,
}

func configETag(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return `"` + hex.EncodeToString(sum[:8]) + `"`, nil
}

// normalizeETag nettoie un ETag renvoyé par un reverse proxy (Caddy/Nginx) :
// supprime le préfixe weak (W/), les guillemets et les suffixes de compression (-zstd, -gzip, -br, -deflate).
func normalizeETag(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(s), "w/") {
		s = strings.TrimSpace(s[2:])
	}
	s = strings.Trim(s, `"`)
	for _, suf := range []string{"-zstd", "-gzip", "-br", "-deflate"} {
		if strings.HasSuffix(strings.ToLower(s), suf) {
			s = s[:len(s)-len(suf)]
			break
		}
	}
	return s
}

func etagMatches(ifMatchHeader, curETag string) bool {
	target := normalizeETag(curETag)
	for _, part := range strings.Split(ifMatchHeader, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if p == "*" || normalizeETag(p) == target {
			return true
		}
	}
	return false
}

func (srv *Server) getConfig(w http.ResponseWriter, r *http.Request) {
	doc, err := readConfigNode(srv.ConfigPath)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if etag, err := configETag(srv.ConfigPath); err == nil {
		w.Header().Set("ETag", etag)
	}
	var out map[string]any
	if err := doc.Decode(&out); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, out)
}

// secretsPath — daemon/config/.secrets.yaml (gitignoré) : clés API des plateformes,
// jamais dans config.yaml versionné.
func (srv *Server) secretsPath() string {
	return filepath.Join(filepath.Dir(srv.ConfigPath), ".secrets.yaml")
}

// GeminiKeyPoolEntry expose une clé du pool Gemini sous forme masquée uniquement.
type GeminiKeyPoolEntry struct {
	Index     int    `json:"index"`
	Masked    string `json:"masked"`
	Source    string `json:"source"` // "env" | "secrets"
	Removable bool   `json:"removable"`
}

func readEnvGeminiKeys() []string {
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	for i := 1; i <= 20; i++ {
		k := strings.TrimSpace(os.Getenv(fmt.Sprintf("GEMINI_API_KEY_%d", i)))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out
}

func readSecretsGeminiKeys(doc *yaml.Node) []string {
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil
	}
	idx := findKey(root, "geminiApiKeys")
	if idx < 0 {
		return nil
	}
	seq := root.Content[idx+1]
	if seq.Kind != yaml.SequenceNode {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(seq.Content))
	for _, n := range seq.Content {
		if n.Kind != yaml.ScalarNode {
			continue
		}
		k := strings.TrimSpace(n.Value)
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out
}

func setSecretsGeminiKeys(doc *yaml.Node, keys []string) {
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return
	}
	seq := &yaml.Node{Kind: yaml.SequenceNode}
	for _, k := range keys {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		seq.Content = append(seq.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k})
	}
	if idx := findKey(root, "geminiApiKeys"); idx >= 0 {
		root.Content[idx+1] = seq
		return
	}
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "geminiApiKeys"},
		seq,
	)
}

func buildGeminiKeyPool(doc *yaml.Node) []GeminiKeyPoolEntry {
	seen := map[string]bool{}
	out := make([]GeminiKeyPoolEntry, 0, 8)
	for _, k := range readEnvGeminiKeys() {
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, GeminiKeyPoolEntry{
			Index:     len(out) + 1,
			Masked:    nodes.MaskAPIKey(k),
			Source:    "env",
			Removable: false,
		})
	}
	for _, k := range readSecretsGeminiKeys(doc) {
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, GeminiKeyPoolEntry{
			Index:     len(out) + 1,
			Masked:    nodes.MaskAPIKey(k),
			Source:    "secrets",
			Removable: true,
		})
	}
	return out
}

func popMappingScalar(doc *yaml.Node, key string) (val string, found bool) {
	if doc == nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return "", false
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return "", false
	}
	idx := findKey(root, key)
	if idx < 0 {
		return "", false
	}
	v := root.Content[idx+1]
	root.Content = append(root.Content[:idx], root.Content[idx+2:]...)
	if v.Kind == yaml.ScalarNode {
		return strings.TrimSpace(v.Value), true
	}
	return "", true
}

func (srv *Server) getSecrets(w http.ResponseWriter, r *http.Request) {
	doc, err := readConfigNode(srv.secretsPath())
	if err != nil {
		// Pas encore de fichier secrets → objet vide + pool issu de l'env.
		writeJSON(w, 200, map[string]any{
			"publisher":     map[string]any{},
			"geminiKeyPool": buildGeminiKeyPool(nil),
		})
		return
	}
	var out map[string]any
	if err := doc.Decode(&out); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if out == nil {
		out = map[string]any{}
	}
	// Jamais de clés brutes geminiApiKeys dans la réponse HTTP.
	delete(out, "geminiApiKeys")
	out["geminiKeyPool"] = buildGeminiKeyPool(doc)
	writeJSON(w, 200, out)
}

func (srv *Server) patchSecrets(w http.ResponseWriter, r *http.Request) {
	var patch yaml.Node
	dec := yaml.NewDecoder(r.Body)
	if err := dec.Decode(&patch); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, 400, map[string]any{"error": "body invalide : " + err.Error()})
		return
	}
	doc, err := readConfigNode(srv.secretsPath())
	if err != nil {
		// Premier enregistrement : on part d'un document vide.
		doc = &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode}}}
	}

	// Empêche un patch brut de remplacer accidentellement geminiApiKeys sans validation.
	popMappingScalar(&patch, "geminiApiKeys")
	addKey, hasAdd := popMappingScalar(&patch, "addGeminiApiKey")
	removeMasked, hasRemoveMasked := popMappingScalar(&patch, "removeGeminiApiKeyMasked")
	removeIndexRaw, hasRemoveIndex := popMappingScalar(&patch, "removeGeminiApiKeyIndex")

	changed := false

	if hasAdd {
		if len(addKey) < 16 {
			writeJSON(w, 400, map[string]any{"error": "clé Gemini invalide (16 caractères minimum requis)"})
			return
		}
		exists := false
		for _, k := range readEnvGeminiKeys() {
			if k == addKey {
				exists = true
				break
			}
		}
		secretsKeys := readSecretsGeminiKeys(doc)
		if !exists {
			for _, k := range secretsKeys {
				if k == addKey {
					exists = true
					break
				}
			}
		}
		if !exists {
			secretsKeys = append(secretsKeys, addKey)
			setSecretsGeminiKeys(doc, secretsKeys)
			changed = true
		}
	}

	if hasRemoveMasked && removeMasked != "" {
		secretsKeys := readSecretsGeminiKeys(doc)
		next := make([]string, 0, len(secretsKeys))
		removed := false
		for _, k := range secretsKeys {
			if !removed && nodes.MaskAPIKey(k) == removeMasked {
				removed = true
				continue
			}
			next = append(next, k)
		}
		if removed {
			setSecretsGeminiKeys(doc, next)
			changed = true
		}
	}

	if hasRemoveIndex && removeIndexRaw != "" {
		targetIdx, convErr := strconv.Atoi(removeIndexRaw)
		if convErr != nil || targetIdx < 1 {
			writeJSON(w, 400, map[string]any{"error": "removeGeminiApiKeyIndex invalide"})
			return
		}
		pool := buildGeminiKeyPool(doc)
		var target *GeminiKeyPoolEntry
		for i := range pool {
			if pool[i].Index == targetIdx {
				target = &pool[i]
				break
			}
		}
		if target == nil {
			writeJSON(w, 404, map[string]any{"error": "clé introuvable dans le pool"})
			return
		}
		if !target.Removable {
			writeJSON(w, 400, map[string]any{"error": "impossible de supprimer une clé définie dans l'environnement"})
			return
		}
		secretsKeys := readSecretsGeminiKeys(doc)
		next := make([]string, 0, len(secretsKeys))
		removed := false
		for _, k := range secretsKeys {
			if !removed && nodes.MaskAPIKey(k) == target.Masked {
				removed = true
				continue
			}
			next = append(next, k)
		}
		if removed {
			setSecretsGeminiKeys(doc, next)
			changed = true
		}
	}

	if !isEmptyDocument(&patch) {
		if mergeNode(doc, &patch) {
			changed = true
		}
	}

	if !changed {
		writeJSON(w, 200, map[string]any{"ok": true, "geminiKeyPool": buildGeminiKeyPool(doc)})
		return
	}
	if err := writeConfigNodeWithPerm(srv.secretsPath(), doc, 0o600); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	if srv.Resolver != nil {
		srv.Resolver.Invalidate()
	}
	writeJSON(w, 200, map[string]any{"ok": true, "geminiKeyPool": buildGeminiKeyPool(doc)})
}

func (srv *Server) patchConfig(w http.ResponseWriter, r *http.Request) {
	var patch yaml.Node
	dec := yaml.NewDecoder(r.Body)
	if err := dec.Decode(&patch); err != nil {
		if writeMaxBytesIfTooLarge(w, err) {
			return
		}
		writeJSON(w, 400, map[string]any{"error": "body YAML/JSON invalide : " + err.Error()})
		return
	}

	if isEmptyDocument(&patch) {
		writeJSON(w, 400, map[string]any{"error": "body vide ou non-objet"})
		return
	}

	// Verrou optimiste : si le client envoie If-Match, on refuse d'écraser une
	// configuration plus récente modifiée ailleurs (autre onglet / CLI),
	// tout en tolérant les suffixes de compression ajoutés par Caddy/Nginx (-zstd, -gzip, -br).
	if ifMatch := strings.TrimSpace(r.Header.Get("If-Match")); ifMatch != "" && ifMatch != "*" {
		curETag, err := configETag(srv.ConfigPath)
		if err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		if !etagMatches(ifMatch, curETag) {
			w.Header().Set("ETag", curETag)
			writeJSON(w, http.StatusPreconditionFailed, map[string]any{
				"error": "La configuration a été modifiée ailleurs. Rechargez la page avant d'enregistrer.",
			})
			return
		}
	}

	// Validation serveur stricte (modèles actifs, URLs RSS, bornes numériques).
	var patchMap map[string]any
	if err := patch.Decode(&patchMap); err != nil {
		writeJSON(w, 400, map[string]any{"error": "structure de config invalide : " + err.Error()})
		return
	}
	if errs := validateConfigPatch(patchMap); len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":   "Configuration refusée : " + strings.Join(errs, " · "),
			"details": errs,
		})
		return
	}

	doc, err := readConfigNode(srv.ConfigPath)
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}

	if !mergeNode(doc, &patch) {
		if etag, err := configETag(srv.ConfigPath); err == nil {
			w.Header().Set("ETag", etag)
		}
		writeJSON(w, 200, map[string]any{"ok": true, "changed": false})
		return
	}

	if err := writeConfigNode(srv.ConfigPath, doc); err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}

	// Le daemon relit le YAML au prochain accès (cache 30 s du resolver).
	if srv.Resolver != nil {
		srv.Resolver.Invalidate()
	}

	if etag, err := configETag(srv.ConfigPath); err == nil {
		w.Header().Set("ETag", etag)
	}
	var out map[string]any
	if err := doc.Decode(&out); err == nil {
		writeJSON(w, 200, out)
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func validateConfigPatch(m map[string]any) []string {
	var errs []string
	checkModel := func(field, val string) {
		v := strings.TrimSpace(val)
		if v == "" {
			return
		}
		if !allowedModels[v] {
			errs = append(errs, fmt.Sprintf("%s=%q non autorisé (modèle obsolète ou inconnu)", field, v))
		}
	}
	asMap := func(v any) map[string]any {
		if x, ok := v.(map[string]any); ok {
			return x
		}
		return nil
	}
	asInt := func(v any) (int, bool) {
		switch x := v.(type) {
		case int:
			return x, true
		case int64:
			return int(x), true
		case float64:
			return int(x), true
		}
		return 0, false
	}

	if orch := asMap(m["orchestrator"]); orch != nil {
		if s, ok := orch["aiModel"].(string); ok {
			checkModel("orchestrator.aiModel", s)
		}
	}
	if res := asMap(m["research"]); res != nil {
		if s, ok := res["aiModelFlash"].(string); ok {
			checkModel("research.aiModelFlash", s)
		}
		if s, ok := res["aiModelDecrypt"].(string); ok {
			checkModel("research.aiModelDecrypt", s)
		}
	}
	if ed := asMap(m["editorial"]); ed != nil {
		if s, ok := ed["aiModelPro"].(string); ok {
			checkModel("editorial.aiModelPro", s)
		}
		if byFmt := asMap(ed["modelByFormat"]); byFmt != nil {
			for k, v := range byFmt {
				if s, ok := v.(string); ok {
					checkModel("editorial.modelByFormat."+k, s)
				}
			}
		}
		if byType := asMap(ed["modelByType"]); byType != nil {
			for k, v := range byType {
				if s, ok := v.(string); ok {
					checkModel("editorial.modelByType."+k, s)
				}
			}
		}
	}
	if reg, ok := m["modelRegistry"].([]any); ok {
		for _, item := range reg {
			if row := asMap(item); row != nil {
				if s, ok := row["value"].(string); ok {
					checkModel("modelRegistry.value", s)
				}
			}
		}
	}
	if ing := asMap(m["ingestion"]); ing != nil {
		if srcs := asMap(ing["sources"]); srcs != nil {
			if rss, ok := srcs["rss"].([]any); ok {
				for _, item := range rss {
					s, ok := item.(string)
					if !ok {
						errs = append(errs, "ingestion.sources.rss contient une entrée non-texte")
						continue
					}
					u, err := url.Parse(strings.TrimSpace(s))
					if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
						errs = append(errs, fmt.Sprintf("URL RSS invalide : %q", s))
					}
				}
			}
		}
	}
	if sched := asMap(m["scheduling"]); sched != nil {
		if n, ok := asInt(sched["scrapingIntervalMinutes"]); ok && (n < 1 || n > 1440) {
			errs = append(errs, fmt.Sprintf("scheduling.scrapingIntervalMinutes=%d hors bornes (1..1440)", n))
		}
	}
	if pub := asMap(m["publisher"]); pub != nil {
		if n, ok := asInt(pub["quietHoursStart"]); ok && (n < 0 || n > 23) {
			errs = append(errs, fmt.Sprintf("publisher.quietHoursStart=%d hors bornes (0..23)", n))
		}
		if n, ok := asInt(pub["quietHoursEnd"]); ok && (n < 0 || n > 23) {
			errs = append(errs, fmt.Sprintf("publisher.quietHoursEnd=%d hors bornes (0..23)", n))
		}
	}
	if mem := asMap(m["memory"]); mem != nil {
		if n, ok := asInt(mem["windowDays"]); ok && (n < 1 || n > 3650) {
			errs = append(errs, fmt.Sprintf("memory.windowDays=%d hors bornes (1..3650)", n))
		}
	}
	return errs
}

// ── Fusion YAML (préserve commentaires + sections non patchées) ────────────

func readConfigNode(path string) (*yaml.Node, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func writeConfigNode(path string, doc *yaml.Node) error {
	return writeConfigNodeWithPerm(path, doc, 0o644)
}

func writeConfigNodeWithPerm(path string, doc *yaml.Node, perm os.FileMode) error {
	raw, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	configWriteMu.Lock()
	defer configWriteMu.Unlock()

	dir := filepath.Dir(path)
	dirPerm := os.FileMode(0o755)
	if perm == 0o600 {
		dirPerm = 0o700
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(dir, dirPerm); err != nil {
			return err
		}
	}

	// Backup du dernier état valide avant édition (jamais de config perdue).
	if cur, err := os.ReadFile(path); err == nil {
		_ = atomicWriteFile(path+".bak", cur, perm)
	}
	return atomicWriteFile(path, raw, perm)
}

// atomicWriteFile écrit via CreateTemp + Chmod + Sync + Close + Rename et nettoie en cas d'erreur.
func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if err := f.Chmod(perm); err != nil {
		_ = f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// isEmptyDocument — true si le document YAML décodé ne contient aucun contenu.
func isEmptyDocument(n *yaml.Node) bool {
	if n == nil || n.Kind == 0 {
		return true
	}
	if n.Kind == yaml.DocumentNode {
		if len(n.Content) == 0 {
			return true
		}
		return isEmptyDocument(n.Content[0])
	}
	if n.Kind == yaml.MappingNode {
		return len(n.Content) == 0
	}
	return false
}

// mergeNode fusionne src dans dst. Les mappings se fusionnent clé à clé ;
// tout le reste (scalaires, séquences) est remplacé si différent.
// Retourne true si quelque chose a changé.
func mergeNode(dst, src *yaml.Node) bool {
	if dst == nil || src == nil {
		return false
	}
	if dst.Kind == yaml.DocumentNode && src.Kind == yaml.DocumentNode {
		if len(dst.Content) == 0 || len(src.Content) == 0 {
			return false
		}
		return mergeNode(dst.Content[0], src.Content[0])
	}
	if dst.Kind == yaml.MappingNode && src.Kind == yaml.MappingNode {
		changed := false
		for i := 0; i+1 < len(src.Content); i += 2 {
			k := src.Content[i]
			v := src.Content[i+1]
			if j := findKey(dst, k.Value); j >= 0 {
				changed = mergeNode(dst.Content[j+1], v) || changed
			} else {
				dst.Content = append(dst.Content, k, v)
				changed = true
			}
		}
		return changed
	}
	if !nodesEqual(dst, src) {
		replaceNode(dst, src)
		return true
	}
	return false
}

func findKey(m *yaml.Node, key string) int {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return i
		}
	}
	return -1
}

func nodesEqual(a, b *yaml.Node) bool {
	if a == nil || b == nil || a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case yaml.ScalarNode:
		return a.Value == b.Value && a.Tag == b.Tag
	case yaml.SequenceNode:
		if len(a.Content) != len(b.Content) {
			return false
		}
		for i := range a.Content {
			if !nodesEqual(a.Content[i], b.Content[i]) {
				return false
			}
		}
		return true
	default: // mapping : laissé à mergeNode
		return false
	}
}

func replaceNode(dst, src *yaml.Node) {
	head, line, foot := dst.HeadComment, dst.LineComment, dst.FootComment
	dst.Kind = src.Kind
	dst.Style = src.Style
	dst.Tag = src.Tag
	dst.Value = src.Value
	dst.Anchor = src.Anchor
	dst.Alias = src.Alias
	dst.Content = src.Content
	// On garde la doc du fichier existant quand le patch n'apporte pas de commentaire.
	if src.HeadComment != "" {
		dst.HeadComment = src.HeadComment
	} else {
		dst.HeadComment = head
	}
	if src.LineComment != "" {
		dst.LineComment = src.LineComment
	} else {
		dst.LineComment = line
	}
	if src.FootComment != "" {
		dst.FootComment = src.FootComment
	} else {
		dst.FootComment = foot
	}
}
