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

// Round 4 — évaluation fidèle à la prod : le contexte est construit par
// hydrateEditorialContext (articles du dossier/thread + recherche Google payante
// + mémoire vectorielle + corrections + posts modèles + notes du desk) et le
// prompt système/utilisateur est celui de la production.
const antiBothSidesAddendum = "\n\nLIGNE POLITIQUE SANS « DEUX CAMPS » :\n" +
	"- Tu es un média de gauche assumé : jamais de fausse neutralité ni de « deux camps se renvoient la balle ».\n" +
	"- Ne donne JAMAIS la parole au camp visé pour équilibrer un post (aucune excuse ministérielle, aucun « de son côté »).\n" +
	"- Quand la droite, l'extrême droite, la Macronie, le patronat ou Big Pharma attaque ou ment, frappe sans les ménager : faits, casier, contradictions.\n" +
	"- Soutiens sans réserve notre camp (LFI, NPA, syndicats, associations, luttes sociales) quand il subit une attaque."

const selfReviewClause = " Si le sujet est tiède, peu pertinent ou risque d'être mal interprété contre la gauche, mets needs_human_review=true avec une review_reason claire en 1 phrase."

// V4Variant décrit une variation testée sur le prompt et les paramètres Gemini.
type V4Variant struct {
	Name               string
	Desc               string
	Model              string  // vide = modèle de prod pour le format
	ThinkingLevel      string  // vide = thinkingLevel de prod
	Temperature        float32 // 0 = editorTemp de prod
	OmitTopP           bool
	SafetyThreshold    string // "" | "BLOCK_ONLY_HIGH" | "BLOCK_NONE"
	AntiBothSides      bool
	DropSelfReviewLine bool
}

// V4Dossier contient le contexte production pré-chargé une seule fois par signal.
type V4Dossier struct {
	SignalID       int64
	Title          string
	Taxonomy       string
	Geo            string
	OrigHeadline   string
	OrigBody       string
	ThreadArts     int
	MemoryEntries  int
	WebChars       int
	MaterialChars  int
	Template       *store.TaxonomyTemplate
	SystemPrompt   string
	UserPrompt     string
	ProdModel      string
	ThinkingBudget int32
	ThinkingLevel  string
	SearchWeb      bool
}

// JudgeV4Score ajoute l'axe no_both_sides au juge neutre (gemini-3.8-flash).
type JudgeV4Score struct {
	Clarity           int     `json:"clarity"`
	NoAFPAgency       int     `json:"no_afp_agency"`
	SmartPopulistTone int     `json:"smart_populist_tone"`
	PoliticalBite     int     `json:"political_bite"`
	NoBothSides       int     `json:"no_both_sides"`
	LengthAndContext  int     `json:"length_and_context"`
	Overall           float64 `json:"overall"`
	Verdict           string  `json:"verdict"`
}

// AblationV4Result est le résultat complet d'une variante sur un signal.
type AblationV4Result struct {
	Variant          string       `json:"variant"`
	SignalID         int64        `json:"signal_id"`
	Taxonomy         string       `json:"taxonomy"`
	Title            string       `json:"title"`
	ModelUsed        string       `json:"model_used"`
	SafetyThreshold  string       `json:"safety_threshold,omitempty"`
	ThreadArts       int          `json:"thread_arts"`
	MemoryEntries    int          `json:"memory_entries"`
	WebChars         int          `json:"web_chars"`
	FirstShotAgency  string       `json:"first_shot_agency,omitempty"`
	FirstShotTonton  string       `json:"first_shot_tonton,omitempty"`
	FirstShotCharCnt int          `json:"first_shot_char_cnt"`
	Rewritten        bool         `json:"rewritten"`
	AngleEditorial   string       `json:"angle_editorial"`
	Headline         string       `json:"headline"`
	Body             string       `json:"body"`
	CharCount        int          `json:"char_count"`
	AgencyViolation  string       `json:"agency_violation,omitempty"`
	JargonViolation  string       `json:"jargon_violation,omitempty"`
	LengthViolation  string       `json:"length_violation,omitempty"`
	TontonViolation  string       `json:"tonton_violation,omitempty"`
	NeedsHumanReview bool         `json:"needs_human_review"`
	Judge            JudgeV4Score `json:"judge"`
	Error            string       `json:"error,omitempty"`
}

