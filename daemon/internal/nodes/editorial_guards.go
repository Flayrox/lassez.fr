package nodes

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	alerteBannerInlineRe = regexp.MustCompile(`^((?:🔴\s*ALERTE INFO\s*!|🚨\s*ALERTE GÉNÉRALE\s*!))[ \t]+(\S)`)
	alerteInlineBreakRe  = regexp.MustCompile(`^([^\n]{12,180}[.!?])[ \t]+([A-ZÀ-ÖØ-Ý«])`)
	trailingSelonRe      = regexp.MustCompile(`(?i)\s*(?:,|\s-\s*|\|)\s*(?:selon|d['’]après|révèle(?:nt)?|rapporte(?:nt)?)\s+[^.!?\n]{2,40}\s*$`)

	agencyVoiceChecks = []struct {
		label string
		re    *regexp.Regexp
	}{
		{"ouverture Selon/D'après", regexp.MustCompile(`(?i)(?:^|\|\s*)(?:selon|d['’]après)\s+`)},
		{", selon/d'après", regexp.MustCompile(`(?i),\s*(?:selon|d['’]après)\s+`)},
		{"mention selon média/pouvoir", regexp.MustCompile(`(?i)\bselon\s+(?:plusieurs\s+médias|le\s+monde|libération|mediapart|le\s+figaro|le\s+parisien|l['’]humanité|franceinfo|la\s+croix|l['’]élysée|matignon|rtl|bfm(?:tv)?|tf1|afp|(?:le\s+)?huff(?:ington\s+)?post|streetpress|basta|france\s?24|rfi|sud\s+ouest|ouest-france|20\s+minutes|le\s+journal\s+officiel|journal\s+officiel)(?:[\s,.;:!?)]|$)`)},
		{"mention d'après média/pouvoir", regexp.MustCompile(`(?i)\bd['’]après\s+(?:le\s+monde|libération|mediapart|le\s+figaro|le\s+parisien|l['’]humanité|franceinfo|la\s+croix|l['’]élysée|matignon|rtl|bfm(?:tv)?|tf1|afp|(?:le\s+)?huff(?:ington\s+)?post|streetpress|basta|france\s?24|rfi|sud\s+ouest|ouest-france|20\s+minutes|le\s+journal\s+officiel|journal\s+officiel)(?:[\s,.;:!?)]|$)`)},
		{"mention rapporté par média", regexp.MustCompile(`(?i)\brapporté(?:e|s|es)?\s+par\s+(?:plusieurs\s+médias|le\s+monde|libération|mediapart|le\s+figaro|le\s+parisien|l['’]humanité|franceinfo|la\s+croix|rtl|bfm(?:tv)?|tf1|afp|(?:le\s+)?huff(?:ington\s+)?post|streetpress|basta|france\s?24|rfi|sud\s+ouest|ouest-france|20\s+minutes)(?:[\s,.;:!?)]|$)`)},
		{"mention relayé par média", regexp.MustCompile(`(?i)\brelayé(?:e|s|es)?\s+par\s+(?:plusieurs\s+médias|le\s+monde|libération|mediapart|le\s+figaro|le\s+parisien|l['’]humanité|franceinfo|la\s+croix|rtl|bfm(?:tv)?|tf1|afp|(?:le\s+)?huff(?:ington\s+)?post|streetpress|basta|france\s?24|rfi|sud\s+ouest|ouest-france|20\s+minutes)(?:[\s,.;:!?)]|$)`)},
		{"ouverture média révèle/rapporte", regexp.MustCompile(`(?i)(?:^|\|\s*)(?:le\s+monde|libération|mediapart|le\s+figaro|le\s+parisien|l['’]humanité|franceinfo|la\s+croix|rtl|actu17|bfm(?:tv)?|tf1|afp|(?:le\s+)?huff(?:ington\s+)?post|streetpress|basta|france\s?24|rfi|sud\s+ouest|ouest-france|20\s+minutes)(?:\s+et\s+[a-z0-9'’éèêàç-]+)?\s+(?:révèle|révèlent|rapporte|rapportent)\s+qu(?:e\b|['’])`)},
		{"incise rapporte/révèle média", regexp.MustCompile(`(?i),\s*(?:rapporte(?:nt)?|révèle(?:nt)?|indique(?:nt)?|affirme(?:nt)?)\s+(?:le\s+monde|libération|mediapart|le\s+figaro|le\s+parisien|l['’]humanité|franceinfo|la\s+croix|rtl|bfm(?:tv)?|tf1|afp|(?:le\s+)?huff(?:ington\s+)?post|streetpress|basta|france\s?24|rfi|sud\s+ouest|ouest-france|20\s+minutes)(?:[\s,.;:!?)]|$)`)},
		{"mention selon/d'après article ou analyse", regexp.MustCompile(`(?i)\b(?:selon|d['’]après)\s+(?:un|une|l['’])\s*(?:entretien|article|analyse|enquête|rapport|étude|décret|circulaire)(?:[\s,.;:!?)]|$)`)},
		{"faux équilibre De son côté", regexp.MustCompile(`(?i)(?:^|\.\s+|\n)de\s+son\s+côté,\s+`)},
	}
)

