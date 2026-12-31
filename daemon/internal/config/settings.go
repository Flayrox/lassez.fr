package config

import (
	"os"
	"path/filepath"
	"strconv"

	"gopkg.in/yaml.v3"
)

// LoadYAMLSettings lit config/config.yaml et l'aplatit en map avec les
// CLÉS HISTORIQUES que les nœuds Go lisent déjà (aiModelFlash,
// similarityThreshold, minPublishDelay…). Secrets injectés depuis l'env.
func LoadYAMLSettings(path string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}, err
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return map[string]any{}, err
	}
	out := flatten(doc)
	// Secrets locaux (daemon/config/.secrets.yaml, gitignoré) — écrits par le
	// studio via /api/secrets. Ils écrasent l'env si présents dans le fichier.
	if sec := LoadSecrets(filepath.Join(filepath.Dir(path), ".secrets.yaml")); sec != nil {
		for k, v := range sec {
			out[k] = v
		}
	}

	// Mode qoe.fi : mock tant qu'aucune clé n'est configurée (QOE_MOCK force).
	// Calculé APRÈS le merge des secrets pour voir une clé collée par le studio.
	qoeMock := os.Getenv("QOE_MOCK")
	qoeKey, _ := out["qoeApiKey"].(string)
	if qoeMock == "true" {
		out["qoeMockEnabled"] = true
	} else if qoeMock == "false" {
		out["qoeMockEnabled"] = false
	} else {
		out["qoeMockEnabled"] = qoeKey == ""
	}
	return out, nil
}

