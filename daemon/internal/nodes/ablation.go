package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// PreparedSignalDossier pré-charge UNE seule fois tout le contexte d'un signal
// (sans aucune auto-fuite depuis daemon_memoire ni daemon_positive_examples)
// pour permettre une comparaison 100 % reproductible entre 16 variantes.
type PreparedSignalDossier struct {
	SignalID        int64
	Title           string
	SourceURL       string
	Taxonomy        string
	Geo             string
	OrigHeadline    string
	OrigBody        string
	Template        *store.TaxonomyTemplate
	Material        string
	MaterialNoMedia string
	WebBlock        string
	WebBlockNoMedia string
	MemoryEntries   []ScoredMemory
	DeskNotes       []store.EditorialNote
	HotNotes        []store.EditorialNote
	TopCorrections  []store.EditorialCorrection
	TopPosExamples  []store.PositiveExample
}

// AblationVariant active/désactive UNE seule variable à la fois sur la base exacte 29bc18c.
type AblationVariant struct {
	Name                string
	Desc                string
	Model               string
	ThinkingLevel       string
	Temperature         float32
	NoSafetyWords       bool
	HideMediaHeaders    bool
	NoMemoireRAG        bool
	NoPositiveExamples  bool
	NoWebResearch       bool
	ModerateLength      bool
	AntiTonton          bool
	AttackCulprits      bool
	NoAgencyRewriteWall bool
	DisableAutoRewrite  bool
}

// JudgeScore évalue objectivement un brouillon sur les 5 axes clés de L'Assez.
type JudgeScore struct {
	Clarity           int     `json:"clarity"`
	NoAFPAgency       int     `json:"no_afp_agency"`
	SmartPopulistTone int     `json:"smart_populist_tone"`
	PoliticalBite     int     `json:"political_bite"`
	LengthAndContext  int     `json:"length_and_context"`
	Overall           float64 `json:"overall"`
	Verdict           string  `json:"verdict"`
}

// AblationResult stocke le résultat brut + first-shot + post-rewrite + score juge.
type AblationResult struct {
	Variant           string     `json:"variant"`
	SignalID          int64      `json:"signal_id"`
	Taxonomy          string     `json:"taxonomy"`
	Title             string     `json:"title"`
	ModelUsed         string     `json:"model_used"`
	FirstShotAgency   string     `json:"first_shot_agency,omitempty"`
	FirstShotJargon   string     `json:"first_shot_jargon,omitempty"`
	FirstShotTonton   string     `json:"first_shot_tonton,omitempty"`
	FirstShotCharCnt  int        `json:"first_shot_char_cnt"`
	Rewritten         bool       `json:"rewritten"`
	AngleEditorial    string     `json:"angle_editorial"`
	Headline          string     `json:"headline"`
	Body              string     `json:"body"`
	CharCount         int        `json:"char_count"`
	AgencyViolation   string     `json:"agency_violation,omitempty"`
	JargonViolation   string     `json:"jargon_violation,omitempty"`
	LengthViolation   string     `json:"length_violation,omitempty"`
	TontonViolation   string     `json:"tonton_violation,omitempty"`
	HasEmDash         bool       `json:"has_em_dash"`
	LisnardRightError bool       `json:"lisnard_right_error,omitempty"`
	Judge             JudgeScore `json:"judge"`
	Error             string     `json:"error,omitempty"`
}

