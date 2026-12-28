package nodes

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type editorialDossier struct {
	name     string
	keywords []string
	body     string
}

// loadMatchingDossiers charge les fiches de fond versionnées (config/dossiers/*.md)
// et ne retourne QUE celles dont au moins un mot-clé correspond au sujet en cours.
// Zéro coût en tokens sur les sujets non concernés.
func loadMatchingDossiers(clusterText string, overrideDirs ...string) string {
	normText := normalizeForKeywordMatch(clusterText)
	if normText == "" {
		return ""
	}
	dirs := overrideDirs
	if len(dirs) == 0 {
		dirs = []string{
			filepath.Join("config", "dossiers"),
			filepath.Join("daemon", "config", "dossiers"),
		}
	}
	var dir string
	for _, d := range dirs {
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			dir = d
			break
		}
	}
	if dir == "" {
		return ""
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var matched []editorialDossier
	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(strings.ToLower(ent.Name()), ".md") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, ent.Name()))
		if err != nil {
			continue
		}
		dos := parseDossierMarkdown(ent.Name(), string(raw))
		if len(dos.keywords) == 0 || dos.body == "" {
			continue
		}
		if dossierMatchesText(dos.keywords, normText) {
			matched = append(matched, dos)
		}
	}
	if len(matched) == 0 {
		return ""
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].name < matched[j].name })

	var sb strings.Builder
	sb.WriteString("\n\nFICHES DE FOND DE LA RÉDACTION (pioche UNIQUEMENT 1 ou 2 repères pertinents qui renforcent directement l'angle du post, sans jamais transformer une brève en dissertation) :\n")
	for _, d := range matched {
		fmt.Fprintf(&sb, "\n%s\n", truncateRunes(d.body, 5500))
	}
	return sb.String()
}

func parseDossierMarkdown(name, raw string) editorialDossier {
	dos := editorialDossier{name: name}
	text := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	lines := strings.Split(text, "\n")
	bodyStart := 0
	if len(lines) > 0 && strings.HasPrefix(strings.ToLower(strings.TrimSpace(lines[0])), "keywords:") {
		kwRaw := strings.TrimSpace(lines[0][len("keywords:"):])
		for _, part := range strings.Split(kwRaw, ",") {
			if kw := normalizeForKeywordMatch(part); kw != "" {
				dos.keywords = append(dos.keywords, kw)
			}
		}
		bodyStart = 1
	}
	dos.body = strings.TrimSpace(strings.Join(lines[bodyStart:], "\n"))
	return dos
}

func dossierMatchesText(keywords []string, normText string) bool {
	padded := " " + normText + " "
	for _, kw := range keywords {
		if strings.Contains(padded, " "+kw+" ") {
			return true
		}
	}
	return false
}

func normalizeForKeywordMatch(s string) string {
	var b strings.Builder
	lastSpace := true
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			b.WriteRune(r)
			lastSpace = false
		} else if !lastSpace {
			b.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(b.String())
}
