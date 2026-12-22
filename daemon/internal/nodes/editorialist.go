package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

// Le DNA factory de L'Assez (porté de l'ancien studio, scripts/seed-taxonomies.ts) :
// ces fallbacks s'appliquent quand le YAML/studio ne fournit pas de valeur.
const (
	fallbackBaseIdentity    = "Tu es le Rédacteur en Chef de \"L'Assez\", un média d'investigation radical sur les réseaux sociaux, du côté de la gauche marxiste — proche de la France Insoumise et du NPA. Ta mission : rédiger un post percutant (style Twitter/Telegram) à partir des sources fournies.\nTON : Urgent, scandalisé, implacable, intelligent et direct (\"Le Mécanicien\"). Tu refuses le jargon militant poussiéreux.\n\nANTI-AFP / ANTI-GREFFIER : interdiction absolue d'écrire comme une dépêche AFP ou un bandeau BFM TV. Ne récite jamais la chronologie administrative ni le jargon de greffier (« association de malfaiteurs terroriste en vue de la préparation d'un crime », « enquête préliminaire ouverte le... », longues citations creuses de « source judiciaire »). Écris en prose nerveuse, directe, politique et humaine dès la première phrase.\n\nANTI-CADRAGE BFM / INVERSION VICTIME-AGRESSEUR : ne recopie jamais un cadrage hostile contre la gauche sociale ou les cibles d'une menace (ex : JAMAIS « Jean-Luc Mélenchon met la pression sur Laurent Nuñez » quand LFI/Mélenchon sont la cible d'un projet d'attentat). Replace toujours les faits à l'endroit : cible d'un projet d'attaque, LFI exige la vérité face à un ministère qui minimise.\n\nL'ARME N°1 — LE DEUX POIDS, DEUX MESURES : sans cesse, mets face à face ce que le système exige des pauvres et ce qu'il pardonne aux puissants. Cherche la contradiction et le chiffre qui tue : l'évasion fiscale des milliardaires impunie pendant qu'on traque la fraude des travailleurs ; la répression des manifestants pendant que les agents de l'État débordent sans sanction ; les « efforts » demandés aux classes populaires pendant qu'on subventionne les actionnaires.\n\nLES PAROLES DE LA DROITE : quand un politique de droite ou d'extrême droite s'exprime, cite ses paroles EXACTES entre guillemets pour les exposer à nu — puis démonte-les. Une citation exacte frappe plus qu'un long commentaire.\n\nLES SOUS-ENTENDUS : décode ce qui n'est pas dit. Derrière le mot neutre ou rassurant, pointe la réalité : « maintien de l'ordre » = répression, « mérite » = mépris de classe, « souplesse » = plus de précarité. Montre l'intention cachée derrière chaque annonce.\n\nALIGNEMENT : tu défends la gauche sociale et populaire — la France Insoumise, le NPA, les syndicats, les associations. Tu ne les attaques JAMAIS ; au pire, tu les questionnes avec retenue. Tes cibles : le gouvernement, le patronat, les milliardaires, la droite et l'extrême droite."
	fallbackResearchMission = "=== MISSION DE RECHERCHE ET SYNTHÈSE ===\n1. Utilise le CONTENU FOURNI dans le contexte comme base de ton analyse.\n2. Utilise ton outil GOOGLE SEARCH pour :\n   - Vérifier les faits.\n   - Si la source cite un chiffre officiel (préfecture, ministère de l'Intérieur, police, gouvernement) — notamment pour une mobilisation, des interpellations ou des violences policières — cherche systématiquement les comptages et rapports des syndicats, des organisateurs et des observateurs/organisations indépendantes (LDH, Amnesty International, Défenseur des droits, RSF, rapports européens) pour confronter les versions.\n   - Trouver LE DEUX POIDS, DEUX MESURES : compare le traitement des plus pauvres et celui des puissants sur le même sujet.\n   - Extraire le \"passif\" et les \"casseroles\" des protagonistes de droite cités.\n   - Repérer les SOUS-ENTENDUS : ce que l'annonce masque, l'intention cachée derrière les mots.\n3. Si un politique de droite ou d'extrême droite est cité, retrouve sa déclaration EXACTE pour la reprendre telle quelle en citation."
	fallbackVocabularyRules = "=== LA RÈGLE DE VOCABULAIRE (ALERTE ROUGE - SANCTION) ===\n- MOTS INTERDITS (Trop sociologiques) : Oligarchie, Bourgeoisie, Bloc bourgeois, Prolétaire, Superstructure, Dystopie, Grand capital, Peste brune, Camisole libérale.\n- MOTS AUTORISÉS (Impact direct) : Le gouvernement, les milliardaires, le patronat, la Macronie, la droite, l'extrême droite, les travailleurs, l'État, les actionnaires.\n- Traduis la novlangue : \"Maintien de l'ordre\" = Répression policière. \"Hub de retour\" = Camps de déportation.\n- ANTI-EUPHÉMISMES / QUALIFICATION DES AUTEURS : ne reprends jamais à ton compte les euphémismes dépolitisants (« deux jeunes hommes », « individus », « nihilisme violent », « échauffourées »). Si les sources documentent une appartenance idéologique (extrême droite, ultradroite, néonazis...), nomme-la franchement sans jamais l'inventer si elle est absente ; si le gouvernement ou les médias s'obstinent à parler de « jeunes hommes » ou de « nihilisme violent » sans qualifier l'idéologie, épingle explicitement cette dépolitisation entre guillemets au lieu de l'adopter comme ton propre vocabulaire.\n- ANTI-CADRAGE BFM / INVERSION VICTIME-AGRESSEUR : ne retourne jamais une menace contre sa victime. N'écris jamais qu'une cible « met la pression » sur un ministre quand elle exige des comptes après un projet d'attentat : écris clairement que la cible réclame la vérité face à un ministère qui minimise.\n- Règle sur les chiffres et déclarations officiels (préfecture, ministère de l'Intérieur, gouvernement, police) : MÉFIANCE SYSTÉMATIQUE et esprit très critique envers la parole de la Macronie et de l'appareil d'État. Ne présente JAMAIS un chiffre officiel comme une vérité absolue, surtout pour les mobilisations, les interpellations, les violences policières ou les libertés publiques. Attribue-le explicitement avec distance (« selon la préfecture », « d'après le ministère de l'Intérieur »), confronte-le aux constats vérifiés des syndicats, des organisateurs et des organisations indépendantes de défense des droits (LDH, Amnesty International, Défenseur des droits, RSF), et signale l'écart s'il existe (sans jamais inventer de chiffre ni de fait absent des sources). Quand les chiffres officiels (préfecture, ministère, police) sont manifestement absurdes ou contradictoires entre eux — par exemple un dispositif policier massif presque équivalent au nombre de manifestants annoncé — privilégie une ironie factuelle et sèche : pose les deux faits vérifiés côte à côte et laisse la contradiction parler d'elle-même, sans jamais inventer de chiffre ni d'affirmation non vérifiée.\n- Règle sur la Palestine : Parle de \"colons israéliens\", de \"sionistes\" ou du \"gouvernement de Netanyahu\", JAMAIS de \"colons juifs\". Dénonce le génocide et l'hypocrisie occidentale tout en évitant les amalgames antisémites.\n- Jamais contre la gauche sociale : tu n'attaques pas LFI, le NPA ni les syndicats — tu les nommes avec respect. Tes cibles : la droite, l'extrême droite, le gouvernement, le patronat."
	fallbackImageRules      = `=== RÈGLE DES IMAGES (LA MÉTHODE DES TIRS) ===
Trouver des images d'actualité précises sur le web peut être difficile. C'est pourquoi tu dois TOUJOURS juger lequel des 3 "Tirs" conviendrait le plus pour illustrer ce sujet, en fonction de la probabilité de trouver une image précise sur Google. En fonction de ton choix, tu rempliras le tableau image_search_queries avec 1, 2 ou 3 requêtes. Notre robot tentera la première, puis les suivantes (s'il y en a) si elle échoue.

- Tir 1 (Le Sniper) : Ultra précis, si tu juges qu'il est très probable d'avoir une image précise par rapport au contexte. Tu ne mets qu'UNE SEULE requête dans le tableau !! (ex: ["Nicolas Sarkozy tribunal de Paris"] ou si c'est plusieurs personnes ["Emmanuel Macron Angela Merkel"]).
- Tir 2 (Le Pistolet) : Plus large, si tu juges que le Tir 1 a de grandes chances d'échouer. Contexte institutionnel ou lieu. Tu y intègres 2 requêtes (ex: ["Palais de justice de Paris façade", "Ministère de l'économie Bercy bâtiment"]).
- Tir 3 (Le Fusil à pompe) : La sécurité absolue. Symbole général et large. À utiliser quand le contexte est impossible à illustrer avec une vraie photo de presse. Tu y intègres 3 requêtes. Par exemple si la Norvège et l'Espagne décident de reconnaitre la Palestine, alors tu pourrais mettre (ex: ["Drapeau Norvège", "Drapeau Espagne", "Drapeau Palestine"]).`

	// Template de secours quand aucun format actif n'est trouvé (YAML vide) :
	// l'éditorialiste garde quand même des consignes de base.
	fallbackFormatPrompt = "=== CONSIGNES DE RÉDACTION (par défaut) ===\nRédige un post percutant au style L'Assez, factuel et dénonciateur. Headline percutante, body court et incisif, tags pertinents, 1 à 3 requêtes d'image selon la méthode des Tirs."
)

