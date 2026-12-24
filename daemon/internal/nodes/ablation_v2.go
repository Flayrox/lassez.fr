package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// orderedSchemaEditorialistJSON génère un responseSchema JSON STRICTEMENT ORDONNÉ
// (jamais trié alphabétiquement par Go map[string]any) :
// taxonomie (enum) -> geo (enum) -> angle_editorial -> headline -> body -> ...
func orderedSchemaEditorialistJSON() json.RawMessage {
	const raw = `{
  "type": "object",
  "properties": {
    "taxonomie": {
      "type": "string",
      "enum": ["FLASH", "ALERTE", "CITATION", "DECRYPTAGE", "INFO"],
      "description": "Format éditorial du post."
    },
    "geo": {
      "type": "string",
      "enum": ["france", "international"],
      "description": "Zone géographique principale."
    },
    "angle_editorial": {
      "type": "string",
      "description": "1 phrase directe et combative nommant le fait concret et le vrai responsable politique ou économique (Macronie, politique libérale, Big Pharma, patronat, milliardaires, droite, extrême droite dont David Lisnard)."
    },
    "headline": {
      "type": "string",
      "description": "Titre viral en MAJUSCULES : rôle/camp en premier pour les figures peu connues."
    },
    "body": {
      "type": "string",
      "description": "Post en voix active directe (FLASH : 🚨 [émojis] FLASH | 250-520 car. ; ALERTE : 🔴 ALERTE INFO !\\n\\n[ÉMOJI] SUJET : TITRE\\n\\n 480-820 car.). Zéro Selon/D'après/De son côté, zéro jargon, zéro cliché tonton/Facebook, zéro tiret long."
    },
    "tags": {
      "type": "array",
      "items": { "type": "string" },
      "description": "Mots-clés courts."
    },
    "image_search_queries": {
      "type": "array",
      "items": { "type": "string" },
      "description": "1 à 3 requêtes d'image adaptées au contexte et au camp."
    },
    "needs_human_review": {
      "type": "boolean",
      "description": "true seulement si le sujet est tiède, ambigu ou risqué."
    },
    "review_reason": {
      "type": "string",
      "description": "Raison courte si needs_human_review=true, sinon vide."
    },
    "needs_video_from_desk": {
      "type": "boolean",
      "description": "true si une vidéo de terrain manque vraiment."
    },
    "video_request": {
      "type": "string",
      "description": "Question courte si needs_video_from_desk=true, sinon vide."
    },
    "metadata": {
      "type": "object",
      "properties": {
        "accent_color": { "type": "string" }
      },
      "required": ["accent_color"]
    }
  },
  "required": ["taxonomie", "geo", "angle_editorial", "headline", "body"]
}`
	return json.RawMessage(raw)
}

// MultiTurnFewShotSet stocke de vraies paires user->model JSON hors jeu de test.
type MultiTurnFewShotSet struct {
	Flash  []geminiTurn
	Alerte []geminiTurn
}

type orderedExampleJSON struct {
	Taxonomie          string   `json:"taxonomie"`
	Geo                string   `json:"geo"`
	AngleEditorial     string   `json:"angle_editorial"`
	Headline           string   `json:"headline"`
	Body               string   `json:"body"`
	Tags               []string `json:"tags"`
	ImageSearchQueries []string `json:"image_search_queries"`
	NeedsHumanReview   bool     `json:"needs_human_review"`
	ReviewReason       string   `json:"review_reason"`
	NeedsVideoFromDesk bool     `json:"needs_video_from_desk"`
	VideoRequest       string   `json:"video_request"`
	Metadata           struct {
		AccentColor string `json:"accent_color"`
	} `json:"metadata"`
}

