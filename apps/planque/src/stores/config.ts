import { defineStore } from 'pinia'
import { ref, computed, watch } from 'vue'
import { toast } from 'vue-sonner'
import { api, setApiBase, pipelineApiBase } from '../lib/api'
import { FACTORY_PROMPTS, FACTORY_FORMATS } from './factory'
import {
  ATELIER_DEFAULTS,
  DAYS,
  DEFAULT_MODEL_REGISTRY,
  DEFAULT_PIPELINES,
  defaultSources,
  type FormatItem,
  type PipelineInfo,
  type WeeklySlot,
} from './config/types'
import {
  applyYamlToState,
  defaultMatrixFor,
  isObj,
  serializeToYamlConfig,
  type ConfigStateRefs,
} from './config/yamlCodec'

export {
  BIAS_VALUES,
  detectTrust,
  hostOf,
  type FormatItem,
  type PipelineInfo,
  type SourceItem,
  type WeeklySlot,
} from './config/types'

export const useConfigStore = defineStore('config', () => {
  // ── Pipelines (registre multi-instances) ──
  const pipelines = ref<PipelineInfo[]>([...DEFAULT_PIPELINES])
  const activePipelineId = ref(localStorage.getItem('studio-active-pipeline') ?? 'principal')
  const activePipeline = computed(
    () => pipelines.value.find(p => p.id === activePipelineId.value) ?? pipelines.value[0] ?? DEFAULT_PIPELINES[0],
  )

  async function loadPipelines() {
    try {
      const res = await api('/api/pipelines')
      if (!res.ok) return
      const y = await res.json()
      if (!Array.isArray(y?.data) || y.data.length === 0) return
      const valid = y.data.filter((p: any) => p && typeof p.id === 'string')
      if (valid.length > 0) pipelines.value = valid
      if (pipelines.value.length && !pipelines.value.some(p => p.id === activePipelineId.value)) {
        activePipelineId.value = pipelines.value[0].id
      }
      const active = pipelines.value.find(p => p.id === activePipelineId.value)
      if (active) setApiBase(pipelineApiBase(active.port))
    } catch { /* daemon down → fallback sur les pipelines par défaut */ }
  }

  async function switchPipeline(id: string) {
    const p = pipelines.value.find(x => x.id === id)
    if (!p || p.id === activePipelineId.value) return
    activePipelineId.value = p.id
    localStorage.setItem('studio-active-pipeline', p.id)
    setApiBase(pipelineApiBase(p.port))
    await loadFromDaemon()
    await loadSourceHealth()
  }

  // ── État principal ──
  const atelier = ref(ATELIER_DEFAULTS.map(n => ({ ...n })))
  const positions = ref<Record<string, { x: number; y: number }>>({})

  const sources = ref({
    list: defaultSources(),
    lookbackHours: 10,
    maxArticlesPerScan: 20,
    concurrency: 5,
  })

  const filtres = ref({
    motsCles: '',
    motsInterdits: '',
    seuilRessemblance: 65,
    fenetreDoublonsHeures: 10,
    imagesAutorisees: true,
  })

  const ecriture = ref({
    modeleRapide: 'Gemini Decision 2',
    modeleRedaction: 'Gemini 4 Hydrogen',
    modeleOrchestrateur: 'Gemini 4 Hydrogen',
    thinkingRapide: 2048,
    thinkingOrchestrateur: 2048,
    thinkingLevel: 'low' as '' | 'low' | 'medium' | 'high',
    maxSujetsOrchestrateur: 50,
    tachesEnMemeTempsRapide: 5,
    tachesEnMemeTempsRedaction: 3,
    scoreMini: 65,
    webSearchEnabled: true,
    modeleParFormat: {
      FLASH: 'Gemini 4 Hydrogen',
      CITATION: 'Gemini 4 Hydrogen',
      ALERTE: 'Gemini 4 Hydrogen',
      DECRYPTAGE: 'Gemini 4 Hydrogen',
      INFO: 'Gemini 4 Hydrogen',
    } as Record<string, string>,
    promptEditorial: '',
    personaName: 'Le Mécanicien',
    consigneTri: FACTORY_PROMPTS.consigneTri,
    criteresRejet: FACTORY_PROMPTS.criteresRejet,
    identite: FACTORY_PROMPTS.identite,
    mission: FACTORY_PROMPTS.mission,
    vocabulaire: FACTORY_PROMPTS.vocabulaire,
    consignesImages: FACTORY_PROMPTS.consignesImages,
    thinkingBudget: 16384,
    memoireActivee: true,
    memoireJours: 30,
    consigneGlobale: '',
  })

  const modelRegistry = ref<{ label: string; value: string }[]>(DEFAULT_MODEL_REGISTRY.map(m => ({ ...m })))
  const formats = ref<FormatItem[]>(FACTORY_FORMATS.map(x => ({ ...x, actif: true, exemples: [...x.exemples] })))

  const partage = ref({
    discord: true,
    qoe: true,
    x: false,
    bluesky: false,
    mastodon: false,
    socialMinScore: 75,
    discordMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    qoeMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    xMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    blueskyMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    mastodonMode: 'DIRECT' as 'DIRECT' | 'SCHEDULED',
    delaiMini: 1,
    delaiMaxi: 2,
    auto: false,
    autoApprove: true,
    quietHoursEnabled: true,
    quietHoursStart: 0,
    quietHoursEnd: 8,
    discordTestMode: true,
  })

  const secrets = ref({
    discordWebhookUrl: '',
    xApiKey: '', xApiSecret: '', xAccessToken: '', xAccessSecret: '',
    blueskyIdentifier: '', blueskyAppPassword: '',
    mastodonInstanceUrl: '', mastodonAccessToken: '',
    qoeApiKey: '', qoePublicationId: '', qoeBaseUrl: 'https://api.qoe.fi/v1',
    geminiApiKey: '',
    vertexServiceAccount: '', vertexRegion: 'global',
    googleCseApiKey: '', googleCseId: '',
  })

  const planning = ref({
    mode: 'calendar' as 'pulse' | 'calendar' | 'hybrid',
    intervalleMinutes: 6,
    timezone: 'Europe/Paris',
    weeklySlots: DAYS.map(d => ({ day: d, time: '20:08' })) as WeeklySlot[],
    publishOffsetMinutes: 30,
    activeFrom: '',
    activeUntil: '',
  })

  const media = ref({
    overlayEnabled: true,
    overlayOpacity: 50,
    boxScale169: 78,
    boxScale11: 78,
  })

  const systeme = ref({
    niveauLogs: 'INFO',
    garderLogsJours: 7,
    miroirLogs: true,
    maintenanceMode: false,
    maintenanceMessage: 'L’Assez fait peau neuve. Nous revenons dans quelques instants.',
    popupEnabled: false,
    popupTitle: 'Soutenez L’Assez !',
    popupText: 'Votre média indépendant a besoin de vous pour continuer ses enquêtes sans concession. Soutenez-nous par un don.',
    popupLinkLabel: 'Faire un don',
    popupLinkUrl: '/soutenir',
  })

  const matrix = ref<Record<string, Record<string, boolean>>>(defaultMatrixFor(formats.value))

  // ── État de sauvegarde & synchronisation daemon ──
  const saveState = ref<'clean' | 'saving' | 'saved' | 'error'>('clean')
  const lastSavedAt = ref<Date | null>(null)
  const configPending = ref(false)
  const configRevision = ref<string | null>(null)
  const hydrating = ref(false)
  const dirty = ref(false)
  const apiOk = ref(false)
  const apiError = ref<string | null>(null)
  const sourceHealth = ref<Record<string, {
    url: string; type: string; source_name: string
    consecutive_failures: number; last_status: string; last_error: string
    status: 'HEALTHY' | 'DEGRADED' | 'DISABLED'; last_ok_at: string; last_check_at: string
    last_http_status?: number; http_status?: number; cache_hit?: boolean
  }>>({})

  let baseline = ''
  let loadsInFlight = 0

  function normalizeETag(raw: string | null): string | null {
    if (!raw) return null
    const cleaned = raw.trim().replace(/^[wW]\//, '').trim().replace(/^"|"$/g, '').replace(/-(zstd|gzip|br|deflate)$/i, '')
    return cleaned ? `"${cleaned}"` : null
  }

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

  function stateSnapshot() {
    return JSON.stringify([
      atelier.value, positions.value, sources.value, filtres.value, ecriture.value,
      formats.value, partage.value, planning.value, media.value,
      systeme.value, matrix.value, modelRegistry.value,
    ])
  }

  function markDirty() { dirty.value = true }

  function currentRefs(): ConfigStateRefs {
    return {
      atelier: atelier.value,
      sources: sources.value,
      filtres: filtres.value,
      ecriture: ecriture.value,
      formats: formats.value,
      partage: partage.value,
      planning: planning.value,
      media: media.value,
      systeme: systeme.value,
      matrix: matrix.value,
      modelRegistry: modelRegistry.value,
    }
  }

  function assignRefs(next: ConfigStateRefs) {
    atelier.value = next.atelier
    sources.value = next.sources
    filtres.value = next.filtres
    ecriture.value = next.ecriture
    formats.value = next.formats
    partage.value = next.partage
    planning.value = next.planning
    media.value = next.media
    systeme.value = next.systeme
    matrix.value = next.matrix
    modelRegistry.value = next.modelRegistry
  }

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
    } catch { /* daemon down → santé inconnue */ }
  }

  async function pushToDaemon() {
    try {
      const headers: Record<string, string> = { 'Content-Type': 'application/json' }
      if (configRevision.value) headers['If-Match'] = configRevision.value
      const res = await api('/api/config', {
        method: 'PATCH',
        headers,
        body: JSON.stringify(serializeToYamlConfig(currentRefs(), modelValueOf)),
      })
      if (res.status === 412) {
        apiError.value = 'La configuration a été modifiée ailleurs — rechargement depuis le serveur.'
        toast.error(apiError.value)
        await loadFromDaemon()
        return
      }
      if (!res.ok) {
        let msg = `HTTP ${res.status}`
        try {
          const errBody = await res.json()
          if (errBody?.error) msg = errBody.error
        } catch { /* ignore */ }
        throw new Error(msg)
      }
      const nextRev = normalizeETag(res.headers.get('ETag'))
      if (nextRev) configRevision.value = nextRev
      const text = await res.text()
      if (text) JSON.parse(text)
      apiOk.value = true
      apiError.value = null
    } catch (e: any) {
      apiOk.value = false
      apiError.value = e?.message || String(e)
      toast.error(`Sauvegarde impossible : ${apiError.value}`)
      console.warn('[studio] config non envoyée au daemon :', apiError.value)
    }
  }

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
    } catch { /* daemon down */ }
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

  async function save() {
    if (!apiOk.value && !configRevision.value) {
      saveState.value = 'error'
      configPending.value = false
      return
    }
    saveState.value = 'saving'
    dirty.value = false
    await pushToDaemon()
    await pushSecretsToDaemon()
    lastSavedAt.value = new Date()
    configPending.value = false
    if (apiError.value) {
      saveState.value = 'error'
    } else {
      baseline = stateSnapshot()
      dirty.value = false
      saveState.value = 'saved'
      toast.success('Configuration enregistrée')
    }
  }

  async function discardChanges() {
    await loadFromDaemon()
    dirty.value = false
    saveState.value = 'clean'
    toast('Modifications annulées')
  }

  async function loadFromDaemon() {
    loadsInFlight++
    hydrating.value = true
    await loadPipelines()
    try {
      const res = await api('/api/config')
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const etag = normalizeETag(res.headers.get('ETag'))
      if (etag) configRevision.value = etag
      const text = await res.text()
      if (text) {
        const next = currentRefs()
        applyYamlToState(JSON.parse(text), next)
        assignRefs(next)
      }
      apiOk.value = true
      apiError.value = null
    } catch (e: any) {
      apiOk.value = false
      apiError.value = e?.message || String(e)
    }
    normalizeModelFields()
    baseline = stateSnapshot()
    loadsInFlight--
    if (loadsInFlight === 0) {
      hydrating.value = false
      if (stateSnapshot() === baseline) {
        dirty.value = false
        configPending.value = false
      }
    }
    await loadSecretsFromDaemon()
    await loadSourceHealth()
  }

  try {
    localStorage.removeItem('studio-config-v2')
    localStorage.removeItem('labo-config-v2')
  } catch { /* ignore */ }
  normalizeModelFields()
  baseline = stateSnapshot()
  loadFromDaemon()

  watch([atelier, positions, sources, filtres, ecriture, formats, partage, planning, media, systeme, matrix, modelRegistry], () => {
    if (hydrating.value) return
    dirty.value = stateSnapshot() !== baseline
  }, { deep: true })
  baseline = stateSnapshot()

  return {
    atelier, positions, sources, filtres, ecriture, formats,
    partage, planning, media, systeme, matrix, modelRegistry, secrets,
    sourceHealth, dirty, markDirty, save, discardChanges, saveState, lastSavedAt, apiOk, apiError, loadFromDaemon,
    pushSecretsToDaemon, loadSourceHealth, configPending,
    pipelines, activePipelineId, activePipeline, switchPipeline, loadPipelines,
  }
})
