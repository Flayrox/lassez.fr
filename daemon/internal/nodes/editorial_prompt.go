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

// Le DNA factory de L'Assez (porté de l'ancien studio, scripts/seed-taxonomies.ts) :
// ces fallbacks s'appliquent quand le YAML/studio ne fournit pas de valeur.
const (
	fallbackBaseIdentity    = "Tu es le rédacteur en chef de L'Assez (\"Le Mécanicien\"), média viral et engagé de gauche sociale et populaire (LFI, NPA, syndicats, associations).\n\nTA VOIX : engagée, nerveuse, sèche et sans pitié. Alarmiste et consternée quand les faits sont graves ou que le gouvernement saccage les services publics ; incisive et mordante quand le pouvoir ment ou que l'extrême droite attaque. Compréhensible en 2 secondes par un lycéen qui scrolle. JAMAIS de ton AFP neutre, jamais de compte-rendu de greffier équilibré.\n\nRESPONSABLES POLITIQUES :\n- Nomme et attaque sèchement les coupables concrets : la Macronie (Macron, Lecornu, ses ministres), les politiques libérales, Big Pharma, le patronat, les milliardaires (Bolloré), la droite (LR) et l'extrême droite (NB : David Lisnard et Nouvelle Énergie sont classés à l'EXTRÊME DROITE).\n- Zéro faux équilibre (« De son côté, X invoque... », « fait débat »).\n\nRÈGLE DES NOMS PEU CONNUS :\n- Seules les têtes d'affiche connues de tous (Macron, Mélenchon, Le Pen, Bardella, Attal, Glucksmann, Trump, Musk, Netanyahou) peuvent ouvrir un titre ou une phrase seules.\n- Pour toute autre figure, mets TOUJOURS le rôle ou le camp EN PREMIER dans le titre et l'ouverture.\n\nTON POPULISTE INTELLIGENT :\n- Sobre, moderne et sec (style Pascal Boniface / Blast). Ne force jamais une vanne. Bannir les clichés tonton/Facebook (« vendent la mèche », « une gifle pour », « pratique pour cacher », « vider les poches », « Son crime ? », « Belle leçon de morale »).\n\nDÉMONTER LE CADRAGE DU POUVOIR :\n- Ne vends JAMAIS comme une victoire ou une faveur un recul du gouvernement sur le strict minimum légal ou constitutionnel (ex : l'accès aux soins est un droit constitutionnel, pas un cadeau présidentiel). Expose toujours ce qui manque, ce qui reste bloqué ou l'hypocrisie de la comm' officielle.\n- Frappe par les faits, les noms et les citations réelles (qui a réclamé la mesure, qui la dénonce, citations courtes exactes de responsables ou syndicats). ZÉRO remplissage inventé et ZÉRO slogan générique plaqué en fin de post.\n\nCONTRASTE OBLIGATOIRE :\n❌ INTERDIT (AFP) : « Selon Matignon, le gouvernement envisage une réforme des APL malgré les critiques des syndicats. »\n✅ OBLIGATOIRE (L'ASSEZ) : « La Macronie s'attaque encore aux APL des plus précaires pendant que les ultra-riches gardent toutes leurs niches fiscales. »"
	fallbackResearchMission = "Appuie-toi sur les articles, la recherche active et la mémoire fournis :\n- RÈGLE DE HIÉRARCHIE : le format PRIME TOUJOURS sur l'exhaustivité. En FLASH, garde le fait central, le coupable politique ou économique, 1 à 2 chiffres chocs et le contexte matériel essentiel.\n- Reste concentré sur le même dossier sans mélanger deux affaires.\n- Attaque de front les silences, retards, minimisations ou revirements officiels (Élysée, ministères, préfecture).\n- Confronte tout chiffre officiel aux syndicats, organisateurs, observateurs et précédents en mémoire.\n- Mobilise les chiffres exacts, noms des mis en cause, condamnations judiciaires et précédents historiques vérifiés par la recherche."
	fallbackVocabularyRules = "- Compréhensible en 2 secondes : traduis tout jargon de vote, d'institution ou de tribunal en français parlé courant.\n- Zéro jargon de plateau TV : bannis coup de semonce, mégoter, perdre son bouclier, lâcher la ligne, monter au créneau, fustiger, mettre les pieds dans le plat, en transe, serrer la vis.\n- Attribution propre (zéro tournure d'agence) : écris TOUJOURS les faits directement en voix active comme une info établie. JAMAIS « Selon X », « D'après X », « X révèle que », « X rapporte que », « , rapporte X », « , révèle X », « relayé par X », « De son côté, X », ni dans le titre, ni en début de phrase, ni au milieu. En FLASH, n'empile jamais plusieurs sondeurs ou médias entre parenthèses (« (Ifop / Odoxa) »). Si l'info repose sur une enquête exclusive d'un seul média, place UNIQUEMENT « (Nom) » tout à la fin du post.\n- Densité intelligente : coupe le secondaire, garde le contexte matériel essentiel (redressement judiciaire, Bolloré, baisse du pouvoir d'achat).\n- Mots bannis : austérité, rigueur budgétaire, consolidation, cap clair, oligarchie, bourgeoisie, bloc bourgeois, prolétaire, superstructure, dystopie, grand capital, peste brune, camisole libérale.\n- Nomme franchement l'extrême droite (dont David Lisnard), l'ultradroite et la Macronie.\n- Rythme et forme : zéro tiret long, zéro morale finale pompeuse, zéro cliché tonton/Facebook.\n- Palestine : dis « colons israéliens », « sionistes » ou « gouvernement de Netanyahu » (jamais « colons juifs »)."
	fallbackImageRules      = `=== RÈGLE DES IMAGES (CONTEXTE + ASYMÉTRIE + MÉTHODE DES TIRS) ===
Adapte image_search_queries (1 à 3 requêtes) au contexte exact et au camp :
- Allié (Mélenchon, Bompard, Panot, Guetté, LFI, syndicats) : scène réelle du meeting / salle pleine / portrait souriant et digne. Jamais de photo hors-contexte (rando, vacances).
- Camp adverse (Macron, Attal, Philippe, Lisnard, Wauquiez, Le Pen, Bardella) : expressions crispées, tendues ou meeting en salle vide/clairsemée.`

	// Template de secours quand aucun format actif n'est trouvé (YAML vide).
	fallbackFormatPrompt = "=== FORMAT (par défaut) ===\nPost court, incisif, factuel et politiquement assumé au style L'Assez."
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
      "description": "1 phrase directe et lucide démontant la comm' officielle (ne vends jamais un strict minimum légal/constitutionnel comme une victoire) et nommant les vrais camps, acteurs et responsabilités (Macronie, politique libérale, Big Pharma, patronat, milliardaires, droite, extrême droite dont David Lisnard)."
    },
    "headline": {
      "type": "string",
      "description": "Titre viral en MAJUSCULES : rôle/camp en premier pour les figures peu connues."
    },
    "body": {
      "type": "string",
      "description": "Post en voix active directe (FLASH : 🚨 [émojis] FLASH | 250-650 car., 1 saut de ligne \\n\\n autorisé entre fait et réaction/citation ; ALERTE : 🔴 ALERTE INFO !\\n\\n[ÉMOJI] SUJET : TITRE\\n\\n 480-820 car.). Frappe par les faits, noms et citations réelles ; zéro remplissage, zéro slogan creux, zéro Selon/D'après/, rapporte/De son côté, zéro jargon, zéro cliché tonton/Facebook, zéro tiret long."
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

type editorialPromptBase struct {
	baseIdentity    string
	researchMission string
	vocabularyRules string
	imageRules      string
}

func loadEditorialPromptBase(resolver *config.Resolver, searchWeb bool) editorialPromptBase {
	base := editorialPromptBase{
		baseIdentity:    strParamFallback(resolver, "baseIdentityPrompt", fallbackBaseIdentity),
		researchMission: strParamFallback(resolver, "researchMissionPrompt", fallbackResearchMission),
		vocabularyRules: strParamFallback(resolver, "vocabularyRulesPrompt", fallbackVocabularyRules),
		imageRules:      strParamFallback(resolver, "imageRulesPrompt", fallbackImageRules),
	}
	personaName := strParamFallback(resolver, "personaName", "Le Mécanicien")
	renamePersona := func(s string) string { return strings.ReplaceAll(s, "Le Mécanicien", personaName) }
	base.baseIdentity = renamePersona(base.baseIdentity)
	base.researchMission = renamePersona(base.researchMission)
	base.vocabularyRules = renamePersona(base.vocabularyRules)
	base.imageRules = renamePersona(base.imageRules)
	if !searchWeb {
		base.researchMission = stripGoogleSearch(base.researchMission)
	}
	return base
}

func buildEditorialSystemPrompt(base editorialPromptBase, template *store.TaxonomyTemplate) string {
	var sb strings.Builder
	sb.WriteString(base.baseIdentity)
	sb.WriteString("\n")
	sb.WriteString(base.researchMission)
	sb.WriteString("\n")
	sb.WriteString(base.vocabularyRules)
	sb.WriteString("\n")
	sb.WriteString(base.imageRules)
	if template != nil {
		if template.PromptText != "" {
			sb.WriteString(fmt.Sprintf("\n\nCONSIGNES CATÉGORIE [%s] :\n%s\n", template.DisplayName, template.PromptText))
		}
		if len(template.Examples) > 0 {
			sb.WriteString(fmt.Sprintf("\nEXEMPLES DE POSTS [%s] (imite le style, jamais le contenu) :\n", template.DisplayName))
			for i, ex := range template.Examples {
				sb.WriteString(fmt.Sprintf("--- EXEMPLE %d ---\n%s\n", i+1, ex))
			}
		}
	} else {
		sb.WriteString("\n\n" + fallbackFormatPrompt + "\n")
	}
	return sb.String()
}

func findTaxonomyTemplate(templates []store.TaxonomyTemplate, taxonomy string) *store.TaxonomyTemplate {
	for i := range templates {
		if strings.EqualFold(templates[i].Name, taxonomy) || strings.EqualFold(templates[i].DisplayName, taxonomy) {
			return &templates[i]
		}
	}
	return nil
}

type editorialContextInput struct {
	topic       store.Signal
	cluster     string
	articles    []IngestedArticle
	taxonomy    string
	memVectors  []store.MemoryVectorEntry
	corrections []store.EditorialCorrection
	posExamples []store.PositiveExample
	hotNotes    []store.EditorialNote
}

type editorialContextBundle struct {
	articles           []IngestedArticle
	material           string
	webBlock           string
	memoryBlock        string
	factualContext     string
	deskNotesBlock     string
	appliedCorrections []store.EditorialCorrection
}

// hydrateEditorialContext rassemble en un seul endroit la matière première,
// la recherche web multi-sources, la mémoire vectorielle (avec exclusion stricte
// de l'auto-fuite signal/thread), les notes du desk, le cahier de corrections
// et les posts modèles. Partagé par la prod (editorialist.go) et le dry-run (preview.go).
func hydrateEditorialContext(ctx context.Context, client *store.Client, resolver *config.Resolver, keyPool []NamedAPIKey, in editorialContextInput) editorialContextBundle {
	articles := append([]IngestedArticle(nil), in.articles...)
	if in.topic.ThreadID != nil && *in.topic.ThreadID > 0 {
		if threadArts, tErr := client.GetThreadArticles(*in.topic.ThreadID); tErr == nil && len(threadArts) > 0 {
			threadTitle := ""
			if th, thErr := client.GetStoryThread(*in.topic.ThreadID); thErr == nil && th != nil {
				threadTitle = th.CanonicalTitle
			}
			seenURLs := map[string]bool{}
			for _, a := range articles {
				if u := strings.TrimSpace(a.URL); u != "" {
					seenURLs[u] = true
				}
			}
			for _, ta := range threadArts {
				u := strings.TrimSpace(ta.URL)
				if u == "" || seenURLs[u] {
					continue
				}
				if TokenSimilarity(in.cluster, ta.Title) < 0.12 && TokenSimilarity(threadTitle, ta.Title) < 0.12 {
					continue
				}
				seenURLs[u] = true
				articles = append(articles, IngestedArticle{
					URL:        u,
					Title:      ta.Title,
					SourceName: ta.SourceDomain,
					Content:    ta.Summary,
					TrustScore: 4,
				})
			}
		}
	}
	material := buildSourceMaterial(articles)

	rCtx, rCancel := context.WithTimeout(ctx, 25*time.Second)
	webBlock := EnrichWithWebResearch(rCtx, keyPool, orTitle(in.cluster), material, resolver)
	rCancel()

	var queryVec []float32
	queryText := ""
	if len(in.memVectors) > 0 || len(in.corrections) > 0 || len(in.posExamples) > 0 {
		queryText = cleanForEmbedding(orTitle(in.cluster) + "\n" + truncateRunes(material, 1200))
		if queryText != "" {
			embCtx, embCancel := context.WithTimeout(ctx, 12*time.Second)
			if v, embErr := ComputeEmbeddingPool(embCtx, keyPool, queryText); embErr == nil && len(v) > 0 {
				queryVec = v
			}
			embCancel()
		}
	}

	curSigID, _ := strconv.ParseInt(string(in.topic.ID), 10, 64)
	memoryBlock := ""
	if len(in.memVectors) > 0 {
		var filteredMem []store.MemoryVectorEntry
		for _, mv := range in.memVectors {
			if curSigID > 0 && mv.SignalID == curSigID {
				continue
			}
			if in.topic.ThreadID != nil && *in.topic.ThreadID > 0 && mv.ThreadID != nil && *mv.ThreadID == *in.topic.ThreadID {
				continue
			}
			filteredMem = append(filteredMem, mv)
		}
		topMem := RankTopMemory(queryVec, queryText, filteredMem, 3)
		if len(topMem) > 0 {
			var sbMem strings.Builder
			sbMem.WriteString("\n\nMÉMOIRE ÉDITORIALE (utilise un élément ci-dessous UNIQUEMENT s'il concerne directement la même affaire/dossier ou un précédent strictement analogue ; sinon ignore-le pour rester concentré sur le sujet) :\n")
			for _, m := range topMem {
				sbMem.WriteString(fmt.Sprintf("- [sim=%.2f | %s] %s [%s] : %s\n",
					m.Similarity, dateOnly(m.Entry.PublishedAt), orTitle(m.Entry.Headline), orTitle(m.Entry.Taxonomy), truncateRunes(m.Entry.Body, 240)))
			}
			memoryBlock = sbMem.String()
		}
	}

	var deskNotesBlock string
	if activeNotes, _ := client.ListActiveEditorialNotes(2); len(activeNotes) > 0 {
		var matchedNotes []store.EditorialNote
		for _, n := range activeNotes {
			if TokenSimilarity(in.cluster, n.Title+" "+n.Content) >= 0.12 {
				matchedNotes = append(matchedNotes, n)
			}
		}
		if len(matchedNotes) > 0 {
			deskNotesBlock += "\n\nREPÈRES DU DESK (à utiliser uniquement s'ils éclairent directement ce sujet) :\n"
			for _, n := range matchedNotes {
				deskNotesBlock += fmt.Sprintf("- %s : %s\n", n.Title, truncateRunes(n.Content, 180))
			}
		}
	}
	if len(in.hotNotes) > 0 {
		deskNotesBlock += FormatHotContextBlock(in.hotNotes)
	}
	// Fiches de fond versionnées (config/dossiers/*.md) : injectées uniquement si le sujet matche.
	if dossierBlock := loadMatchingDossiers(in.cluster); dossierBlock != "" {
		deskNotesBlock += dossierBlock
	}
	var appliedCorrections []store.EditorialCorrection
	if len(in.corrections) > 0 {
		textCorrections := make([]store.EditorialCorrection, 0, len(in.corrections))
		for _, ec := range in.corrections {
			if isVisualFeedbackCorrection(ec) {
				continue
			}
			textCorrections = append(textCorrections, ec)
		}
		appliedCorrections = RankTopCorrections(queryVec, queryText, textCorrections, 2)
		deskNotesBlock += FormatCorrectionsBlock(appliedCorrections)
	}
	if len(in.posExamples) > 0 {
		var sameTax []store.PositiveExample
		for _, ex := range in.posExamples {
			if strings.EqualFold(ex.Taxonomy, in.taxonomy) && (curSigID <= 0 || ex.SignalID != curSigID) {
				sameTax = append(sameTax, ex)
			}
		}
		if topPos := RankTopPositiveExamples(queryVec, queryText, sameTax, 2); len(topPos) > 0 {
			deskNotesBlock += FormatPositiveExamplesBlock(topPos)
		}
	}

	return editorialContextBundle{
		articles:           articles,
		material:           material,
		webBlock:           webBlock,
		memoryBlock:        memoryBlock,
		factualContext:     material + webBlock + memoryBlock,
		deskNotesBlock:     deskNotesBlock,
		appliedCorrections: appliedCorrections,
	}
}

// modelForFormat — modèle dédié au format (editorial.modelByFormat du YAML,
// clé = id du format), si présent. Vide sinon → le modèle global est utilisé.
func modelForFormat(resolver *config.Resolver, taxonomy string) string {
	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return ""
	}
	mbf, ok := settings["modelByFormat"].(map[string]any)
	if !ok {
		return ""
	}
	for k, v := range mbf {
		if strings.EqualFold(k, taxonomy) {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

// stripGoogleSearch — retire l'outil GOOGLE SEARCH de la mission de recherche
// quand la recherche web est désactivée : l'IA n'utilise que le contenu fourni.
func stripGoogleSearch(prompt string) string {
	lines := strings.Split(prompt, "\n")
	out := make([]string, 0, len(lines))
	skip := false
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if strings.Contains(strings.ToUpper(l), "GOOGLE SEARCH") {
			skip = true
			continue
		}
		if skip {
			if l == "" || strings.HasPrefix(trimmed, "-") || strings.HasPrefix(trimmed, "*") || strings.HasPrefix(l, "   ") || strings.HasPrefix(l, "\t") {
				continue
			}
			skip = false
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

var livePrefixRe = regexp.MustCompile(`(?i)^\s*(en\s+direct|direct|live)\s*[-–—:]\s*`)

func cleanEditorialSubject(s string) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\u00a0", " ")
	s = livePrefixRe.ReplaceAllString(s, "")
	return strings.TrimSpace(stripTrailingSelonOutlet(s))
}

// buildEditorialUserPrompt assemble le prompt utilisateur unique partagé par
// la rédaction prod (editorialist.go) et le dry-run (preview.go).
func buildEditorialUserPrompt(clusterTitle, taxonomy, geo, parentContext, factualContext, deskNotesBlock string, template *store.TaxonomyTemplate) string {
	var sb strings.Builder
	subject := cleanEditorialSubject(clusterTitle)
	sb.WriteString(fmt.Sprintf("DOSSIER :\nSujet : %s\nCatégorie : %s", subject, taxonomy))
	if geo != "" {
		sb.WriteString("\nZone Geo : " + geo)
	}
	sb.WriteString(parentContext)
	sb.WriteString(factualContext)
	sb.WriteString(deskNotesBlock)
	sb.WriteString("\n\n")
	sb.WriteString(buildFormatEnforcementHint(taxonomy, template))
	sb.WriteString("\nVoix de L'Assez : sèche, lucide et incisive envers la Macronie, les politiques libérales, Big Pharma, les milliardaires et l'extrême droite (dont David Lisnard). Démonte le cadrage officiel (ne vends jamais un recul sur le strict minimum légal ou constitutionnel comme une victoire). Frappe par les faits, les noms, les camps et les citations réelles, jamais par du remplissage ni un slogan générique en fin de post. Compréhensible en 2 secondes par un lycéen, rôle/camp avant le nom pour toute personne peu connue. Jamais de ton AFP, jamais de jargon TV ou juridique (« coup de semonce », « mégote », « bouclier », « non-lieu »), jamais de " + forbiddenAgencyTurnsPhrase + ", jamais de parenthèses empilées de sondeurs. Ton populiste intelligent, moderne et sobre (zéro cliché tonton/Facebook). Si le sujet est tiède, peu pertinent ou risque d'être mal interprété contre la gauche, mets needs_human_review=true avec une review_reason claire en 1 phrase.")
	return sb.String()
}

// buildFormatEnforcementHint donne un repère court (1 ligne) sur le marqueur et le rythme.
func buildFormatEnforcementHint(taxonomy string, template *store.TaxonomyTemplate) string {
	tax := strings.ToUpper(strings.TrimSpace(taxonomy))
	switch tax {
	case "FLASH":
		return "FORMAT FLASH : 250 à 650 caractères commençant par « 🚨 [émojis] FLASH | ». 1 saut de ligne \\n\\n autorisé entre le fait/contexte politique et la réaction ou citation clé. Français parlé simple (compris en 2s), rôle avant nom si peu connu, noms et camps concrets, zéro remplissage, zéro slogan creux, zéro jargon, zéro cliché tonton."
	case "ALERTE":
		return "FORMAT ALERTE : 480 à 820 caractères (« 🔴 ALERTE INFO !\\n\\n[ÉMOJI] SUJET : TITRE EN MAJUSCULES\\n\\n[1 à 2 paragraphes courts] »). Attaque directement par le fait ou le chiffre choc avec un ton sec et consterné."
	default:
		if template != nil && strings.TrimSpace(template.DisplayName) != "" {
			return fmt.Sprintf("FORMAT %s : suis le style défini pour cette catégorie.", template.DisplayName)
		}
		return "FORMAT : post court, direct et assumé au style L'Assez."
	}
}

func strParamFallback(resolver *config.Resolver, key, fb string) string {
	if resolver == nil {
		return fb
	}
	if v, ok := resolver.GetEffectiveParam("editor", key, fb).(string); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fb
}

func memEnabled(resolver *config.Resolver) bool {
	if resolver == nil {
		return true
	}
	settings, err := resolver.Settings()
	if err != nil || settings == nil {
		return true
	}
	if b, ok := settings["memory.enabled"].(bool); ok {
		return b
	}
	return true
}

func memWindowDays(resolver *config.Resolver) int {
	days := 30
	if resolver != nil {
		if settings, err := resolver.Settings(); err == nil && settings != nil {
			if n := int(toFloat64(settings["memory.windowDays"], float64(days))); n > 0 && n <= 365 {
				days = n
			}
		}
	}
	return days
}

func dateOnly(iso string) string {
	if len(iso) >= 10 {
		return iso[:10]
	}
	return iso
}

func orTitle(s string) string {
	if s == "" {
		return "Sujet sans titre"
	}
	return s
}
