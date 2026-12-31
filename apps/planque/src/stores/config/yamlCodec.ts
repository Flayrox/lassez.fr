import { FACTORY_FORMATS } from '../factory'
import {
  ATELIER_DEFAULTS,
  BIAS_VALUES,
  DAYS,
  LEGACY_DEFAULT_FORMAT_IDS,
  detectTrust,
  uid,
  type AtelierNode,
  type FormatItem,
  type SourceItem,
  type WeeklySlot,
} from './types'

export function isObj(v: unknown): v is Record<string, any> {
  return typeof v === 'object' && v !== null && !Array.isArray(v)
}

export const lines = (s: string) => s.split('\n').map(x => x.trim()).filter(Boolean)
export const round2 = (n: number) => Math.round(n * 100) / 100
export const sOr = (v: any, def: string) => (typeof v === 'string' && v ? v : def)
export const boolOr = (v: any, def: boolean) => (typeof v === 'boolean' ? v : def)
export const numOr = (v: any, def: number) => (typeof v === 'number' ? v : def)
export const pctOf = (v: any, def: number) => (typeof v === 'number' ? Math.round(v * 100) : def)

const LEGACY_SLOT_TO_FORMAT: Record<string, string> = {
  alerte: 'ALERTE',
  standard: 'INFO',
  decrypt: 'DECRYPTAGE',
}

export function legacyModels(editorial: any): Record<string, string> {
  if (!isObj(editorial) || !isObj(editorial.modelByType)) return {}
  const mbt = editorial.modelByType
  const out: Record<string, string> = {}
  for (const [slot, fmtId] of Object.entries(LEGACY_SLOT_TO_FORMAT)) {
    if (typeof mbt[slot] === 'string' && mbt[slot]) out[fmtId] = mbt[slot]
  }
  return out
}

export function normalizeModelByFormat(
  saved: unknown,
  legacy: Record<string, string>,
  def: Record<string, string>,
): Record<string, string> {
  const out: Record<string, string> = { ...def }
  if (isObj(saved)) {
    for (const k of Object.keys(saved)) if (typeof saved[k] === 'string' && saved[k]) out[k] = saved[k]
  } else {
    for (const k of Object.keys(legacy)) if (legacy[k]) out[k] = legacy[k]
  }
  return out
}

export function normalizeRegistry(
  saved: unknown,
  fallback: { label: string; value: string }[],
): { label: string; value: string }[] {
  if (!Array.isArray(saved)) return fallback
  const out = saved
    .filter((m: any) => m && typeof m.label === 'string' && typeof m.value === 'string')
    .map((m: any) => ({ label: m.label, value: m.value }))
  return out.length ? out : fallback
}

export function defaultMatrixFor(formats: FormatItem[]): Record<string, Record<string, boolean>> {
  return Object.fromEntries(
    formats.map(f => [f.id, { qoe: true, discord: f.nom.includes('Alerte'), x: false, bluesky: false, mastodon: false }]),
  )
}

export function mergeFormats(saved: unknown): FormatItem[] {
  const out: FormatItem[] = FACTORY_FORMATS.map(x => ({ ...x, actif: true, exemples: [...x.exemples] }))
  if (!Array.isArray(saved)) return out
  const byId = new Map<string, any>()
  for (const f of saved) {
    if (f && typeof f === 'object' && typeof f.id === 'string' && !LEGACY_DEFAULT_FORMAT_IDS.includes(f.id)) {
      byId.set(f.id, f)
    }
  }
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

export function normalizePlanning(
  saved: unknown,
  def: {
    mode: 'pulse' | 'calendar' | 'hybrid'
    intervalleMinutes: number
    timezone: string
    weeklySlots: WeeklySlot[]
    publishOffsetMinutes: number
    activeFrom: string
    activeUntil: string
  },
) {
  let { mode, intervalleMinutes, timezone, weeklySlots, publishOffsetMinutes, activeFrom, activeUntil } = def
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
      const times = saved.times.filter((t: any) => typeof t === 'string' && t.trim())
      weeklySlots = times.flatMap((t: string) => DAYS.map(d => ({ day: d, time: t })))
    }
  }
  return { mode, intervalleMinutes, timezone, weeklySlots, publishOffsetMinutes, activeFrom, activeUntil }
}