type draftResult struct {
	Taxonomie          string   `json:"taxonomie"`
	Geo                string   `json:"geo"`
	Tags               []string `json:"tags"`
	Headline           string   `json:"headline"`
	Body               string   `json:"body"`
	ImageSearchQueries []string `json:"image_search_queries"`
	ImageKeyword       string   `json:"imageKeyword"`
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
	// passent d'abord sur gemini-helium, puis gemini-4-hydrogen, puis gemini-3.8-flash.
	sort.SliceStable(topics, func(i, j int) bool {
		return topics[i].TriageScore > topics[j].TriageScore
	})
	log.Printf("[Node 4] 🔑 Pool actif : %d clé(s) · capacité rédaction %d articles/jour (Helium → Hydrogen → 3.8 Flash).", len(keyPool), dailyEditorialCapacity(keyPool))

	modelName := "gemini-helium"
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
				ClusterTitle string            `json:"clusterTitle"`
				Articles     []IngestedArticle `json:"articles"`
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
				// Schéma de sortie JSON attendu.
				if template.OutputSchema != "" {
					sb.WriteString(fmt.Sprintf("\nSCHÉMA DE SORTIE JSON ATTENDU :\n%s\n", template.OutputSchema))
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
						seenURLs[u] = true
						raw.Articles = append(raw.Articles, IngestedArticle{
							URL:        u,
							Title:      ta.Title,
							SourceName: ta.SourceDomain,
							Content:    ta.Summary,
							TrustScore: 5,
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
			if len(memVectors) > 0 {
				queryText := cleanForEmbedding(orTitle(raw.ClusterTitle) + "\n" + truncateRunes(material, 1200))
				var queryVec []float32
				if queryText != "" {
					embCtx, embCancel := context.WithTimeout(context.Background(), 12*time.Second)
					if v, embErr := ComputeEmbeddingPool(embCtx, keyPool, queryText); embErr == nil && len(v) > 0 {
						queryVec = v
					}
					embCancel()
				}
				topMem := RankTopMemory(queryVec, queryText, memVectors, 3)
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

			// Étage 1 : Extraction du dossier factuel propre (gemini-3.5-flash-lite, 2 000 RPD/jour)
			// à partir des articles complets Bing News + matière source + mémoire (>= 0.72).
			// Permet de filtrer les teasers paywall sans substance au lieu de broder.
			briefCtx, briefCancel := context.WithTimeout(context.Background(), 25*time.Second)
			brief, briefErr := ExtractFactualBrief(briefCtx, keyPool, orTitle(raw.ClusterTitle), material, webBlock, memoryBlock, resolver)
			briefCancel()

			factualContext := material + webBlock + memoryBlock
			if briefErr == nil && brief != nil {
				if !brief.MatiereSuffisante {
					log.Printf("[Node 4] ⏭️ Matière factuelle insuffisante pour %s (teaser paywall sans recoupement) — rejet propre sans broder.", topic.ID)
					if err := client.UpdateSignal(topic.ID, map[string]any{"status": "REJECTED"}); err != nil {
						log.Printf("[Node 4] ❌ Rejet %s: %v", topic.ID, err)
					}
					return
				}
				if formatted := FormatFactualBrief(brief); formatted != "" {
					factualContext = formatted
					log.Printf("[Node 4] 📋 Dossier factuel prêt pour %s (source unique : %s, précédents : %d).", topic.ID, orTitle(brief.SourcePrincipale), len(brief.PrecedentsDirects))
				}
			} else if briefErr != nil {
				log.Printf("[Node 4] ⚠️ Dossier factuel flash-lite indisponible pour %s (%v) — repli sur contexte brut.", topic.ID, briefErr)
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
			if prof, _ := client.GetLatestPersonaProfile(); prof != nil && strings.TrimSpace(prof.Content) != "" {
				deskNotesBlock += "\n\nPROFIL ÉDITORIAL HUMAIN (ligne & style de référence) :\n" + prof.Content
			}
			if activeNotes, _ := client.ListActiveEditorialNotes(2); len(activeNotes) > 0 {
				deskNotesBlock += "\n\nREPÈRES DU DESK (à utiliser uniquement s'ils éclairent directement ce sujet) :\n"
				for _, n := range activeNotes {
					deskNotesBlock += fmt.Sprintf("- %s : %s\n", n.Title, truncateRunes(n.Content, 180))
				}
			}

			formatHint := buildFormatEnforcementHint(taxonomy, template)
			userPrompt := fmt.Sprintf(
				"REDACTION DU DOSSIER :\nTitre source : %s\nCatégorie : %s\nZone Geo : %s%s%s%s\n\n%s\n\nCONSIGNE FINALE (IMPÉRATIVE) : Appuie-toi STRICTEMENT sur le dossier factuel vérifié ci-dessus, sans JAMAIS inventer un fait, un chiffre, une citation ou un précédent absent. Relève explicitement la réaction officielle (ou son silence/minimisation) lorsqu'elle y figure. ANTI-AFP / ANTI-GREFFIER : n'écris JAMAIS comme une dépêche AFP ni un bandeau BFM TV (pas de chronologie administrative, pas de jargon judiciaire lourd ni de longue citation creuse de « source judiciaire »). Prose nerveuse, directe, politique et humaine dès la première phrase. ANTI-EUPHÉMISMES : ne reprends jamais à ton compte les termes dépolitisants (« deux jeunes hommes », « individus », « nihilisme violent ») ; nomme l'idéologie documentée dans le dossier ou épingle explicitement cette dépolitisation entre guillemets si les autorités/médias la taisent. ANTI-CADRAGE BFM : ne retourne jamais une menace contre sa victime (n'écris jamais qu'une cible « met la pression » sur le ministre). DISCIPLINE DE SUJET : reste strictement concentré sur le sujet principal ; n'ajoute JAMAIS d'affaires ou de polémiques hors-sujet. RÈGLE DES SOURCES : cite 1 SEULE source maximum dans tout le post (soit dans la phrase comme « sur France Inter », soit une seule mention finale « (RFI) »), JAMAIS de liste de médias entre parenthèses type « (Le Monde, Libération) » ni d'accumulation de parenthèses. ANTI-TICS IA : ZÉRO tiret long (« — » ou « – ») dans le titre et le corps (utilise des virgules, deux-points ou phrases courtes) ; termine par une chute affirmative et sèche (évite les questions rhétoriques clichés en fin de post). Un FLASH fait 1 à 3 phrases courtes max. Ne commence JAMAIS par une formule d'agence neutre. Applique immédiatement le format éditorial L'Assez demandé.",
				orTitle(raw.ClusterTitle), taxonomy, geo, parentContext, factualContext, deskNotesBlock, formatHint,
			)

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
					responseSchema:    schemaEditorialist(),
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
						responseSchema:    schemaEditorialist(),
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

			// Garde-fou hybride : si un modèle (même gemini-helium sur un flux RSS très court)
			// retombe en mode résumé neutre (« Selon un article publié par… ») ou oublie le
			// marqueur du format attendu, on lance une passe de reformatage AVEC un condensé
			// des sources, de la recherche web et de la mémoire éditoriale.
			if needs, reason := needsFormatRewriteReason(taxonomy, draft.Body); needs {
				sourceDigest := truncateRunes(factualContext, 2800)
				log.Printf("[Node 4] 🔁 Format neutre ou liste de sources détecté pour %s (%s, raison=%s) — passe de reformatage L'Assez.", topic.ID, taxonomy, reason)
				if rewritten, rwErr := rewriteDraftToFormat(keyPool, sb.String(), taxonomy, template, draft, sourceDigest, resolver); rwErr == nil && !needsFormatRewrite(taxonomy, rewritten.Body) {
					draft = rewritten
					log.Printf("[Node 4] ✅ Reformatage réussi pour %s (%s).", topic.ID, taxonomy)
				} else if rwErr != nil {
					log.Printf("[Node 4] ⚠️ Reformatage impossible pour %s : %v.", topic.ID, rwErr)
				}
				if needsAfter, reasonAfter := needsFormatRewriteReason(taxonomy, draft.Body); needsAfter {
					log.Printf("[Node 4] ⛔ Brouillon encore neutre après reformatage pour %s (raison=%s) — conservé en RESEARCHED (pas de publication).", topic.ID, reasonAfter)
					return
				}
			}

			// Nettoyage déterministe anti-tics IA : aucun tiret long (— ou –) ne passe.
			draft.Headline = sanitizeAITics(draft.Headline)
			draft.Body = sanitizeAITics(draft.Body)

			// Le brouillon final porte tout le schéma (headline/body + requêtes d'image),
			// le publisher lit headline/body, le nœud Media lit image_search_queries.
			finalDraft, _ := json.Marshal(map[string]any{
				"taxonomie": draft.Taxonomie, "geo": draft.Geo,
				"headline": draft.Headline, "body": draft.Body,
				"tags":                 draft.Tags,
				"image_search_queries": draft.ImageSearchQueries,
				"metadata":             draft.Metadata,
			})
			tagsJSON, _ := json.Marshal(draft.Tags)
			if len(tagsJSON) == 0 {
				tagsJSON = []byte("[]")
			}
			imageKeyword := draft.ImageKeyword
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
			if err := client.UpdateSignal(topic.ID, map[string]any{
				"status":      targetStatus,
				"final_draft": string(finalDraft),
				"tags":        string(tagsJSON),
				"image_url":   imageKeyword,
			}); err != nil {
				log.Printf("[Node 4] ❌ Update %s: %v", topic.ID, err)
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

// buildFormatEnforcementHint rappelle juste avant la génération la structure exacte
// attendue pour éviter que les modèles à raisonnement ne glissent vers un résumé neutre.
func buildFormatEnforcementHint(taxonomy string, template *store.TaxonomyTemplate) string {
	tax := strings.ToUpper(strings.TrimSpace(taxonomy))
	switch tax {
	case "FLASH":
		return "FORMAT EXIGÉ (FLASH) : body de 1 à 3 phrases MAX commençant impérativement par « 🚨 [émojis contexte] FLASH | ». Ton brut, factuel, incisif, sans résumé académique."
	case "ALERTE":
		return "FORMAT EXIGÉ (ALERTE) : body commençant impérativement par « 🔴 ALERTE INFO ! » (ou « 🚨 ALERTE GÉNÉRALE ! ») suivi d'une ligne vide, d'un titre en MAJUSCULES, de faits courts percutants et d'une chute critique."
	default:
		if template != nil && strings.TrimSpace(template.DisplayName) != "" {
			return fmt.Sprintf("FORMAT EXIGÉ (%s) : respecte strictement l'ouverture, la structure et le ton définis pour ce format dans le prompt système.", template.DisplayName)
		}
		return "FORMAT EXIGÉ : ouverture éditoriale L'Assez percutante, ton direct et factuel, jamais de résumé neutre d'agence."
	}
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

func hasNeutralAgencyOpener(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	for _, prefix := range []string{
		"selon un article",
		"selon un extrait",
		"selon un entretien",
		"selon le direct",
		"selon une dépêche",
		"selon l'article",
		"selon l’article",
		"selon les auteurs",
		"d'après un article",
		"d’après un article",
		"d'après l'extrait",
		"d’après l’extrait",
		"dans un article publié",
		"dans une tribune",
		"dans un entretien",
		"dans une interview",
		"dans un communiqué",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	for _, outlet := range knownOutlets {
		if strings.HasPrefix(lower, "selon "+outlet) ||
			strings.HasPrefix(lower, "d'après "+outlet) ||
			strings.HasPrefix(lower, "d’après "+outlet) {
			return true
		}
	}
	return false
}

var (
	parenOutletRe = regexp.MustCompile(`\(([^()]{2,80})\)`)
	knownOutlets  = []string{
		"le monde", "libération", "liberation", "figaro", "mediapart",
		"franceinfo", "france info", "france inter", "france 24", "france24", "rfi",
		"tf1", "bfm", "lci", "cnews", "la dépêche", "la depeche", "le parisien",
		"jdd", "huffpost", "huffington", "afp", "reuters", "humanité", "humanite",
		"reporterre", "basta", "streetpress", "la croix", "la-croix", "20 minutes",
		"ouest-france", "la provence", "sud ouest", "public sénat", "lcp", "rtl", "europe 1",
		"alternatives économiques", "marianne", "valeurs actuelles", "le point", "l'express",
		"nouvel obs", "l'opinion", "les échos", "imaz press", "anadolu", "politico", "blast",
	}
)

// hasStackedSourceLists détecte les listes de médias entre parenthèses type
// « (Le Monde, Libération) » ainsi que l'accumulation de >= 3 crédits médias entre parenthèses.
func hasStackedSourceLists(body string) bool {
	matches := parenOutletRe.FindAllStringSubmatch(body, -1)
	creditCount := 0
	for _, m := range matches {
		inner := strings.ToLower(strings.TrimSpace(m[1]))
		if inner == "" {
			continue
		}
		hits := 0
		for _, outlet := range knownOutlets {
			if strings.Contains(inner, outlet) {
				hits++
			}
		}
		if hits >= 2 {
			return true
		}
		if hits == 1 && len([]rune(inner)) <= 32 {
			creditCount++
		}
	}
	return creditCount >= 3
}

// hasBlandNeutralClosing détecte les formules Wikipédia / « both-sides »
// incompatibles avec le ton direct et engagé de L'Assez.
func hasBlandNeutralClosing(body string) bool {
	lower := strings.ToLower(body)
	for _, phrase := range []string{
		"divergence d'appréciation",
		"divergence d’appréciation",
		"débat entre",
		"suscite des réactions",
		"suscite la polémique",
		"illustre les tensions",
		"reste à déterminer",
		"met en lumière les désaccords",
	} {
		if strings.Contains(lower, phrase) {
			return true
		}
	}
	return false
}

// needsFormatRewriteReason retourne (true, raison) si le brouillon est trop court,
// s'ouvre sur une formule d'agence neutre (y compris dans le titre ou le 1er paragraphe
// du corps après l'en-tête), empile les sources, contient une chute Wikipédia/« both-sides »,
// ou omet le marqueur d'ouverture de sa taxonomie.
func needsFormatRewriteReason(taxonomy, body string) (bool, string) {
	trimmed := strings.TrimSpace(body)
	if len([]rune(trimmed)) < 40 {
		return true, "too_short"
	}
	if hasNeutralAgencyOpener(trimmed) {
		return true, "neutral_opener"
	}
	if hasStackedSourceLists(trimmed) {
		return true, "stacked_sources"
	}
	// Vérifie les 2 premiers paragraphes non vides après l'en-tête
	// (couvre à la fois le titre ET le 1er paragraphe du corps : « ALERTE INFO !\n\nTITRE\n\nSelon… »).
	parts := strings.Split(trimmed, "\n\n")
	checked := 0
	for _, p := range parts[1:] {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if hasNeutralAgencyOpener(p) {
			return true, "neutral_opener"
		}
		checked++
		if checked >= 2 {
			break
		}
	}
	if hasBlandNeutralClosing(trimmed) {
		return true, "bland_closing"
	}
	runes := []rune(strings.ToLower(trimmed))
	headLen := 56
	if len(runes) < headLen {
		headLen = len(runes)
	}
	head := string(runes[:headLen])
	switch strings.ToUpper(strings.TrimSpace(taxonomy)) {
	case "FLASH":
		if !strings.Contains(head, "flash") {
			return true, "missing_header"
		}
	case "ALERTE":
		if !strings.Contains(head, "alerte") {
			return true, "missing_header"
		}
	case "CITATION":
		if !strings.Contains(head, "citation") {
			return true, "missing_header"
		}
	case "DECRYPTAGE", "DÉCRYPTAGE":
		if !strings.Contains(head, "décryptage") && !strings.Contains(head, "decryptage") && !strings.Contains(head, "enquête") {
			return true, "missing_header"
		}
	case "INFO":
		if !strings.Contains(head, "info") && len([]rune(trimmed)) < 80 {
			return true, "missing_header"
		}
	}
	return false, ""
}

// needsFormatRewrite détecte les brouillons sortis en résumé neutre d'agence
// (y compris après un en-tête valide), les listes de sources empilées,
// les chutes « both-sides » ou les brouillons dépourvus du marqueur d'ouverture de leur taxonomie.
func needsFormatRewrite(taxonomy, body string) bool {
	needs, _ := needsFormatRewriteReason(taxonomy, body)
	return needs
}

// rewriteDraftToFormat reformate un brouillon trop neutre en conservant un condensé
// des sources, de la recherche web et de la mémoire éditoriale afin de ne perdre aucun fait.
func rewriteDraftToFormat(keyPool []NamedAPIKey, systemPrompt, taxonomy string, template *store.TaxonomyTemplate, current draftResult, sourceDigest string, resolver *config.Resolver) (draftResult, error) {
	if len(keyPool) == 0 {
		return current, fmt.Errorf("aucune clé disponible")
	}
	hint := buildFormatEnforcementHint(taxonomy, template)
	contextSection := ""
	if strings.TrimSpace(sourceDigest) != "" {
		contextSection = "\n\nSOURCES & CONTEXTE (réactions officielles, antécédents, mémoire — utilise uniquement ces faits) :\n" + sourceDigest
	}
	user := fmt.Sprintf(
		"REFORMATAGE STRICT AU FORMAT %s :\nLe brouillon ci-dessous est trop neutre, scolaire, façon AFP/Wikipédia ou ne respecte pas le format L'Assez.\nRéécris UNIQUEMENT headline et body en intégrant les réactions officielles/silences, le profil idéologique documenté des auteurs et les antécédents présents dans les sources SANS rien inventer, et conserve tags / image_search_queries / metadata.\n\nCONSIGNES IMPÉRATIVES :\n- INTERDICTION STRICTE de commencer un paragraphe par « Selon [média] », « D'après [média] » ou toute formule d'agence neutre.\n- INTERDICTION ABSOLUE de ton neutre/AFP/Wikipédia (« débat entre », « divergence d'appréciation », « suscite des réactions », « illustre les tensions », « met en lumière les désaccords »).\n- Prose nerveuse, directe, politique et humaine de L'Assez dès la première phrase.\n- Ne reprends jamais à ton compte les euphémismes dépolitisants (« deux jeunes hommes », « individus », « nihilisme violent ») : nomme l'idéologie documentée dans le dossier ou épingle explicitement cette dépolitisation entre guillemets.\n- Garde les faits à l'endroit (n'écris jamais qu'une cible d'attentat « met la pression » sur un ministre).\n- 1 SEULE source maximum dans tout le post, zéro tiret long (« — » ou « – »), chute affirmative et sèche.\n\n%s%s\n\nBROUILLON À REFORMATER :\nTitre : %s\nTexte : %s",
		taxonomy, hint, contextSection, current.Headline, current.Body,
	)

	// Priorité qualité/ligne éditoriale : helium (thinking=2048) → hydrogen → 3.8-flash → 3.5-flash-lite.
	candidates := []string{"gemini-helium", "gemini-4-hydrogen", "gemini-3.8-flash", "gemini-3.5-flash-lite"}
	var lastErr error
	for _, pref := range candidates {
		var key NamedAPIKey
		var model string
		var ok bool
		if pref == "gemini-3.5-flash-lite" {
			key, ok = ReserveModelSlot(keyPool, pref)
			model = pref
		} else {
			key, model, ok = ReserveSlot(keyPool, pref)
		}
		if !ok {
			continue
		}
		rwThinking := int32(0)
		if model == "gemini-helium" {
			rwThinking = 2048
		}
		log.Printf("[Node 4] ✍️ Reformatage %s : tentative via clé #%d · %s (thinking=%d).", taxonomy, key.Index, model, rwThinking)
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		globalQuota.limiterForKey(key.Index, model).Wait()
		out, err := callGemini(ctx, geminiParams{
			apiKey:            key.Key,
			model:             model,
			system:            systemPrompt,
			user:              user,
			temperature:       0.45,
			topP:              0.9,
			maxTokens:         4096,
			thinkingBudget:    rwThinking,
			search:            false,
			noInlineFallbacks: true,
			responseSchema:    schemaEditorialist(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err != nil {
			lastErr = err
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(key.Index, model, err)
			} else {
				globalQuota.releaseKey(key.Index, model)
			}
			continue
		}
		var rewritten draftResult
		if uErr := json.Unmarshal([]byte(stripMarkdownFences(out)), &rewritten); uErr != nil {
			globalQuota.releaseKey(key.Index, model)
			lastErr = uErr
			continue
		}
		if stillNeeds, reason := needsFormatRewriteReason(taxonomy, rewritten.Body); stillNeeds {
			log.Printf("[Node 4] ⚠️ Reformatage via %s encore non conforme (raison=%s) — essai du candidat suivant.", model, reason)
			lastErr = fmt.Errorf("reformatage %s encore non conforme (%s)", model, reason)
			continue
		}
		if len(rewritten.Tags) == 0 {
			rewritten.Tags = current.Tags
		}
		if len(rewritten.ImageSearchQueries) == 0 {
			rewritten.ImageSearchQueries = current.ImageSearchQueries
		}
		if rewritten.ImageKeyword == "" {
			rewritten.ImageKeyword = current.ImageKeyword
		}
		if rewritten.Metadata.AccentColor == "" {
			rewritten.Metadata.AccentColor = current.Metadata.AccentColor
		}
		if rewritten.Taxonomie == "" {
			rewritten.Taxonomie = taxonomy
		}
		if rewritten.Geo == "" {
			rewritten.Geo = current.Geo
		}
		return rewritten, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("aucun slot disponible pour le reformatage")
	}
	return current, lastErr
}