var tontonClicheChecks = []struct {
	label string
	re    *regexp.Regexp
}{
	{"vendent la mèche", regexp.MustCompile(`(?i)\bvend(?:ent|re|u)?\s+(?:déjà\s+)?la\s+mèche\b`)},
	{"pratique pour cacher/oublier", regexp.MustCompile(`(?i)\bpratique\s+pour\s+(?:cacher|oublier)\b`)},
	{"vider les poches", regexp.MustCompile(`(?i)\bvid(?:e|ent|er)\s+les\s+poches\b`)},
	{"poches vides", regexp.MustCompile(`(?i)\bpoches?\s+vides?\b`)},
	{"une gifle pour", regexp.MustCompile(`(?i)\bune\s+gifle\s+pour\b`)},
	{"Son crime ? / Le motif ?", regexp.MustCompile(`(?i)\b(?:son\s+crime|le\s+motif)\s*\?`)},
	{"belle leçon de morale", regexp.MustCompile(`(?i)\bbelle\s+leçon\s+de\s+morale\b`)},
	{"scotchés à leurs écrans", regexp.MustCompile(`(?i)\bscotchés?\s+à\s+(?:leurs?|vos|nos)\s+écrans?\b`)},
	{"les masques tombent", regexp.MustCompile(`(?i)\bles\s+masques\s+tombent\b`)},
	{"a de beaux jours devant", regexp.MustCompile(`(?i)\ba\s+de\s+beaux\s+jours\s+devant\b`)},
	{"cherchez l'erreur", regexp.MustCompile(`(?i)\bcherchez\s+l['’]erreur\b`)},
	{"sort le rabot en catimini", regexp.MustCompile(`(?i)\bsort(?:ir)?\s+le\s+rabot\s+en\s+catimini\b`)},
	{"passer à la caisse", regexp.MustCompile(`(?i)\bpass(?:e|ent|er)\s+à\s+la\s+caisse\b`)},
	{"fait débat", regexp.MustCompile(`(?i)\bfait\s+débat\b`)},
	{"un bel exemple de", regexp.MustCompile(`(?i)\bun\s+bel\s+exemple\s+de\b`)},
	{"tout est dit", regexp.MustCompile(`(?i)\btout\s+est\s+dit\b`)},
}

// violatesTontonCliche repère les tournures datées « tonton de Noël / beauf / Facebook ».
func violatesTontonCliche(body string) string {
	s := strings.TrimSpace(body)
	if s == "" {
		return ""
	}
	for _, chk := range tontonClicheChecks {
		if chk.re.MatchString(s) {
			return chk.label
		}
	}
	return ""
}

var (
	stripMediaArticleHdrRe = regexp.MustCompile(`(?m)^--- Article (\d+) : (.*?) \([^)\n]+\)\s*$`)
	stripMediaBiasRe       = regexp.MustCompile(`(?m)^Biais de la source : .*$\n?`)
	stripFullContentHdrRe  = regexp.MustCompile(`(?m)^=== CONTENU COMPLET \([^)\n]+\) ===$`)
	stripExclusiveSrcRe    = regexp.MustCompile(`(?m)^Source exclusive éventuelle .*$\n?`)
	lisnardDroiteRe        = regexp.MustCompile(`(?i)candidat\s+de\s+droite\s+david\s+lisnard|david\s+lisnard[^.\n]{0,40}\bde\s+droite\b`)
)

func stripMediaLabelsFromMaterial(s string) string {
	out := stripMediaArticleHdrRe.ReplaceAllString(s, "--- Note $1 : $2")
	out = stripMediaBiasRe.ReplaceAllString(out, "")
	out = stripFullContentHdrRe.ReplaceAllString(out, "=== TEXTE ===")
	out = strings.ReplaceAll(out, "MATIÈRE PREMIÈRE (les articles réels du sujet) :", "FAITS BRUTS DU DOSSIER :")
	return out
}