export interface ConfigStateRefs {
  atelier: AtelierNode[]
  sources: { list: SourceItem[]; lookbackHours: number; maxArticlesPerScan: number; concurrency: number }
  filtres: { motsCles: string; motsInterdits: string; seuilRessemblance: number; fenetreDoublonsHeures: number; imagesAutorisees: boolean }
  ecriture: any
  formats: FormatItem[]
  partage: any
  planning: {
    mode: 'pulse' | 'calendar' | 'hybrid'
    intervalleMinutes: number
    timezone: string
    weeklySlots: WeeklySlot[]
    publishOffsetMinutes: number
    activeFrom: string
    activeUntil: string
  }
  media: { overlayEnabled: boolean; overlayOpacity: number; boxScale169: number; boxScale11: number }
  systeme: any
  matrix: Record<string, Record<string, boolean>>
  modelRegistry: { label: string; value: string }[]
}

export function serializeToYamlConfig(s: ConfigStateRefs, modelValueOf: (label: string) => string): Record<string, any> {
  const targetsByType: Record<string, Record<string, boolean>> = {}
  for (const f of s.formats) {
    const m = s.matrix[f.id] ?? {}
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
      timeWindowHours: s.sources.lookbackHours,
      maxArticlesPerScan: s.sources.maxArticlesPerScan,
      concurrency: s.sources.concurrency,
      sources: { rss: s.sources.list.filter(x => x.active).map(x => x.url) },
    },
    sourcesMeta: s.sources.list.map(x => ({
      url: x.url, trust: x.trust, bias: x.bias, allowImages: x.allowImages, active: x.active,
    })),
    dedup: {
      similarityThreshold: round2(s.filtres.seuilRessemblance / 100),
      lookbackHours: s.filtres.fenetreDoublonsHeures,
    },
    filters: {
      keywords: lines(s.filtres.motsCles),
      bannedKeywords: lines(s.filtres.motsInterdits),
      allowSourceImages: s.filtres.imagesAutorisees,
    },
    orchestrator: {
      aiModel: modelValueOf(s.ecriture.modeleOrchestrateur),
      thinkingBudget: s.ecriture.thinkingOrchestrateur,
      maxItemsPerCycle: s.ecriture.maxSujetsOrchestrateur,
    },
    research: {
      aiModelFlash: modelValueOf(s.ecriture.modeleRapide),
      aiModelDecrypt: modelValueOf(s.ecriture.modeleRedaction),
      thinkingBudget: s.ecriture.thinkingRapide,
      maxConcurrentTasks: s.ecriture.tachesEnMemeTempsRapide,
      scoreThreshold: s.ecriture.scoreMini,
      webSearchEnabled: s.ecriture.webSearchEnabled,
      googleSearchBreaking: s.ecriture.webSearchEnabled,
      googleSearchStandard: s.ecriture.webSearchEnabled,
      googleSearchDecrypt: s.ecriture.webSearchEnabled,
      systemPrompt: s.ecriture.consigneTri,
      rejectCriteria: s.ecriture.criteresRejet,
      customPromptModifier: s.ecriture.consigneGlobale,
    },
    editorial: {
      aiModelPro: modelValueOf(s.ecriture.modeleRedaction),
      maxConcurrentTasks: s.ecriture.tachesEnMemeTempsRedaction,
      aiPrompt: s.ecriture.promptEditorial,
      modelByFormat: Object.fromEntries(
        Object.entries(s.ecriture.modeleParFormat).map(([k, v]) => [k, modelValueOf(v as string)]),
      ),
      modelByType: {
        alerte: modelValueOf(s.ecriture.modeleParFormat['ALERTE'] ?? s.ecriture.modeleRedaction),
        standard: modelValueOf(s.ecriture.modeleParFormat['INFO'] ?? s.ecriture.modeleRedaction),
        decrypt: modelValueOf(s.ecriture.modeleParFormat['DECRYPTAGE'] ?? s.ecriture.modeleRedaction),
      },
      personaName: s.ecriture.personaName || 'Le Mécanicien',
      thinkingBudget: s.ecriture.thinkingBudget ?? 8192,
      ...(s.ecriture.thinkingLevel ? { thinkingLevel: s.ecriture.thinkingLevel } : {}),
      baseIdentity: s.ecriture.identite,
      researchMission: s.ecriture.mission,
      vocabularyRules: s.ecriture.vocabulaire,
      imageRules: s.ecriture.consignesImages,
      customModifier: s.ecriture.consigneGlobale,
    },
    modelRegistry: s.modelRegistry,
    formats: s.formats.map(f => ({
      id: f.id, nom: f.nom, actif: f.actif, couleur: f.couleur,
      description: f.description, consigne: f.consigne,
      exemples: f.exemples, schema: f.schema,
    })),
    publisher: {
      enableDiscord: s.partage.discord,
      discordTestMode: s.partage.discordTestMode,
      enableQoe: s.partage.qoe,
      enableX: s.partage.x,
      enableBluesky: s.partage.bluesky,
      enableMastodon: s.partage.mastodon,
      socialMinScore: s.partage.socialMinScore,
      discordPublishMode: s.partage.discordMode,
      qoePublishMode: s.partage.qoeMode,
      xPublishMode: s.partage.xMode,
      blueskyPublishMode: s.partage.blueskyMode,
      mastodonPublishMode: s.partage.mastodonMode,
      minDelayMinutes: s.partage.delaiMini,
      maxDelayMinutes: s.partage.delaiMaxi,
      enableAutoPublish: s.partage.auto,
      enableAutoApprove: s.partage.autoApprove,
      quietHoursEnabled: s.partage.quietHoursEnabled,
      quietHoursStart: s.partage.quietHoursStart,
      quietHoursEnd: s.partage.quietHoursEnd,
      targetsByType,
    },
    memory: {
      enabled: s.ecriture.memoireActivee,
      windowDays: s.ecriture.memoireJours,
    },
    scheduling: {
      mode: s.planning.mode,
      scrapingIntervalMinutes: s.planning.intervalleMinutes,
      weeklySlots: s.planning.weeklySlots,
      timezone: s.planning.timezone,
      publishOffsetMinutes: s.planning.publishOffsetMinutes,
      activeFrom: s.planning.activeFrom,
      activeUntil: s.planning.activeUntil,
    },
    media: {
      overlayEnabled: s.media.overlayEnabled,
      overlayOpacity: round2(s.media.overlayOpacity / 100),
      boxScale169: round2(s.media.boxScale169 / 100),
      boxScale11: round2(s.media.boxScale11 / 100),
    },
    system: {
      logLevel: s.systeme.niveauLogs,
      logRetentionDays: s.systeme.garderLogsJours,
      logMirrorEnabled: s.systeme.miroirLogs,
      maintenanceMode: s.systeme.maintenanceMode,
      maintenanceMessage: s.systeme.maintenanceMessage,
      popupEnabled: s.systeme.popupEnabled,
      popupTitle: s.systeme.popupTitle,
      popupText: s.systeme.popupText,
      popupLinkLabel: s.systeme.popupLinkLabel,
      popupLinkUrl: s.systeme.popupLinkUrl,
    },
    pipeline: {
      graphJson: JSON.stringify({ nodes: s.atelier.map(n => ({ type: n.type, enabled: n.enabled })) }),
    },
  }
}