// LoadMultiTurnFewShots construit de vraies paires multi-turn user/model JSON à partir
// des posts modèles validés (strictement hors signaux de test).
func LoadMultiTurnFewShots(client *store.Client, excludeIDs map[int64]bool) MultiTurnFewShotSet {
	out := MultiTurnFewShotSet{}
	if client == nil {
		return out
	}
	flashTargets := []int64{347, 350, 365}
	alerteTargets := []int64{368, 366, 357}

	buildTurns := func(targets []int64, tax string, accent string, maxPairs int) []geminiTurn {
		var turns []geminiTurn
		posList, _ := client.ListPositiveExamples(tax, 50)
		bySig := map[int64]store.PositiveExample{}
		for _, p := range posList {
			if p.SignalID > 0 && !excludeIDs[p.SignalID] {
				bySig[p.SignalID] = p
			}
		}
		added := 0
		for _, sid := range targets {
			if added >= maxPairs || excludeIDs[sid] {
				continue
			}
			pe, ok := bySig[sid]
			if !ok {
				continue
			}
			sig, err := client.GetSignal(store.ID(strconv.FormatInt(sid, 10)))
			if err != nil || sig == nil {
				continue
			}
			raw := struct {
				ClusterTitle string            `json:"clusterTitle"`
				Articles     []IngestedArticle `json:"articles"`
			}{}
			_ = json.Unmarshal(sig.RawData, &raw)
			snippet := ""
			if len(raw.Articles) > 0 {
				snippet = truncateRunes(strings.TrimSpace(raw.Articles[0].Content), 600)
			}
			userText := fmt.Sprintf("<dossier_presse>\nSujet : %s\nCatégorie : %s\nExtrait : %s\n</dossier_presse>",
				cleanEditorialSubject(orTitle(raw.ClusterTitle)), tax, snippet)
			geo := strings.ToLower(strings.TrimSpace(sig.Geo))
			if geo != "international" {
				geo = "france"
			}
			ex := orderedExampleJSON{
				Taxonomie:          tax,
				Geo:                geo,
				AngleEditorial:     pe.Headline,
				Headline:           strings.TrimSpace(pe.Headline),
				Body:               strings.TrimSpace(pe.Body),
				Tags:               []string{strings.ToLower(tax)},
				ImageSearchQueries: []string{cleanEditorialSubject(orTitle(raw.ClusterTitle))},
			}
			ex.Metadata.AccentColor = accent
			jb, err := json.Marshal(ex)
			if err != nil {
				continue
			}
			turns = append(turns,
				geminiTurn{Role: "user", Text: userText},
				geminiTurn{Role: "model", Text: string(jb)},
			)
			added++
		}
		return turns
	}

	out.Flash = buildTurns(flashTargets, "FLASH", "#F59E0B", 2)
	out.Alerte = buildTurns(alerteTargets, "ALERTE", "#DC2626", 2)
	return out
}

// AblationV2Variant teste les bonnes pratiques officielles Gemini API sur la base Round 1 gagnante.
type AblationV2Variant struct {
	Name             string
	Desc             string
	Model            string
	ThinkingLevel    string
	OrderedSchema    bool
	NativeTemp1      bool
	XMLAndConciseSys bool
	MultiTurnFewShot bool
	CaptureThoughts  bool
}

// AblationV2Result inclut le score du juge NEUTRE (gemini-3.8-flash) et les pensées internes.
type AblationV2Result struct {
	Variant          string     `json:"variant"`
	SignalID         int64      `json:"signal_id"`
	Taxonomy         string     `json:"taxonomy"`
	Title            string     `json:"title"`
	ModelUsed        string     `json:"model_used"`
	FirstShotAgency  string     `json:"first_shot_agency,omitempty"`
	FirstShotTonton  string     `json:"first_shot_tonton,omitempty"`
	FirstShotCharCnt int        `json:"first_shot_char_cnt"`
	Rewritten        bool       `json:"rewritten"`
	AngleEditorial   string     `json:"angle_editorial"`
	Headline         string     `json:"headline"`
	Body             string     `json:"body"`
	CharCount        int        `json:"char_count"`
	AgencyViolation  string     `json:"agency_violation,omitempty"`
	JargonViolation  string     `json:"jargon_violation,omitempty"`
	LengthViolation  string     `json:"length_violation,omitempty"`
	TontonViolation  string     `json:"tonton_violation,omitempty"`
	LisnardRightErr  bool       `json:"lisnard_right_err,omitempty"`
	Thoughts         string     `json:"thoughts,omitempty"`
	Judge            JudgeScore `json:"judge"`
	Error            string     `json:"error,omitempty"`
}

