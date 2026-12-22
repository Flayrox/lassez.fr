package nodes

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

const (
	mediaBankMaxBytes = 10 << 20 // 10 Mo max par photo locale
)

var (
	nonSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

	allyKeywords = []string{
		"mélenchon", "melenchon", "jlm", "bompard", "panot", "guetté", "guette",
		"aubry", "lfi", "france insoumise", "insoumis", "npa", "poutou",
		"cgt", "solidaires", "ldh", "amnesty", "mamdani", "gauche", "syndicat",
	}
	opponentKeywords = []string{
		"macron", "attal", "philippe", "lisnard", "wauquiez", "nuñez", "nunez",
		"retailleau", "lecorneu", "lecornu", "darmanin", "barrot", "le pen",
		"bardella", "rn", "rassemblement national", "netanyahou", "netanyahu",
		"trump", "bolloré", "bollore", "cnews", "valeurs actuelles",
	}

	knownFigures = []struct {
		canonical string
		aliases   []string
	}{
		{"Manuel Bompard", []string{"manuel bompard", "bompard"}},
		{"Jean-Luc Mélenchon", []string{"jean-luc mélenchon", "jean-luc melenchon", "mélenchon", "melenchon", "jlm"}},
		{"Mathilde Panot", []string{"mathilde panot", "panot"}},
		{"Clémence Guetté", []string{"clémence guetté", "clemence guette", "guetté", "guette"}},
		{"Manon Aubry", []string{"manon aubry", "aubry"}},
		{"Emmanuel Macron", []string{"emmanuel macron", "macron"}},
		{"Gabriel Attal", []string{"gabriel attal", "attal"}},
		{"Édouard Philippe", []string{"édouard philippe", "edouard philippe"}},
		{"David Lisnard", []string{"david lisnard", "lisnard"}},
		{"Laurent Wauquiez", []string{"laurent wauquiez", "wauquiez"}},
		{"Marine Le Pen", []string{"marine le pen", "le pen"}},
		{"Jordan Bardella", []string{"jordan bardella", "bardella"}},
		{"Laurent Nuñez", []string{"laurent nuñez", "laurent nunez", "nuñez", "nunez"}},
		{"Bruno Retailleau", []string{"bruno retailleau", "retailleau"}},
		{"Jean-Noël Barrot", []string{"jean-noël barrot", "jean-noel barrot", "barrot"}},
		{"Benjamin Netanyahou", []string{"benjamin netanyahou", "netanyahou", "netanyahu"}},
		{"Donald Trump", []string{"donald trump", "trump"}},
		{"Zohran Mamdani", []string{"zohran mamdani", "mamdani"}},
	}
)

// ExtractKnownFigure repère la première personnalité politique connue dans un texte
// et retourne son nom propre correctement capitalisé.
func ExtractKnownFigure(text string) string {
	low := strings.ToLower(strings.TrimSpace(text))
	if low == "" {
		return ""
	}
	for _, f := range knownFigures {
		for _, alias := range f.aliases {
			if strings.Contains(low, alias) {
				return f.canonical
			}
		}
	}
	return ""
}

// InferMediaCamp détermine automatiquement le camp éditorial d'une personnalité ou scène.
func InferMediaCamp(subject, text string) string {
	low := strings.ToLower(strings.TrimSpace(subject + " " + text))
	for _, k := range opponentKeywords {
		if strings.Contains(low, k) {
			return "opponent"
		}
	}
	for _, k := range allyKeywords {
		if strings.Contains(low, k) {
			return "ally"
		}
	}
	return "neutral"
}

// inferMediaMood extrait les tags d'ambiance/émotion mentionnés dans le message Discord.
func inferMediaMood(note string) string {
	low := strings.ToLower(note)
	hints := []string{"souriant", "souriante", "digne", "calme", "foule", "meeting", "moche", "crispé", "crispe", "tendu", "vide", "clairsem", "grima"}
	var found []string
	for _, h := range hints {
		if strings.Contains(low, h) {
			found = append(found, h)
		}
	}
	return strings.Join(found, ", ")
}

func sanitizeMediaSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		switch r {
		case 'é', 'è', 'ê', 'ë':
			b.WriteByte('e')
		case 'à', 'â', 'ä':
			b.WriteByte('a')
		case 'î', 'ï':
			b.WriteByte('i')
		case 'ô', 'ö':
			b.WriteByte('o')
		case 'ù', 'û', 'ü':
			b.WriteByte('u')
		case 'ç':
			b.WriteByte('c')
		default:
			b.WriteRune(r)
		}
	}
	slug := nonSlugRe.ReplaceAllString(b.String(), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		slug = "visuel"
	}
	if len(slug) > 48 {
		slug = slug[:48]
	}
	return slug
}

func resolveMediaBankDir() string {
	if p := strings.TrimSpace(os.Getenv("MEDIA_BANK_DIR")); p != "" {
		return p
	}
	if st, err := os.Stat("/var/www/lassez-v2/data"); err == nil && st.IsDir() {
		return "/var/www/lassez-v2/data/media-bank"
	}
	return filepath.Join(".", "data", "media-bank")
}

func resolveMediaBankPublicBase() string {
	if u := strings.TrimSpace(os.Getenv("MEDIA_BANK_PUBLIC_BASE_URL")); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://lassez.fr/media-bank"
}

func mimeToImageExt(mimeType string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "image/jpeg", "image/jpg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}

// SaveMediaBankImage télécharge une image (SSRF-safe), la stocke durablement sur disque
// (pour ne jamais dépendre des liens CDN Discord expirants) et l'indexe dans daemon_media_bank.
func SaveMediaBankImage(ctx context.Context, client *store.Client, subject, note, sourceThread, imageURL string) (*store.MediaBankItem, error) {
	if client == nil {
		return nil, fmt.Errorf("store client nil")
	}
	sub := strings.TrimSpace(subject)
	if sub == "" {
		sub = strings.TrimSpace(note)
	}
	if sub == "" {
		sub = "visuel"
	}
	rawURL := strings.TrimSpace(imageURL)
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		return nil, fmt.Errorf("URL image invalide")
	}

	httpClient := &http.Client{
		Timeout:       20 * time.Second,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	rCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(rCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; LAssezBot/2.0; +https://lassez.fr)")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("téléchargement image HTTP %d", resp.StatusCode)
	}
	ext, ok := mimeToImageExt(resp.Header.Get("Content-Type"))
	if !ok {
		return nil, fmt.Errorf("format image non supporté (%s)", resp.Header.Get("Content-Type"))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, mediaBankMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) < 2048 || int64(len(data)) > mediaBankMaxBytes {
		return nil, fmt.Errorf("taille image hors bornes (%d octets)", len(data))
	}

	dir := resolveMediaBankDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	filename := fmt.Sprintf("%s-%d%s", sanitizeMediaSlug(sub), time.Now().UTC().UnixNano(), ext)
	localPath := filepath.Join(dir, filename)
	if err := os.WriteFile(localPath, data, 0644); err != nil {
		return nil, err
	}

	item := store.MediaBankItem{
		Subject:      sub,
		Camp:         InferMediaCamp(sub, note),
		ContextTags:  strings.TrimSpace(note),
		Mood:         inferMediaMood(note),
		LocalPath:    localPath,
		PublicURL:    resolveMediaBankPublicBase() + "/" + filename,
		SourceThread: strings.TrimSpace(sourceThread),
	}
	id, err := client.InsertMediaBankItem(item)
	if err != nil {
		_ = os.Remove(localPath)
		return nil, err
	}
	item.ID = id
	return &item, nil
}