export function applyYamlToState(y: any, s: ConfigStateRefs) {
  if (!isObj(y)) return
  const ing = isObj(y.ingestion) ? y.ingestion : {}
  const src = isObj(ing.sources) ? ing.sources : {}

  const metaByUrl = new Map<string, any>()
  if (Array.isArray(y.sourcesMeta)) {
    for (const m of y.sourcesMeta) if (m && typeof m.url === 'string') metaByUrl.set(m.url, m)
  }
  const orderedUrls: string[] = []
  const seenUrls = new Set<string>()
  if (Array.isArray(src.rss)) {
    for (const u of src.rss) {
      if (typeof u === 'string' && u.trim() && !seenUrls.has(u)) {
        seenUrls.add(u)
        orderedUrls.push(u)
      }
    }
  }
  for (const u of metaByUrl.keys()) {
    if (u.trim() && !seenUrls.has(u)) {
      seenUrls.add(u)
      orderedUrls.push(u)
    }
  }
  const list: SourceItem[] = []
  for (const u of orderedUrls) {
    const prev = s.sources.list.find(x => x.url === u)
    const meta = metaByUrl.get(u) ?? {}
    const inActiveRss = Array.isArray(src.rss) && src.rss.includes(u)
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
      active: meta.active !== undefined ? Boolean(meta.active) : inActiveRss,
    })
  }
  if (list.length > 0) s.sources.list = list
  s.sources.lookbackHours = numOr(ing.timeWindowHours, s.sources.lookbackHours)
  s.sources.maxArticlesPerScan = numOr(ing.maxArticlesPerScan, s.sources.maxArticlesPerScan)
  s.sources.concurrency = numOr(ing.concurrency, s.sources.concurrency)

  const dedup = isObj(y.dedup) ? y.dedup : {}
  s.filtres = {
    ...s.filtres,
    seuilRessemblance: pctOf(dedup.similarityThreshold, s.filtres.seuilRessemblance),
    fenetreDoublonsHeures: numOr(dedup.lookbackHours, s.filtres.fenetreDoublonsHeures),
    ...(isObj(y.filters) ? {
      motsCles: (Array.isArray(y.filters.keywords) ? y.filters.keywords : []).join(', '),
      motsInterdits: (Array.isArray(y.filters.bannedKeywords) ? y.filters.bannedKeywords : []).join(', '),
      imagesAutorisees: boolOr(y.filters.allowSourceImages, s.filtres.imagesAutorisees),
    } : {}),
  }

  const research = isObj(y.research) ? y.research : {}
  const orchestrator = isObj(y.orchestrator) ? y.orchestrator : {}
  const editorial = isObj(y.editorial) ? y.editorial : {}
  s.ecriture = {
    ...s.ecriture,
    modeleRapide: sOr(research.aiModelFlash, s.ecriture.modeleRapide),
    modeleRedaction: sOr(editorial.aiModelPro, sOr(research.aiModelDecrypt, s.ecriture.modeleRedaction)),
    modeleOrchestrateur: sOr(orchestrator.aiModel, s.ecriture.modeleOrchestrateur),
    thinkingRapide: numOr(research.thinkingBudget, s.ecriture.thinkingRapide),
    thinkingOrchestrateur: numOr(orchestrator.thinkingBudget, s.ecriture.thinkingOrchestrateur),
    maxSujetsOrchestrateur: numOr(orchestrator.maxItemsPerCycle, s.ecriture.maxSujetsOrchestrateur),
    tachesEnMemeTempsRapide: numOr(research.maxConcurrentTasks, s.ecriture.tachesEnMemeTempsRapide),
    tachesEnMemeTempsRedaction: numOr(editorial.maxConcurrentTasks, s.ecriture.tachesEnMemeTempsRedaction),
    scoreMini: numOr(research.scoreThreshold, s.ecriture.scoreMini),
    personaName: sOr(editorial.personaName, 'Le Mécanicien'),
    thinkingBudget: numOr(editorial.thinkingBudget, s.ecriture.thinkingBudget),
    thinkingLevel: (editorial.thinkingLevel === 'low' || editorial.thinkingLevel === 'medium' || editorial.thinkingLevel === 'high')
      ? editorial.thinkingLevel
      : '',
    consigneTri: sOr(research.systemPrompt, s.ecriture.consigneTri),
    criteresRejet: sOr(research.rejectCriteria, s.ecriture.criteresRejet),
    identite: sOr(editorial.baseIdentity, s.ecriture.identite),
    mission: sOr(editorial.researchMission, s.ecriture.mission),
    vocabulaire: sOr(editorial.vocabularyRules, s.ecriture.vocabulaire),
    consignesImages: sOr(editorial.imageRules, s.ecriture.consignesImages),
    consigneGlobale: sOr(editorial.customModifier, sOr(research.customPromptModifier, s.ecriture.consigneGlobale)),
    webSearchEnabled: boolOr(
      research.webSearchEnabled,
      boolOr(research.googleSearchBreaking, boolOr(research.googleSearchStandard, boolOr(research.googleSearchDecrypt, s.ecriture.webSearchEnabled))),
    ),
    modeleParFormat: normalizeModelByFormat(editorial.modelByFormat, legacyModels(editorial), s.ecriture.modeleParFormat),
    promptEditorial: sOr(editorial.aiPrompt, s.ecriture.promptEditorial),
    memoireActivee: boolOr(isObj(y.memory) ? y.memory.enabled : undefined, s.ecriture.memoireActivee),
    memoireJours: numOr(isObj(y.memory) ? y.memory.windowDays : undefined, s.ecriture.memoireJours),
  }
  if (Array.isArray(y.modelRegistry) && y.modelRegistry.length > 0) {
    s.modelRegistry = normalizeRegistry(y.modelRegistry, s.modelRegistry)
  }

  if (Array.isArray(y.formats)) {
    s.formats = mergeFormats(y.formats)
  }

  const pub = isObj(y.publisher) ? y.publisher : {}
  s.partage = {
    ...s.partage,
    discord: boolOr(pub.enableDiscord, s.partage.discord),
    qoe: boolOr(pub.enableQoe, s.partage.qoe),
    x: boolOr(pub.enableX, s.partage.x),
    bluesky: boolOr(pub.enableBluesky, s.partage.bluesky),
    mastodon: boolOr(pub.enableMastodon, s.partage.mastodon),
    socialMinScore: numOr(pub.socialMinScore, s.partage.socialMinScore),
    discordTestMode: boolOr(pub.discordTestMode, s.partage.discordTestMode),
    discordMode: sOr(pub.discordPublishMode, s.partage.discordMode) as 'DIRECT' | 'SCHEDULED',
    qoeMode: sOr(pub.qoePublishMode, s.partage.qoeMode) as 'DIRECT' | 'SCHEDULED',
    xMode: sOr(pub.xPublishMode, s.partage.xMode) as 'DIRECT' | 'SCHEDULED',
    blueskyMode: sOr(pub.blueskyPublishMode, s.partage.blueskyMode) as 'DIRECT' | 'SCHEDULED',
    mastodonMode: sOr(pub.mastodonPublishMode, s.partage.mastodonMode) as 'DIRECT' | 'SCHEDULED',
    delaiMini: numOr(pub.minDelayMinutes, s.partage.delaiMini),
    delaiMaxi: numOr(pub.maxDelayMinutes, s.partage.delaiMaxi),
    auto: boolOr(pub.enableAutoPublish, s.partage.auto),
    autoApprove: boolOr(pub.enableAutoApprove, s.partage.autoApprove),
    quietHoursEnabled: boolOr(pub.quietHoursEnabled, s.partage.quietHoursEnabled),
    quietHoursStart: numOr(pub.quietHoursStart, s.partage.quietHoursStart),
    quietHoursEnd: numOr(pub.quietHoursEnd, s.partage.quietHoursEnd),
  }
  if (isObj(pub.targetsByType)) {
    const nextMatrix = defaultMatrixFor(s.formats)
    for (const f of s.formats) {
      const t = pub.targetsByType[f.id]
      if (isObj(t)) {
        nextMatrix[f.id] = {
          qoe: t.qoe !== false,
          discord: t.discord !== false,
          x: t.x === true,
          bluesky: t.bluesky === true,
          mastodon: t.mastodon === true,
        }
      }
    }
    s.matrix = nextMatrix
  }

  const sched = isObj(y.scheduling) ? y.scheduling : {}
  s.planning = normalizePlanning({
    mode: sched.mode,
    intervalleMinutes: sched.scrapingIntervalMinutes,
    timezone: sched.timezone,
    weeklySlots: Array.isArray(sched.weeklySlots) ? sched.weeklySlots : undefined,
    publishOffsetMinutes: sched.publishOffsetMinutes,
    activeFrom: sched.activeFrom,
    activeUntil: sched.activeUntil,
  }, s.planning)

  const med = isObj(y.media) ? y.media : {}
  s.media = {
    ...s.media,
    overlayEnabled: boolOr(med.overlayEnabled, s.media.overlayEnabled),
    overlayOpacity: pctOf(med.overlayOpacity, s.media.overlayOpacity),
    boxScale169: pctOf(med.boxScale169, s.media.boxScale169),
    boxScale11: pctOf(med.boxScale11, s.media.boxScale11),
  }

  const sys = isObj(y.system) ? y.system : {}
  s.systeme = {
    ...s.systeme,
    niveauLogs: sOr(sys.logLevel, s.systeme.niveauLogs),
    garderLogsJours: numOr(sys.logRetentionDays, s.systeme.garderLogsJours),
    miroirLogs: boolOr(sys.logMirrorEnabled, s.systeme.miroirLogs),
    maintenanceMode: boolOr(sys.maintenanceMode, s.systeme.maintenanceMode),
    maintenanceMessage: sOr(sys.maintenanceMessage, s.systeme.maintenanceMessage),
    popupEnabled: boolOr(sys.popupEnabled, s.systeme.popupEnabled),
    popupTitle: sOr(sys.popupTitle, s.systeme.popupTitle),
    popupText: sOr(sys.popupText, s.systeme.popupText),
    popupLinkLabel: sOr(sys.popupLinkLabel, s.systeme.popupLinkLabel),
    popupLinkUrl: sOr(sys.popupLinkUrl, s.systeme.popupLinkUrl),
  }

  if (isObj(y.pipeline) && typeof y.pipeline.graphJson === 'string' && y.pipeline.graphJson.trim()) {
    try {
      const g = JSON.parse(y.pipeline.graphJson)
      if (Array.isArray(g.nodes)) {
        const enabledByType: Record<string, boolean> = {}
        for (const n of g.nodes) if (n && typeof n.type === 'string') enabledByType[n.type] = n.enabled !== false
        const merged = ATELIER_DEFAULTS.map(n => {
          const e = enabledByType[n.type]
          return e === undefined ? { ...n } : { ...n, enabled: e }
        })
        for (const type of Object.keys(enabledByType)) {
          if (!merged.some(n => n.type === type)) {
            merged.push({ type, label: type, enabled: enabledByType[type], desc: '', order: merged.length + 1 })
          }
        }
        s.atelier = merged
      }
    } catch { /* graphe corrompu → on garde l'existant */ }
  }
}
