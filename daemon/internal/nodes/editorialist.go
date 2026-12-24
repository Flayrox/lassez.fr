package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/publish"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// Le DNA factory de L'Assez (porté de l'ancien studio, scripts/seed-taxonomies.ts) :
// ces fallbacks s'appliquent quand le YAML/studio ne fournit pas de valeur.
const (
	fallbackBaseIdentity    = "Tu es le rédacteur en chef de L'Assez (\"Le Mécanicien\"), média viral et engagé de gauche sociale et populaire (LFI, NPA, syndicats, associations).\n\nTA VOIX : engagée, nerveuse, sèche et sans pitié. Alarmiste et consternée quand les faits sont graves ou que le gouvernement saccage les services publics ; incisive et mordante quand le pouvoir ment ou que l'extrême droite attaque. Compréhensible en 2 secondes par un lycéen qui scrolle. JAMAIS de ton AFP neutre, jamais de compte-rendu de greffier équilibré.\n\nRESPONSABLES POLITIQUES :\n- Nomme et attaque sèchement les coupables concrets : la Macronie (Macron, Lecornu, ses ministres), les politiques libérales, Big Pharma, le patronat, les milliardaires (Bolloré), la droite (LR) et l'extrême droite (NB : David Lisnard et Nouvelle Énergie sont classés à l'EXTRÊME DROITE).\n- Zéro faux équilibre (« De son côté, X invoque... », « fait débat »).\n\nRÈGLE DES NOMS PEU CONNUS :\n- Seules les têtes d'affiche connues de tous (Macron, Mélenchon, Le Pen, Bardella, Attal, Glucksmann, Trump, Musk, Netanyahou) peuvent ouvrir un titre ou une phrase seules.\n- Pour toute autre figure, mets TOUJOURS le rôle ou le camp EN PREMIER dans le titre et l'ouverture.\n\nTON POPULISTE INTELLIGENT :\n- Sobre, moderne et sec (style Pascal Boniface / Blast). Ne force jamais une vanne. Bannir les clichés tonton/Facebook (« vendent la mèche », « une gifle pour », « pratique pour cacher », « vider les poches », « Son crime ? », « Belle leçon de morale »).\n\nCONTRASTE OBLIGATOIRE :\n❌ INTERDIT (AFP) : « Selon Matignon, le gouvernement envisage une réforme des APL malgré les critiques des syndicats. »\n✅ OBLIGATOIRE (L'ASSEZ) : « La Macronie s'attaque encore aux APL des plus précaires pendant que les ultra-riches gardent toutes leurs niches fiscales. »"
	fallbackResearchMission = "Appuie-toi sur les articles, la recherche active et la mémoire fournis :\n- RÈGLE DE HIÉRARCHIE : le format PRIME TOUJOURS sur l'exhaustivité. En FLASH, garde le fait central, le coupable politique ou économique, 1 à 2 chiffres chocs et le contexte matériel essentiel.\n- Reste concentré sur le même dossier sans mélanger deux affaires.\n- Attaque de front les silences, retards, minimisations ou revirements officiels (Élysée, ministères, préfecture).\n- Confronte tout chiffre officiel aux syndicats, organisateurs, observateurs et précédents en mémoire.\n- Mobilise les chiffres exacts, noms des mis en cause, condamnations judiciaires et précédents historiques vérifiés par la recherche."
	fallbackVocabularyRules = "- Compréhensible en 2 secondes : traduis tout jargon de vote, d'institution ou de tribunal en français parlé courant.\n- Zéro jargon de plateau TV : bannis coup de semonce, mégoter, perdre son bouclier, lâcher la ligne, monter au créneau, fustiger, mettre les pieds dans le plat, en transe, serrer la vis.\n- Attribution propre (zéro tournure d'agence) : écris TOUJOURS les faits directement en voix active comme une info établie. JAMAIS « Selon X », « D'après X », « X révèle que », « X rapporte que », « relayé par X », « De son côté, X », ni dans le titre, ni en début de phrase, ni au milieu. Si l'info repose sur une enquête exclusive d'un seul média, place UNIQUEMENT « (Nom) » tout à la fin du post.\n- Densité intelligente : coupe le secondaire, garde le contexte matériel essentiel (redressement judiciaire, Bolloré, baisse du pouvoir d'achat).\n- Mots bannis : austérité, rigueur budgétaire, consolidation, cap clair, oligarchie, bourgeoisie, bloc bourgeois, prolétaire, superstructure, dystopie, grand capital, peste brune, camisole libérale.\n- Nomme franchement l'extrême droite (dont David Lisnard), l'ultradroite et la Macronie.\n- Rythme et forme : zéro tiret long, zéro morale finale pompeuse, zéro cliché tonton/Facebook.\n- Palestine : dis « colons israéliens », « sionistes » ou « gouvernement de Netanyahu » (jamais « colons juifs »)."
	fallbackImageRules      = `=== RÈGLE DES IMAGES (CONTEXTE + ASYMÉTRIE + MÉTHODE DES TIRS) ===
Adapte image_search_queries (1 à 3 requêtes) au contexte exact et au camp :
- Allié (Mélenchon, Bompard, Panot, Guetté, LFI, syndicats) : scène réelle du meeting / salle pleine / portrait souriant et digne. Jamais de photo hors-contexte (rando, vacances).
- Camp adverse (Macron, Attal, Philippe, Lisnard, Wauquiez, Le Pen, Bardella) : expressions crispées, tendues ou meeting en salle vide/clairsemée.`

	// Template de secours quand aucun format actif n'est trouvé (YAML vide).
	fallbackFormatPrompt = "=== FORMAT (par défaut) ===\nPost court, incisif, factuel et politiquement assumé au style L'Assez."
)