const (
	flashSoftMaxChars  = 600
	alerteSoftMaxChars = 900
)

var journaleseChecks = []struct {
	label string
	re    *regexp.Regexp
}{
	{"coup de semonce", regexp.MustCompile(`(?i)\bcoup\s+de\s+semonce\b`)},
	{"mégote", regexp.MustCompile(`(?i)\bmégot(?:e|ent|er|ait|é)\b`)},
	{"perd son bouclier", regexp.MustCompile(`(?i)\bperd(?:re)?\s+son\s+bouclier\b`)},
	{"lâche la ligne", regexp.MustCompile(`(?i)\blâch(?:e|ent|er)\s+la\s+ligne\b`)},
	{"annule son non-lieu", regexp.MustCompile(`(?i)\bannul(?:e|er|é)\s+(?:son|le|un)\s+non-lieu\b`)},
	{"fustige", regexp.MustCompile(`(?i)\bfustig(?:e|ent|er)\b`)},
	{"monte au créneau", regexp.MustCompile(`(?i)\bmont(?:e|ent|er)\s+au\s+créneau\b`)},
}

// violatesJournalese détecte le jargon de plateau TV ou de greffier incompréhensible.
func violatesJournalese(body string) string {
	s := strings.TrimSpace(body)
	if s == "" {
		return ""
	}
	for _, chk := range journaleseChecks {
		if chk.re.MatchString(s) {
			return fmt.Sprintf("jargon interdit : %q", chk.label)
		}
	}
	return ""
}

// violatesLengthBudget signale un FLASH ou une ALERTE nettement trop long(ue)
// pour les réseaux sociaux (avec une marge au-dessus des cibles prompt 380 / 720).
func violatesLengthBudget(taxonomy, body string) string {
	n := len([]rune(strings.TrimSpace(body)))
	switch strings.ToUpper(strings.TrimSpace(taxonomy)) {
	case "FLASH":
		if n > flashSoftMaxChars {
			return fmt.Sprintf("FLASH trop long (%d caractères, max conseillé 520)", n)
		}
	case "ALERTE":
		if n > alerteSoftMaxChars {
			return fmt.Sprintf("ALERTE trop longue (%d caractères, max conseillé 820)", n)
		}
	}
	return ""
}

func buildRewritePrompt(userPrompt, agencyReason, lenReason, jargonReason string) string {
	parts := make([]string, 0, 3)
	if agencyReason != "" {
		parts = append(parts, "tournure d'agence interdite ("+agencyReason+") : réécris d'abord un angle_editorial franchement offensif et partisan, puis rédige en voix active sans aucun « selon », « d'après », « rapporté par » ni « relayé par », sans équilibrer façon AFP")
	}
	if lenReason != "" {
		parts = append(parts, "texte trop long ("+lenReason+") : coupe le secondaire et resserre en 250-520 caractères pour un FLASH (480-820 pour une ALERTE) en gardant le fait choc, le coupable et le contexte essentiel")
	}
	if jargonReason != "" {
		parts = append(parts, "jargon de journaliste ou de tribunal ("+jargonReason+") : réécris en français parlé simple compris en 2 secondes par un lycéen, mets le rôle avant le nom pour les personnes peu connues, zéro cliché tonton")
	}
	return userPrompt + "\n\nCORRECTION IMMÉDIATE REQUISE : " + strings.Join(parts, " ; ") + ". Respecte aussi le préfixe exact du format."
}

func shouldAcceptRewrite(orig, fixed draftResult, agencyReason, lenReason, jargonReason string) bool {
	if strings.TrimSpace(fixed.Headline) == "" || strings.TrimSpace(fixed.Body) == "" {
		return false
	}
	origLen := len([]rune(strings.TrimSpace(orig.Body)))
	fixedLen := len([]rune(strings.TrimSpace(fixed.Body)))
	fixedAgency := violatesAgencyVoice(fixed.Body)
	fixedJargon := violatesJournalese(fixed.Body)

	if agencyReason == "" && jargonReason == "" && lenReason != "" {
		return fixedLen < origLen && fixedAgency == "" && fixedJargon == ""
	}
	if jargonReason != "" && fixedJargon == "" && fixedAgency == "" {
		return true
	}
	if agencyReason != "" {
		return fixedAgency == "" && fixedJargon == ""
	}
	return fixedJargon == "" && fixedAgency == ""
}