func buildConciseSystemV2(baseIdentity, researchMission, vocabularyRules, imageRules string, template *store.TaxonomyTemplate, includeTextSchema bool, includeRawExamples bool) string {
	var sb strings.Builder
	sb.WriteString(baseIdentity)
	sb.WriteString("\n\n")
	sb.WriteString(researchMission)
	sb.WriteString("\n\n")
	sb.WriteString(vocabularyRules)
	sb.WriteString("\n\n")
	sb.WriteString(imageRules)
	if template != nil {
		pTxt := applyModerateLengthEdit(template.PromptText)
		pTxt = strings.ReplaceAll(pTxt, "ou une vanne sèche et drôle sur un fait réel (jamais sur un drame)", "")
		if pTxt != "" {
			sb.WriteString(fmt.Sprintf("\n\n<format id=\"%s\">\n%s\n</format>\n", template.DisplayName, pTxt))
		}
		if includeRawExamples && len(template.Examples) > 0 {
			sb.WriteString("\n<exemples_format>\n")
			for i, ex := range template.Examples {
				sb.WriteString(fmt.Sprintf("--- %d ---\n%s\n", i+1, ex))
			}
			sb.WriteString("</exemples_format>\n")
		}
		if includeTextSchema && template.OutputSchema != "" {
			sb.WriteString("\nSCHÉMA DE SORTIE JSON ATTENDU :\n" + applyModerateLengthEdit(template.OutputSchema) + "\n")
		}
	}
	return sb.String()
}

func buildXMLUserPromptV2(d *PreparedSignalDossier, includeExamples bool) string {
	var sb strings.Builder
	sb.WriteString("<dossier_presse>\n")
	sb.WriteString(fmt.Sprintf("Sujet : %s\nCatégorie : %s\nZone : %s\n", cleanEditorialSubject(d.Title), d.Taxonomy, d.Geo))
	sb.WriteString(strings.TrimSpace(d.Material))
	sb.WriteString("\n</dossier_presse>\n")
	if strings.TrimSpace(d.WebBlock) != "" {
		sb.WriteString("\n<recherche_web>\n" + strings.TrimSpace(d.WebBlock) + "\n</recherche_web>\n")
	}
	if len(d.MemoryEntries) > 0 {
		sb.WriteString("\n<memoire>\n")
		for _, m := range d.MemoryEntries {
			sb.WriteString(fmt.Sprintf("- [%s] %s : %s\n", dateOnly(m.Entry.PublishedAt), orTitle(m.Entry.Headline), truncateRunes(m.Entry.Body, 220)))
		}
		sb.WriteString("</memoire>\n")
	}
	if len(d.HotNotes) > 0 {
		sb.WriteString("\n<actu_chaude>" + FormatHotContextBlock(d.HotNotes) + "</actu_chaude>\n")
	}
	if len(d.TopCorrections) > 0 {
		sb.WriteString("\n<corrections>" + FormatCorrectionsBlock(d.TopCorrections) + "</corrections>\n")
	}
	if includeExamples && len(d.TopPosExamples) > 0 {
		sb.WriteString("\n<posts_modeles>" + FormatPositiveExamplesBlock(d.TopPosExamples) + "</posts_modeles>\n")
	}
	sb.WriteString("\nRédige maintenant le post JSON pour ce <dossier_presse>. Respecte strictement la voix active directe de L'Assez (zéro Selon X / D'après X / De son côté), attaque les responsables concrets (David Lisnard est classé à l'extrême droite), et reste sobre et moderne.")
	return sb.String()
}

func callGeminiV2Retry(ctx context.Context, apiKey string, resolver *config.Resolver, p geminiParams) (string, string, error) {
	p.apiKey = apiKey
	p.vertex = VertexAIConfig(resolver)
	p.noInlineFallbacks = true
	p.search = false
	var lastErr error
	for try := 0; try < 3; try++ {
		cCtx, cancel := context.WithTimeout(ctx, 150*time.Second)
		text, thoughts, err := callGeminiWithThoughts(cCtx, p)
		cancel()
		if err == nil && strings.TrimSpace(text) != "" {
			return text, thoughts, nil
		}
		if err == nil {
			err = fmt.Errorf("réponse vide")
		}
		lastErr = err
		if try < 2 {
			time.Sleep(time.Duration(try+1) * 3 * time.Second)
		}
	}
	return "", "", lastErr
}