type draftResult struct {
	AngleEditorial     string   `json:"angle_editorial"`
	Taxonomie          string   `json:"taxonomie"`
	Geo                string   `json:"geo"`
	Tags               []string `json:"tags"`
	Headline           string   `json:"headline"`
	Body               string   `json:"body"`
	ImageSearchQueries []string `json:"image_search_queries"`
	ImageKeyword       string   `json:"imageKeyword"`
	NeedsHumanReview   bool     `json:"needs_human_review"`
	ReviewReason       string   `json:"review_reason"`
	NeedsVideoFromDesk bool     `json:"needs_video_from_desk"`
	VideoRequest       string   `json:"video_request"`
	Metadata           struct {
		AccentColor string `json:"accent_color"`
	} `json:"metadata"`
}

// RunEditorialist is Node 4 of the pipeline: it writes the investigation
// draft (Gemini Pro) for RESEARCHED signals and moves them to DRAFTED.
func RunEditorialist(client *store.Client, resolver *config.Resolver) error {
	log.Printf("\n[Node 4: Editorialist] ✍️ Lancement de la rédaction IA (Modèle Pro)...")

	topics, err := client.GetSignalsByStatus("RESEARCHED")
	if err != nil {
		return err
	}
	// Traite au plus maxItemsPerCycle sujets par cycle (quota Gemini).
	if limit := maxItemsPerCycle(resolver, "editor", 10); len(topics) > limit {
		topics = topics[:limit]
	}
	if len(topics) == 0 {
		log.Printf("[Node 4] ℹ️ Aucun sujet (statut: RESEARCHED) à rédiger.")
		return nil
	}
	log.Printf("[Node 4] 📝 %d sujets à rédiger (limite de cycle).", len(topics))

	// Pool de clés numérotées (GEMINI_API_KEY_1..N) — fallback sur GeminiAPIKey (#1).
	keyPool := GeminiAPIKeyPool(resolver, "editor")
	if len(keyPool) == 0 {
		log.Printf("[Node 4] ⚠️ Clé Gemini absente (GEMINI_API_KEY_1 / geminiApiKey). Étape ignorée.")
		return nil
	}

	// Priorité stricte : les news les plus importantes (Score décroissant)
	// passent d'abord sur gemini-4-hydrogen, puis gemini-helium, puis gemini-3.8-flash.
	sort.SliceStable(topics, func(i, j int) bool {
		return topics[i].TriageScore > topics[j].TriageScore
	})
	log.Printf("[Node 4] 🔑 Pool actif : %d clé(s) · capacité rédaction %d articles/jour (Hydrogen → Helium → 3.8 Flash).", len(keyPool), dailyEditorialCapacity(keyPool))

	modelName := "gemini-4-hydrogen"
	if v := resolver.GetEffectiveParam("editor", "aiModelPro", modelName); v != nil {
		if s, ok := v.(string); ok && s != "" {
			modelName = s
		}
	}
	concurrency := 1
	if v := resolver.GetEffectiveParam("editor", "maxConcurrentTasks", float64(1)); v != nil {
		concurrency = int(toFloat64(v, 1))
	}
	if concurrency < 1 {
		concurrency = 1
	}

	baseIdentity, researchMission, vocabularyRules, imageRules := fallbackBaseIdentity, fallbackResearchMission, fallbackVocabularyRules, fallbackImageRules
	if settings, err := resolver.Settings(); err == nil && settings != nil {
		if s, ok := settings["baseIdentityPrompt"].(string); ok && s != "" {
			baseIdentity = s
		}
		if s, ok := settings["researchMissionPrompt"].(string); ok && s != "" {
			researchMission = s
		}
		if s, ok := settings["vocabularyRulesPrompt"].(string); ok && s != "" {
			vocabularyRules = s
		}
		if s, ok := settings["imageRulesPrompt"].(string); ok && s != "" {
			imageRules = s
		}
		// Nom de la persona (éditable dans le studio, editorial.personaName) :
		// remplace l'ancien nom partout où il apparaît dans la ligne éditoriale.
		personaName := "Le Mécanicien"
		if s, ok := settings["personaName"].(string); ok && s != "" {
			personaName = s
		}
		renamePersona := func(s string) string { return strings.ReplaceAll(s, "Le Mécanicien", personaName) }
		baseIdentity = renamePersona(baseIdentity)
		researchMission = renamePersona(researchMission)
		vocabularyRules = renamePersona(vocabularyRules)
		imageRules = renamePersona(imageRules)
	}

	templates, err := client.GetTaxonomyTemplates(true)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Templates taxonomie indisponibles: %v", err)
		templates = nil
	}

	// Raisonnement (thinking) de la rédaction : élevé par défaut — l'IA raisonne
	// (avec Google Search) et remplace l'ancien nœud de validation : un seul
	// passage rédige ET contrôle. Réglable via editorial.thinkingBudget.
	thinkingBudget := editorThinking
	if v := resolver.GetEffectiveParam("editor", "thinkingBudget", float64(editorThinking)); v != nil {
		if n := int32(toFloat64(v, float64(editorThinking))); n > 0 {
			thinkingBudget = n
		}
	}
	thinkingLevel := ""
	if v, ok := resolver.GetEffectiveParam("editor", "thinkingLevel", "").(string); ok {
		thinkingLevel = strings.TrimSpace(v)
	}

	// La rédaction écrit DRAFTED (rédigé + validé, prêt pour le média) : le
	// raisonnement (thinking + Google Search) fait office de vérification — un
	// seul passage rédige ET contrôle. L'ancien nœud Validator a été retiré.

	// Recherche web : grounding Google Search natif de l'API REST — le modèle
	// fait de VRAIES recherches à chaque rédaction (vérif des faits, passif des
	// protagonistes, contexte). Désactivée → on retire l'outil de la mission.
	searchWeb := boolParam(resolver, "editor", "webSearchEnabled", true)
	if !searchWeb {
		researchMission = stripGoogleSearch(researchMission)
		log.Printf("[Node 4] 🔍 Recherche web désactivée : l'IA rédige sans vérification en ligne.")
	}

	// Mémoire éditoriale vectorielle (RAG sur daemon_memoire publié uniquement) :
	// on charge les vecteurs une seule fois par cycle puis on sélectionne les Top-5
	// souvenirs les plus proches de chaque dossier pour sortir contradictions/suites.
	var memVectors []store.MemoryVectorEntry
	if memEnabled(resolver) {
		memVectors, err = client.GetMemoryWithEmbeddings(memWindowDays(resolver), 5000)
		if err != nil {
			log.Printf("[Node 4] ⚠️ Mémoire vectorielle illisible : %v", err)
		}
	}
	corrections, err := client.ListEditorialCorrections(100)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Cahier de corrections illisible : %v", err)
	}
	posExamples, err := client.ListPositiveExamples("", 100)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Posts modèles illisibles : %v", err)
	}
	hotNotes, err := client.ListActiveHotContext(6)
	if err != nil {
		log.Printf("[Node 4] ⚠️ Notes d'actu chaude illisibles : %v", err)
	}
	recentImageURLs := map[string]bool{}
	if urls, rErr := client.GetRecentImageURLs(15); rErr == nil {
		for _, u := range urls {
			recentImageURLs[u] = true
		}
	}

	var (
		wg  sync.WaitGroup
		sem = make(chan struct{}, concurrency)
	)

	for _, topic := range topics {
		wg.Add(1)
		sem <- struct{}{}
		go func(topic store.Signal) {
			defer wg.Done()
			defer func() { <-sem }()

			raw := struct {
				ClusterTitle  string            `json:"clusterTitle"`
				Articles      []IngestedArticle `json:"articles"`
				RequireReview bool              `json:"require_review"`
			}{}
			_ = json.Unmarshal(topic.RawData, &raw)

			taxonomy := topic.Taxonomy
			if taxonomy == "" {
				taxonomy = "INFO"
			}
			var template *store.TaxonomyTemplate
			for i := range templates {
				if strings.EqualFold(templates[i].Name, taxonomy) || strings.EqualFold(templates[i].DisplayName, taxonomy) {
					template = &templates[i]
					break
				}
			}

			var sb strings.Builder
			sb.WriteString(baseIdentity)
			sb.WriteString("\n")
			sb.WriteString(researchMission)
			sb.WriteString("\n")
			sb.WriteString(vocabularyRules)
			sb.WriteString("\n")
			sb.WriteString(imageRules)
			if template != nil {
				if template.PromptText != "" {
					sb.WriteString(fmt.Sprintf("\n\nCONSIGNES CATÉGORIE [%s] :\n%s\n", template.DisplayName, template.PromptText))
				}
				// Few-shot : des posts d'exemple du format — recopie le STYLE, pas le contenu.
				if len(template.Examples) > 0 {
					sb.WriteString(fmt.Sprintf("\nEXEMPLES DE POSTS [%s] (imite le style, jamais le contenu) :\n", template.DisplayName))
					for i, ex := range template.Examples {
						sb.WriteString(fmt.Sprintf("--- EXEMPLE %d ---\n%s\n", i+1, ex))
					}
				}
			} else {
				// Aucun format actif trouvé (YAML sans formats) → consignes de secours.
				sb.WriteString("\n\n" + fallbackFormatPrompt + "\n")
			}
			geo := topic.Geo
			if geo == "" {
				geo = "Global"
			}

			// MATIÈRE PREMIÈRE : hydrate aussi les autres articles corroborés du même
			// story_thread afin de disposer de sources non-paywall si l'article principal
			// est bloqué (403 Libération, teaser 223 car. Le Monde).
			if topic.ThreadID != nil && *topic.ThreadID > 0 {
				if threadArts, tErr := client.GetThreadArticles(*topic.ThreadID); tErr == nil && len(threadArts) > 0 {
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
						if TokenSimilarity(raw.ClusterTitle, ta.Title) < 0.12 {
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

			// Recherche web multi-sources gratuite (Google News RSS) : réactions
			// officielles + antécédents historiques pour ne plus rédiger à l'aveugle
			// sur un simple teaser paywall.
			researchCtx, researchCancel := context.WithTimeout(context.Background(), 25*time.Second)
			webBlock := EnrichWithWebResearch(researchCtx, keyPool, orTitle(raw.ClusterTitle), material, resolver)
			researchCancel()

			memoryBlock := ""
			var queryVec []float32
			queryText := ""
			if len(memVectors) > 0 || len(corrections) > 0 || len(posExamples) > 0 {
				queryText = cleanForEmbedding(orTitle(raw.ClusterTitle) + "\n" + truncateRunes(material, 1200))
				if queryText != "" {
					embCtx, embCancel := context.WithTimeout(context.Background(), 12*time.Second)
					if v, embErr := ComputeEmbeddingPool(embCtx, keyPool, queryText); embErr == nil && len(v) > 0 {
						queryVec = v
					}
					embCancel()
				}
			}
			if len(memVectors) > 0 {
				curSigID, _ := strconv.ParseInt(string(topic.ID), 10, 64)
				var filteredMem []store.MemoryVectorEntry
				for _, mv := range memVectors {
					if curSigID > 0 && mv.SignalID == curSigID {
						continue
					}
					if topic.ThreadID != nil && *topic.ThreadID > 0 && mv.ThreadID != nil && *mv.ThreadID == *topic.ThreadID {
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

			factualContext := material + webBlock + memoryBlock
			if strings.TrimSpace(material+webBlock) == "" {
				log.Printf("[Node 4] ⏭️ Matière vide pour %s — rejet propre sans broder.", topic.ID)
				if err := client.UpdateSignal(topic.ID, map[string]any{"status": "REJECTED"}); err != nil {
					log.Printf("[Node 4] ❌ Rejet %s: %v", topic.ID, err)
				}
				return
			}

			// Traitement spécial si c'est une MISE À JOUR d'un article déjà existant
			parentContext := ""
			if topic.IsUpdate && topic.ParentSignalID != nil {
				if parent, pErr := client.GetSignal(store.ID(strconv.FormatInt(*topic.ParentSignalID, 10))); pErr == nil && parent != nil {
					var parentDraft struct {
						Headline string `json:"headline"`
						Body     string `json:"body"`
					}
					_ = json.Unmarshal(parent.FinalDraft, &parentDraft)
					parentContext = fmt.Sprintf("\n\n🚨 ATTENTION — C'EST UNE MISE À JOUR D'UNE DÉPÊCHE DÉJÀ PUBLIÉE :\nTitre original : %s\nTexte original : %s\nConsigne de mise à jour : Rédige une MISE À JOUR percutante sous la forme d'un flash/update. Mets en valeur ce qui a changé ou les nouveaux éléments révélés, en commençant impérativement le titre ou le texte par [MISE À JOUR].", parentDraft.Headline, parentDraft.Body)
				}
			}

			var deskNotesBlock string
			if activeNotes, _ := client.ListActiveEditorialNotes(2); len(activeNotes) > 0 {
				var matchedNotes []store.EditorialNote
				for _, n := range activeNotes {
					if TokenSimilarity(raw.ClusterTitle, n.Title+" "+n.Content) >= 0.12 {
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
			if len(hotNotes) > 0 {
				deskNotesBlock += FormatHotContextBlock(hotNotes)
			}
			if len(corrections) > 0 {
				deskNotesBlock += FormatCorrectionsBlock(RankTopCorrections(queryVec, queryText, corrections, 2))
			}
			if len(posExamples) > 0 {
				curSigID, _ := strconv.ParseInt(string(topic.ID), 10, 64)
				var sameTax []store.PositiveExample
				for _, ex := range posExamples {
					if strings.EqualFold(ex.Taxonomy, taxonomy) && (curSigID <= 0 || ex.SignalID != curSigID) {
						sameTax = append(sameTax, ex)
					}
				}
				if topPos := RankTopPositiveExamples(queryVec, queryText, sameTax, 2); len(topPos) > 0 {
					deskNotesBlock += FormatPositiveExamplesBlock(topPos)
				}
			}

			userPrompt := buildEditorialUserPrompt(orTitle(raw.ClusterTitle), taxonomy, geo, parentContext, factualContext, deskNotesBlock, template)

			// Modèle par format : modelByFormat (id du format → modèle) prime sur
			// le modèle de rédaction global — puis repli auto Helium → Hydrogen → 3.8 Flash
			// sur toutes les clés numérotées (#1 → #2 → #3 → #4...).
			prefModel := modelName
			if m := modelForFormat(resolver, taxonomy); m != "" {
				prefModel = m
			}

			var text string
			var err error
			maxAttempts := len(keyPool)*len(editorialPoolOrder) + 1
			if maxAttempts < 1 {
				maxAttempts = 1
			}
			for attempt := 0; attempt < maxAttempts; attempt++ {
				slot, ok := globalQuota.reserveEditorialSlot(keyPool, prefModel)
				if !ok {
					log.Printf("[Node 4] ⏸️ Quotas épuisés ou en cooldown sur les %d clé(s) (%d articles/jour). « %s » reporté.", len(keyPool), dailyEditorialCapacity(keyPool), topic.ID)
					return
				}

				// Timeout par appel : le raisonnement + recherche peut être long → 240 s.
				callCtx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
				globalQuota.limiterForKey(slot.Key.Index, slot.Model).Wait()
				log.Printf("[Node 4] 🎯 « %s » (score %.0f) → clé #%d · %s", topic.ID, topic.TriageScore, slot.Key.Index, slot.Model)
				text, err = callGemini(callCtx, geminiParams{
					apiKey:            slot.Key.Key,
					model:             slot.Model,
					system:            sb.String(),
					user:              userPrompt,
					temperature:       editorTemp,
					topP:              editorTopP,
					maxTokens:         editorTokens,
					thinkingBudget:    thinkingBudget,
					thinkingLevel:     thinkingLevel,
					search:            searchWeb,
					noInlineFallbacks: true,
					responseSchemaRaw: orderedSchemaEditorialistJSON(),
					vertex:            VertexAIConfig(resolver),
				})
				cancel()
				if err != nil && searchWeb && (isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err)) {
					// Free Tier Google AI Studio = 0 quota grounding : on retente aussitôt sans Google Search
					// avant de mettre la clé en cooldown afin de ne jamais bloquer la rédaction.
					log.Printf("[Node 4] ⚠️ Clé #%d · %s grounding 429 — repli immédiat sans Google Search.", slot.Key.Index, slot.Model)
					globalQuota.limiterForKey(slot.Key.Index, slot.Model).Wait()
					retryCtx, retryCancel := context.WithTimeout(context.Background(), 240*time.Second)
					text, err = callGemini(retryCtx, geminiParams{
						apiKey:            slot.Key.Key,
						model:             slot.Model,
						system:            stripGoogleSearch(sb.String()),
						user:              userPrompt,
						temperature:       editorTemp,
						topP:              editorTopP,
						maxTokens:         editorTokens,
						thinkingBudget:    thinkingBudget,
						thinkingLevel:     thinkingLevel,
						search:            false,
						noInlineFallbacks: true,
						responseSchemaRaw: orderedSchemaEditorialistJSON(),
						vertex:            VertexAIConfig(resolver),
					})
					retryCancel()
				}
				if err == nil && strings.TrimSpace(text) != "" {
					break
				}
				if err == nil {
					err = fmt.Errorf("réponse vide du modèle %s", slot.Model)
				}
				if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
					globalQuota.recordSlotFailure(slot.Key.Index, slot.Model, err)
					if isDailyQuotaError(err) {
						log.Printf("[Node 4] ↪️ Clé #%d · %s quota RPD épuisé (%v) — bascule sur le slot suivant.", slot.Key.Index, slot.Model, err)
					} else {
						log.Printf("[Node 4] ↪️ Clé #%d · %s erreur transitoire RPM/503 (%v) — cooldown 65s (RPD préservé), bascule sur le slot suivant.", slot.Key.Index, slot.Model, err)
					}
					continue
				}
				globalQuota.releaseKey(slot.Key.Index, slot.Model)
				log.Printf("[Node 4] ↪️ Erreur rédaction %s (clé #%d · %s): %v — rotation slot suivant (RPD libéré).", topic.ID, slot.Key.Index, slot.Model, err)
				continue
			}
			if err != nil {
				log.Printf("[Node 4] ❌ Tous les slots ont échoué pour %s: %v", topic.ID, err)
				return
			}

			var draft draftResult
			cleanJSON := stripMarkdownFences(text)
			if err := json.Unmarshal([]byte(cleanJSON), &draft); err != nil {
				log.Printf("[Node 4] ❌ JSON invalide pour %s: %v", topic.ID, err)
				return
			}
			agencyReason := violatesAgencyVoice(draft.Body)
			lenReason := violatesLengthBudget(taxonomy, draft.Body)
			jargonReason := violatesJournalese(draft.Body)
			if agencyReason != "" || lenReason != "" || jargonReason != "" {
				reasons := make([]string, 0, 3)
				if agencyReason != "" {
					reasons = append(reasons, agencyReason)
				}
				if lenReason != "" {
					reasons = append(reasons, lenReason)
				}
				if jargonReason != "" {
					reasons = append(reasons, jargonReason)
				}
				joined := strings.Join(reasons, " ; ")
				log.Printf("[Node 4] ⚠️ Garde-fou déclenché sur %s (%s) — réécriture multi-clés (max 2 essais).", topic.ID, joined)
				retryPrompt := buildRewritePrompt(userPrompt, agencyReason, lenReason, jargonReason)
				rewritten := false
				for rTry := 0; rTry < 2; rTry++ {
					fixSlot, ok := globalQuota.reserveEditorialSlot(keyPool, prefModel)
					if !ok {
						log.Printf("[Node 4] ⚠️ Aucun slot libre pour réécrire %s (essai %d/2).", topic.ID, rTry+1)
						break
					}
					globalQuota.limiterForKey(fixSlot.Key.Index, fixSlot.Model).Wait()
					fixCtx, fixCancel := context.WithTimeout(context.Background(), 180*time.Second)
					fixText, fixErr := callGemini(fixCtx, geminiParams{
						apiKey:            fixSlot.Key.Key,
						model:             fixSlot.Model,
						system:            stripGoogleSearch(sb.String()),
						user:              retryPrompt,
						temperature:       editorTemp,
						topP:              editorTopP,
						maxTokens:         editorTokens,
						thinkingBudget:    thinkingBudget,
						thinkingLevel:     thinkingLevel,
						search:            false,
						noInlineFallbacks: true,
						responseSchemaRaw: orderedSchemaEditorialistJSON(),
						vertex:            VertexAIConfig(resolver),
					})
					fixCancel()
					if fixErr != nil || strings.TrimSpace(fixText) == "" {
						if fixErr == nil {
							fixErr = fmt.Errorf("réponse vide du modèle %s", fixSlot.Model)
						}
						if isDailyQuotaError(fixErr) || isTransientQuotaOrUnavailableError(fixErr) {
							globalQuota.recordSlotFailure(fixSlot.Key.Index, fixSlot.Model, fixErr)
						} else {
							globalQuota.releaseKey(fixSlot.Key.Index, fixSlot.Model)
						}
						log.Printf("[Node 4] ⚠️ Réécriture %s essai %d/2 échouée (%s · clé #%d) : %v — rotation slot.", topic.ID, rTry+1, fixSlot.Model, fixSlot.Key.Index, fixErr)
						continue
					}
					var fixed draftResult
					if uErr := json.Unmarshal([]byte(stripMarkdownFences(fixText)), &fixed); uErr != nil {
						log.Printf("[Node 4] ⚠️ Réécriture %s essai %d/2 JSON invalide : %v", topic.ID, rTry+1, uErr)
						continue
					}
					if shouldAcceptRewrite(draft, fixed, agencyReason, lenReason, jargonReason) {
						draft = fixed
						rewritten = true
						log.Printf("[Node 4] ✅ Réécriture %s retenue via %s (clé #%d · %d car., agence=%q, jargon=%q).", topic.ID, fixSlot.Model, fixSlot.Key.Index, len([]rune(strings.TrimSpace(draft.Body))), violatesAgencyVoice(draft.Body), violatesJournalese(draft.Body))
						break
					}
					log.Printf("[Node 4] ⚠️ Réécriture %s essai %d/2 écartée (%d car. -> %d car.).", topic.ID, rTry+1, len([]rune(strings.TrimSpace(draft.Body))), len([]rune(strings.TrimSpace(fixed.Body))))
				}
				if !rewritten {
					log.Printf("[Node 4] ⚠️ Réécriture %s non retenue après rotation.", topic.ID)
				}
			}
			if strings.TrimSpace(draft.AngleEditorial) != "" {
				log.Printf("[Node 4] 💡 Angle %s (%d car.) : %s", topic.ID, len([]rune(strings.TrimSpace(draft.Body))), truncateRunes(strings.TrimSpace(draft.AngleEditorial), 200))
			}

			// Hygiène déterministe légère uniquement (pas de boucle de réécriture par un modèle plus faible).
			draft.Headline = stripTrailingSelonOutlet(sanitizeAITics(draft.Headline))
			draft.Body = normalizeDraftLayout(taxonomy, ensureFormatPrefix(taxonomy, geo, sanitizeAITics(draft.Body)))
			if strings.TrimSpace(draft.Headline) == "" || strings.TrimSpace(draft.Body) == "" {
				log.Printf("[Node 4] ❌ Brouillon vide (headline ou body manquant) pour %s.", topic.ID)
				return
			}

			// Sélection intelligente d'une vraie image (ou clip .mp4 du Radar @AlertesInfos/@ImpactMediaFR,
			// jamais @xnaowb) via 1 seul appel Flash Lite.
			articleURL := ""
			if len(raw.Articles) > 0 {
				articleURL = strings.TrimSpace(raw.Articles[0].URL)
			}
			var radarMediaURLs []string
			var visualPositives []string
			if mediaItems, mErr := client.ListPersonaMemory(30); mErr == nil {
				sigText := strings.ToLower(draft.Headline + " " + raw.ClusterTitle)
				for _, pm := range mediaItems {
					// Apprentissage visuel : derniers visuels validés sur Discord.
					if pm.Source == "discord_bot" && pm.Kind == "positive" && len(visualPositives) < 3 {
						visualPositives = append(visualPositives, truncateRunes(pm.Content, 160))
						continue
					}
					auth := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(pm.Author), "@"))
					// Exclut explicitement xnaowb pour les médias/illustrations.
					if auth != "alertesinfos" && auth != "impactmediafr" && auth != "impact" {
						continue
					}
					if strings.TrimSpace(pm.MediaURLs) == "" || pm.MediaURLs == "[]" {
						continue
					}
					if TokenSimilarity(sigText, strings.ToLower(pm.Content)) < 0.35 {
						continue
					}
					var urls []string
					if json.Unmarshal([]byte(pm.MediaURLs), &urls) == nil {
						radarMediaURLs = append(radarMediaURLs, urls...)
					}
				}
			}
			var visualNegatives []string
			for _, ec := range corrections {
				if strings.Contains(strings.ToLower(ec.Reason), "image") && len(visualNegatives) < 3 {
					visualNegatives = append(visualNegatives, truncateRunes(ec.BeforeHeadline+" : "+ec.Reason, 160))
				}
			}
			visualMemoryBlock := ""
			if len(visualPositives) > 0 || len(visualNegatives) > 0 {
				var vb strings.Builder
				vb.WriteString("Retours récents de la rédaction sur les visuels :")
				for _, p := range visualPositives {
					vb.WriteString("\n- Validé : " + p)
				}
				for _, n := range visualNegatives {
					vb.WriteString("\n- Rejeté : " + n)
				}
				visualMemoryBlock = vb.String()
			}
			var selectedImageURL string
			var imageCandidates []string
			bankItems, _ := client.SearchMediaBank(draft.Headline+" "+raw.ClusterTitle, 3)
			selCtx, selCancel := context.WithTimeout(context.Background(), 75*time.Second)
			if sel := SelectBestMedia(selCtx, keyPool, draft.Headline, draft.Body, draft.ImageSearchQueries, articleURL, radarMediaURLs, bankItems, recentImageURLs, visualMemoryBlock, resolver); sel != nil {
				selectedImageURL = sel.URL
				imageCandidates = sel.Candidates
				if selectedImageURL != "" {
					log.Printf("[Node 4] 🖼️ Visuel choisi pour %s (%d candidate(s)) : %s", topic.ID, len(imageCandidates), selectedImageURL)
				}
			}
			selCancel()

			// Le brouillon final porte tout le schéma (headline/body + visuel + candidates + review + demande vidéo).
			reviewReason := strings.TrimSpace(draft.ReviewReason)
			// Filet de sécurité final : ne jamais auto-publier un brouillon qui garde une tournure d'agence
			// ou explose largement le budget de longueur après réécriture.
			stillAgency := violatesAgencyVoice(draft.Body)
			bodyRunes := len([]rune(strings.TrimSpace(draft.Body)))
			hardTooLong := (strings.EqualFold(taxonomy, "FLASH") && bodyRunes > 700) || (strings.EqualFold(taxonomy, "ALERTE") && bodyRunes > 1050)
			if stillAgency != "" || hardTooLong {
				draft.NeedsHumanReview = true
				guardMsg := "Garde-fou auto : tournure d'agence ou longueur excessive persistante après réécriture — validation humaine requise."
				if stillAgency != "" && hardTooLong {
					guardMsg = fmt.Sprintf("Garde-fou auto : %s + trop long (%d car.) après réécriture.", stillAgency, bodyRunes)
				} else if stillAgency != "" {
					guardMsg = fmt.Sprintf("Garde-fou auto : %s après réécriture.", stillAgency)
				} else {
					guardMsg = fmt.Sprintf("Garde-fou auto : %s trop long (%d car.) après réécriture.", taxonomy, bodyRunes)
				}
				if reviewReason != "" {
					reviewReason += "\n" + guardMsg
				} else {
					reviewReason = guardMsg
				}
				log.Printf("[Node 4] 🛡️ %s dirigé vers REVIEW (#desk-contexte) : %s", topic.ID, guardMsg)
			}
			needsVideo := draft.NeedsVideoFromDesk && !isVideoMediaURL(selectedImageURL)
			needsReview := raw.RequireReview || draft.NeedsHumanReview || needsVideo
			if needsVideo {
				vr := strings.TrimSpace(draft.VideoRequest)
				if vr == "" {
					vr = "Tu as une vidéo de terrain pour illustrer ce post ?"
				}
				videoNote := "🎬 " + vr + " (Réponds ici avec la vidéo ou un lien X, ou clique sur « Pas de vidéo (photo) ».)"
				if reviewReason != "" {
					reviewReason += "\n" + videoNote
				} else {
					reviewReason = videoNote
				}
			}
			if needsReview && reviewReason == "" && raw.RequireReview {
				reviewReason = "Lien transmis via #desk-contexte : validation humaine avant publication."
			}
			finalDraft, _ := json.Marshal(map[string]any{
				"taxonomie": draft.Taxonomie, "geo": draft.Geo,
				"headline": draft.Headline, "body": draft.Body,
				"tags":                  draft.Tags,
				"image_search_queries":  draft.ImageSearchQueries,
				"image_url":             selectedImageURL,
				"image_candidates":      imageCandidates,
				"needs_human_review":    needsReview,
				"review_reason":         reviewReason,
				"needs_video_from_desk": needsVideo,
				"metadata":              draft.Metadata,
			})
			tagsJSON, _ := json.Marshal(draft.Tags)
			if len(tagsJSON) == 0 {
				tagsJSON = []byte("[]")
			}
			imageKeyword := selectedImageURL
			if imageKeyword == "" {
				imageKeyword = draft.ImageKeyword
			}
			if imageKeyword == "" && len(draft.ImageSearchQueries) > 0 {
				imageKeyword = draft.ImageSearchQueries[0]
			}
			if imageKeyword == "" {
				imageKeyword = topic.ImageURL
			}
			if imageKeyword == "" {
				imageKeyword = "investigation"
			}

			targetStatus := "DRAFTED" // rédigé + validé — le média le prend en charge ensuite
			if needsReview {
				targetStatus = "REVIEW" // garde-fou : jamais auto-publié tant que la rédaction n'a pas cliqué
			}
			if err := client.UpdateSignal(topic.ID, map[string]any{
				"status":      targetStatus,
				"final_draft": string(finalDraft),
				"tags":        string(tagsJSON),
				"image_url":   imageKeyword,
			}); err != nil {
				log.Printf("[Node 4] ❌ Update %s: %v", topic.ID, err)
				return
			}
			if needsReview {
				if botTok, deskID := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN")), strings.TrimSpace(os.Getenv("DISCORD_DESK_CHANNEL_ID")); botTok != "" && deskID != "" {
					if rErr := publish.SendDiscordDeskReview(botTok, deskID, string(topic.ID), draft.Headline, draft.Body, selectedImageURL, reviewReason, needsVideo); rErr != nil {
						log.Printf("[Node 4] ⚠️ Envoi review #desk-contexte %s : %v", topic.ID, rErr)
					}
				}
				log.Printf("[Node 4] 🧐 Article #%s envoyé en REVIEW dans #desk-contexte : %s", topic.ID, draft.Headline)
				return
			}
			// Cooldown 2h à la création du brouillon + mise à jour exacte de post_count et du méga-événement.
			if topic.ThreadID != nil && *topic.ThreadID > 0 {
				if err := client.MarkThreadPublished(*topic.ThreadID, time.Now().Add(draftCooldownDuration)); err != nil {
					log.Printf("[Node 4] ⚠️ Cooldown dossier #%d : %v", *topic.ThreadID, err)
				}
				if th, tErr := client.GetStoryThread(*topic.ThreadID); tErr == nil && th != nil && th.EventClusterID != nil && *th.EventClusterID > 0 {
					_ = client.MarkEventClusterDrafted(*th.EventClusterID)
				}
			}
			log.Printf("[Node 4] ✅ Article rédigé : %s", draft.Headline)
		}(topic)
	}
	wg.Wait()

	log.Printf("[Node 4: Editorialist] Rédaction terminée.")
	return nil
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
			// Les puces de l'outil sont indentées ; une ligne non indentée relance.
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
	sb.WriteString("\nVoix de L'Assez : sèche, consternée et incisive envers la Macronie, les politiques libérales, Big Pharma, les milliardaires et l'extrême droite (dont David Lisnard). Compréhensible en 2 secondes par un lycéen, rôle/camp avant le nom pour toute personne peu connue. Jamais de ton AFP, jamais de jargon TV ou juridique (« coup de semonce », « mégote », « bouclier », « non-lieu »), jamais de « Selon X / D'après X / De son côté / relayé par X ». Ton populiste intelligent, moderne et sobre (zéro cliché tonton/Facebook). Si le sujet est tiède, peu pertinent ou risque d'être mal interprété contre la gauche, mets needs_human_review=true avec une review_reason claire en 1 phrase.")
	return sb.String()
}

// buildFormatEnforcementHint donne un repère court (1 ligne) sur le marqueur et le rythme.
func buildFormatEnforcementHint(taxonomy string, template *store.TaxonomyTemplate) string {
	tax := strings.ToUpper(strings.TrimSpace(taxonomy))
	switch tax {
	case "FLASH":
		return "FORMAT FLASH : 250 à 520 caractères commençant par « 🚨 [émojis] FLASH | ». Français parlé simple (compris en 2s), rôle avant nom si peu connu, attaque sèche sur le responsable + contexte concret, zéro jargon, zéro cliché tonton."
	case "ALERTE":
		return "FORMAT ALERTE : 480 à 820 caractères (« 🔴 ALERTE INFO !\\n\\n[ÉMOJI] SUJET : TITRE EN MAJUSCULES\\n\\n[1 à 2 paragraphes courts] »). Attaque directement par le fait ou le chiffre choc avec un ton sec et consterné."
	default:
		if template != nil && strings.TrimSpace(template.DisplayName) != "" {
			return fmt.Sprintf("FORMAT %s : suis le style défini pour cette catégorie.", template.DisplayName)
		}
		return "FORMAT : post court, direct et assumé au style L'Assez."
	}
}

var (
	alerteBannerInlineRe = regexp.MustCompile(`^((?:🔴\s*ALERTE INFO\s*!|🚨\s*ALERTE GÉNÉRALE\s*!))[ \t]+(\S)`)
	alerteInlineBreakRe  = regexp.MustCompile(`^([^\n]{12,180}[.!?])[ \t]+([A-ZÀ-ÖØ-Ý«])`)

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
		// Si la première phrase après la bannière est un titre en majuscules collé au corps,
		// on insère un double saut de ligne juste après la ponctuation de fin du titre.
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