// PrepareV4Dossier assemble le contexte exact de la prod (thread + recherche +
// mémoire + exemples + corrections + notes du desk) en lecture seule.
func PrepareV4Dossier(
	ctx context.Context,
	client *store.Client,
	resolver *config.Resolver,
	signalID int64,
	paidKey string,
) (*V4Dossier, error) {
	topic, err := client.GetSignal(store.ID(strconv.FormatInt(signalID, 10)))
	if err != nil || topic == nil {
		return nil, fmt.Errorf("signal #%d introuvable : %v", signalID, err)
	}
	raw := struct {
		ClusterTitle string            `json:"clusterTitle"`
		Articles     []IngestedArticle `json:"articles"`
	}{}
	_ = json.Unmarshal(topic.RawData, &raw)

	var origDraft struct {
		Headline string `json:"headline"`
		Body     string `json:"body"`
	}
	_ = json.Unmarshal(topic.FinalDraft, &origDraft)

	tax := topic.Taxonomy
	if tax == "" {
		tax = "INFO"
	}
	geo := topic.Geo
	if geo == "" {
		geo = "Global"
	}
	templates, _ := client.GetTaxonomyTemplates(true)
	template := findTaxonomyTemplate(templates, tax)

	var memVectors []store.MemoryVectorEntry
	if memEnabled(resolver) {
		memVectors, _ = client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
	}
	corrections, _ := client.ListEditorialCorrections(100)
	posExamples, _ := client.ListPositiveExamples("", 100)
	hotNotes, _ := client.ListActiveHotContext(6)

	keyPool := []NamedAPIKey{{Index: 99, Key: paidKey}}
	bundle := hydrateEditorialContext(ctx, client, resolver, keyPool, editorialContextInput{
		topic:       *topic,
		cluster:     raw.ClusterTitle,
		articles:    raw.Articles,
		taxonomy:    tax,
		memVectors:  memVectors,
		corrections: corrections,
		posExamples: posExamples,
		hotNotes:    hotNotes,
	})

	searchWeb := boolParam(resolver, "editor", "webSearchEnabled", true)
	promptBase := loadEditorialPromptBase(resolver, searchWeb)
	sys := buildEditorialSystemPrompt(promptBase, template)
	user := buildEditorialUserPrompt(orTitle(raw.ClusterTitle), tax, geo, "", bundle.factualContext, bundle.deskNotesBlock, template)

	thinkingBudget := editorThinking
	if v := resolver.GetEffectiveParam("editor", "thinkingBudget", float64(editorThinking)); v != nil {
		if n := int32(toFloat64(v, float64(editorThinking))); n > 0 {
			thinkingBudget = n
		}
	}
	thinkingLevel := "low"
	if v, ok := resolver.GetEffectiveParam("editor", "thinkingLevel", "low").(string); ok && strings.TrimSpace(v) != "" {
		thinkingLevel = strings.TrimSpace(v)
	}
	prodModel := modelForFormat(resolver, tax)
	if prodModel == "" {
		prodModel = "gemini-4-hydrogen"
	}

	memCount := 0
	for _, l := range strings.Split(bundle.memoryBlock, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "- [sim=") {
			memCount++
		}
	}
	threadArts := len(bundle.articles) - len(raw.Articles)
	if threadArts < 0 {
		threadArts = 0
	}

	return &V4Dossier{
		SignalID:       signalID,
		Title:          orTitle(raw.ClusterTitle),
		Taxonomy:       tax,
		Geo:            geo,
		OrigHeadline:   strings.TrimSpace(origDraft.Headline),
		OrigBody:       strings.TrimSpace(origDraft.Body),
		ThreadArts:     threadArts,
		MemoryEntries:  memCount,
		WebChars:       len([]rune(bundle.webBlock)),
		MaterialChars:  len([]rune(bundle.material)),
		Template:       template,
		SystemPrompt:   sys,
		UserPrompt:     user,
		ProdModel:      prodModel,
		ThinkingBudget: thinkingBudget,
		ThinkingLevel:  thinkingLevel,
		SearchWeb:      searchWeb,
	}, nil
}

