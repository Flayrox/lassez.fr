package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
)

const (
	wikiFRAPIBase       = "https://fr.wikipedia.org/w/api.php"
	wikiFRTimeout       = 4 * time.Second
	researchAgentMaxLen = 3400
	researchMaxQueries  = 5
)

// ResearchQuery représente une requête ciblée planifiée par l'agent de recherche web.
type ResearchQuery struct {
	Query string `json:"query"`
	Axis  string `json:"axis"` // "passif" | "precedent" | "chiffres" | "reactions" | "web_culture"
}

// ResearchPlan regroupe les requêtes web multi-axes et les entités Wikipédia FR à vérifier.
type ResearchPlan struct {
	Queries      []ResearchQuery `json:"queries"`
	WikiEntities []string        `json:"wiki_entities"`
}

func schemaResearchPlan() map[string]any {
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"queries": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"query": map[string]any{"type": "STRING"},
						"axis":  map[string]any{"type": "STRING", "enum": []string{"passif", "precedent", "chiffres", "reactions", "web_culture"}},
					},
					"required": []string{"query", "axis"},
				},
			},
			"wiki_entities": map[string]any{
				"type":  "ARRAY",
				"items": map[string]any{"type": "STRING"},
			},
		},
		"required": []string{"queries", "wiki_entities"},
	}
}

func normalizeResearchAxis(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "passif", "precedent", "chiffres", "reactions", "web_culture":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "chiffres"
	}
}

func parseResearchPlanJSON(raw string) (*ResearchPlan, error) {
	var p ResearchPlan
	if err := json.Unmarshal([]byte(stripMarkdownFences(raw)), &p); err != nil {
		return nil, err
	}
	cleanQ := make([]ResearchQuery, 0, len(p.Queries))
	seenQ := map[string]bool{}
	for _, rq := range p.Queries {
		q := cleanSearchQuery(rq.Query)
		if len([]rune(q)) < 4 || seenQ[strings.ToLower(q)] {
			continue
		}
		seenQ[strings.ToLower(q)] = true
		cleanQ = append(cleanQ, ResearchQuery{Query: q, Axis: normalizeResearchAxis(rq.Axis)})
		if len(cleanQ) >= researchMaxQueries {
			break
		}
	}
	cleanW := make([]string, 0, len(p.WikiEntities))
	seenW := map[string]bool{}
	for _, w := range p.WikiEntities {
		e := strings.TrimSpace(w)
		if len([]rune(e)) < 3 || seenW[strings.ToLower(e)] {
			continue
		}
		seenW[strings.ToLower(e)] = true
		cleanW = append(cleanW, e)
		if len(cleanW) >= 2 {
			break
		}
	}
	p.Queries = cleanQ
	p.WikiEntities = cleanW
	return &p, nil
}