// flatten — aplatit le YAML en clés historiques + clés préfixées.
func flatten(d map[string]any) map[string]any {
	out := map[string]any{}

	get := func(path ...string) any {
		cur := any(d)
		for _, p := range path {
			m, ok := cur.(map[string]any)
			if !ok {
				return nil
			}
			cur = m[p]
		}
		return cur
	}
	set := func(k string, v any) {
		if v != nil {
			out[k] = v
		}
	}
	f := func(path ...string) float64 {
		switch v := get(path...).(type) {
		case int:
			return float64(v)
		case float64:
			return v
		}
		return 0
	}
	s := func(path ...string) string {
		v, _ := get(path...).(string)
		return v
	}

	// Ingestion
	set("rss_lookback_hours", f("ingestion", "timeWindowHours"))
	set("rssLookbackHours", f("ingestion", "rssLookbackHours"))
	set("maxArticles", f("ingestion", "maxArticlesPerScan"))
	set("ingestion.concurrency", f("ingestion", "concurrency"))
	// Bloc brut préservé : GetActiveSources() lit les listes d'URLs dedans
	if ing := get("ingestion"); ing != nil {
		out["ingestion"] = ing
	}

	// Dedup
	set("similarityThreshold", f("dedup", "similarityThreshold"))
	set("dedupLookbackHours", f("dedup", "lookbackHours"))
	set("dedup.recentHours", f("dedup", "lookbackHours"))

	// Orchestrateur (chef de desk — remplace le Tri quand il est activé)
	set("orchestrator.aiModel", s("orchestrator", "aiModel"))
	set("orchestrator.thinkingBudget", f("orchestrator", "thinkingBudget"))
	set("orchestrator.maxItemsPerCycle", f("orchestrator", "maxItemsPerCycle"))

	// Research
	set("research.aiModelFlash", s("research", "aiModelFlash"))
	set("research.thinkingBudget", f("research", "thinkingBudget"))
	set("research.maxConcurrentTasks", f("research", "maxConcurrentTasks"))
	set("research.customModifier", s("research", "customPromptModifier"))
	set("aiModelFlash", orString(s("research", "aiModelFlash"), "gemini-3.8-flash"))
	set("aiModelDecrypt", s("research", "aiModelDecrypt"))
	set("researcherSystemPrompt", s("research", "systemPrompt"))
	set("researcherRejectCriteria", s("research", "rejectCriteria"))
	set("webSearchEnabled", get("research", "webSearchEnabled"))
	// Recherche web PAR TYPE (google_search_breaking/standard/decrypt_enabled)
	set("googleSearchBreakingEnabled", get("research", "googleSearchBreaking"))
	set("googleSearchStandardEnabled", get("research", "googleSearchStandard"))
	set("googleSearchDecryptEnabled", get("research", "googleSearchDecrypt"))
	set("scoreThreshold", f("research", "scoreThreshold"))

	// Editorial
	set("editor.aiModelPro", s("editorial", "aiModelPro"))
	set("editor.maxConcurrentTasks", f("editorial", "maxConcurrentTasks"))
	// Raisonnement (thinking) de la rédaction — élevé par défaut dans le code.
	set("editor.thinkingBudget", f("editorial", "thinkingBudget"))
	set("editor.thinkingLevel", s("editorial", "thinkingLevel"))
	set("aiModelPro", orString(s("editorial", "aiModelPro"), "gemini-3.8-flash"))
	set("baseIdentityPrompt", s("editorial", "baseIdentity"))
	set("researchMissionPrompt", s("editorial", "researchMission"))
	set("vocabularyRulesPrompt", s("editorial", "vocabularyRules"))
	set("imageRulesPrompt", s("editorial", "imageRules"))
	// Nom de la persona (éditable dans le studio) : remplacé dans les prompts IA.
	set("personaName", orString(s("editorial", "personaName"), "Le Mécanicien"))
	set("customPromptModifier", s("editorial", "customModifier"))
	set("aiPrompt", s("editorial", "aiPrompt"))
	// Modèles par format (modelByFormat : id du format → modèle) — l'éditorialiste
	// choisit le modèle selon la taxonomie du sujet. Legacy modelByType conservé
	// (ai_model_main/breaking/standard/decrypt) pour les vieilles configs.
	if mbf, ok := get("editorial", "modelByFormat").(map[string]any); ok {
		set("modelByFormat", mbf)
	}
	if mbt, ok := get("editorial", "modelByType").(map[string]any); ok {
		set("aiModelBreaking", sMap(mbt, "alerte"))
		set("aiModelStandard", sMap(mbt, "standard"))
		set("aiModelDecrypt", sMap(mbt, "decrypt"))
	}
	if reg, ok := get("modelRegistry").([]any); ok {
		set("modelRegistry", reg)
	}
	if meta, ok := get("sourcesMeta").([]any); ok {
		set("sourcesMeta", meta)
	}

	// Publisher
	set("enableDiscord", get("publisher", "enableDiscord"))
	set("enableQoe", get("publisher", "enableQoe"))
	set("enableX", get("publisher", "enableX"))
	set("enableBluesky", get("publisher", "enableBluesky"))
	set("enableMastodon", get("publisher", "enableMastodon"))
	set("socialMinScore", f("publisher", "socialMinScore"))
	set("discordTestMode", get("publisher", "discordTestMode"))
	set("discordPublishMode", s("publisher", "discordPublishMode"))
	set("qoePublishMode", s("publisher", "qoePublishMode"))
	set("xPublishMode", s("publisher", "xPublishMode"))
	set("blueskyPublishMode", s("publisher", "blueskyPublishMode"))
	set("mastodonPublishMode", s("publisher", "mastodonPublishMode"))
	set("minPublishDelay", f("publisher", "minDelayMinutes"))
	set("maxPublishDelay", f("publisher", "maxDelayMinutes"))
	set("enableAutoPublish", get("publisher", "enableAutoPublish"))
	set("enableAutoApprove", get("publisher", "enableAutoApprove"))
	set("quietHoursEnabled", get("publisher", "quietHoursEnabled"))
	set("quietHoursStart", get("publisher", "quietHoursStart"))
	set("quietHoursEnd", get("publisher", "quietHoursEnd"))
	set("targetsByType", get("publisher", "targetsByType"))
	// qoe.fi (clé + publication dans .secrets.yaml, base URL dans le YAML)
	set("qoeApiKey", s("publisher", "qoeApiKey"))
	set("qoePublicationId", s("publisher", "qoePublicationId"))
	set("qoeBaseUrl", s("publisher", "qoeBaseUrl"))

	// Scheduling — cadence hebdomadaire : "LUN 20:08" (toutes les semaines),
	// "LUN 20:08 A" (semaines impaires) ou "B" (paires). Plusieurs heures par
	// jour = plusieurs lignes. Fenêtre d'activité + offset de publication lus
	// par le scheduler et le publisher.
	mode := s("scheduling", "mode")
	set("schedulingMode", mode)
	set("scrapingInterval", f("scheduling", "scrapingIntervalMinutes"))
	if slotsRaw, ok := get("scheduling", "weeklySlots").([]any); ok && len(slotsRaw) > 0 {
		lines := ""
		for _, sl := range slotsRaw {
			if m, ok := sl.(map[string]any); ok {
				day, _ := m["day"].(string)
				tm, _ := m["time"].(string)
				line := day + " " + tm
				if wk, _ := m["week"].(string); wk == "A" || wk == "B" {
					line += " " + wk
				}
				lines += line + "\n"
			}
		}
		set("daemonSchedule", lines)
	} else {
		set("daemonSchedule", "")
	}
	// Cadence enrichie pour le publisher (publications planifiées) : créneaux
	// bruts (day/time/week/publish), offset scan→publication et fenêtre d'activité.
	set("weeklySlots", get("scheduling", "weeklySlots"))
	set("schedulingPublishOffsetMinutes", f("scheduling", "publishOffsetMinutes"))
	set("schedulingActiveFrom", s("scheduling", "activeFrom"))
	set("schedulingActiveUntil", s("scheduling", "activeUntil"))
	set("schedulingTimezone", s("scheduling", "timezone"))

	// Pipeline graph (nœuds actifs — le graphe visuel du studio)
	set("pipelineGraphJson", s("pipeline", "graphJson"))

	// Filtres (keywords / banned — le studio les persiste dans le YAML)
	if filters, ok := get("filters").(map[string]any); ok {
		if kws, ok := filters["keywords"].([]any); ok {
			set("keywords", kws)
		}
		if bws, ok := filters["bannedKeywords"].([]any); ok {
			set("bannedKeywords", bws)
		}
		set("allowSourceImages", filters["allowSourceImages"])
	}

	// Mémoire éditoriale (Palier 1) — injectée dans l'orchestrateur et la rédaction
	set("memory.enabled", get("memory", "enabled"))
	set("memory.windowDays", f("memory", "windowDays"))

	// Radar humain (@xnaowb, @AlertesInfos, @Impact...) + Cerveau de Desk réflexif
	set("radar.enabled", get("radar", "enabled"))
	set("radar.intervalMinutes", f("radar", "intervalMinutes"))
	set("radar.brainIntervalMinutes", f("radar", "brainIntervalMinutes"))
	set("radar.personaHandle", s("radar", "personaHandle"))
	if rfeeds, ok := get("radar", "feeds").([]any); ok {
		set("radar.feeds", rfeeds)
	}

	// Media
	set("imageOverlayEnabled", get("media", "overlayEnabled"))
	set("imageOverlayOpacity", f("media", "overlayOpacity"))
	set("imageBoxScale169", f("media", "boxScale169"))
	set("imageBoxScale11", f("media", "boxScale11"))

	// Formats (taxonomy templates pour l'éditorialiste)
	if formats, ok := get("formats").([]any); ok {
		set("formats", formats)
	}

	// Système
	set("logLevel", s("system", "logLevel"))
	set("logRetentionDays", f("system", "logRetentionDays"))
	set("logMirrorEnabled", get("system", "logMirrorEnabled"))
	set("maintenanceMode", get("system", "maintenanceMode"))
	set("maintenanceMessage", s("system", "maintenanceMessage"))

	// QoE — le mode mock est recalculé dans LoadYAMLSettings APRÈS le merge
	// des secrets (une clé collée par le studio désactive le mock).

	// Secrets depuis l'env — jamais dans le YAML versionné.
	EnvOverride(out, map[string]string{
		"GEMINI_API_KEY":      "geminiApiKey",
		"DISCORD_WEBHOOK_URL": "discordWebhookUrl",
	})

	return out
}

// sMap lit une valeur string dans une map.
func sMap(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// LoadSecrets lit le fichier de secrets local (structure {publisher: {...}})
// et l'aplatit en clés historiques (discordWebhookUrl, xApiKey…).
func LoadSecrets(path string) map[string]any {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil // pas de fichier secrets → rien
	}
	var doc struct {
		Publisher map[string]any `yaml:"publisher"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil || doc.Publisher == nil {
		return nil
	}
	out := map[string]any{}
	for k, v := range doc.Publisher {
		if s, ok := v.(string); ok && s != "" {
			out[k] = s
		}
	}
	return out
}

func orString(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var _ = strconv.Itoa // keep import if future use