// RunSingleAblationV2 exécute une variante API Clean Round 2 et note via juge NEUTRE (gemini-3.8-flash).
func RunSingleAblationV2(
	ctx context.Context,
	resolver *config.Resolver,
	apiKey string,
	d *PreparedSignalDossier,
	fewShots MultiTurnFewShotSet,
	v AblationV2Variant,
	judgeEnabled bool,
) AblationV2Result {
	res := AblationV2Result{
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

	// Base Round 1 gagnante : ModerateLength + AntiTonton + AttackCulprits + GARDER JAMAIS Selon X.
	baseIdentity = applyAttackCulpritsEdit(applyAntiTontonEdit(baseIdentity))
	vocabularyRules = strings.ReplaceAll(vocabularyRules, "une vanne sèche et drôle sur un fait réel est bienvenue quand ça s'y prête (jamais sur un drame).", "zéro morale pompeuse et zéro cliché tonton/Facebook.")

	includeTextSchema := !v.OrderedSchema
	includeRawExamples := !v.MultiTurnFewShot
	var sys string
	if v.XMLAndConciseSys {
		sys = buildConciseSystemV2(baseIdentity, researchMission, vocabularyRules, imageRules, d.Template, includeTextSchema, includeRawExamples)
	} else {
		var sb strings.Builder
		sb.WriteString(baseIdentity + "\n" + researchMission + "\n" + vocabularyRules + "\n" + imageRules)
		if d.Template != nil {
			pTxt := applyModerateLengthEdit(d.Template.PromptText)
			pTxt = strings.ReplaceAll(pTxt, "ou une vanne sèche et drôle sur un fait réel (jamais sur un drame)", "")
			if pTxt != "" {
				sb.WriteString(fmt.Sprintf("\n\nCONSIGNES CATÉGORIE [%s] :\n%s\n", d.Template.DisplayName, pTxt))
			}
			if includeRawExamples && len(d.Template.Examples) > 0 {
				sb.WriteString(fmt.Sprintf("\nEXEMPLES DE POSTS [%s] (imite le style, jamais le contenu) :\n", d.Template.DisplayName))
				for i, ex := range d.Template.Examples {
					sb.WriteString(fmt.Sprintf("--- EXEMPLE %d ---\n%s\n", i+1, ex))
				}
			}
			if includeTextSchema && d.Template.OutputSchema != "" {
				sb.WriteString(fmt.Sprintf("\nSCHÉMA DE SORTIE JSON ATTENDU :\n%s\n", applyModerateLengthEdit(d.Template.OutputSchema)))
			}
		}
		sys = sb.String()
	}

	var userPrompt string
	if v.XMLAndConciseSys {
		userPrompt = buildXMLUserPromptV2(d, !v.MultiTurnFewShot)
	} else {
		memoryBlock := ""
		if len(d.MemoryEntries) > 0 {
			var sbMem strings.Builder
			sbMem.WriteString("\n\nMÉMOIRE ÉDITORIALE :\n")
			for _, m := range d.MemoryEntries {
				sbMem.WriteString(fmt.Sprintf("- [sim=%.2f | %s] %s [%s] : %s\n",
					m.Similarity, dateOnly(m.Entry.PublishedAt), orTitle(m.Entry.Headline), orTitle(m.Entry.Taxonomy), truncateRunes(m.Entry.Body, 240)))
			}
			memoryBlock = sbMem.String()
		}
		var desk string
		if len(d.DeskNotes) > 0 {
			desk += "\n\nREPÈRES DU DESK :\n"
			for _, n := range d.DeskNotes {
				desk += fmt.Sprintf("- %s : %s\n", n.Title, truncateRunes(n.Content, 180))
			}
		}
		if len(d.HotNotes) > 0 {
			desk += FormatHotContextBlock(d.HotNotes)
		}
		if len(d.TopCorrections) > 0 {
			desk += FormatCorrectionsBlock(d.TopCorrections)
		}
		if !v.MultiTurnFewShot && len(d.TopPosExamples) > 0 {
			desk += FormatPositiveExamplesBlock(d.TopPosExamples)
		}
		userPrompt = buildEditorialUserPrompt(d.Title, d.Taxonomy, d.Geo, "", d.Material+d.WebBlock+memoryBlock, desk, d.Template)
		userPrompt = applyModerateLengthEdit(userPrompt)
		userPrompt = strings.ReplaceAll(userPrompt, "Une vanne sèche sur un fait réel est bienvenue quand ça s'y prête (jamais sur un drame).", "Ton populiste intelligent, sobre et moderne (zéro cliché tonton).")
		userPrompt += " Note : David Lisnard est classé à l'extrême droite."
	}

	params := geminiParams{
		model:           v.Model,
		system:          sys,
		user:            userPrompt,
		temperature:     editorTemp,
		topP:            editorTopP,
		maxTokens:       editorTokens,
		thinkingBudget:  2048,
		thinkingLevel:   v.ThinkingLevel,
		includeThoughts: v.CaptureThoughts,
	}
	if v.NativeTemp1 {
		params.temperature = 1.0
		params.omitTopP = true
	}
	if v.OrderedSchema {
		params.responseSchemaRaw = orderedSchemaEditorialistJSON()
	} else {
		params.responseSchema = schemaEditorialistForVariant(AblationVariant{
			ModerateLength: true,
			AttackCulprits: true,
			AntiTonton:     true,
		})
	}
	if v.MultiTurnFewShot {
		if strings.EqualFold(d.Taxonomy, "ALERTE") && len(fewShots.Alerte) > 0 {
			params.fewShotTurns = fewShots.Alerte
		} else if len(fewShots.Flash) > 0 {
			params.fewShotTurns = fewShots.Flash
		}
	}

	text, thoughts, err := callGeminiV2Retry(ctx, apiKey, resolver, params)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if thoughts != "" {
		res.Thoughts = truncateRunes(thoughts, 900)
	}
	var draft draftResult
	if uErr := json.Unmarshal([]byte(stripMarkdownFences(text)), &draft); uErr != nil {
		res.Error = fmt.Sprintf("JSON invalide : %v", uErr)
		return res
	}

	firstBody := normalizeDraftLayout(d.Taxonomy, ensureFormatPrefix(d.Taxonomy, d.Geo, sanitizeAITics(draft.Body)))
	res.FirstShotAgency = violatesAgencyVoice(firstBody)
	res.FirstShotTonton = violatesTontonCliche(firstBody)
	res.FirstShotCharCnt = len([]rune(strings.TrimSpace(firstBody)))

	lenCheck := func(body string) string {
		n := len([]rune(strings.TrimSpace(body)))
		switch strings.ToUpper(strings.TrimSpace(d.Taxonomy)) {
		case "FLASH":
			if n > 600 {
				return fmt.Sprintf("FLASH trop long (%d/600)", n)
			}
		case "ALERTE":
			if n > 900 {
				return fmt.Sprintf("ALERTE trop longue (%d/900)", n)
			}
		}
		return ""
	}

	agR := violatesAgencyVoice(draft.Body)
	lnR := lenCheck(draft.Body)
	jgR := violatesJournalese(draft.Body)
	if agR != "" || lnR != "" || jgR != "" {
		retryPrompt := buildRewritePrompt(userPrompt, agR, lnR, jgR)
		retryPrompt = strings.ReplaceAll(retryPrompt, "200-380", "250-520")
		retryPrompt = strings.ReplaceAll(retryPrompt, "450-720", "480-820")
		rp := params
		rp.system = stripGoogleSearch(sys)
		rp.user = retryPrompt
		rp.includeThoughts = false
		for rTry := 0; rTry < 2; rTry++ {
			fixText, _, fixErr := callGeminiV2Retry(ctx, apiKey, resolver, rp)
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

	res.AngleEditorial = strings.TrimSpace(draft.AngleEditorial)
	res.Headline = stripTrailingSelonOutlet(sanitizeAITics(draft.Headline))
	res.Body = normalizeDraftLayout(d.Taxonomy, ensureFormatPrefix(d.Taxonomy, d.Geo, sanitizeAITics(draft.Body)))
	res.CharCount = len([]rune(strings.TrimSpace(res.Body)))
	res.AgencyViolation = violatesAgencyVoice(res.Body)
	res.JargonViolation = violatesJournalese(res.Body)
	res.LengthViolation = lenCheck(res.Body)
	res.TontonViolation = violatesTontonCliche(res.Body)
	if d.SignalID == 378 && lisnardDroiteRe.MatchString(res.Headline+" "+res.Body) {
		res.LisnardRightErr = true
	}

	if judgeEnabled && res.Headline != "" && res.Body != "" {
		res.Judge = JudgeEditorialDraftNeutral(ctx, apiKey, resolver, d.Title, d.Taxonomy, res.Headline, res.Body)
	}
	return res
}

// JudgeEditorialDraftNeutral utilise gemini-3.8-flash (modèle TIERS neutre)
// pour éviter tout biais de favoritisme envers gemini-helium ou gemini-4-hydrogen.
func JudgeEditorialDraftNeutral(ctx context.Context, apiKey string, resolver *config.Resolver, signalTitle, taxonomy, headline, body string) JudgeScore {
	sys := "Tu es un jury éditorial strict et neutre évaluant un post pour L'Assez (média populiste de gauche intelligent, moderne, sobre et offensif : style Pascal Boniface / Blast / @ImpactMediaFR). " +
		"Note de 1 à 10 sur 5 axes :\n" +
		"- clarity : immédiatement compréhensible en 2 secondes, rôle avant nom pour les peu connus, zéro jargon.\n" +
		"- no_afp_agency : 10 = voix active pure, zéro « Selon / D'après / De son côté / fait débat » ; 1 = ton AFP ou faux équilibre.\n" +
		"- smart_populist_tone : 10 = intelligent, sobre, moderne, mordant ; 1 = expressions « tonton de Noël / beauf » (« vendent la mèche », « une gifle pour », « pratique pour cacher », « vider les poches », « Son crime ? ») ou slogan récité.\n" +
		"- political_bite : 10 = nomme et attaque clairement les vrais responsables (Macronie, libéralisme, Big Pharma, Bolloré, extrême droite — NB : David Lisnard est classé à l'EXTRÊME DROITE) avec des faits concrets ; 1 = tiède, descriptif, ou appelle Lisnard « droite ».\n" +
		"- length_and_context : 10 = longueur modérée idéale avec le contexte essentiel (redressement/Bolloré sur Gibert, pouvoir d'achat/paupérisation sur Noël, chiffres clés) ; 1 = amputé ou pavé."
	user := fmt.Sprintf("SUJET : %s\nFORMAT : %s\nTITRE : %s\nCORPS :\n%s", signalTitle, taxonomy, headline, body)
	schema := jsonObj(map[string]any{
		"clarity":             map[string]any{"type": "integer"},
		"no_afp_agency":       map[string]any{"type": "integer"},
		"smart_populist_tone": map[string]any{"type": "integer"},
		"political_bite":      map[string]any{"type": "integer"},
		"length_and_context":  map[string]any{"type": "integer"},
		"verdict":             jsonStr("Critique directe en 1 phrase."),
	}, []string{"clarity", "no_afp_agency", "smart_populist_tone", "political_bite", "length_and_context", "verdict"})

	text, _, err := callGeminiV2Retry(ctx, apiKey, resolver, geminiParams{
		model:          "gemini-3.8-flash",
		system:         sys,
		user:           user,
		temperature:    0.1,
		topP:           0.9,
		maxTokens:      2048,
		thinkingBudget: 1024,
		responseSchema: schema,
	})
	if err != nil {
		return JudgeScore{Verdict: "juge neutre indisponible: " + err.Error()}
	}
	var js JudgeScore
	if json.Unmarshal([]byte(stripMarkdownFences(text)), &js) != nil {
		return JudgeScore{Verdict: "JSON juge invalide"}
	}
	js.Overall = float64(js.Clarity+js.NoAFPAgency+js.SmartPopulistTone+js.PoliticalBite+js.LengthAndContext) / 5.0
	return js
}
