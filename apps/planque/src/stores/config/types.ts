export interface WeeklySlot {
  day: string
  time: string
  week?: 'A' | 'B'
  publish?: string
}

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

export interface AtelierNode {
  type: string
  label: string
  enabled: boolean
  desc: string
  order: number
}

export const BIAS_VALUES = [
  'Extrême-Gauche',
  'Gauche',
  'Centre-Gauche',
  'Centre',
  'Centre-Droit',
  'Droite',
  'Extrême-Droite',
  'Service Public',
  'Indépendant',
]

export const DAYS = ['DIM', 'LUN', 'MAR', 'MER', 'JEU', 'VEN', 'SAM']

export const LEGACY_DEFAULT_FORMAT_IDS = ['ALERTE_INFO', 'FAIT_DU_JOUR', 'A_VENIR']

export const TRUST_KEYWORDS = {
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

export function uid() {
  return Math.random().toString(36).slice(2, 9)
}

export const DEFAULT_RSS = [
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

export function defaultSources(): SourceItem[] {
  return DEFAULT_RSS.map(url => ({
    id: uid(),
    url,
    trust: detectTrust(url),
    bias: 'Indépendant',
    allowImages: true,
    active: true,
  }))
}

export const DEFAULT_PIPELINES: PipelineInfo[] = [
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

export const ATELIER_DEFAULTS: AtelierNode[] = [
  { type: 'ingestion', label: 'Collecte', enabled: true, desc: 'RSS conditionnel HTTP 304 (ETag)', order: 1 },
  { type: 'dedup', label: 'Anti-doublons', enabled: true, desc: 'Embeddings vectoriels + dossiers suivis', order: 2 },
  { type: 'orchestrator', label: 'Orchestrateur', enabled: false, desc: 'Compatibilité legacy (désactivé en v2)', order: 3 },
  { type: 'research', label: 'Tri v2', enabled: true, desc: 'Decision 2 · score calibré (seuil 46)', order: 4 },
  { type: 'editor', label: 'Rédaction', enabled: true, desc: 'Hydrogen → Helium → 3.8 Flash + hygiène', order: 5 },
  { type: 'media', label: 'Image', enabled: true, desc: 'Sourcing multi-sources + banque locale', order: 6 },
]

// Synchronisé avec ModelCatalog backend (daemon/internal/nodes/quota.go).
export const DEFAULT_MODEL_REGISTRY: { label: string; value: string }[] = [
  { label: 'Gemini 4 Hydrogen', value: 'gemini-4-hydrogen' },
  { label: 'Gemini Helium', value: 'gemini-helium' },
  { label: 'Gemini 3.8 Flash', value: 'gemini-3.8-flash' },
  { label: 'Gemini Decision 2', value: 'gemini-decision-2' },
  { label: 'Gemini 3.5 Flash Lite', value: 'gemini-3.5-flash-lite' },
]