// planResearchQueries utilise un gros modèle (Hydrogen -> Helium -> 3.8 Flash)
// uniquement sur les sujets déjà retenus (RESEARCHED) pour planifier une vraie enquête web.
func planResearchQueries(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, material string, resolver *config.Resolver) *ResearchPlan {
	fallback := func() *ResearchPlan {
		qs := fallbackSearchQueries(clusterTitle)
		plan := &ResearchPlan{}
		for i, q := range qs {
			axis := "chiffres"
			if i == 1 {
				axis = "precedent"
			}
			plan.Queries = append(plan.Queries, ResearchQuery{Query: q, Axis: axis})
		}
		if len(qs) > 0 {
			plan.Queries = append(plan.Queries, ResearchQuery{Query: qs[0] + " réactions", Axis: "reactions"})
		}
		return plan
	}
	if len(keyPool) == 0 {
		return fallback()
	}

	sys := "Tu es l'enquêteur web senior de L'Assez (média de gauche sociale et populaire). " +
		"Tu prépares 2 à 4 requêtes de recherche web très précises (Bing/Google News FR) et 0 à 2 entités Wikipédia FR à vérifier AVANT rédaction.\n" +
		"Objectifs selon le dossier :\n" +
		"- passif : condamnations judiciaires, désinformation, affaires des médias ou responsables cités (ex: 'Frontières condamnation racisme Erik Tegnér', 'CNews sanction Arcom').\n" +
		"- precedent : affaires similaires antérieures (ex: 'projet attentat LFI déjà appris presse', 'chiffres manifestants ministère Intérieur').\n" +
		"- chiffres : montants précis, bilans, noms complets des mis en cause absents d'un texte court.\n" +
		"- reactions : qui a réclamé, soutenu ou dénoncé la mesure et les réactions des camps politiques (droite, extrême droite, gauche, syndicats, associations, personnalités) pour confronter les camps (ex: 'réactions droite gauche calendrier présidentielle 2027', 'syndicats réaction réforme retraites').\n" +
		"- web_culture : vérifier si un slogan ou une formule est devenu un mème moqué ou une polémique virale (ex: 'cap clair Glucksmann meme').\n" +
		"Requêtes courtes (4 à 8 mots), factuelles, exploitables telles quelles sur un moteur d'actu."

	user := fmt.Sprintf("SUJET : %s\n\nEXTRAIT :\n%s", strings.TrimSpace(clusterTitle), truncateRunes(strings.TrimSpace(material), 900))
	for _, pref := range editorialPoolOrder {
		k, m, ok := ReserveSlot(keyPool, pref)
		if !ok {
			continue
		}
		cCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		globalQuota.limiterForKey(k.Index, m).Wait()
		out, err := callGemini(cCtx, geminiParams{
			apiKey:            k.Key,
			model:             m,
			system:            sys,
			user:              user,
			temperature:       0.2,
			maxTokens:         512,
			thinkingLevel:     "low",
			thinkingBudget:    512,
			search:            false,
			noInlineFallbacks: true,
			responseSchema:    schemaResearchPlan(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err == nil && strings.TrimSpace(out) != "" {
			if plan, pErr := parseResearchPlanJSON(out); pErr == nil && len(plan.Queries) > 0 {
				log.Printf("[ResearchAgent] 🔎 %d requête(s) + %d Wikipédia (%s)", len(plan.Queries), len(plan.WikiEntities), m)
				return plan
			}
			continue
		}
		if err != nil {
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(k.Index, m, err)
			} else {
				globalQuota.releaseKey(k.Index, m)
			}
		}
	}
	return fallback()
}

type wikiSearchResp struct {
	Query struct {
		Search []struct {
			Title string `json:"title"`
		} `json:"search"`
	} `json:"query"`
}

type wikiExtractResp struct {
	Query struct {
		Pages map[string]struct {
			Title   string `json:"title"`
			Extract string `json:"extract"`
		} `json:"pages"`
	} `json:"query"`
}

func parseWikiTopTitle(raw []byte) string {
	var parsed wikiSearchResp
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Query.Search) == 0 {
		return ""
	}
	return strings.TrimSpace(parsed.Query.Search[0].Title)
}

func parseWikiExtract(raw []byte) (title, extract string) {
	var parsed wikiExtractResp
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", ""
	}
	for _, p := range parsed.Query.Pages {
		if strings.TrimSpace(p.Extract) != "" {
			return strings.TrimSpace(p.Title), truncateRunes(multiSpaceRe.ReplaceAllString(strings.TrimSpace(p.Extract), " "), 420)
		}
	}
	return "", ""
}