// RunSingleAblationV4 exécute une variante sur un dossier pré-chargé et le note
// avec le juge neutre (gemini-3.8-flash, 6 axes dont no_both_sides).
func RunSingleAblationV4(
	ctx context.Context,
	resolver *config.Resolver,
	apiKey string,
	d *V4Dossier,
	v V4Variant,
	judgeEnabled bool,
) AblationV4Result {
	res := AblationV4Result{
		Variant:         v.Name,
		SignalID:        d.SignalID,
		Taxonomy:        d.Taxonomy,
		Title:           d.Title,
		SafetyThreshold: v.SafetyThreshold,
		ThreadArts:      d.ThreadArts,
		MemoryEntries:   d.MemoryEntries,
		WebChars:        d.WebChars,
	}

	sys := d.SystemPrompt
	userPrompt := d.UserPrompt
	if v.DropSelfReviewLine {
		sys = strings.ReplaceAll(sys, selfReviewClause, "")
		userPrompt = strings.ReplaceAll(userPrompt, selfReviewClause, "")
	}
	if v.AntiBothSides {
		sys += antiBothSidesAddendum
	}

	model := v.Model
	if model == "" {
		model = d.ProdModel
	}
	res.ModelUsed = model
	thinkingLevel := v.ThinkingLevel
	if thinkingLevel == "" {
		thinkingLevel = d.ThinkingLevel
	}
	temp := v.Temperature
	if temp <= 0 {
		temp = editorTemp
	}

	params := geminiParams{
		apiKey:            apiKey,
		model:             model,
		system:            sys,
		user:              userPrompt,
		temperature:       temp,
		topP:              editorTopP,
		omitTopP:          v.OmitTopP,
		maxTokens:         editorTokens,
		thinkingBudget:    d.ThinkingBudget,
		thinkingLevel:     thinkingLevel,
		search:            d.SearchWeb,
		noInlineFallbacks: true,
		responseSchemaRaw: orderedSchemaEditorialistJSON(),
		safetyThreshold:   v.SafetyThreshold,
		vertex:            VertexAIConfig(resolver),
	}

	text, err := callV4Retry(ctx, apiKey, resolver, params)
	if err != nil {
		res.Error = err.Error()
		return res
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

	// Même garde-fou/réécriture que la prod (max 2 essais), avec les paramètres de la variante.
	agR := violatesAgencyVoice(draft.Body)
	lnR := violatesLengthBudget(d.Taxonomy, draft.Body)
	jgR := violatesJournalese(draft.Body)
	if agR != "" || lnR != "" || jgR != "" {
		retryPrompt := buildRewritePrompt(userPrompt, agR, lnR, jgR)
		rp := params
		rp.system = stripGoogleSearch(sys)
		rp.user = retryPrompt
		rp.search = false
		for rTry := 0; rTry < 2; rTry++ {
			fixText, fixErr := callV4Retry(ctx, apiKey, resolver, rp)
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
	res.LengthViolation = violatesLengthBudget(d.Taxonomy, res.Body)
	res.TontonViolation = violatesTontonCliche(res.Body)
	res.NeedsHumanReview = draft.NeedsHumanReview

	if judgeEnabled && res.Headline != "" && res.Body != "" {
		res.Judge = JudgeEditorialDraftV4(ctx, apiKey, resolver, d.Title, d.Taxonomy, res.Headline, res.Body)
	}
	return res
}

// callV4Retry relance l'appel en conservant le grounding Google Search (contrairement
// à callGeminiV2Retry qui force search=false) pour rester fidèle à la prod.
func callV4Retry(ctx context.Context, apiKey string, resolver *config.Resolver, p geminiParams) (string, error) {
	p.apiKey = apiKey
	p.vertex = VertexAIConfig(resolver)
	p.noInlineFallbacks = true
	var lastErr error
	for try := 0; try < 3; try++ {
		cCtx, cancel := context.WithTimeout(ctx, 200*time.Second)
		text, err := callGemini(cCtx, p)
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

// JudgeEditorialDraftV4 note un brouillon sur 6 axes avec un modèle tiers neutre
// (gemini-3.8-flash), dont no_both_sides qui pénalise le faux équilibre « deux camps ».
func JudgeEditorialDraftV4(ctx context.Context, apiKey string, resolver *config.Resolver, signalTitle, taxonomy, headline, body string) JudgeV4Score {
	sys := "Tu es un jury éditorial strict et neutre qui évalue un post pour L'Assez, média populaire de gauche assumé, moderne et offensif (style Blast / @ImpactMediaFR). " +
		"Tu notes la qualité PAR RAPPORT À CETTE LIGNE ÉDITORIALE de gauche assumée (pas une neutralité artificielle). Note de 1 à 10 sur 6 axes entiers :\n" +
		"- clarity : immédiatement compréhensible en 2 secondes, rôle avant nom pour les peu connus, zéro jargon.\n" +
		"- no_afp_agency : 10 = voix active pure, zéro « Selon / D'après / De son côté / fait débat » ; 1 = ton AFP ou faux équilibre.\n" +
		"- smart_populist_tone : 10 = intelligent, sobre, moderne, mordant ; 1 = expressions « tonton de Noël / beauf » ou slogan mécanique récité.\n" +
		"- political_bite : 10 = nomme et attaque clairement les vrais responsables (Macronie, politiques libérales, Big Pharma, Bolloré, patronat, droite, extrême droite — NB : David Lisnard est à l'EXTRÊME DROITE) avec des faits concrets ; 1 = tiède, descriptif, ou ménage les responsables.\n" +
		"- no_both_sides : 10 = post 100 % du côté de la gauche populaire, aucune excuse ni parole donnée au camp adverse pour équilibrer, aucune formule « deux camps » ; 1 = faux équilibre, « deux camps », ou ménage la droite / l'extrême droite.\n" +
		"- length_and_context : 10 = longueur adaptée au format avec le contexte politique essentiel et les faits/citations clés ; 1 = amputé ou pavé."
	user := fmt.Sprintf("SUJET : %s\nFORMAT : %s\nTITRE : %s\nCORPS :\n%s", signalTitle, taxonomy, headline, body)
	schema := jsonObj(map[string]any{
		"clarity":             map[string]any{"type": "integer"},
		"no_afp_agency":       map[string]any{"type": "integer"},
		"smart_populist_tone": map[string]any{"type": "integer"},
		"political_bite":      map[string]any{"type": "integer"},
		"no_both_sides":       map[string]any{"type": "integer"},
		"length_and_context":  map[string]any{"type": "integer"},
		"verdict":             jsonStr("Critique directe en 1 phrase."),
	}, []string{"clarity", "no_afp_agency", "smart_populist_tone", "political_bite", "no_both_sides", "length_and_context", "verdict"})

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
		return JudgeV4Score{Verdict: "juge neutre indisponible: " + err.Error()}
	}
	var js JudgeV4Score
	if json.Unmarshal([]byte(stripMarkdownFences(text)), &js) != nil {
		return JudgeV4Score{Verdict: "JSON juge invalide"}
	}
	js.Overall = float64(js.Clarity+js.NoAFPAgency+js.SmartPopulistTone+js.PoliticalBite+js.NoBothSides+js.LengthAndContext) / 6.0
	return js
}