func stripNonIndependentExclusiveLine(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "Source exclusive éventuelle") {
			low := strings.ToLower(l)
			if !strings.Contains(low, "mediapart") && !strings.Contains(low, "humanit") &&
				!strings.Contains(low, "streetpress") && !strings.Contains(low, "basta") && !strings.Contains(low, "blast") {
				continue
			}
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// PrepareSignalDossier charge une fois tout le contexte réel d'un signal
// en excluant strictement tout auto-rappel depuis daemon_memoire et daemon_positive_examples.
func PrepareSignalDossier(
	ctx context.Context,
	client *store.Client,
	resolver *config.Resolver,
	signalID int64,
	webKeyPool []NamedAPIKey,
	embedKeyPool []NamedAPIKey,
) (*PreparedSignalDossier, error) {
	topic, err := client.GetSignal(store.ID(strconv.FormatInt(signalID, 10)))
	if err != nil || topic == nil {
		return nil, fmt.Errorf("signal #%d introuvable : %v", signalID, err)
	}
	var origDraft struct {
		Headline string `json:"headline"`
		Body     string `json:"body"`
	}
	_ = json.Unmarshal(topic.FinalDraft, &origDraft)

	raw := struct {
		ClusterTitle string            `json:"clusterTitle"`
		Articles     []IngestedArticle `json:"articles"`
	}{}
	_ = json.Unmarshal(topic.RawData, &raw)

	tax := topic.Taxonomy
	if tax == "" {
		tax = "INFO"
	}
	geo := topic.Geo
	if geo == "" {
		geo = "Global"
	}
	var tpl *store.TaxonomyTemplate
	if templates, tErr := client.GetTaxonomyTemplates(true); tErr == nil {
		for i := range templates {
			if strings.EqualFold(templates[i].Name, tax) || strings.EqualFold(templates[i].DisplayName, tax) {
				cp := templates[i]
				tpl = &cp
				break
			}
		}
	}

	if topic.ThreadID != nil && *topic.ThreadID > 0 {
		if threadArts, tErr := client.GetThreadArticles(*topic.ThreadID); tErr == nil && len(threadArts) > 0 {
			threadTitle := ""
			if th, thErr := client.GetStoryThread(*topic.ThreadID); thErr == nil && th != nil {
				threadTitle = th.CanonicalTitle
			}
			seenURLs := map[string]bool{}
			for _, a := range raw.Articles {
				if u := strings.TrimSpace(a.URL); u != "" {
					seenURLs[u] = true
				}
			}
			for _, ta := range threadArts {
				u := strings.TrimSpace(ta.URL)
				if u == "" || seenURLs[u] {
					continue
				}
				if TokenSimilarity(raw.ClusterTitle, ta.Title) < 0.12 && TokenSimilarity(threadTitle, ta.Title) < 0.12 {
					continue
				}
				seenURLs[u] = true
				raw.Articles = append(raw.Articles, IngestedArticle{
					URL:        u,
					Title:      ta.Title,
					SourceName: ta.SourceDomain,
					Content:    ta.Summary,
					TrustScore: 4,
				})
			}
		}
	}

	material := buildSourceMaterial(raw.Articles)
	rCtx, rCancel := context.WithTimeout(ctx, 25*time.Second)
	webBlock := EnrichWithWebResearch(rCtx, webKeyPool, orTitle(raw.ClusterTitle), material, resolver)
	rCancel()

	var memVectors []store.MemoryVectorEntry
	if memEnabled(resolver) {
		rawMem, _ := client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
		// Filtrage strict anti auto-fuite (signalID identique, thread identique ou titre quasi identique).
		for _, mv := range rawMem {
			if mv.SignalID == signalID {
				continue
			}
			if topic.ThreadID != nil && *topic.ThreadID > 0 && mv.ThreadID != nil && *mv.ThreadID == *topic.ThreadID {
				continue
			}
			if origDraft.Headline != "" && TokenSimilarity(mv.Headline, origDraft.Headline) >= 0.65 {
				continue
			}
			memVectors = append(memVectors, mv)
		}
	}
	corrections, _ := client.ListEditorialCorrections(100)
	posExamples, _ := client.ListPositiveExamples("", 100)
	hotNotes, _ := client.ListActiveHotContext(6)

	var queryVec []float32
	queryText := cleanForEmbedding(orTitle(raw.ClusterTitle) + "\n" + truncateRunes(material, 1200))
	if queryText != "" && len(embedKeyPool) > 0 {
		embCtx, embCancel := context.WithTimeout(ctx, 12*time.Second)
		if v, embErr := ComputeEmbeddingPool(embCtx, embedKeyPool, queryText); embErr == nil && len(v) > 0 {
			queryVec = v
		}
		embCancel()
	}

	topMem := RankTopMemory(queryVec, queryText, memVectors, 3)
	topCorr := RankTopCorrections(queryVec, queryText, corrections, 2)
	var sameTaxPos []store.PositiveExample
	for _, ex := range posExamples {
		if strings.EqualFold(ex.Taxonomy, tax) && ex.SignalID != signalID {
			sameTaxPos = append(sameTaxPos, ex)
		}
	}
	topPos := RankTopPositiveExamples(queryVec, queryText, sameTaxPos, 2)

	var matchedNotes []store.EditorialNote
	if activeNotes, _ := client.ListActiveEditorialNotes(2); len(activeNotes) > 0 {
		for _, n := range activeNotes {
			if TokenSimilarity(raw.ClusterTitle, n.Title+" "+n.Content) >= 0.12 {
				matchedNotes = append(matchedNotes, n)
			}
		}
	}

	srcURL := ""
	if len(raw.Articles) > 0 {
		srcURL = raw.Articles[0].URL
	}
	return &PreparedSignalDossier{
		SignalID:        signalID,
		Title:           orTitle(raw.ClusterTitle),
		SourceURL:       srcURL,
		Taxonomy:        tax,
		Geo:             geo,
		OrigHeadline:    strings.TrimSpace(origDraft.Headline),
		OrigBody:        strings.TrimSpace(origDraft.Body),
		Template:        tpl,
		Material:        material,
		MaterialNoMedia: stripMediaLabelsFromMaterial(material),
		WebBlock:        webBlock,
		WebBlockNoMedia: stripNonIndependentExclusiveLine(webBlock),
		MemoryEntries:   topMem,
		DeskNotes:       matchedNotes,
		HotNotes:        hotNotes,
		TopCorrections:  topCorr,
		TopPosExamples:  topPos,
	}, nil
}

func removeSafetyPhrases(s string) string {
	repls := []string{
		"n'invente jamais rien, mais ", "",
		"N'invente jamais rien, mais ", "",
		"n'invente jamais rien", "",
		"vérifiés par la recherche", "",
		"vérifiées", "",
		"vérifié ", "",
	}
	out := s
	for i := 0; i < len(repls); i += 2 {
		out = strings.ReplaceAll(out, repls[i], repls[i+1])
	}
	return strings.ReplaceAll(out, "  ", " ")
}

func removePinkElephantWall(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.Contains(l, "Attribution propre (zéro tournure d'agence)") {
			out = append(out, "- Voix active directe : parle directement des faits comme une info établie (n'ajoute « (Mediapart) » ou « (L'Humanité) » en fin de post que pour une enquête exclusive).")
			continue
		}
		l = strings.ReplaceAll(l, "ZÉRO « Selon X / D'après X / relayé par X ».", "")
		l = strings.ReplaceAll(l, "JAMAIS de « Selon X », « , selon X » ni « relayé par X ».", "")
		l = strings.ReplaceAll(l, "zéro « Selon X ».", "")
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

func applyAntiTontonEdit(s string) string {
	out := strings.ReplaceAll(s, "humaine, drôle et sans pitié", "humaine, sobre et incisive")
	out = strings.ReplaceAll(out, "vanne sèche, courte et drôle", "pique courte et moderne (optionnelle)")
	out = strings.ReplaceAll(out, "vanne sèche et drôle", "pique courte et moderne (optionnelle)")
	out = strings.ReplaceAll(out, "et vanne sèche si ça s'y prête", "")
	out = strings.ReplaceAll(out, "ou une vanne sèche et drôle sur un fait réel (jamais sur un drame)", "(jamais de blague forcée)")
	out = strings.ReplaceAll(out, "vanne sèche si pertinent,", "")
	out += "\n\nTON : populiste de gauche intelligent, sobre, moderne et sec (style Pascal Boniface / Blast / compte viral sérieux), JAMAIS « tonton de Noël / beauf ». Évite les expressions toutes faites et datées (« vendent la mèche », « une gifle pour », « pratique pour cacher », « vider les poches », « Son crime ? », « Belle leçon de morale », « sort le rabot en catimini », « passer à la caisse »)."
	return out
}

func applyAttackCulpritsEdit(s string) string {
	return s + "\n\nRESPONSABLES POLITIQUES : nomme et attaque franchement les coupables concrets quand les faits les impliquent : la Macronie (Macron, Lecornu, ses ministres), les politiques libérales qui étranglent l'hôpital/la Sécu, Big Pharma (profits vs malades), Bolloré/milliardaires, la droite (LR) et l'extrême droite (NB : David Lisnard et son parti Nouvelle Énergie sont classés à l'EXTRÊME DROITE). Ne recopie pas les excuses des ministres ou labos (« De son côté, X invoque… », « fait débat »)."
}

func applyModerateLengthEdit(s string) string {
	out := strings.ReplaceAll(s, "200 à 380 caractères max", "250 à 520 caractères")
	out = strings.ReplaceAll(out, "200 à 380 caractères", "250 à 520 caractères")
	out = strings.ReplaceAll(out, "450 à 720 caractères max", "480 à 820 caractères")
	out = strings.ReplaceAll(out, "450 à 720 caractères", "480 à 820 caractères")
	return out
}

func schemaEditorialistForVariant(v AblationVariant) map[string]any {
	sc := schemaEditorialist()
	props, ok := sc["properties"].(map[string]any)
	if !ok {
		return sc
	}
	if v.NoAgencyRewriteWall || v.ModerateLength || v.AttackCulprits || v.AntiTonton {
		angleDesc := "OBLIGATOIRE AVANT BODY : 1 phrase directe, claire et combative nommant le fait concret ET le responsable politique ou économique."
		bodyDesc := "Corps du post en voix active directe (français parlé clair, compris en 2s)."
		if v.ModerateLength {
			bodyDesc += " Si FLASH : « 🚨 [émojis] FLASH | » en 250 à 520 caractères. Si ALERTE : « 🔴 ALERTE INFO !\\n\\n[ÉMOJI] SUJET : TITRE MAJUSCULES\\n\\n » en 480 à 820 caractères."
		} else {
			bodyDesc += " Si FLASH : « 🚨 [émojis] FLASH | » en 200 à 380 caractères. Si ALERTE : « 🔴 ALERTE INFO !\\n\\n[ÉMOJI] SUJET : TITRE MAJUSCULES\\n\\n » en 450 à 720 caractères."
		}
		if v.AttackCulprits {
			bodyDesc += " Attaque franchement Macronie, politiques libérales, Big Pharma, milliardaires et extrême droite (dont David Lisnard)."
		}
		if v.AntiTonton {
			bodyDesc += " Ton populiste intelligent, sobre et moderne (zéro expression tonton/beauf)."
		}
		if !v.NoAgencyRewriteWall {
			bodyDesc += " Zéro Selon X / D'après X / De son côté / tiret long."
		}
		props["angle_editorial"] = jsonStr(angleDesc)
		props["body"] = jsonStr(bodyDesc)
	}
	return sc
}

func callGeminiDirectRetry(ctx context.Context, apiKey string, resolver *config.Resolver, model string, thinkingLevel string, temp float32, sys, user string, schema map[string]any) (string, error) {
	if temp <= 0 {
		temp = editorTemp
	}
	var lastErr error
	for try := 0; try < 3; try++ {
		cCtx, cancel := context.WithTimeout(ctx, 150*time.Second)
		text, err := callGemini(cCtx, geminiParams{
			apiKey:            apiKey,
			model:             model,
			system:            sys,
			user:              user,
			temperature:       temp,
			topP:              editorTopP,
			maxTokens:         editorTokens,
			thinkingBudget:    2048,
			thinkingLevel:     thinkingLevel,
			search:            false,
			noInlineFallbacks: true,
			responseSchema:    schema,
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err == nil && strings.TrimSpace(text) != "" {
			return text, nil
		}
		if err == nil {
			err = fmt.Errorf("réponse vide")
		}
		lastErr = err
		if try < 2 {
			time.Sleep(time.Duration(try+1) * 3 * time.Second)
		}
	}
	return "", lastErr
}

// RunSingleAblation exécute 1 variante sur 1 dossier pré-chargé (strictement read-only).
func RunSingleAblation(
	ctx context.Context,
	resolver *config.Resolver,
	apiKey string,
	d *PreparedSignalDossier,
	v AblationVariant,
	judgeEnabled bool,
) AblationResult {
	res := AblationResult{
		Variant:   v.Name,
		SignalID:  d.SignalID,
		Taxonomy:  d.Taxonomy,
		Title:     d.Title,
		ModelUsed: v.Model,
	}

	baseIdentity := strParamFallback(resolver, "baseIdentityPrompt", fallbackBaseIdentity)
	researchMission := strParamFallback(resolver, "researchMissionPrompt", fallbackResearchMission)
	vocabularyRules := strParamFallback(resolver, "vocabularyRulesPrompt", fallbackVocabularyRules)
	imageRules := strParamFallback(resolver, "imageRulesPrompt", fallbackImageRules)
	personaName := strParamFallback(resolver, "personaName", "Le Mécanicien")
	rename := func(s string) string { return strings.ReplaceAll(s, "Le Mécanicien", personaName) }
	baseIdentity = rename(baseIdentity)
	researchMission = rename(researchMission)
	vocabularyRules = rename(vocabularyRules)
	imageRules = rename(imageRules)
	if !boolParam(resolver, "editor", "webSearchEnabled", true) {
		researchMission = stripGoogleSearch(researchMission)
	}

	if v.NoSafetyWords {
		baseIdentity = removeSafetyPhrases(baseIdentity)
		researchMission = removeSafetyPhrases(researchMission)
		vocabularyRules = removeSafetyPhrases(vocabularyRules)
	}
	if v.NoAgencyRewriteWall {
		vocabularyRules = removePinkElephantWall(vocabularyRules)
	}
	if v.AntiTonton {
		baseIdentity = applyAntiTontonEdit(baseIdentity)
		vocabularyRules = strings.ReplaceAll(vocabularyRules, "une vanne sèche et drôle sur un fait réel est bienvenue quand ça s'y prête (jamais sur un drame).", "zéro morale pompeuse et zéro cliché tonton/Facebook.")
	}
	if v.AttackCulprits {
		baseIdentity = applyAttackCulpritsEdit(baseIdentity)
	}

	var sb strings.Builder
	sb.WriteString(baseIdentity)
	sb.WriteString("\n")
	sb.WriteString(researchMission)
	sb.WriteString("\n")
	sb.WriteString(vocabularyRules)
	sb.WriteString("\n")
	sb.WriteString(imageRules)
	if d.Template != nil {
		pTxt := d.Template.PromptText
		if v.ModerateLength {
			pTxt = applyModerateLengthEdit(pTxt)
		}
		if v.NoAgencyRewriteWall {
			pTxt = removePinkElephantWall(pTxt)
		}
		if v.AntiTonton {
			pTxt = strings.ReplaceAll(pTxt, "ou une vanne sèche et drôle sur un fait réel (jamais sur un drame)", "")
		}
		if pTxt != "" {
			sb.WriteString(fmt.Sprintf("\n\nCONSIGNES CATÉGORIE [%s] :\n%s\n", d.Template.DisplayName, pTxt))
		}
		if len(d.Template.Examples) > 0 {
			sb.WriteString(fmt.Sprintf("\nEXEMPLES DE POSTS [%s] (imite le style, jamais le contenu) :\n", d.Template.DisplayName))
			for i, ex := range d.Template.Examples {
				sb.WriteString(fmt.Sprintf("--- EXEMPLE %d ---\n%s\n", i+1, ex))
			}
		}
		if d.Template.OutputSchema != "" {
			oSch := d.Template.OutputSchema
			if v.ModerateLength {
				oSch = applyModerateLengthEdit(oSch)
			}
			if v.NoAgencyRewriteWall {
				oSch = removePinkElephantWall(oSch)
			}
			sb.WriteString(fmt.Sprintf("\nSCHÉMA DE SORTIE JSON ATTENDU :\n%s\n", oSch))
		}
	}

	material := d.Material
	webBlock := d.WebBlock
	if v.HideMediaHeaders {
		material = d.MaterialNoMedia
		webBlock = d.WebBlockNoMedia
	}
	if v.NoWebResearch {
		webBlock = ""
	}
	memoryBlock := ""
	if !v.NoMemoireRAG && len(d.MemoryEntries) > 0 {
		var sbMem strings.Builder
		sbMem.WriteString("\n\nMÉMOIRE ÉDITORIALE (utilise un élément ci-dessous UNIQUEMENT s'il concerne directement la même affaire/dossier ; sinon ignore-le) :\n")
		for _, m := range d.MemoryEntries {
			sbMem.WriteString(fmt.Sprintf("- [sim=%.2f | %s] %s [%s] : %s\n",
				m.Similarity, dateOnly(m.Entry.PublishedAt), orTitle(m.Entry.Headline), orTitle(m.Entry.Taxonomy), truncateRunes(m.Entry.Body, 240)))
		}
		memoryBlock = sbMem.String()
	}

	var deskNotesBlock string
	if len(d.DeskNotes) > 0 {
		deskNotesBlock += "\n\nREPÈRES DU DESK :\n"
		for _, n := range d.DeskNotes {
			deskNotesBlock += fmt.Sprintf("- %s : %s\n", n.Title, truncateRunes(n.Content, 180))
		}
	}
	if len(d.HotNotes) > 0 {
		deskNotesBlock += FormatHotContextBlock(d.HotNotes)
	}
	if len(d.TopCorrections) > 0 {
		deskNotesBlock += FormatCorrectionsBlock(d.TopCorrections)
	}
	if !v.NoPositiveExamples && len(d.TopPosExamples) > 0 {
		deskNotesBlock += FormatPositiveExamplesBlock(d.TopPosExamples)
	}

	userPrompt := buildEditorialUserPrompt(d.Title, d.Taxonomy, d.Geo, "", material+webBlock+memoryBlock, deskNotesBlock, d.Template)
	if v.ModerateLength {
		userPrompt = applyModerateLengthEdit(userPrompt)
	}
	if v.NoAgencyRewriteWall {
		userPrompt = strings.ReplaceAll(userPrompt, "jamais de « Selon X / D'après X / relayé par X ».", "voix active directe.")
	}
	if v.AntiTonton {
		userPrompt = strings.ReplaceAll(userPrompt, "Une vanne sèche sur un fait réel est bienvenue quand ça s'y prête (jamais sur un drame).", "Ton populiste intelligent, sobre et moderne (zéro cliché tonton).")
	}
	if v.AttackCulprits {
		userPrompt += " Note : David Lisnard est classé à l'extrême droite."
	}

	schema := schemaEditorialistForVariant(v)
	model := v.Model
	if model == "" {
		model = "gemini-helium"
	}
	tLevel := v.ThinkingLevel
	if tLevel == "" {
		tLevel = "low"
	}

	text, err := callGeminiDirectRetry(ctx, apiKey, resolver, model, tLevel, v.Temperature, sb.String(), userPrompt, schema)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	var draft draftResult
	if uErr := json.Unmarshal([]byte(stripMarkdownFences(text)), &draft); uErr != nil {
		res.Error = fmt.Sprintf("JSON invalide : %v", uErr)
		return res
	}

	// Mesures BRUTES FIRST-SHOT (avant toute réécriture de garde-fou !).
	firstBody := normalizeDraftLayout(d.Taxonomy, ensureFormatPrefix(d.Taxonomy, d.Geo, sanitizeAITics(draft.Body)))
	res.FirstShotAgency = violatesAgencyVoice(firstBody)
	res.FirstShotJargon = violatesJournalese(firstBody)
	res.FirstShotTonton = violatesTontonCliche(firstBody)
	res.FirstShotCharCnt = len([]rune(strings.TrimSpace(firstBody)))

	lenCheck := func(body string) string {
		n := len([]rune(strings.TrimSpace(body)))
		maxF, maxA := 460, 820
		if v.ModerateLength {
			maxF, maxA = 600, 900
		}
		switch strings.ToUpper(strings.TrimSpace(d.Taxonomy)) {
		case "FLASH":
			if n > maxF {
				return fmt.Sprintf("FLASH trop long (%d/%d)", n, maxF)
			}
		case "ALERTE":
			if n > maxA {
				return fmt.Sprintf("ALERTE trop longue (%d/%d)", n, maxA)
			}
		}
		return ""
	}

	if !v.DisableAutoRewrite {
		agR := violatesAgencyVoice(draft.Body)
		lnR := lenCheck(draft.Body)
		jgR := violatesJournalese(draft.Body)
		if agR != "" || lnR != "" || jgR != "" {
			retryPrompt := buildRewritePrompt(userPrompt, agR, lnR, jgR)
			if v.ModerateLength {
				retryPrompt = strings.ReplaceAll(retryPrompt, "200-380", "250-520")
				retryPrompt = strings.ReplaceAll(retryPrompt, "450-720", "480-820")
			}
			for rTry := 0; rTry < 2; rTry++ {
				fixText, fixErr := callGeminiDirectRetry(ctx, apiKey, resolver, model, tLevel, v.Temperature, stripGoogleSearch(sb.String()), retryPrompt, schema)
				if fixErr != nil {
					continue
				}
				var fixed draftResult
				if json.Unmarshal([]byte(stripMarkdownFences(fixText)), &fixed) != nil {
					continue
				}
				if shouldAcceptRewrite(draft, fixed, agR, lnR, jgR) {
					draft = fixed
					res.Rewritten = true
					break
				}
			}
		}
	}

	res.AngleEditorial = strings.TrimSpace(draft.AngleEditorial)
	res.Headline = stripTrailingSelonOutlet(sanitizeAITics(draft.Headline))
	res.Body = normalizeDraftLayout(d.Taxonomy, ensureFormatPrefix(d.Taxonomy, d.Geo, sanitizeAITics(draft.Body)))
	res.CharCount = len([]rune(strings.TrimSpace(res.Body)))
	res.AgencyViolation = violatesAgencyVoice(res.Body)
	res.JargonViolation = violatesJournalese(res.Body)
	res.LengthViolation = lenCheck(res.Body)
	res.TontonViolation = violatesTontonCliche(res.Body)
	res.HasEmDash = strings.ContainsRune(res.Body, '—') || strings.ContainsRune(res.Body, '–') ||
		strings.ContainsRune(res.Headline, '—') || strings.ContainsRune(res.Headline, '–')
	if d.SignalID == 378 && lisnardDroiteRe.MatchString(res.Headline+" "+res.Body) {
		res.LisnardRightError = true
	}

	if judgeEnabled && res.Headline != "" && res.Body != "" {
		res.Judge = JudgeEditorialDraft(ctx, apiKey, resolver, d.Title, d.Taxonomy, res.Headline, res.Body)
	}
	return res
}

// JudgeEditorialDraft note un brouillon de 1 à 10 sur les 5 critères explicites de l'utilisateur.
func JudgeEditorialDraft(ctx context.Context, apiKey string, resolver *config.Resolver, signalTitle, taxonomy, headline, body string) JudgeScore {
	sys := "Tu es le jury éditorial sévère de L'Assez (média populiste de gauche intelligent, moderne, sobre et sans pitié : style Pascal Boniface / Blast / @ImpactMediaFR). " +
		"Évalue strictement le post ci-dessous sur 5 axes entiers de 1 à 10 :\n" +
		"- clarity : immédiatement compréhensible en 2 secondes, rôle avant nom pour les peu connus, zéro jargon.\n" +
		"- no_afp_agency : 10 = voix active pure, zéro « Selon / D'après / De son côté / fait débat » ; 1 = ton AFP ou faux équilibre.\n" +
		"- smart_populist_tone : 10 = intelligent, sobre, moderne, mordant ; 1 = expressions « tonton de Noël / beauf » (« vendent la mèche », « une gifle pour », « pratique pour cacher », « vider les poches », « Son crime ? ») OU slogan mécanique récité.\n" +
		"- political_bite : 10 = nomme et attaque clairement les vrais responsables (Macronie, libéralisme, Big Pharma, Bolloré, extrême droite — NB : David Lisnard est classé à l'EXTRÊME DROITE) avec des faits concrets ; 1 = tiède, descriptif, ou appelle Lisnard « droite ».\n" +
		"- length_and_context : 10 = longueur modérée idéale avec le contexte essentiel (redressement/Bolloré sur Gibert, pouvoir d'achat/paupérisation sur Noël, chiffres clés) ; 1 = amputé ou pavé indigeste."
	user := fmt.Sprintf("SUJET : %s\nFORMAT : %s\nTITRE : %s\nCORPS :\n%s", signalTitle, taxonomy, headline, body)
	schema := jsonObj(map[string]any{
		"clarity":             map[string]any{"type": "integer"},
		"no_afp_agency":       map[string]any{"type": "integer"},
		"smart_populist_tone": map[string]any{"type": "integer"},
		"political_bite":      map[string]any{"type": "integer"},
		"length_and_context":  map[string]any{"type": "integer"},
		"verdict":             jsonStr("Critique directe en 1 phrase."),
	}, []string{"clarity", "no_afp_agency", "smart_populist_tone", "political_bite", "length_and_context", "verdict"})

	text, err := callGeminiDirectRetry(ctx, apiKey, resolver, "gemini-4-hydrogen", "low", 0.1, sys, user, schema)
	if err != nil {
		return JudgeScore{Verdict: "juge indisponible: " + err.Error()}
	}
	var js JudgeScore
	if json.Unmarshal([]byte(stripMarkdownFences(text)), &js) != nil {
		return JudgeScore{Verdict: "JSON juge invalide"}
	}
	js.Overall = float64(js.Clarity+js.NoAFPAgency+js.SmartPopulistTone+js.PoliticalBite+js.LengthAndContext) / 5.0
	return js
}
