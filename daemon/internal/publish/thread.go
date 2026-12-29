package publish

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxThreadChunks   = 5
	threadSuffixSlack = 7 // réserve pour " (1/5)" / " (10/10)"
)

// BuildSocialBody retourne le corps prêt pour les réseaux à limite de caractères.
// On privilégie msg.Body seul (qui inclut déjà le titre sur nos ALERTE et le
// préfixe « 🚨 FLASH | … ») pour éviter toute duplication du titre.
func BuildSocialBody(msg Message) string {
	if b := strings.TrimSpace(msg.Body); b != "" {
		return b
	}
	return strings.TrimSpace(msg.Headline)
}

// SplitThread découpe proprement un texte (+ URL optionnelle) en 1 à 5 posts
// respectant strictement maxLen runes par post :
//   - si le texte (+ URL) tient dans maxLen, retourne 1 seul post sans suffixe ;
//   - sinon découpe sur \n\n, puis fins de phrases, puis espaces (jamais en
//     milieu de mot) et ajoute " (i/N)" à chaque post.
func SplitThread(text, url string, includeURL bool, maxLen int) []string {
	cleanText := strings.TrimSpace(text)
	cleanURL := ""
	if includeURL {
		cleanURL = strings.TrimSpace(url)
	}

	if maxLen <= 0 {
		if cleanURL != "" {
			if cleanText == "" {
				return []string{cleanURL}
			}
			return []string{cleanText + "\n\n" + cleanURL}
		}
		if cleanText == "" {
			return nil
		}
		return []string{cleanText}
	}

	// Cas simple : tout tient dans un seul post sans suffixe (1/2).
	single := cleanText
	if cleanURL != "" {
		if single == "" {
			single = cleanURL
		} else {
			single = single + "\n\n" + cleanURL
		}
	}
	if single == "" {
		return nil
	}
	if utf8.RuneCountInString(single) <= maxLen {
		return []string{single}
	}

	// Thread multi-posts : on réserve threadSuffixSlack runes pour " (i/N)".
	limit := maxLen - threadSuffixSlack
	if limit < 20 {
		limit = maxLen
	}

	chunks := splitCleanChunks(cleanText, limit, maxThreadChunks)
	if len(chunks) == 0 && cleanURL == "" {
		return []string{Truncate(cleanText, maxLen)}
	}

	// Place l'URL à la fin du dernier chunk si elle tient, sinon dans un chunk dédié.
	if cleanURL != "" {
		if len(chunks) == 0 {
			chunks = []string{Truncate(cleanURL, maxLen)}
		} else {
			lastIdx := len(chunks) - 1
			candidate := chunks[lastIdx] + "\n\n" + cleanURL
			if utf8.RuneCountInString(candidate) <= limit {
				chunks[lastIdx] = candidate
			} else if len(chunks) < maxThreadChunks && utf8.RuneCountInString(cleanURL) <= limit {
				chunks = append(chunks, cleanURL)
			} else {
				// Plus de place pour un chunk supplémentaire : on tronque le dernier
				// proprement pour préserver l'URL intacte dans la limite.
				chunks[lastIdx] = AppendURL(chunks[lastIdx], cleanURL, limit)
			}
		}
	}

	if len(chunks) == 1 {
		return []string{Truncate(chunks[0], maxLen)}
	}

	total := len(chunks)
	out := make([]string, total)
	for i, c := range chunks {
		suffix := fmt.Sprintf(" (%d/%d)", i+1, total)
		avail := maxLen - utf8.RuneCountInString(suffix)
		body := strings.TrimSpace(c)
		if avail > 0 && utf8.RuneCountInString(body) > avail {
			body = Truncate(body, avail)
		}
		out[i] = body + suffix
	}
	return out
}

func splitCleanChunks(text string, limit, maxChunks int) []string {
	remaining := strings.TrimSpace(text)
	if remaining == "" {
		return nil
	}
	var out []string
	for remaining != "" && len(out) < maxChunks {
		if utf8.RuneCountInString(remaining) <= limit {
			out = append(out, remaining)
			break
		}
		// Si c'est le dernier chunk autorisé, on tronque proprement à la frontière de mot.
		if len(out) == maxChunks-1 {
			cut := bestSplitIndex(remaining, limit-1)
			part := strings.TrimSpace(remaining[:cut])
			if part == "" {
				part = Truncate(remaining, limit)
			} else {
				part = strings.TrimRight(part, ".,;: ") + "…"
			}
			out = append(out, Truncate(part, limit))
			break
		}
		cut := bestSplitIndex(remaining, limit)
		if cut <= 0 {
			cut = runeByteOffset(remaining, limit)
		}
		part := strings.TrimSpace(remaining[:cut])
		if part == "" {
			break
		}
		out = append(out, part)
		remaining = strings.TrimSpace(remaining[cut:])
	}
	return out
}

// bestSplitIndex renvoie l'index en octets UTF-8 idéal pour couper s dans les
// limit premières runes : \n\n > fin de phrase > saut de ligne > espace.
func bestSplitIndex(s string, limit int) int {
	byteCap := runeByteOffset(s, limit)
	if byteCap <= 0 {
		return 0
	}
	if byteCap >= len(s) {
		return len(s)
	}
	window := s[:byteCap]
	minUseful := byteCap / 3

	// 1. Saut de paragraphe "\n\n".
	if idx := strings.LastIndex(window, "\n\n"); idx >= minUseful {
		return idx
	}
	// 2. Fin de phrase (. / ! / ? suivi d'espace ou fin de ligne).
	bestSent := -1
	for _, sep := range []string{".\n", "!\n", "?\n", ". ", "! ", "? "} {
		if idx := strings.LastIndex(window, sep); idx+1 > bestSent {
			bestSent = idx + 1 // inclut la ponctuation
		}
	}
	if bestSent >= minUseful {
		return bestSent
	}
	// 3. Saut de ligne simple.
	if idx := strings.LastIndex(window, "\n"); idx >= minUseful {
		return idx
	}
	// 4. Espace (jamais au milieu d'un mot).
	if idx := strings.LastIndex(window, " "); idx > 0 {
		return idx
	}
	return byteCap
}

func runeByteOffset(s string, maxRunes int) int {
	if maxRunes <= 0 {
		return 0
	}
	count := 0
	for i := range s {
		if count == maxRunes {
			return i
		}
		count++
	}
	return len(s)
}
