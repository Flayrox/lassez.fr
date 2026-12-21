import { defineStore } from 'pinia'
import { ref, computed, watch } from 'vue'
import { api, setApiBase, pipelineApiBase } from '../lib/api'
import { FACTORY_PROMPTS, FACTORY_FORMATS } from './factory'

// Store studio — valeurs par défaut = la VRAIE config qui tournait sur le VPS
// (radar.db 04/08/2026, voir daemon/config/config.yaml)

// Créneau hebdomadaire de la cadence : day+time (scan), week A/B optionnel
// (semaines ISO impaires = A, paires = B), publish optionnel (heure de
// publication explicite — sinon scan + publishOffsetMinutes).
export interface WeeklySlot { day: string; time: string; week?: 'A' | 'B'; publish?: string }
export interface FormatItem {
  id: string
  nom: string
  actif: boolean
  couleur: string
  description: string
  consigne: string      // formatInstructions — envoyées à l'IA de rédaction
  exemples: string[]    // few-shot learning — des posts d'exemple à recopier
  schema: string        // outputSchemaJson — le schéma JSON de sortie attendu
}
export interface SourceItem {
  id: string
  url: string
  trust: 'high' | 'medium' | 'low'
  bias: string
  allowImages: boolean
  active: boolean
}

// Une instance du registre daemon/config/pipelines.yaml.
export interface PipelineInfo {
  id: string
  name: string
  description: string
  enabled: boolean
  configPath: string
  dbPath: string
  port: number
  color: string
}

// Les 9 biais de l'ancienne table sources (source_bias)
export const BIAS_VALUES = ['Extrême-Gauche', 'Gauche', 'Centre-Gauche', 'Centre', 'Centre-Droit', 'Droite', 'Extrême-Droite', 'Service Public', 'Indépendant']

const DAYS = ['DIM', 'LUN', 'MAR', 'MER', 'JEU', 'VEN', 'SAM']

// ── Trust map réelle du VPS (source_trust_map) ──
const TRUST_KEYWORDS = {
  high: ['mediapart', 'humanite', 'humanité', 'blast', 'reporterre', 'basta', 'politis', 'arretsurimages', 'arrêt sur images', '972mag', 'amnesty', 'hrw', 'btselem', 'fidh', 'phr', 'palestinechronicle', 'wafa', 'palinfo', 'maannews', 'franceinsoumise', 'jlmelenchon', 'mathildepanot', 'rimahas', 'manuel_bompard', 'impactmediafr'],
  medium: ['france24', 'rfi', 'francetvinfo', 'lemonde', 'leparisien', 'lacroix', 'la-croix', 'rtl', 'nouvelobs', 'globalvoices', 'thenewhumanitarian', 'theconversation', 'chathamhouse', 'haaretz', 'un.org', 'brevesdepresse', 'alertesinfos', 'mediavenir'],
  low: ['lefigaro', 'figaro', 'cnews', 'cnews_fr', 'bfmtv', 'bfm', 'freedomhouse'],
} as const

export function detectTrust(url: string): SourceItem['trust'] {
  const h = url.toLowerCase()
  for (const level of ['high', 'medium', 'low'] as const)
    if (TRUST_KEYWORDS[level].some(k => h.includes(k))) return level
  return 'medium'
}
export function hostOf(url: string): string {
  try { return new URL(url).hostname.replace(/^www\./, '') } catch { return url }
}
function uid() { return Math.random().toString(36).slice(2, 9) }

const DEFAULT_RSS = [
  'https://www.france24.com/en/rss',
  'https://www.rfi.fr/en/rss',
  'https://www.lemonde.fr/rss/une.xml',
  'https://www.mediapart.fr/articles/feed',
  'https://www.francetvinfo.fr/titres.rss',
  'https://www.humanite.fr/rss',
  'https://www.la-croix.com/RSS',
  'http://tempsreel.nouvelobs.com/rss.xml',
  'https://www.blast-info.fr/rss.xml',
  'https://basta.media/spip.php?page=backend',
  'https://reporterre.net/spip.php?page=backend',
]

function defaultSources(): SourceItem[] {
  return DEFAULT_RSS.map(url => ({ id: uid(), url, trust: detectTrust(url), bias: 'Indépendant', allowImages: true, active: true }))
}

