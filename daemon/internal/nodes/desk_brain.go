package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/Flayrox/lassez.fr/daemon/internal/config"
	"github.com/Flayrox/lassez.fr/daemon/internal/publish"
	"github.com/Flayrox/lassez.fr/daemon/internal/store"
)

type DeskActorUpdate struct {
	Handle      string `json:"handle"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	Camp        string `json:"camp"`
	Notes       string `json:"notes"`
}

type DeskInformalLead struct {
	Title       string `json:"title"`
	SearchQuery string `json:"search_query"`
	Taxonomy    string `json:"taxonomy"`
	Geo         string `json:"geo"`
	Rationale   string `json:"rationale"`
}

// DeskBrainReport synthétise un cycle réflexif complet du Cerveau de Desk.
type DeskBrainReport struct {
	TasksExecuted        int                `json:"tasks_executed"`
	Observations         []DeskObservation  `json:"observations"`
	NewWatchTasks        []DeskNewWatchTask `json:"new_watch_tasks"`
	ActorUpdates         []DeskActorUpdate  `json:"actor_updates"`
	InformalLeads        []DeskInformalLead `json:"informal_leads"`
	PersonaProfileUpdate string             `json:"persona_profile_update"`
	DeskQuestion         string             `json:"desk_question"`
	ModelUsed            string             `json:"model_used"`
}

type DeskObservation struct {
	Title      string  `json:"title"`
	Content    string  `json:"content"`
	Confidence float64 `json:"confidence"`
}

type DeskNewWatchTask struct {
	Title       string `json:"title"`
	SearchQuery string `json:"search_query"`
	Rationale   string `json:"rationale"`
	TTLHours    int    `json:"ttl_hours"`
}

func schemaDeskBrain() map[string]any {
	return map[string]any{
		"type": "OBJECT",
		"properties": map[string]any{
			"observations": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"title":      map[string]any{"type": "STRING"},
						"content":    map[string]any{"type": "STRING"},
						"confidence": map[string]any{"type": "NUMBER"},
					},
					"required": []string{"title", "content", "confidence"},
				},
			},
			"new_watch_tasks": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"title":        map[string]any{"type": "STRING"},
						"search_query": map[string]any{"type": "STRING"},
						"rationale":    map[string]any{"type": "STRING"},
						"ttl_hours":    map[string]any{"type": "INTEGER"},
					},
					"required": []string{"title", "search_query", "rationale", "ttl_hours"},
				},
			},
			"persona_profile_update": map[string]any{
				"type":        "STRING",
				"description": "Synthèse concise (3-4 phrases max) de l'ADN éditorial et du style d'analyse humain observés dans le radar persona. Vide si peu d'exemples.",
			},
			"desk_question": map[string]any{
				"type":        "STRING",
				"description": "0 ou 1 question courte MAX à poser au rédacteur en chef sur Discord UNIQUEMENT en cas de doute concret (chiffre officiel suspect, contexte manquant ou sujet chaud à confirmer). Vide la plupart du temps.",
			},
			"actor_updates": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"handle":       map[string]any{"type": "STRING"},
						"display_name": map[string]any{"type": "STRING"},
						"role":         map[string]any{"type": "STRING"},
						"camp":         map[string]any{"type": "STRING"},
						"notes":        map[string]any{"type": "STRING"},
					},
					"required": []string{"handle", "role", "camp"},
				},
			},
			"informal_leads": map[string]any{
				"type": "ARRAY",
				"items": map[string]any{
					"type": "OBJECT",
					"properties": map[string]any{
						"title":        map[string]any{"type": "STRING"},
						"search_query": map[string]any{"type": "STRING"},
						"taxonomy":     map[string]any{"type": "STRING", "enum": []string{"FLASH", "ALERTE"}},
						"geo":          map[string]any{"type": "STRING", "enum": []string{"france", "international"}},
						"rationale":    map[string]any{"type": "STRING"},
					},
					"required": []string{"title", "search_query", "taxonomy", "geo", "rationale"},
				},
			},
		},
		"required": []string{"observations", "new_watch_tasks", "persona_profile_update"},
	}
}

// RunDeskBrain exécute un cycle autonome en 2 temps :
//  1. Exécution des tâches de veille auto-programmées actives (via Bing News RSS).
//  2. Réflexion panoramique méta (gemini-helium) sur le paysage médiatique du jour
//     et le radar humain (@xnaowb) pour écrire des notes de desk et programmer
//     de nouvelles tâches de suivi.
func RunDeskBrain(ctx context.Context, client *store.Client, resolver *config.Resolver) (*DeskBrainReport, error) {
	if client == nil {
		return nil, fmt.Errorf("store client nil")
	}
	report := &DeskBrainReport{}
	keyPool := GeminiAPIKeyPool(resolver, "editor")
	if len(keyPool) == 0 {
		return report, fmt.Errorf("aucune clé Gemini disponible pour le Cerveau de Desk")
	}

	// ── Temps 1 : exécuter jusqu'à 3 tâches de veille actives ──
	activeTasks, _ := client.ListWatchTasks("ACTIVE", 10)
	nowStr := time.Now().UTC().Format(time.RFC3339)
	httpClient := &http.Client{
		Timeout:       webSearchReqTimeout,
		Transport:     newSSRFTransport(),
		CheckRedirect: ssrfCheckRedirect,
	}
	for _, t := range activeTasks {
		if t.ExpiresAt != "" && t.ExpiresAt <= nowStr {
			_ = client.UpdateWatchTask(t.ID, "EXPIRED", t.LastFindings)
			continue
		}
		if report.TasksExecuted >= 3 {
			continue
		}
		block := fetchAndFormatBingNewsWithClient(ctx, httpClient, bingNewsRSSBase, []string{t.SearchQuery})
		if strings.TrimSpace(block) == "" {
			block = fetchAndFormatGoogleNewsWithClient(ctx, httpClient, googleNewsRSSBase, []string{t.SearchQuery})
		}
		findings := summarizeWatchFindings(ctx, keyPool, t, block, resolver)
		_ = client.UpdateWatchTask(t.ID, "", findings)
		report.TasksExecuted++
	}

	// ── Temps 2 : réflexion panoramique méta sur les signaux + radar humain ──
	signals, _ := client.ListSignals("", "", "", 35)
	personaItems, _ := client.ListPersonaMemory(30)
	actors, _ := client.ListActors(30)
	existingNotes, _ := client.ListActiveEditorialNotes(5)
	hotNotes, _ := client.ListActiveHotContext(6)
	tasksNow, _ := client.ListWatchTasks("ACTIVE", 6)

	var sb strings.Builder
	sb.WriteString("=== DERNIERS SIGNAUX & SUJETS DU DESK ===\n")
	for _, s := range signals {
		title := strings.TrimSpace(s.SourceTitle)
		if title != "" {
			sb.WriteString(fmt.Sprintf("- [%s | %s] %s\n", s.Status, s.TypeOuverture, truncateRunes(title, 150)))
		}
	}
	if len(actors) > 0 {
		sb.WriteString("\n=== COMPTES & ACTEURS CONNUS DU DESK ===\n")
		for _, a := range actors {
			sb.WriteString(fmt.Sprintf("- @%s (%s | %s) : %s\n", a.Handle, a.Role, a.Camp, truncateRunes(a.Notes, 90)))
		}
	}
	if len(personaItems) > 0 {
		sb.WriteString("\n=== RADAR HUMAIN (@xnaowb & COMPTES SUIVIS : tweets, citations, scènes visuelles) ===\n")
		for _, p := range personaItems {
			line := fmt.Sprintf("- [%s | @%s] %s", p.Kind, p.Author, truncateRunes(p.Content, 260))
			if qt := strings.TrimSpace(p.QuotedText); qt != "" {
				line += " | CITÉ : " + truncateRunes(qt, 240)
			}
			if mc := strings.TrimSpace(p.MediaCaption); mc != "" {
				line += " | SCÈNE : " + truncateRunes(mc, 140)
			}
			sb.WriteString(line + "\n")
		}
	}
	if trends := FetchGoogleTrendsFR(ctx); len(trends) > 0 {
		sb.WriteString("\n=== TENDANCES GOOGLE FRANCE (TEMPS RÉEL) ===\n")
		for _, tr := range trends {
			sb.WriteString("- " + tr + "\n")
		}
	}
	if len(tasksNow) > 0 {
		sb.WriteString("\n=== TÂCHES DE VEILLE DÉJÀ ACTIVES (ne pas dupliquer) ===\n")
		for _, t := range tasksNow {
			sb.WriteString(fmt.Sprintf("- %s (requête: %q) -> %s\n", t.Title, t.SearchQuery, truncateRunes(t.LastFindings, 140)))
		}
	}
	if len(existingNotes) > 0 {
		sb.WriteString("\n=== NOTES RÉCENTES DU DESK ===\n")
		for _, n := range existingNotes {
			sb.WriteString(fmt.Sprintf("- %s : %s\n", n.Title, truncateRunes(n.Content, 160)))
		}
	}
	if len(hotNotes) > 0 {
		sb.WriteString(FormatHotContextBlock(hotNotes))
	}

	personaCount := len(personaItems)
	sys := "Tu es le rédacteur en chef réflexif de L'Assez, doté de la finesse géopolitique et du sens critique médiatique d'un analyste indépendant. Tu prends de la hauteur sur l'ensemble du paysage médiatique du jour pour détecter les signaux faibles : changements de cadrage ou de ton des médias dominants, silences suspects, récits qui traversent les frontières, dynamiques virales. ZÉRO langue de bois, ZÉRO banalité, ZÉRO tiret long (— ou –)."
	user := fmt.Sprintf(
		"%s\n\nMISSION :\n"+
			"1. Produis 1 à 3 observations méta vraiment perspicaces (signaux faibles, silences médiatiques, bascules de cadrage, angles stratégiques).\n"+
			"2. Propose 0 à 2 nouvelles tâches de veille concrètes (avec une requête courte exploitable sur Bing News) pour suivre l'évolution d'un dossier clé ou vérifier une hypothèse.\n"+
			"3. Si le RADAR HUMAIN contient au moins 5 éléments (%d actuellement), mets à jour persona_profile_update en 3-4 phrases sèches résumant sa ligne, ses obsessions et son ton ; sinon laisse vide.\n"+
			"4. Dans actor_updates, ajoute ou mets à jour (0 à 3) les comptes @handle politiques, militants, journalistes ou médias nouveaux/importants repérés dans les tweets cités ou le radar.\n"+
			"5. Dans informal_leads, propose 0 ou 1 sujet MAXIMUM UNIQUEMENT s'il s'agit d'un buzz majeur de vraie politique, de luttes sociales, de violences d'État ou de géopolitique (absent de DERNIERS SIGNAUX). EXCLUSIONS STRICTES : aucun drama TikTok ou d'influenceurs, aucun people, aucun fait divers isolé. Dans rationale, écris UNIQUEMENT des faits politiques bruts et concrets (qui dit/fait quoi et quel est l'enjeu) : JAMAIS de jargon interne ni de commentaire méta (« relayé par @... », « dans le radar humain », « reste éclipsé dans les signaux publiés »).\n"+
			"6. Dans desk_question, pose 0 ou 1 question courte au rédacteur en chef UNIQUEMENT si un contexte précis manque (chiffre douteux de l'Intérieur, sujet chaud du radar à confirmer, angle à trancher) ; sinon laisse vide.",
		sb.String(), personaCount,
	)

	var out string
	var err error
	for _, pref := range []string{"gemini-helium", "gemini-4-hydrogen", "gemini-3.8-flash"} {
		k, m, ok := ReserveSlot(keyPool, pref)
		if !ok {
			continue
		}
		cCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		globalQuota.limiterForKey(k.Index, m).Wait()
		out, err = callGemini(cCtx, geminiParams{
			apiKey:            k.Key,
			model:             m,
			system:            sys,
			user:              user,
			temperature:       0.5,
			topP:              0.9,
			maxTokens:         4096,
			thinkingBudget:    4096,
			search:            false,
			noInlineFallbacks: true,
			responseSchema:    schemaDeskBrain(),
			vertex:            VertexAIConfig(resolver),
		})
		cancel()
		if err == nil && strings.TrimSpace(out) != "" {
			report.ModelUsed = m
			break
		}
		if err != nil {
			if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
				globalQuota.recordSlotFailure(k.Index, m, err)
			} else {
				globalQuota.releaseKey(k.Index, m)
			}
		}
	}
	if err != nil || strings.TrimSpace(out) == "" {
		return report, fmt.Errorf("réflexion Desk Brain échouée : %v", err)
	}

	parsed, parseErr := parseDeskBrainOutput(out)
	if parseErr != nil {
		return report, parseErr
	}
	report.Observations = parsed.Observations
	report.NewWatchTasks = parsed.NewWatchTasks
	report.ActorUpdates = parsed.ActorUpdates
	report.InformalLeads = parsed.InformalLeads
	report.PersonaProfileUpdate = parsed.PersonaProfileUpdate
	if len(report.InformalLeads) > 0 {
		lead := report.InformalLeads[0]
		if strings.TrimSpace(lead.Title) != "" && strings.TrimSpace(lead.SearchQuery) != "" {
			foreignCount, foreignSamples := FetchGDELTInternationalBuzz(ctx, lead.SearchQuery)
			buzzNote := sanitizeDeskRationale(lead.Rationale)
			if pressBlock := fetchAndFormatBingNewsWithClient(ctx, httpClient, bingNewsRSSBase, []string{lead.SearchQuery}); strings.TrimSpace(pressBlock) != "" {
				buzzNote += "\n\n" + truncateRunes(strings.TrimSpace(pressBlock), 2200)
			} else if gBlock := fetchAndFormatGoogleNewsWithClient(ctx, httpClient, googleNewsRSSBase, []string{lead.SearchQuery}); strings.TrimSpace(gBlock) != "" {
				buzzNote += "\n\n" + truncateRunes(strings.TrimSpace(gBlock), 2200)
			}
			if foreignCount >= 2 {
				buzzNote += fmt.Sprintf("\n[BUZZ INTERNATIONAL GDELT : repris par %d médias étrangers : %s]", foreignCount, strings.Join(foreignSamples, " | "))
			}
			tax := normalizeDeskLeadTaxonomy(lead.Taxonomy)
			geo := normalizeDeskLeadGeo(lead.Geo)
			srcName := extractDeskLeadSource(lead.Title, lead.Rationale)
			rawJSON, _ := json.Marshal(map[string]any{
				"clusterTitle": lead.Title,
				"articles": []map[string]any{
					{
						"title":       lead.Title,
						"source_name": srcName,
						"trust_score": 7,
						"content":     buzzNote,
					},
				},
			})
			_ = client.InsertRawSignal(&store.Signal{
				RawData:     rawJSON,
				Tags:        json.RawMessage("[\"radar\",\"viral\"]"),
				Status:      "RESEARCHED",
				Taxonomy:    tax,
				Geo:         geo,
				TriageScore: 72,
			})
			log.Printf("[DeskBrain] 🔥 Sujet informel promu en RESEARCHED : %s (médias étrangers GDELT: %d)", lead.Title, foreignCount)
		}
	}
	for _, au := range report.ActorUpdates {
		if strings.TrimSpace(au.Handle) == "" {
			continue
		}
		_ = client.UpsertActor(store.Actor{
			Handle:      au.Handle,
			DisplayName: au.DisplayName,
			Role:        au.Role,
			Camp:        au.Camp,
			Notes:       au.Notes,
		})
	}

	expObs := time.Now().UTC().Add(36 * time.Hour).Format(time.RFC3339)
	for _, obs := range report.Observations {
		if strings.TrimSpace(obs.Title) == "" || strings.TrimSpace(obs.Content) == "" {
			continue
		}
		_, _ = client.InsertEditorialNote(store.EditorialNote{
			Kind:       "observation",
			Title:      obs.Title,
			Content:    obs.Content,
			Confidence: obs.Confidence,
			ExpiresAt:  expObs,
		})
	}
	for _, nt := range report.NewWatchTasks {
		if strings.TrimSpace(nt.Title) == "" || strings.TrimSpace(nt.SearchQuery) == "" {
			continue
		}
		ttl := nt.TTLHours
		if ttl <= 0 || ttl > 168 {
			ttl = 48
		}
		_, _ = client.CreateWatchTask(store.WatchTask{
			Title:       nt.Title,
			SearchQuery: nt.SearchQuery,
			Rationale:   nt.Rationale,
			Status:      "ACTIVE",
			Priority:    6,
			ExpiresAt:   time.Now().UTC().Add(time.Duration(ttl) * time.Hour).Format(time.RFC3339),
		})
	}
	if personaCount >= 5 && strings.TrimSpace(report.PersonaProfileUpdate) != "" {
		_, _ = client.InsertEditorialNote(store.EditorialNote{
			Kind:       "persona_profile",
			Title:      "Profil éditorial humain (@xnaowb)",
			Content:    report.PersonaProfileUpdate,
			Confidence: 0.85,
		})
	}
	if q := strings.TrimSpace(report.DeskQuestion); q != "" {
		botTok := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN"))
		deskCh := strings.TrimSpace(os.Getenv("DISCORD_DESK_CHANNEL_ID"))
		if botTok != "" && deskCh != "" {
			if err := publish.SendDiscordDeskQuestion(botTok, deskCh, q); err != nil {
				log.Printf("[DeskBrain] ⚠️ Question Discord non envoyée : %v", err)
			}
		}
	}
	log.Printf("[DeskBrain] 🧠 Cycle réflexif terminé (%s) : %d obs, %d nouvelle(s) tâche(s), %d tâche(s) exécutée(s).",
		report.ModelUsed, len(report.Observations), len(report.NewWatchTasks), report.TasksExecuted)
	return report, nil
}

func parseDeskBrainOutput(raw string) (*DeskBrainReport, error) {
	cleaned := stripMarkdownFences(raw)
	var r DeskBrainReport
	if err := json.Unmarshal([]byte(cleaned), &r); err != nil {
		return nil, err
	}
	for i := range r.Observations {
		r.Observations[i].Title = sanitizeAITics(strings.TrimSpace(r.Observations[i].Title))
		r.Observations[i].Content = sanitizeAITics(strings.TrimSpace(r.Observations[i].Content))
	}
	for i := range r.NewWatchTasks {
		r.NewWatchTasks[i].Title = sanitizeAITics(strings.TrimSpace(r.NewWatchTasks[i].Title))
		r.NewWatchTasks[i].Rationale = sanitizeAITics(strings.TrimSpace(r.NewWatchTasks[i].Rationale))
		r.NewWatchTasks[i].SearchQuery = strings.TrimSpace(r.NewWatchTasks[i].SearchQuery)
	}
	for i := range r.ActorUpdates {
		r.ActorUpdates[i].Handle = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(r.ActorUpdates[i].Handle), "@"))
		r.ActorUpdates[i].Notes = sanitizeAITics(strings.TrimSpace(r.ActorUpdates[i].Notes))
	}
	for i := range r.InformalLeads {
		r.InformalLeads[i].Title = sanitizeAITics(strings.TrimSpace(r.InformalLeads[i].Title))
		r.InformalLeads[i].Rationale = sanitizeAITics(strings.TrimSpace(r.InformalLeads[i].Rationale))
		r.InformalLeads[i].SearchQuery = strings.TrimSpace(r.InformalLeads[i].SearchQuery)
	}
	r.PersonaProfileUpdate = sanitizeAITics(strings.TrimSpace(r.PersonaProfileUpdate))
	r.DeskQuestion = sanitizeAITics(strings.TrimSpace(r.DeskQuestion))
	return &r, nil
}

var deskHandleRe = regexp.MustCompile(`@[A-Za-z0-9_]{2,32}`)

func normalizeDeskLeadTaxonomy(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "ALERTE":
		return "ALERTE"
	default:
		return "FLASH"
	}
}

func normalizeDeskLeadGeo(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "international", "monde", "world", "intl", "etranger", "étranger":
		return "international"
	default:
		return "france"
	}
}

var metaRationaleLeakRe = regexp.MustCompile(`(?i)\b(relay[ée]?\s+par\s+@[a-z0-9_]+|dans\s+le\s+radar\s+humain|dans\s+les\s+signaux\s+publi[ée]s|reste\s+[ée]clips[ée]\s+dans\s+les\s+signaux[^.]*\.?)`)

func sanitizeDeskRationale(raw string) string {
	s := strings.TrimSpace(metaRationaleLeakRe.ReplaceAllString(raw, ""))
	s = strings.TrimLeft(s, ",;:. -")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func extractDeskLeadSource(title, rationale string) string {
	if m := deskHandleRe.FindString(rationale); m != "" {
		return m
	}
	if m := deskHandleRe.FindString(title); m != "" {
		return m
	}
	return ""
}

func summarizeWatchFindings(ctx context.Context, keyPool []NamedAPIKey, task store.WatchTask, webBlock string, resolver *config.Resolver) string {
	if strings.TrimSpace(webBlock) == "" {
		return "Aucun nouvel élément trouvé lors de ce passage."
	}
	key, ok := ReserveModelSlot(keyPool, "gemini-3.5-flash-lite")
	if !ok {
		return "Résultats récupérés (résumé en attente de quota flash-lite)."
	}
	cCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	globalQuota.limiterForKey(key.Index, "gemini-3.5-flash-lite").Wait()
	out, err := callGemini(cCtx, geminiParams{
		apiKey:            key.Key,
		model:             "gemini-3.5-flash-lite",
		system:            "Tu résumes en 2 phrases sèches et factuelles ce que les résultats révèlent sur la tâche de veille. Zéro tiret long.",
		user:              fmt.Sprintf("Tâche : %s\nObjectif : %s\n%s", task.Title, task.Rationale, truncateRunes(webBlock, 4500)),
		temperature:       0.1,
		topP:              0.8,
		maxTokens:         300,
		thinkingBudget:    0,
		search:            false,
		noInlineFallbacks: true,
		vertex:            VertexAIConfig(resolver),
	})
	if err != nil {
		if isDailyQuotaError(err) || isTransientQuotaOrUnavailableError(err) {
			globalQuota.recordSlotFailure(key.Index, "gemini-3.5-flash-lite", err)
		} else {
			globalQuota.releaseKey(key.Index, "gemini-3.5-flash-lite")
		}
		return "Résultats récupérés (synthèse indisponible)."
	}
	return sanitizeAITics(truncateRunes(strings.TrimSpace(out), 500))
}