func fetchWikipediaFRSummary(ctx context.Context, client *http.Client, entity string) string {
	ent := strings.TrimSpace(entity)
	if ent == "" {
		return ""
	}
	sURL := fmt.Sprintf("%s?action=query&list=search&srlimit=1&format=json&srsearch=%s", wikiFRAPIBase, url.QueryEscape(ent))
	sCtx, cancel := context.WithTimeout(ctx, wikiFRTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(sCtx, http.MethodGet, sURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", "LAssezBot/2.0 (+https://lassez.fr)")
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	sBody, _ := io.ReadAll(io.LimitReader(resp.Body, 128<<10))
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	topTitle := parseWikiTopTitle(sBody)
	if topTitle == "" {
		return ""
	}

	eURL := fmt.Sprintf("%s?action=query&prop=extracts&exintro=1&explaintext=1&redirects=1&format=json&titles=%s", wikiFRAPIBase, url.QueryEscape(topTitle))
	eCtx, eCancel := context.WithTimeout(ctx, wikiFRTimeout)
	defer eCancel()
	req2, err := http.NewRequestWithContext(eCtx, http.MethodGet, eURL, nil)
	if err != nil {
		return ""
	}
	req2.Header.Set("User-Agent", "LAssezBot/2.0 (+https://lassez.fr)")
	resp2, err := client.Do(req2)
	if err != nil {
		return ""
	}
	eBody, _ := io.ReadAll(io.LimitReader(resp2.Body, 256<<10))
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		return ""
	}
	t, ex := parseWikiExtract(eBody)
	if ex == "" {
		return ""
	}
	return fmt.Sprintf("- [Wikipédia] %s : %s", t, ex)
}

func formatResearchAgentBlock(items []webSearchItem, wikiNotes []string) string {
	if len(items) == 0 && len(wikiNotes) == 0 {
		return ""
	}
	byAxis := map[string][]webSearchItem{}
	for _, it := range items {
		ax := normalizeResearchAxis(it.Angle)
		byAxis[ax] = append(byAxis[ax], it)
	}

	var sb strings.Builder
	sb.WriteString("\n\n=== DOSSIER DE RECHERCHE WEB MULTI-AXES ===\n")
	writeSection := func(label, axis string) {
		list := byAxis[axis]
		if len(list) == 0 {
			return
		}
		sb.WriteString("\n" + label + "\n")
		for _, it := range list {
			datePart := it.PubDate
			if datePart == "" {
				datePart = "récent"
			}
			line := fmt.Sprintf("- [%s] %s", datePart, it.Title)
			if strings.TrimSpace(it.FullText) != "" {
				line += " : " + truncateRunes(multiSpaceRe.ReplaceAllString(strings.TrimSpace(it.FullText), " "), 380)
			} else if it.Snippet != "" {
				line += " : " + truncateRunes(it.Snippet, 180)
			}
			sb.WriteString(line + "\n")
		}
	}
	writeSection("FAITS & CHIFFRES :", "chiffres")
	writeSection("RÉACTIONS DES CAMPS :", "reactions")
	writeSection("PASSIF / CONDAMNATIONS :", "passif")
	writeSection("PRÉCÉDENTS & RÉCURRENCES :", "precedent")
	writeSection("CULTURE WEB / MÈMES :", "web_culture")

	if len(wikiNotes) > 0 {
		sb.WriteString("\nREPÈRES WIKIPÉDIA FR :\n")
		for _, w := range wikiNotes {
			sb.WriteString(w + "\n")
		}
	}
	return truncateRunes(sb.String(), researchAgentMaxLen)
}

// RunResearchAgent exécute une enquête web multi-axes (planification Hydrogen/Helium
// + Bing/Google News RSS + Wikipédia FR) et retourne un dossier compact.
func RunResearchAgent(ctx context.Context, keyPool []NamedAPIKey, clusterTitle, material string, resolver *config.Resolver) string {
	plan := planResearchQueries(ctx, keyPool, clusterTitle, material, resolver)
	if plan == nil || (len(plan.Queries) == 0 && len(plan.WikiEntities) == 0) {
		return ""
	}
	client := &http.Client{
		Timeout:       webSearchReqTimeout,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	results := make([][]webSearchItem, len(plan.Queries))
	wikiNotes := make([]string, len(plan.WikiEntities))
	var wg sync.WaitGroup
	for i, rq := range plan.Queries {
		wg.Add(1)
		go func(idx int, q ResearchQuery) {
			defer wg.Done()
			items, err := fetchBingNewsRSS(ctx, client, bingNewsRSSBase, q.Query, q.Axis)
			if err != nil || len(items) == 0 {
				items, _ = fetchGoogleNewsRSS(ctx, client, googleNewsRSSBase, q.Query, q.Axis)
			}
			if len(items) > 3 {
				items = items[:3]
			}
			results[idx] = items
		}(i, rq)
	}
	for i, ent := range plan.WikiEntities {
		wg.Add(1)
		go func(idx int, e string) {
			defer wg.Done()
			wikiNotes[idx] = fetchWikipediaFRSummary(ctx, client, e)
		}(i, ent)
	}
	wg.Wait()

	merged := dedupeWebSearchItems(results, 8)
	enrichItemsWithFullText(ctx, merged, 2)
	var cleanWiki []string
	for _, w := range wikiNotes {
		if strings.TrimSpace(w) != "" {
			cleanWiki = append(cleanWiki, w)
		}
	}
	return formatResearchAgentBlock(merged, cleanWiki)
}

func formatGoogleGroundedBlock(text string) string {
	clean := strings.TrimSpace(text)
	if clean == "" {
		return ""
	}
	return "\n\n=== DOSSIER DE RECHERCHE GOOGLE SEARCH (TEMPS RÉEL) ===\n" + truncateRunes(clean, researchAgentMaxLen) + "\n"
}

// RunGoogleGroundedResearch effectue 1 seule recherche native Google Search via la clé
// payante dédiée (GEMINI_PAID_API_KEY) sur Hydrogen -> Helium -> 3.8 Flash.
// Les 4 clés gratuites restent intactes pour la rédaction, les images et le triage.
func RunGoogleGroundedResearch(ctx context.Context, paidKey, clusterTitle, material string, resolver *config.Resolver) (string, error) {
	key := strings.TrimSpace(paidKey)
	if key == "" {
		return "", fmt.Errorf("GEMINI_PAID_API_KEY absente")
	}
	sys := "Tu es l'enquêteur web senior de L'Assez (média engagé à gauche sociale et populaire). " +
		"Tu fais de vraies recherches Google pour fournir un dossier factuel ultra-précis, vérifié et compact AVANT rédaction.\n" +
		"Réponds en français, sans blabla, en 4 rubriques courtes (laisse vide si rien de pertinent) :\n" +
		"- FAITS & CHIFFRES : montants exacts, dates, noms complets des personnes/mis en cause, derniers rebondissements.\n" +
		"- PASSIF / CONDAMNATIONS : condamnations judiciaires, sursis, désinformations avérées ou sanctions visant les médias/responsables cités.\n" +
		"- RÉACTIONS DES CAMPS : qui a réclamé ou soutenu la mesure, qui la dénonce, et les réactions ou citations exactes de la droite, de l'extrême droite, de la gauche, des syndicats, associations et personnalités (ex: Nathalie Arthaud qui demande si l'exécutif a peur du 1er-Mai).\n" +
		"- PRÉCÉDENTS & RÉCURRENCES : affaires analogues passées (ex: projets d'attentat contre LFI déjà appris dans la presse, sous-estimations répétées de l'Intérieur).\n" +
		"- CULTURE WEB / MÈMES : si une formule clé ou un slogan du sujet est un mème moqué ou une polémique virale.\n" +
		"Rédige en notes brutes et directes : n'écris jamais « selon Le Monde », « d'après Mediapart » ou de formulations d'agence, donne les faits, noms et chiffres nus.\n" +
		"Zéro invention, zéro tiret long, max 2000 caractères."
	user := fmt.Sprintf("SUJET : %s\n\nEXTRAIT DU DOSSIER :\n%s", strings.TrimSpace(clusterTitle), truncateRunes(strings.TrimSpace(material), 1000))

	var lastErr error
	for _, model := range editorialPoolOrder {
		if ctx.Err() != nil {
			break
		}
		cCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		out, err := callGemini(cCtx, geminiParams{
			apiKey:            key,
			model:             model,
			system:            sys,
			user:              user,
			temperature:       0.2,
			topP:              0.9,
			maxTokens:         2048,
			thinkingLevel:     "low",
			thinkingBudget:    1024,
			search:            true,
			noInlineFallbacks: true,
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err == nil && strings.TrimSpace(out) != "" {
			ClearPaidGeminiError()
			log.Printf("[ResearchAgent] 🌐 Recherche Google Search native réussie (%s, clé payante dédiée).", model)
			return formatGoogleGroundedBlock(out), nil
		}
		lastErr = err
		log.Printf("[ResearchAgent] ⚠️ Google Search natif (%s) : %v", model, err)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("réponse vide de Google Search natif")
	}
	RecordPaidGeminiError(lastErr)
	return "", lastErr
}