export const useConfigStore = defineStore('config', () => {
  // ── Pipelines (registre multi-instances) ──
  // Valeurs par défaut immédiates (registre canonique) pour ne jamais avoir de liste vide
  const defaultPipelines: PipelineInfo[] = [
    {
      id: 'principal',
      name: 'Principal',
      description: 'Le pipeline principal — tous les formats (FLASH, ALERTE…)',
      enabled: true,
      configPath: 'config/config.yaml',
      dbPath: '../data/pipeline.db',
      port: 4406,
      color: '#F59E0B',
    },
    {
      id: 'flash',
      name: 'Flash',
      description: 'Pipeline dédié au rythme FLASH — sources réduites, scans rapprochés',
      enabled: true,
      configPath: 'config/pipelines/flash.yaml',
      dbPath: '../data/pipeline-flash.db',
      port: 4407,
      color: '#3B82F6',
    },
  ]
  const pipelines = ref<PipelineInfo[]>([...defaultPipelines])
  // Le pipeline actif est mémorisé : on retombe dessus au rechargement de page.
  const activePipelineId = ref(localStorage.getItem('studio-active-pipeline') ?? 'principal')
  const activePipeline = computed(() => pipelines.value.find(p => p.id === activePipelineId.value) ?? pipelines.value[0] ?? defaultPipelines[0])

  // Charge le registre (chaque instance répond avec la même liste).
  async function loadPipelines() {
    try {
      const res = await api('/api/pipelines')
      if (!res.ok) return
      const y = await res.json()
      if (!Array.isArray(y?.data) || y.data.length === 0) return
      const valid = y.data.filter((p: any) => p && typeof p.id === 'string')
      if (valid.length > 0) {
        pipelines.value = valid
      }
      if (pipelines.value.length && !pipelines.value.some(p => p.id === activePipelineId.value)) {
        activePipelineId.value = pipelines.value[0].id
      }
      const active = pipelines.value.find(p => p.id === activePipelineId.value)
      if (active) setApiBase(pipelineApiBase(active.port))
    } catch { /* daemon down → fallback sur les pipelines par défaut */ }
  }

  // Bascule de pipeline : on pointe l'API sur l'instance choisie puis on
  // recharge la config, les secrets et la santé des sources.
  async function switchPipeline(id: string) {
    const p = pipelines.value.find(x => x.id === id)
    if (!p || p.id === activePipelineId.value) return
    activePipelineId.value = p.id
    localStorage.setItem('studio-active-pipeline', p.id)
    setApiBase(pipelineApiBase(p.port))
    await loadFromDaemon()
    await loadSourceHealth()
  }

  // ── Atelier ──
  // Liste CANONIQUE des nœuds — l'ordre fait foi pour pipeline.graphJson. Un
  // localStorage périmé ne doit JAMAIS pouvoir l'amputer (cf. applyFromYaml /
  // normalizeAtelier) : chaque nœud manquant est ré-ajouté avec ses défauts.
  const atelierDefaults = [
    { type: 'ingestion', label: 'Collecte', enabled: true, desc: 'On récupère les nouveaux articles', order: 1 },
    { type: 'dedup', label: 'Anti-doublons', enabled: true, desc: 'Similarité 65%, fenêtre 10 h', order: 2 },
    { type: 'orchestrator', label: 'Orchestrateur', enabled: false, desc: 'Chef de desk — 1 appel IA/cycle, agenda + aiguillage (remplace le Tri)', order: 3 },
    { type: 'research', label: 'Tri', enabled: true, desc: 'Gemini 3.8 Flash · note 0–100 (repli)', order: 4 },
    { type: 'editor', label: 'Rédaction', enabled: true, desc: 'Gemini Helium écrit et vérifie en un seul passage', order: 5 },
    { type: 'media', label: 'Image', enabled: true, desc: 'Overlay 50%, box 78%', order: 6 },
  ]
  const atelier = ref(atelierDefaults.map(n => ({ ...n })))

  // Positions sauvegardées du graphe (type → x/y) — sinon reposition auto
  const positions = ref<Record<string, { x: number; y: number }>>({})

  // ── Sources structurées (trust par source, comme l'ancien admin mais mieux) ──
  const sources = ref({
    list: defaultSources(),
    lookbackHours: 10,
    maxArticlesPerScan: 20,
    concurrency: 5,
  })

  // ── Filtres ──
  const filtres = ref({
    motsCles: '',
    motsInterdits: '',
    seuilRessemblance: 65,
    fenetreDoublonsHeures: 10,
    imagesAutorisees: true,
  })

  // ── Écriture ──
  const ecriture = ref({
    // Les deux nœuds IA (Tri/Orchestrateur + Rédaction) sur Gemini 3.7 Flash :
    // le Tri/Orchestrateur raisonne MOYEN (2048), la Rédaction TRÈS ÉLEVÉ
    // (16384 — elle rédige ET vérifie en un seul passage).
    modeleRapide: 'Gemini 3.8 Flash',
    modeleRedaction: 'Gemini Helium',
    modeleOrchestrateur: 'Gemini 4 Hydrogen',
    thinkingRapide: 2048,
    thinkingOrchestrateur: 2048,
    thinkingLevel: '' as '' | 'low' | 'medium' | 'high',
    maxSujetsOrchestrateur: 50,
    tachesEnMemeTempsRapide: 5,
    tachesEnMemeTempsRedaction: 3,
    scoreMini: 50,
    // Recherche web : un seul interrupteur global — l'IA de rédaction vérifie
    // les sujets sur le web pour TOUS les types d'articles. Il alimente aussi
    // les anciennes clés par type (google_search_*_enabled) pour compat.
    webSearchEnabled: true,
    // Modèle par format (modeleParFormat : id du format → modèle). Les valeurs
    // ci-dessous = le mapping réel du VPS (ai_model_breaking/standard/decrypt),
    // transposé sur les formats actuels. Un format sans entrée utilise modeleRedaction.
    // Typé Record : les formats sont dynamiques (clés libres, ajoutables dans
    // Formats) — les clés littérales FLASH/CITATION… ne sont que les défauts.
    modeleParFormat: {
      FLASH: 'Gemini 3.8 Flash',
      CITATION: 'Gemini Helium',
      ALERTE: 'Gemini Helium',
      DECRYPTAGE: 'Gemini Helium',
      INFO: 'Gemini 3.8 Flash',
    } as Record<string, string>,
    // Le grand prompt éditorial (ai_prompt) — la ligne éditoriale complète.
    // Les blocs ci-dessous portent le DNA factory de L'Assez (identité "Le
    // Mécanicien", vocabulaire, méthode des 3 tirs…) — éditables dans le studio.
    promptEditorial: '',
    // Nom du rédacteur IA (persona) — remplacé dans les prompts, éditable.
    personaName: 'Le Mécanicien',
    consigneTri: FACTORY_PROMPTS.consigneTri,
    criteresRejet: FACTORY_PROMPTS.criteresRejet,
    identite: FACTORY_PROMPTS.identite,
    mission: FACTORY_PROMPTS.mission,
    vocabulaire: FACTORY_PROMPTS.vocabulaire,
    consignesImages: FACTORY_PROMPTS.consignesImages,
    // Raisonnement de la rédaction (thinking tokens) : très élevé pour rédiger
    // ET vérifier en un seul passage. 0 = réponse directe sans raisonnement.
    thinkingBudget: 16384,
    // Mémoire éditoriale : ce qu'on a publié les N derniers jours, injecté
    // dans l'orchestrateur et la rédaction (contradictions, suites, redites).
    memoireActivee: true,
    memoireJours: 30,
    consigneGlobale: '',
  })

  // ── Registry des modèles IA (label UI + value API) — alimente tous les selects.
  // Cascade gratuite : Helium / 4 Hydrogen / 3.8 Flash / 3.5 Flash Lite / Decision 2.
  const modelRegistry = ref<{ label: string; value: string }[]>([
    { label: 'Gemini Helium', value: 'gemini-helium' },
    { label: 'Gemini 4 Hydrogen', value: 'gemini-4-hydrogen' },
    { label: 'Gemini 3.8 Flash', value: 'gemini-3.8-flash' },
    { label: 'Gemini 3.5 Flash Lite', value: 'gemini-3.5-flash-lite' },
    { label: 'Gemini Decision 2', value: 'gemini-decision-2' },
  ])
  function normalizeRegistry(saved: unknown) {
    if (!Array.isArray(saved)) return modelRegistry.value
    const out = saved.filter((m: any) => m && typeof m.label === 'string' && typeof m.value === 'string')
      .map((m: any) => ({ label: m.label, value: m.value }))
    return out.length ? out : modelRegistry.value
  }

  // ── Formats (les "Formats de News" de l'ancien studio : instructions de
  // format + exemples few-shot + schéma JSON de sortie par type d'info) ──
  const formats = ref<FormatItem[]>(FACTORY_FORMATS.map(x => ({ ...x, actif: true, exemples: [...x.exemples] })))

  // ── Partage ──
  const partage = ref({
    discord: true,
    qoe: true,
    x: false,
    bluesky: false,
    mastodon: false,
    discordMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    qoeMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    xMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    blueskyMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    mastodonMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    delaiMini: 1,
    delaiMaxi: 2,
    auto: false,               // auto_pilot_enabled = false sur le VPS
    quietHoursEnabled: true,   // pause nocturne automatique (heure de Paris)
    quietHoursStart: 0,        // 00h00
    quietHoursEnd: 8,          // 08h00
    discordTestMode: true,
  })

  // ── Secrets plateformes — JAMAIS dans localStorage, ni dans config.yaml versionné.
  // Écrits dans daemon/config/.secrets.yaml (gitignoré) via /api/secrets.
  const secrets = ref({
    discordWebhookUrl: '',
    xApiKey: '', xApiSecret: '', xAccessToken: '', xAccessSecret: '',
    blueskyIdentifier: '', blueskyAppPassword: '',
    mastodonInstanceUrl: '', mastodonAccessToken: '',
    // qoe.fi — la clé d'API + l'id de publication (jamais dans git)
    qoeApiKey: '',
    qoePublicationId: '',
    qoeBaseUrl: 'https://api.qoe.fi/v1',
    // Gemini — la clé qui fait tourner les nœuds IA du pipeline (Tri /
    // Rédaction). Écrite dans .secrets.yaml, jamais dans git.
    geminiApiKey: '',
    // Vertex AI (secours) — compte de service Google Cloud : utilisé
    // automatiquement quand la clé AI Studio est épuisée ou invalide.
    vertexServiceAccount: '',
    vertexRegion: 'global',
    // Recherche d'images officielle Google (Custom Search JSON API) — 100
    // requêtes/jour gratuites. Optionnelle : sans elle, le nœud média
    // retombe sur Wikimedia Commons. Clés dans .secrets.yaml, jamais dans git.
    googleCseApiKey: '',
    googleCseId: '',
  })

  // ── Planning — cadence hebdomadaire (scans + publications planifiées) ──
  const planning = ref({
    mode: 'calendar' as 'pulse' | 'calendar' | 'hybrid',
    intervalleMinutes: 6,
    timezone: 'Europe/Paris',
    weeklySlots: DAYS.map(d => ({ day: d, time: '20:08' })) as WeeklySlot[],
    publishOffsetMinutes: 30, // publications X min après le scan (défaut)
    activeFrom: '',           // fenêtre d'activité (ISO date) — vide = toujours
    activeUntil: '',          // « 3 jours par semaine puis plus jamais »
  })

  // ── Image / média (image_overlay_*, image_box_scale_*) ──
  const media = ref({
    overlayEnabled: true,      // pourcentages entiers pour les sliders
    overlayOpacity: 50,        // image_overlay_opacity = 0.5
    boxScale169: 78,           // image_box_scale_169 = 0.78
    boxScale11: 78,            // image_box_scale_11
  })

  // ── Système + communication (maintenance + popup don) ──
  const systeme = ref({
    niveauLogs: 'INFO',
    garderLogsJours: 7,
    miroirLogs: true,
    maintenanceMode: false,
    maintenanceMessage: 'L’Assez fait peau neuve. Nous revenons dans quelques instants.',
    popupEnabled: false,       // popup_enabled
    popupTitle: 'Soutenez L’Assez !',
    popupText: 'Votre média indépendant a besoin de vous pour continuer ses enquêtes sans concession. Soutenez-nous par un don.',
    popupLinkLabel: 'Faire un don',
    popupLinkUrl: '/soutenir',
  })

  // ── État de sauvegarde (indicateur visible dans la topbar) ──
  const saveState = ref<'clean' | 'saving' | 'saved' | 'error'>('clean')
  const lastSavedAt = ref<Date | null>(null)
  // Une sauvegarde a échoué (daemon éteint) mais la config est en localStorage :
  // on retentera automatiquement jusqu'à ce que config.yaml soit à jour.
  const configPending = ref(false)

  // ── Modèles référencés par NOM (label), pas par valeur API ──
  // Tous les champs « modèle » du store gardent le label affiché ; à la
  // sauvegarde, le label est résolu vers la valeur API courante du registry.
  // Modifier la valeur (ID API) d'un modèle déjà sélectionné ne casse donc
  // plus aucune sélection — les sélections suivent le nom.
  function modelLabelOf(v: string): string {
    if (!v) return v
    const m = modelRegistry.value.find(x => x.value === v)
    return m ? m.label : v
  }
  function modelValueOf(l: string): string {
    if (!l) return l
    const m = modelRegistry.value.find(x => x.label === l)
    return m ? m.value : l
  }
  function normalizeModelFields() {
    // Un modèle inconnu (vieille config, valeur hors registry) est ajouté au
    // registry pour que le select ne reste jamais vide au chargement.
    const ensure = (raw: string): string => {
      const label = modelLabelOf(raw)
      const hasLabel = modelRegistry.value.some(m => m.label === label)
      const hasValue = modelRegistry.value.some(m => m.value === raw)
      if (!hasLabel && !hasValue && raw.trim()) modelRegistry.value.push({ label, value: raw })
      return label
    }
    ecriture.value.modeleRapide = ensure(ecriture.value.modeleRapide)
    ecriture.value.modeleRedaction = ensure(ecriture.value.modeleRedaction)
    ecriture.value.modeleOrchestrateur = ensure(ecriture.value.modeleOrchestrateur)
    const mbf: Record<string, string> = {}
    for (const k of Object.keys(ecriture.value.modeleParFormat)) mbf[k] = ensure(ecriture.value.modeleParFormat[k])
    ecriture.value.modeleParFormat = mbf
  }

  // Garde-fous de l'autosave : pendant qu'on hydrate (localStorage / daemon),
  // on ne veut pas marquer le store « sale ».
  const hydrating = ref(false)
  let baseline = ''
  function stateSnapshot() {
    return JSON.stringify([
      atelier.value, positions.value, sources.value, filtres.value, ecriture.value,
      formats.value, partage.value, planning.value, media.value,
      systeme.value, matrix.value, modelRegistry.value,
    ])
  }

  const dirty = ref(false)
  function markDirty() { dirty.value = true }

  // Debounce de l'autosave — déclaré ici (avant loadFromDaemon) pour pouvoir
  // être annulé à la fin d'une hydration.
  let saveTimer: ReturnType<typeof setTimeout> | null = null
  // Chargements en cours : tant qu'au moins un chargement tourne, hydrating
  // reste true et l'autosave ne peut PAS partir (le daemon fait foi au
  // chargement, jamais le localStorage).
  let loadsInFlight = 0

  // ── API du daemon (config.yaml) — source de vérité quand le robot tourne ──
  const apiOk = ref(false)
  const apiError = ref<string | null>(null)

  // Santé réelle des sources — remplie par GET /api/sources-health (le daemon
  // l'enregistre à chaque scan dans daemon_source_health).
  const sourceHealth = ref<Record<string, {
    url: string; type: string; source_name: string
    consecutive_failures: number; last_status: string; last_error: string
    status: 'HEALTHY' | 'DEGRADED' | 'DISABLED'; last_ok_at: string; last_check_at: string
    last_http_status?: number; http_status?: number; cache_hit?: boolean
  }>>({})

  async function loadSourceHealth() {
    try {
      const res = await api('/api/sources-health')
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const y = await res.json()
      const out: typeof sourceHealth.value = {}
      if (Array.isArray(y?.data)) {
        for (const h of y.data) if (h && typeof h.url === 'string') out[h.url] = h
      }
      sourceHealth.value = out
    } catch { /* daemon down → santé inconnue, la vue reste en repli */ }
  }

  // Matrice format → plateformes (persistée dans publisher.targetsByType du YAML)
  const matrix = ref<Record<string, Record<string, boolean>>>(defaultMatrix())
  function defaultMatrix() {
    return Object.fromEntries(formats.value.map(f => [f.id, { qoe: true, discord: f.nom.includes('Alerte'), x: false, bluesky: false, mastodon: false }]))
  }
  function normalizeMatrix(saved: unknown) {
    const base = defaultMatrix()
    if (!isObj(saved)) return base
    for (const f of formats.value) {
      const m = saved[f.id]
      if (isObj(m)) base[f.id] = { ...base[f.id], ...pick(base[f.id], m) }
    }
    return base
  }

  // Helpers de mapping store ↔ YAML
  const lines = (s: string) => s.split('\n').map(x => x.trim()).filter(Boolean)
  const round2 = (n: number) => Math.round(n * 100) / 100
  const sOr = (v: any, def: string) => (typeof v === 'string' && v ? v : def)
  const boolOr = (v: any, def: boolean) => (typeof v === 'boolean' ? v : def)
  const numOr = (v: any, def: number) => (typeof v === 'number' ? v : def)
  const pctOf = (v: any, def: number) => (typeof v === 'number' ? Math.round(v * 100) : def)
  // editorial.modelByType (legacy, objet {alerte, standard, decrypt}) → transcrit
  // sur les formats actuels, pour migrer une vieille config.yaml.
  const LEGACY_SLOT_TO_FORMAT: Record<string, string> = { alerte: 'ALERTE', standard: 'INFO', decrypt: 'DECRYPTAGE' }
  const legacyModels = (editorial: any): Record<string, string> => {
    if (!isObj(editorial) || !isObj(editorial.modelByType)) return {}
    const mbt = editorial.modelByType
    const out: Record<string, string> = {}
    for (const [slot, fmtId] of Object.entries(LEGACY_SLOT_TO_FORMAT)) {
      if (typeof mbt[slot] === 'string' && mbt[slot]) out[fmtId] = mbt[slot]
    }
    return out
  }
  // Modèles par format : modelByFormat (nouveau) prime ; sinon legacy modelByType ;
  // sinon les défauts du store. Les champs vides ne sont jamais pris.
  function normalizeModelByFormat(saved: unknown, legacy: Record<string, string>, def: Record<string, string>) {
    const out: Record<string, string> = { ...def }
    if (isObj(saved)) {
      for (const k of Object.keys(saved)) if (typeof saved[k] === 'string' && saved[k]) out[k] = saved[k]
    } else {
      for (const k of Object.keys(legacy)) if (legacy[k]) out[k] = legacy[k]
    }
    return out
  }

  // Le store → structure imbriquée de config.yaml (sections gérées par le studio)
  function toYamlConfig(): Record<string, any> {
    const targetsByType: Record<string, Record<string, boolean>> = {}
    for (const f of formats.value) {
      const m = matrix.value[f.id] ?? {}
      targetsByType[f.id] = {
        qoe: m.qoe !== false,
        discord: m.discord !== false,
        x: m.x === true,
        bluesky: m.bluesky === true,
        mastodon: m.mastodon === true,
      }
    }
    return {
      ingestion: {
        timeWindowHours: sources.value.lookbackHours,
        maxArticlesPerScan: sources.value.maxArticlesPerScan,
        concurrency: sources.value.concurrency,
        sources: {
          rss: sources.value.list.filter(s => s.active).map(s => s.url),
        },
      },
      // Métadonnées par source (biais, fiabilité, images, actif) — le daemon lit
      // ingestion.sources.rss (URLs actives) ; cette section est pour le studio.
      sourcesMeta: sources.value.list.map(s => ({ url: s.url, trust: s.trust, bias: s.bias, allowImages: s.allowImages, active: s.active })),
      dedup: {
        similarityThreshold: round2(filtres.value.seuilRessemblance / 100),
        lookbackHours: filtres.value.fenetreDoublonsHeures,
      },
      filters: {
        keywords: lines(filtres.value.motsCles),
        bannedKeywords: lines(filtres.value.motsInterdits),
        allowSourceImages: filtres.value.imagesAutorisees,
      },
      orchestrator: {
        aiModel: modelValueOf(ecriture.value.modeleOrchestrateur),
        thinkingBudget: ecriture.value.thinkingOrchestrateur,
        maxItemsPerCycle: ecriture.value.maxSujetsOrchestrateur,
      },
      research: {
        aiModelFlash: modelValueOf(ecriture.value.modeleRapide),
        aiModelDecrypt: modelValueOf(ecriture.value.modeleRedaction),
        thinkingBudget: ecriture.value.thinkingRapide,
        maxConcurrentTasks: ecriture.value.tachesEnMemeTempsRapide,
        scoreThreshold: ecriture.value.scoreMini,
        // Un seul interrupteur global ; les anciennes clés par type restent
        // écrites à l'identique pour être lisibles par les vieux daemons.
        webSearchEnabled: ecriture.value.webSearchEnabled,
        googleSearchBreaking: ecriture.value.webSearchEnabled,
        googleSearchStandard: ecriture.value.webSearchEnabled,
        googleSearchDecrypt: ecriture.value.webSearchEnabled,
        systemPrompt: ecriture.value.consigneTri,
        rejectCriteria: ecriture.value.criteresRejet,
        customPromptModifier: ecriture.value.consigneGlobale,
      },
      editorial: {
        aiModelPro: modelValueOf(ecriture.value.modeleRedaction),
        maxConcurrentTasks: ecriture.value.tachesEnMemeTempsRedaction,
        aiPrompt: ecriture.value.promptEditorial,
        modelByFormat: Object.fromEntries(
          Object.entries(ecriture.value.modeleParFormat).map(([k, v]) => [k, modelValueOf(v)])
        ),
        // Clés legacy (alerte/standard/decrypt) conservées pour compat — le
        // daemon lit modelByFormat (par id de format) depuis cette version.
        modelByType: {
          alerte: modelValueOf(ecriture.value.modeleParFormat['ALERTE'] ?? ecriture.value.modeleRedaction),
          standard: modelValueOf(ecriture.value.modeleParFormat['INFO'] ?? ecriture.value.modeleRedaction),
          decrypt: modelValueOf(ecriture.value.modeleParFormat['DECRYPTAGE'] ?? ecriture.value.modeleRedaction),
        },
        personaName: ecriture.value.personaName || 'Le Mécanicien',
        thinkingBudget: ecriture.value.thinkingBudget ?? 8192,
        ...(ecriture.value.thinkingLevel ? { thinkingLevel: ecriture.value.thinkingLevel } : {}),
        baseIdentity: ecriture.value.identite,
        researchMission: ecriture.value.mission,
        vocabularyRules: ecriture.value.vocabulaire,
        imageRules: ecriture.value.consignesImages,
        customModifier: ecriture.value.consigneGlobale,
      },
      modelRegistry: modelRegistry.value,
      formats: formats.value.map(f => ({
        id: f.id, nom: f.nom, actif: f.actif, couleur: f.couleur,
        description: f.description, consigne: f.consigne,
        exemples: f.exemples, schema: f.schema,
      })),
      publisher: {
        enableDiscord: partage.value.discord,
        discordTestMode: partage.value.discordTestMode,
        enableQoe: partage.value.qoe,
        enableX: partage.value.x,
        enableBluesky: partage.value.bluesky,
        enableMastodon: partage.value.mastodon,
        discordPublishMode: partage.value.discordMode,
        qoePublishMode: partage.value.qoeMode,
        xPublishMode: partage.value.xMode,
        blueskyPublishMode: partage.value.blueskyMode,
        mastodonPublishMode: partage.value.mastodonMode,
        minDelayMinutes: partage.value.delaiMini,
        maxDelayMinutes: partage.value.delaiMaxi,
        enableAutoPublish: partage.value.auto,
        quietHoursEnabled: partage.value.quietHoursEnabled,
        quietHoursStart: partage.value.quietHoursStart,
        quietHoursEnd: partage.value.quietHoursEnd,
        targetsByType,
      },
      memory: {
        enabled: ecriture.value.memoireActivee,
        windowDays: ecriture.value.memoireJours,
      },
      scheduling: {
        mode: planning.value.mode,
        scrapingIntervalMinutes: planning.value.intervalleMinutes,
        weeklySlots: planning.value.weeklySlots,
        timezone: planning.value.timezone,
        publishOffsetMinutes: planning.value.publishOffsetMinutes,
        activeFrom: planning.value.activeFrom,
        activeUntil: planning.value.activeUntil,
      },
      media: {
        overlayEnabled: media.value.overlayEnabled,
        overlayOpacity: round2(media.value.overlayOpacity / 100),
        boxScale169: round2(media.value.boxScale169 / 100),
        boxScale11: round2(media.value.boxScale11 / 100),
      },
      system: {
        logLevel: systeme.value.niveauLogs,
        logRetentionDays: systeme.value.garderLogsJours,
        logMirrorEnabled: systeme.value.miroirLogs,
        maintenanceMode: systeme.value.maintenanceMode,
        maintenanceMessage: systeme.value.maintenanceMessage,
        popupEnabled: systeme.value.popupEnabled,
        popupTitle: systeme.value.popupTitle,
        popupText: systeme.value.popupText,
        popupLinkLabel: systeme.value.popupLinkLabel,
        popupLinkUrl: systeme.value.popupLinkUrl,
      },
      pipeline: {
        // Le daemon lit pipeline.graphJson (string) pour savoir quels nœuds tourner
        graphJson: JSON.stringify({ nodes: atelier.value.map(n => ({ type: n.type, enabled: n.enabled })) }),
      },
    }
  }

  // config.yaml (JSON) → store
  function applyFromYaml(y: any) {
    if (!isObj(y)) return
    const ing = isObj(y.ingestion) ? y.ingestion : {}
    const src = isObj(ing.sources) ? ing.sources : {}

    // Sources — on préfère sourcesMeta (biais/confiance/images) quand elle existe,
    // sinon on reconstruit depuis la liste d'URLs ingestion.sources.rss.
    const metaByUrl = new Map<string, any>()
    if (Array.isArray(y.sourcesMeta)) {
      for (const m of y.sourcesMeta) if (m && typeof m.url === 'string') metaByUrl.set(m.url, m)
    }
    const list: SourceItem[] = []
    if (Array.isArray(src.rss)) {
      for (const u of src.rss) {
        if (typeof u !== 'string' || !u.trim()) continue
        const prev = sources.value.list.find(s => s.url === u)
        const meta = metaByUrl.get(u) ?? {}
        // La config du daemon fait foi sur fiabilité/biais/images/actif : le
        // localStorage (éventuellement périmé) ne doit JAMAIS les écraser.
        // Seul l'id est conservé pour rester stable côté studio.
        list.push({
          id: prev?.id ?? uid(),
          url: u,
          trust: meta.trust === 'high' || meta.trust === 'medium' || meta.trust === 'low'
            ? meta.trust
            : (prev?.trust ?? detectTrust(u)),
          bias: typeof meta.bias === 'string' && BIAS_VALUES.includes(meta.bias)
            ? meta.bias
            : (prev?.bias ?? 'Indépendant'),
          allowImages: meta.allowImages !== undefined ? meta.allowImages : (prev?.allowImages ?? true),
          active: meta.active !== undefined ? meta.active : (prev?.active ?? true),
        })
      }
    }
    if (list.length > 0) sources.value.list = list
    sources.value.lookbackHours = numOr(ing.timeWindowHours, sources.value.lookbackHours)
    sources.value.maxArticlesPerScan = numOr(ing.maxArticlesPerScan, sources.value.maxArticlesPerScan)
    sources.value.concurrency = numOr(ing.concurrency, sources.value.concurrency)

    // Filtres
    const dedup = isObj(y.dedup) ? y.dedup : {}
    filtres.value = {
      ...filtres.value,
      seuilRessemblance: pctOf(dedup.similarityThreshold, filtres.value.seuilRessemblance),
      fenetreDoublonsHeures: numOr(dedup.lookbackHours, filtres.value.fenetreDoublonsHeures),
      ...(isObj(y.filters) ? {
        motsCles: (Array.isArray(y.filters.keywords) ? y.filters.keywords : []).join(', '),
        motsInterdits: (Array.isArray(y.filters.bannedKeywords) ? y.filters.bannedKeywords : []).join(', '),
        imagesAutorisees: boolOr(y.filters.allowSourceImages, filtres.value.imagesAutorisees),
      } : {}),
    }

    // Écriture
    const research = isObj(y.research) ? y.research : {}
    const orchestrator = isObj(y.orchestrator) ? y.orchestrator : {}
    const editorial = isObj(y.editorial) ? y.editorial : {}
    ecriture.value = {
      ...ecriture.value,
      modeleRapide: sOr(research.aiModelFlash, ecriture.value.modeleRapide),
      modeleRedaction: sOr(editorial.aiModelPro, sOr(research.aiModelDecrypt, ecriture.value.modeleRedaction)),
      modeleOrchestrateur: sOr(orchestrator.aiModel, ecriture.value.modeleOrchestrateur),
      thinkingRapide: numOr(research.thinkingBudget, ecriture.value.thinkingRapide),
      thinkingOrchestrateur: numOr(orchestrator.thinkingBudget, ecriture.value.thinkingOrchestrateur),
      maxSujetsOrchestrateur: numOr(orchestrator.maxItemsPerCycle, ecriture.value.maxSujetsOrchestrateur),
      tachesEnMemeTempsRapide: numOr(research.maxConcurrentTasks, ecriture.value.tachesEnMemeTempsRapide),
      tachesEnMemeTempsRedaction: numOr(editorial.maxConcurrentTasks, ecriture.value.tachesEnMemeTempsRedaction),
      scoreMini: numOr(research.scoreThreshold, ecriture.value.scoreMini),
      personaName: sOr(editorial.personaName, 'Le Mécanicien'),
      thinkingBudget: numOr(editorial.thinkingBudget, ecriture.value.thinkingBudget),
      thinkingLevel: (editorial.thinkingLevel === 'low' || editorial.thinkingLevel === 'medium' || editorial.thinkingLevel === 'high')
        ? editorial.thinkingLevel
        : '',
      consigneTri: sOr(research.systemPrompt, ecriture.value.consigneTri),
      criteresRejet: sOr(research.rejectCriteria, ecriture.value.criteresRejet),
      identite: sOr(editorial.baseIdentity, ecriture.value.identite),
      mission: sOr(editorial.researchMission, ecriture.value.mission),
      vocabulaire: sOr(editorial.vocabularyRules, ecriture.value.vocabulaire),
      consignesImages: sOr(editorial.imageRules, ecriture.value.consignesImages),
      consigneGlobale: sOr(editorial.customModifier, sOr(research.customPromptModifier, ecriture.value.consigneGlobale)),
      // Recherche web globale + modèles par format + grand prompt éditorial
      webSearchEnabled: boolOr(research.webSearchEnabled, boolOr(research.googleSearchBreaking, boolOr(research.googleSearchStandard, boolOr(research.googleSearchDecrypt, ecriture.value.webSearchEnabled)))),
      modeleParFormat: normalizeModelByFormat(editorial.modelByFormat, legacyModels(editorial), ecriture.value.modeleParFormat),
      promptEditorial: sOr(editorial.aiPrompt, ecriture.value.promptEditorial),
      // Mémoire éditoriale (Palier 1)
      memoireActivee: boolOr(isObj(y.memory) ? y.memory.enabled : undefined, ecriture.value.memoireActivee),
      memoireJours: numOr(isObj(y.memory) ? y.memory.windowDays : undefined, ecriture.value.memoireJours),
    }
    if (Array.isArray(y.modelRegistry) && y.modelRegistry.length > 0) {
      modelRegistry.value = normalizeRegistry(y.modelRegistry)
    }

    // Formats — les 5 rubriques de l'ancienne DB restent TOUJOURS présentes
    // avec leurs instructions/exemples/schéma (factory) ; un champ vide dans
    // la config sauvegardée retombe sur le template au lieu de l'effacer.
    if (Array.isArray(y.formats)) {
      formats.value = mergeFormats(y.formats)
    }

    // Partage + matrice
    const pub = isObj(y.publisher) ? y.publisher : {}
    partage.value = {
      ...partage.value,
      discord: boolOr(pub.enableDiscord, partage.value.discord),
      qoe: boolOr(pub.enableQoe, partage.value.qoe),
      x: boolOr(pub.enableX, partage.value.x),
      bluesky: boolOr(pub.enableBluesky, partage.value.bluesky),
      mastodon: boolOr(pub.enableMastodon, partage.value.mastodon),
      discordTestMode: boolOr(pub.discordTestMode, partage.value.discordTestMode),
      discordMode: sOr(pub.discordPublishMode, partage.value.discordMode) as 'DIRECT' | 'SCHEDULED',
      qoeMode: sOr(pub.qoePublishMode, partage.value.qoeMode) as 'DIRECT' | 'SCHEDULED',
      xMode: sOr(pub.xPublishMode, partage.value.xMode) as 'DIRECT' | 'SCHEDULED',
      blueskyMode: sOr(pub.blueskyPublishMode, partage.value.blueskyMode) as 'DIRECT' | 'SCHEDULED',
      mastodonMode: sOr(pub.mastodonPublishMode, partage.value.mastodonMode) as 'DIRECT' | 'SCHEDULED',
      delaiMini: numOr(pub.minDelayMinutes, partage.value.delaiMini),
      delaiMaxi: numOr(pub.maxDelayMinutes, partage.value.delaiMaxi),
      auto: boolOr(pub.enableAutoPublish, partage.value.auto),
      quietHoursEnabled: boolOr(pub.quietHoursEnabled, partage.value.quietHoursEnabled),
      quietHoursStart: numOr(pub.quietHoursStart, partage.value.quietHoursStart),
      quietHoursEnd: numOr(pub.quietHoursEnd, partage.value.quietHoursEnd),
    }
    if (isObj(pub.targetsByType)) {
      matrix.value = defaultMatrix()
      for (const f of formats.value) {
        const t = pub.targetsByType[f.id]
        if (isObj(t)) {
          matrix.value[f.id] = {
            qoe: t.qoe !== false,
            discord: t.discord !== false,
            x: t.x === true,
            bluesky: t.bluesky === true,
            mastodon: t.mastodon === true,
          }
        }
      }
    }

    // Planning
    const sched = isObj(y.scheduling) ? y.scheduling : {}
    planning.value = normalizePlanning({
      mode: sched.mode,
      intervalleMinutes: sched.scrapingIntervalMinutes,
      timezone: sched.timezone,
      weeklySlots: Array.isArray(sched.weeklySlots) ? sched.weeklySlots : undefined,
      publishOffsetMinutes: sched.publishOffsetMinutes,
      activeFrom: sched.activeFrom,
      activeUntil: sched.activeUntil,
    })

    // Media / vidéo / système
    const med = isObj(y.media) ? y.media : {}
    media.value = {
      ...media.value,
      overlayEnabled: boolOr(med.overlayEnabled, media.value.overlayEnabled),
      overlayOpacity: pctOf(med.overlayOpacity, media.value.overlayOpacity),
      boxScale169: pctOf(med.boxScale169, media.value.boxScale169),
      boxScale11: pctOf(med.boxScale11, media.value.boxScale11),
    }
    const sys = isObj(y.system) ? y.system : {}
    systeme.value = {
      ...systeme.value,
      niveauLogs: sOr(sys.logLevel, systeme.value.niveauLogs),
      garderLogsJours: numOr(sys.logRetentionDays, systeme.value.garderLogsJours),
      miroirLogs: boolOr(sys.logMirrorEnabled, systeme.value.miroirLogs),
      maintenanceMode: boolOr(sys.maintenanceMode, systeme.value.maintenanceMode),
      maintenanceMessage: sOr(sys.maintenanceMessage, systeme.value.maintenanceMessage),
      popupEnabled: boolOr(sys.popupEnabled, systeme.value.popupEnabled),
      popupTitle: sOr(sys.popupTitle, systeme.value.popupTitle),
      popupText: sOr(sys.popupText, systeme.value.popupText),
      popupLinkLabel: sOr(sys.popupLinkLabel, systeme.value.popupLinkLabel),
      popupLinkUrl: sOr(sys.popupLinkUrl, systeme.value.popupLinkUrl),
    }

    // Atelier (nœuds actifs depuis pipeline.graphJson)
    if (isObj(y.pipeline) && typeof y.pipeline.graphJson === 'string' && y.pipeline.graphJson.trim()) {
      try {
        const g = JSON.parse(y.pipeline.graphJson)
        if (Array.isArray(g.nodes)) {
          const enabledByType: Record<string, boolean> = {}
          for (const n of g.nodes) if (n && typeof n.type === 'string') enabledByType[n.type] = n.enabled !== false
          // Réconciliation : on part de la liste CANONIQUE des nœuds (l'ordre
          // fait foi pour le graphe) puis on applique l'état du graphe daemon.
          // Un nœud absent du store (localStorage périmé qui l'a amputé) est
          // RÉ-AJOUTÉ à sa position — on ne peut jamais repousser un graphe
          // tronqué ou réordonné vers config.yaml.
          const merged = atelierDefaults.map(n => {
            const e = enabledByType[n.type]
            return e === undefined ? n : { ...n, enabled: e }
          })
          for (const type of Object.keys(enabledByType)) {
            if (!merged.some(n => n.type === type)) {
              merged.push({ type, label: type, enabled: enabledByType[type], desc: '', order: merged.length + 1 })
            }
          }
          atelier.value = merged
        }
      } catch { /* graphe corrompu → on garde l'existant */ }
    }
  }

  // ── Chargement robuste : on ne fait JAMAIS confiance au localStorage. ──
  // Une config d'une ancienne version (forme différente) doit retomber sur les
  // défauts au lieu de faire planter les vues (pages blanches).
  function isObj(v: unknown): v is Record<string, any> {
    return typeof v === 'object' && v !== null && !Array.isArray(v)
  }
  // Merge d'un objet plat : chaque clé manquante côté saved retombe sur le défaut.
  function pick<T extends Record<string, any>>(def: T, saved: unknown): T {
    const out: Record<string, any> = { ...def }
    if (isObj(saved)) for (const k of Object.keys(def)) if (saved[k] !== undefined) out[k] = saved[k]
    return out as T
  }
  // Variante pour la section Écriture : une chaîne VIDE ne doit JAMAIS écraser
  // le défaut — les blocs de prompts (identité, tri…) ont pour convention
  // « vide = texte par défaut du code » (c'était le comportement de l'ancienne
  // DB, où tous les ai_prompt_* étaient vides). Une vieille config ne peut
  // donc plus vider les blocs par accident.
  function pickEcriture<T extends Record<string, any>>(def: T, saved: unknown): T {
    const out: Record<string, any> = { ...def }
    if (!isObj(saved)) return out as T
    for (const k of Object.keys(def)) {
      const v = saved[k]
      if (v === undefined) continue
      if (typeof v === 'string' && v.trim() === '') continue
      out[k] = v
    }
    return out as T
  }
  function normalizeAtelier(saved: unknown) {
    // On part de la liste canonique : un localStorage qui a amputé ou réordonné
    // les nœuds (ancienne version, édition manuelle…) ne peut ni en supprimer
    // ni changer l'ordre du pipeline — chaque nœud manquant revient à sa place.
    const def = atelierDefaults
    if (!Array.isArray(saved) || saved.length === 0) return def.map(n => ({ ...n }))
    const byType = new Map(def.map(n => [n.type, n]))
    const out = saved
      .filter((n: any) => n && typeof n.type === 'string' && byType.has(n.type))
      .map((n: any) => {
        const d = byType.get(n.type)!
        return {
          type: n.type,
          label: typeof n.label === 'string' ? n.label : d.label,
          enabled: n.enabled !== false,
          desc: typeof n.desc === 'string' ? n.desc : d.desc,
          order: typeof n.order === 'number' ? n.order : d.order,
        }
      })
    for (const d of def) if (!out.some(n => n.type === d.type)) out.push({ ...d })
    return out
  }
  // Les 4 anciens formats par défaut (avant le portage de l'ancienne DB) :
  // ils sont remplacés par les 5 rubriques factory, sans consigne à migrer.
  const LEGACY_DEFAULT_FORMAT_IDS = ['ALERTE_INFO', 'FAIT_DU_JOUR', 'A_VENIR']
  function mergeFormats(saved: unknown): FormatItem[] {
    // On part TOUJOURS des 5 rubriques de l'ancienne DB (factory) : instructions
    // de format + exemples few-shot + schéma de sortie. C'est le défaut.
    const out: FormatItem[] = FACTORY_FORMATS.map(x => ({ ...x, actif: true, exemples: [...x.exemples] }))
    if (!Array.isArray(saved)) return out
    const byId = new Map<string, any>()
    for (const f of saved) {
      if (f && typeof f === 'object' && typeof f.id === 'string' && !LEGACY_DEFAULT_FORMAT_IDS.includes(f.id)) byId.set(f.id, f)
    }
    // 1) Les rubriques factory : un champ vide dans la config sauvegardée
    //    retombe sur le template (jamais d'instructions effacées par une
    //    vieille config ou un localStorage périmé).
    for (const base of out) {
      const s = byId.get(base.id)
      if (!s) continue
      base.nom = typeof s.nom === 'string' && s.nom ? s.nom : base.nom
      base.actif = s.actif !== false
      base.couleur = typeof s.couleur === 'string' && s.couleur ? s.couleur : base.couleur
      base.description = typeof s.description === 'string' && s.description ? s.description : base.description
      base.consigne = typeof s.consigne === 'string' && s.consigne ? s.consigne : base.consigne
      base.exemples = Array.isArray(s.exemples) && s.exemples.length > 0 ? s.exemples.filter((e: any) => typeof e === 'string') : base.exemples
      base.schema = typeof s.schema === 'string' && s.schema ? s.schema : base.schema
      byId.delete(base.id)
    }
    // 2) Les formats créés par l'utilisateur (ids hors factory) sont gardés.
    for (const [, s] of byId) {
      out.push({
        id: s.id,
        nom: typeof s.nom === 'string' && s.nom ? s.nom : 'Format',
        actif: s.actif !== false,
        couleur: typeof s.couleur === 'string' && s.couleur ? s.couleur : '#3ecf8e',
        description: typeof s.description === 'string' ? s.description : '',
        consigne: typeof s.consigne === 'string' ? s.consigne : '',
        exemples: Array.isArray(s.exemples) ? s.exemples.filter((e: any) => typeof e === 'string') : [],
        schema: typeof s.schema === 'string' ? s.schema : '',
      })
    }
    return out
  }
  function normalizeFormats(saved: unknown) { return mergeFormats(saved) }
  function normalizeSources(saved: unknown) {
    const def = sources.value
    const out: any = { ...def }
    if (isObj(saved)) {
      for (const k of ['lookbackHours', 'maxArticlesPerScan', 'concurrency'])
        if (saved[k] !== undefined) out[k] = saved[k]
      if (Array.isArray(saved.list) && saved.list.length > 0) {
        out.list = saved.list
          .filter((s: any) => s && typeof s.url === 'string')
          .map((s: any) => ({
            id: typeof s.id === 'string' ? s.id : uid(),
            url: s.url,
            trust: s.trust === 'high' || s.trust === 'medium' || s.trust === 'low' ? s.trust : detectTrust(s.url),
            bias: typeof s.bias === 'string' && BIAS_VALUES.includes(s.bias) ? s.bias : 'Indépendant',
            allowImages: s.allowImages !== false,
            active: s.active !== false,
          }))
      } else if (typeof saved.rss === 'string' && saved.rss.trim()) {
        // Migration v1 → v2 : l'ancienne clé `rss` (textarea) devient la liste structurée
        out.list = saved.rss.split('\n').map((u: string) => u.trim()).filter(Boolean)
          .map((url: string) => ({ id: uid(), url, trust: detectTrust(url), bias: 'Indépendant', allowImages: true, active: true }))
      }
    }
    return out
  }
  function normalizePlanning(saved: unknown) {
    const def = planning.value
    let weeklySlots = def.weeklySlots
    let mode = def.mode
    let intervalleMinutes = def.intervalleMinutes
    let timezone = def.timezone
    let publishOffsetMinutes = def.publishOffsetMinutes
    let activeFrom = def.activeFrom
    let activeUntil = def.activeUntil
    if (isObj(saved)) {
      if (saved.mode === 'pulse' || saved.mode === 'calendar' || saved.mode === 'hybrid') mode = saved.mode
      if (typeof saved.intervalleMinutes === 'number') intervalleMinutes = saved.intervalleMinutes
      if (typeof saved.timezone === 'string') timezone = saved.timezone
      if (typeof saved.publishOffsetMinutes === 'number' && saved.publishOffsetMinutes >= 0) publishOffsetMinutes = saved.publishOffsetMinutes
      if (typeof saved.activeFrom === 'string') activeFrom = saved.activeFrom
      if (typeof saved.activeUntil === 'string') activeUntil = saved.activeUntil
      if (Array.isArray(saved.weeklySlots)) {
        weeklySlots = saved.weeklySlots
          .filter((s: any) => s && typeof s === 'object' && DAYS.includes(s.day) && typeof s.time === 'string')
          .map((s: any) => {
            const slot: WeeklySlot = { day: s.day, time: s.time }
            if (s.week === 'A' || s.week === 'B') slot.week = s.week
            if (typeof s.publish === 'string' && s.publish.trim()) slot.publish = s.publish.trim()
            return slot
          })
      } else if (Array.isArray(saved.times)) {
        // Ancienne forme : `times: ['20:08']` = tous les jours à ces heures
        const times = saved.times.filter((t: any) => typeof t === 'string' && t.trim())
        weeklySlots = times.flatMap((t: string) => DAYS.map(d => ({ day: d, time: t })))
      }
    }
    return { mode, intervalleMinutes, timezone, weeklySlots, publishOffsetMinutes, activeFrom, activeUntil }
  }
  function load() {
    hydrating.value = true
    // Migration : l'ancienne clé « labo-config-v2 » devient « studio-config-v2 »
    // (renommage du cockpit labo → studio) — on récupère la config locale existante.
    let raw = localStorage.getItem('studio-config-v2')
    if (!raw) {
      const legacy = localStorage.getItem('labo-config-v2')
      if (legacy) {
        localStorage.setItem('studio-config-v2', legacy)
        localStorage.removeItem('labo-config-v2')
        raw = legacy
      }
    }
    if (raw) {
      try {
        const o = JSON.parse(raw)
        if (o && typeof o === 'object') {
          atelier.value = normalizeAtelier(o.atelier)
          positions.value = isObj(o.positions) ? o.positions : {}
          sources.value = normalizeSources(o.sources)
          filtres.value = pick(filtres.value, o.filtres)
          ecriture.value = pickEcriture(ecriture.value, o.ecriture)
          formats.value = normalizeFormats(o.formats)
          partage.value = pick(partage.value, o.partage)
          planning.value = normalizePlanning(o.planning)
          media.value = pick(media.value, o.media)
          systeme.value = pick(systeme.value, o.systeme)
          matrix.value = normalizeMatrix(o.matrix)
          modelRegistry.value = normalizeRegistry(o.modelRegistry)
        }
      } catch { /* config illisible → on garde les défauts, pas de page blanche */ }
    }
    hydrating.value = false
    normalizeModelFields()
    baseline = stateSnapshot()
    persistLocal() // réécrit la config normalisée → le localStorage est guéri pour la suite
  }
  load()

  function persistLocal() {
    // Note : les secrets ne sont jamais écrits ici — uniquement .secrets.yaml via le daemon.
    localStorage.setItem('studio-config-v2', JSON.stringify({
      atelier: atelier.value, positions: positions.value,
      sources: sources.value, filtres: filtres.value,
      ecriture: ecriture.value, formats: formats.value, partage: partage.value,
      planning: planning.value, media: media.value,
      systeme: systeme.value, matrix: matrix.value, modelRegistry: modelRegistry.value,
    }))
  }

  // Sauvegarde complète : localStorage (backup local) + config.yaml + secrets via le daemon.
  async function save() {
    saveState.value = 'saving'
    dirty.value = false
    persistLocal()
    await pushToDaemon()
    await pushSecretsToDaemon()
    lastSavedAt.value = new Date()
    if (apiError.value) {
      // Daemon injoignable : rien n'est perdu (localStorage OK), la config.yaml
      // sera rattrapée automatiquement dès que le daemon répond.
      configPending.value = true
      saveState.value = 'error'
    } else {
      configPending.value = false
      saveState.value = 'saved'
    }
  }

  // Rattrapage automatique : tant qu'une sauvegarde est en attente, on retente
  // un push toutes les 15 s — dès que le daemon revient, la config.yaml est à jour.
  setInterval(async () => {
    if (!configPending.value) return
    await pushToDaemon()
    if (!apiError.value) {
      configPending.value = false
      lastSavedAt.value = new Date()
      saveState.value = 'saved'
    }
  }, 15_000)

  // Pousse la config vers le daemon → écrit daemon/config/config.yaml.
  async function pushToDaemon() {
    try {
      const res = await api('/api/config', {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(toYamlConfig()),
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const text = await res.text()
      if (text) JSON.parse(text)
      apiOk.value = true
      apiError.value = null
    } catch (e: any) {
      apiOk.value = false
      apiError.value = e?.message || String(e)
      console.warn('[studio] config non envoyée au daemon :', apiError.value)
    }
  }

  // ── Secrets plateformes → daemon/config/.secrets.yaml (jamais dans git) ──
  async function loadSecretsFromDaemon() {
    try {
      const res = await api('/api/secrets')
      if (!res.ok) return
      const text = await res.text()
      if (!text) return
      const y = JSON.parse(text)
      if (isObj(y) && isObj(y.publisher)) {
        const s = y.publisher
        for (const k of Object.keys(secrets.value)) if (typeof s[k] === 'string') (secrets.value as any)[k] = s[k]
      }
    } catch { /* daemon down → champs secrets vides */ }
  }
  async function pushSecretsToDaemon() {
    try {
      const res = await api('/api/secrets', {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ publisher: secrets.value }),
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const text = await res.text()
      if (text) JSON.parse(text)
    } catch (e: any) {
      console.warn('[studio] secrets non envoyés au daemon :', e?.message || e)
    }
  }

  // Au démarrage : si le daemon répond, sa config.yaml fait foi sur le localStorage.
  async function loadFromDaemon() {
    loadsInFlight++
    hydrating.value = true
    await loadPipelines()
    try {
      const res = await api('/api/config')
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const text = await res.text()
      if (text) {
        const y = JSON.parse(text)
        applyFromYaml(y)
      }
      apiOk.value = true
      apiError.value = null
    } catch (e: any) {
      apiOk.value = false
      apiError.value = e?.message || String(e)
    }
    normalizeModelFields()
    baseline = stateSnapshot()
    persistLocal()
    loadsInFlight--
    if (loadsInFlight === 0) {
      hydrating.value = false
      // Fin d'hydratation : si l'état final est identique au baseline, tout
      // signal « sale » ne peut venir que d'une détection transitoire (le
      // watcher profond a comparé le localStorage périmé au daemon pendant le
      // chargement) — on le neutralise pour que l'autosave ne pousse JAMAIS
      // l'état du localStorage vers config.yaml au chargement.
      // Si l'état diffère encore (vraie édition pendant le chargement), on
      // laisse l'autosave faire son travail.
      if (stateSnapshot() === baseline) {
        dirty.value = false
        if (saveTimer) { clearTimeout(saveTimer); saveTimer = null }
        configPending.value = false
      }
    }
    await loadSecretsFromDaemon()
    await loadSourceHealth()
  }
  loadFromDaemon()

  // Autosave debouncé : toute modification d'une vue déclenche la sauvegarde
  // (localStorage + config.yaml via le daemon) sans bouton à cliquer.
  // Garde-fou : jamais pendant une hydration (le chargement fait foi).
  watch(dirty, (d) => {
    if (!d || hydrating.value) return
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => { save() }, 600)
  })

  // Watcher profond : rattrape les v-model directs qui n'appellent pas
  // markDirty() — TOUT changement d'état est détecté et marqué à sauver,
  // donc rien ne se perd même sans bouton « Enregistrer ».
  watch([atelier, positions, sources, filtres, ecriture, formats, partage, planning, media, systeme, matrix, modelRegistry], () => {
    if (hydrating.value) return
    const s = stateSnapshot()
    if (s !== baseline) {
      baseline = s
      dirty.value = true
    }
  }, { deep: true })
  baseline = stateSnapshot()

  return {
    atelier, positions, sources, filtres, ecriture, formats,
    partage, planning, media, systeme, matrix, modelRegistry, secrets,
    sourceHealth, dirty, markDirty, save, saveState, lastSavedAt, apiOk, apiError, loadFromDaemon,
    pushSecretsToDaemon, loadSourceHealth, configPending,
    pipelines, activePipelineId, activePipeline, switchPipeline, loadPipelines,
  }
})