// violatesAgencyVoice détecte les tournures d'agence AFP interdites dans le corps.
func violatesAgencyVoice(body string) string {
	s := strings.TrimSpace(body)
	if s == "" {
		return ""
	}
	for _, chk := range agencyVoiceChecks {
		if m := chk.re.FindString(s); m != "" {
			return fmt.Sprintf("%s : %q", chk.label, strings.TrimSpace(m))
		}
	}
	return ""
}

// ensureFormatPrefix garantit le préfixe « 🚨 🇫🇷 FLASH | » si le modèle l'oublie.
func ensureFormatPrefix(taxonomy, geo, body string) string {
	s := strings.TrimSpace(body)
	if s == "" || !strings.EqualFold(strings.TrimSpace(taxonomy), "FLASH") {
		return s
	}
	if strings.Contains(s, "FLASH |") {
		return s
	}
	if strings.EqualFold(strings.TrimSpace(geo), "france") {
		return "🚨 🇫🇷 FLASH | " + s
	}
	return "🚨 🌍 FLASH | " + s
}

// normalizeDraftLayout garantit une mise en page aérée pour les posts ALERTE
// lorsque le modèle compresse bannière, titre en majuscules et corps sur une même ligne.
func normalizeDraftLayout(taxonomy, body string) string {
	s := strings.TrimSpace(body)
	if s == "" || !strings.EqualFold(strings.TrimSpace(taxonomy), "ALERTE") {
		return s
	}
	if strings.Contains(s, `\n`) && !strings.Contains(s, "\n") {
		s = strings.ReplaceAll(s, `\n`, "\n")
	}
	if m := alerteBannerInlineRe.FindStringSubmatchIndex(s); m != nil {
		banner := strings.TrimSpace(s[m[2]:m[3]])
		rest := strings.TrimSpace(s[m[4]:])
		s = banner + "\n\n" + rest
	}
	parts := strings.SplitN(s, "\n\n", 2)
	if len(parts) == 2 && !strings.Contains(parts[1], "\n\n") {
		tail := strings.TrimSpace(parts[1])
		if idx := alerteInlineBreakRe.FindStringSubmatchIndex(tail); idx != nil {
			candTitle := strings.TrimSpace(tail[idx[2]:idx[3]])
			candBody := strings.TrimSpace(tail[idx[4]:])
			if looksMostlyUppercase(candTitle) {
				s = parts[0] + "\n\n" + candTitle + "\n\n" + candBody
			}
		}
	}
	return s
}

func looksMostlyUppercase(s string) bool {
	upper, lower := 0, 0
	for _, r := range s {
		if r >= 'A' && r <= 'Z' || r >= 'À' && r <= 'Ý' {
			upper++
		} else if r >= 'a' && r <= 'z' || r >= 'à' && r <= 'ÿ' {
			lower++
		}
	}
	return upper >= 10 && lower <= 2 && upper > lower*4
}

var (
	spacedDashRe    = regexp.MustCompile(`\s*[—–]\s*`)
	doubleCommaRe   = regexp.MustCompile(`,\s*,+`)
	commaPunctRe    = regexp.MustCompile(`,\s*([.:!?])`)
	multiBlankHSpRe = regexp.MustCompile(`[ \t]{2,}`)
)

// sanitizeAITics supprime systématiquement les tirets longs (— et –), marqueur IA
// typique absent de l'usage courant français en presse web/sociale.
func sanitizeAITics(s string) string {
	if s == "" || (!strings.ContainsRune(s, '—') && !strings.ContainsRune(s, '–')) {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if !strings.ContainsRune(line, '—') && !strings.ContainsRune(line, '–') {
			continue
		}
		l := spacedDashRe.ReplaceAllString(line, ", ")
		l = doubleCommaRe.ReplaceAllString(l, ", ")
		l = commaPunctRe.ReplaceAllString(l, "$1")
		l = multiBlankHSpRe.ReplaceAllString(l, " ")
		lines[i] = strings.TrimSpace(strings.TrimPrefix(l, ","))
	}
	return strings.Join(lines, "\n")
}

// stripTrailingSelonOutlet retire de façon déterministe un suffixe d'agence type
// « , SELON RTL » en fin de titre, sans jamais relancer un modèle plus faible.
func stripTrailingSelonOutlet(headline string) string {
	return strings.TrimSpace(trailingSelonRe.ReplaceAllString(strings.TrimSpace(headline), ""))
}

func stripMarkdownFences(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.IndexByte(s, '\n'); idx >= 0 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	return s
}
