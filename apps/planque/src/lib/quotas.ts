// Normaliseur défensif pour GET /api/quotas (matrice 4 clés × 6 modèles).
// Tolère les variations camelCase / snake_case et les réponses vides ou 404.

export interface QuotaModelSlot {
  model: string
  label: string
  role: string
  used: number
  limit: number
  rpm: number
  rpmLimit?: number
  cooldownUntil: string | null
  exhausted: boolean
}

export interface QuotaKeyRow {
  keyId: string
  label: string
  provider: string
  models: QuotaModelSlot[]
}

export interface QuotaModelMeta {
  id: string
  label: string
  role: string
}

export interface QuotaSnapshot {
  keys: QuotaKeyRow[]
  models?: QuotaModelMeta[]
  resetAtPT: string | null
  updatedAt: string | null
  totalUsed: number
  totalLimit: number
  exhaustedCount: number
  cooldownCount: number
}

// Fallback offline synchronisé avec ModelCatalog backend (daemon/internal/nodes/quota.go).
export const CASCADE_MODELS: QuotaModelMeta[] = [
  { id: 'gemini-4-hydrogen', label: 'Gemini 4 Hydrogen', role: 'Rédaction #1' },
  { id: 'gemini-helium', label: 'Gemini Helium', role: 'Rédaction #2' },
  { id: 'gemini-3.8-flash', label: 'Gemini 3.8 Flash', role: 'Rédaction #3' },
  { id: 'gemini-decision-2', label: 'Decision 2', role: 'Tri v2' },
  { id: 'gemini-embedding-001', label: 'Embedding 001', role: 'Clustering' },
  { id: 'gemini-3.5-flash-lite', label: 'Flash Lite 3.5', role: 'Assistant & Vision' },
]

function asNum(v: unknown, fallback = 0): number {
  const n = typeof v === 'number' ? v : Number(v)
  return Number.isFinite(n) && n >= 0 ? n : fallback
}

function asStr(v: unknown): string | null {
  return typeof v === 'string' && v.trim() ? v.trim() : null
}

function modelMeta(id: string): { label: string; role: string } {
  const lower = id.toLowerCase()
  const match = CASCADE_MODELS.find(
    (m) => m.id === lower || lower.includes(m.id.replace('gemini-', '')),
  )
  if (match) return { label: match.label, role: match.role }
  return { label: id, role: 'IA' }
}

function normalizeSlot(modelName: string, raw: any): QuotaModelSlot {
  const obj = raw && typeof raw === 'object' ? raw : {}
  const meta = modelMeta(modelName)
  const used = asNum(obj.used ?? obj.rpd_used ?? obj.rpdUsed ?? obj.requests_used ?? obj.requestsUsed ?? obj.count)
  const limit = asNum(obj.limit ?? obj.rpd_limit ?? obj.rpdLimit ?? obj.daily_limit ?? obj.dailyLimit ?? obj.quota, 0)
  const rpm = asNum(obj.rpm ?? obj.rpm_used ?? obj.rpmUsed)
  const rpmLimitRaw = obj.rpm_limit ?? obj.rpmLimit
  const rpmLimit = rpmLimitRaw !== undefined && rpmLimitRaw !== null ? asNum(rpmLimitRaw) : undefined
  const cooldownUntil = asStr(obj.cooldownUntil ?? obj.cooldown_until ?? obj.retry_after ?? obj.retryAfter)
  const exhausted = Boolean(obj.exhausted ?? obj.is_exhausted ?? obj.isExhausted ?? (limit > 0 && used >= limit))
  return {
    model: modelName,
    label: asStr(obj.label) ?? meta.label,
    role: asStr(obj.role) ?? meta.role,
    used,
    limit,
    rpm,
    rpmLimit,
    cooldownUntil,
    exhausted,
  }
}

export function normalizeQuotas(payload: unknown): QuotaSnapshot | null {
  if (!payload || typeof payload !== 'object') return null
  const root = (payload as Record<string, any>).data ?? payload
  if (!root || typeof root !== 'object') return null

  const resetAtPT = asStr(
    root.resetAtPT ?? root.reset_at_pt ?? root.resetAt ?? root.reset_at ?? root.next_reset_pt,
  )
  const updatedAt = asStr(root.updatedAt ?? root.updated_at ?? root.timestamp)

  const keys: QuotaKeyRow[] = []
  const rawKeys = Array.isArray(root.keys)
    ? root.keys
    : Array.isArray(root.accounts)
      ? root.accounts
      : Array.isArray(root.entries)
        ? root.entries
        : null

  if (rawKeys) {
    rawKeys.forEach((entry: any, idx: number) => {
      if (!entry || typeof entry !== 'object') return
      const keyId = asStr(entry.keyId ?? entry.key_id ?? entry.id ?? entry.name) ?? `key-${idx + 1}`
      const label = asStr(entry.label ?? entry.name) ?? `Clé #${idx + 1}`
      const provider = asStr(entry.provider) ?? 'ai-studio'
      const models: QuotaModelSlot[] = []

      if (Array.isArray(entry.models)) {
        for (const m of entry.models) {
          const mName = asStr(m?.model ?? m?.id ?? m?.name)
          if (mName) models.push(normalizeSlot(mName, m))
        }
      } else if (entry.models && typeof entry.models === 'object') {
        for (const [mName, mVal] of Object.entries(entry.models)) {
          models.push(normalizeSlot(mName, mVal))
        }
      } else if (entry.quotas && typeof entry.quotas === 'object') {
        for (const [mName, mVal] of Object.entries(entry.quotas)) {
          models.push(normalizeSlot(mName, mVal))
        }
      }
      keys.push({ keyId, label, provider, models })
    })
  } else if (root.matrix && typeof root.matrix === 'object') {
    for (const [keyId, val] of Object.entries(root.matrix as Record<string, any>)) {
      const models: QuotaModelSlot[] = []
      if (val && typeof val === 'object') {
        for (const [mName, mVal] of Object.entries(val)) {
          models.push(normalizeSlot(mName, mVal))
        }
      }
      keys.push({ keyId, label: keyId, provider: 'ai-studio', models })
    }
  } else if (root.models && typeof root.models === 'object') {
    const models: QuotaModelSlot[] = Array.isArray(root.models)
      ? root.models
          .map((m: any) => {
            const name = asStr(m?.model ?? m?.id ?? m?.name)
            return name ? normalizeSlot(name, m) : null
          })
          .filter((x: QuotaModelSlot | null): x is QuotaModelSlot => x !== null)
      : Object.entries(root.models).map(([name, val]) => normalizeSlot(name, val))
    if (models.length) {
      keys.push({ keyId: 'default', label: 'Clé principale', provider: 'ai-studio', models })
    }
  }

  let totalUsed = 0
  let totalLimit = 0
  let exhaustedCount = 0
  let cooldownCount = 0
  const now = Date.now()
  for (const k of keys) {
    for (const m of k.models) {
      totalUsed += m.used
      totalLimit += m.limit
      if (m.exhausted) exhaustedCount++
      if (m.cooldownUntil) {
        const ts = new Date(m.cooldownUntil).getTime()
        if (Number.isFinite(ts) && ts > now) cooldownCount++
      }
    }
  }

  if (typeof root.totalUsed === 'number' || typeof root.total_used === 'number') {
    totalUsed = asNum(root.totalUsed ?? root.total_used, totalUsed)
  }
  if (typeof root.totalLimit === 'number' || typeof root.total_limit === 'number') {
    totalLimit = asNum(root.totalLimit ?? root.total_limit, totalLimit)
  }

  const models: QuotaModelMeta[] = []
  if (Array.isArray(root.models)) {
    for (const m of root.models) {
      const id = asStr(m?.id ?? m?.model)
      if (!id) continue
      const fallback = modelMeta(id)
      models.push({
        id,
        label: asStr(m?.label) ?? fallback.label,
        role: asStr(m?.role) ?? fallback.role,
      })
    }
  } else {
    const seen = new Set<string>()
    for (const k of keys) {
      for (const s of k.models) {
        if (!seen.has(s.model)) {
          seen.add(s.model)
          models.push({ id: s.model, label: s.label, role: s.role })
        }
      }
    }
  }

  return {
    keys,
    models: models.length ? models : undefined,
    resetAtPT,
    updatedAt,
    totalUsed,
    totalLimit,
    exhaustedCount,
    cooldownCount,
  }
}

export function quotaPct(used: number, limit: number): number {
  if (!limit || limit <= 0) return used > 0 ? 100 : 0
  return Math.min(100, Math.max(0, Math.round((used / limit) * 100)))
}

export function isSlotCoolingDown(slot: QuotaModelSlot, now = Date.now()): boolean {
  if (!slot.cooldownUntil) return false
  const ts = new Date(slot.cooldownUntil).getTime()
  return Number.isFinite(ts) && ts > now
}

export function formatPTResetCountdown(resetAtPT: string | null, now = Date.now()): string {
  let targetMs: number
  if (resetAtPT) {
    const parsed = new Date(resetAtPT).getTime()
    if (Number.isFinite(parsed)) targetMs = parsed
    else return resetAtPT
  } else {
    // Prochain minuit heure Pacifique (PT) calculé via Intl
    try {
      const parts = new Intl.DateTimeFormat('en-US', {
        timeZone: 'America/Los_Angeles',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false,
      }).formatToParts(new Date(now))
      const get = (type: string) => Number(parts.find((p) => p.type === type)?.value ?? 0)
      const h = get('hour') % 24
      const m = get('minute')
      const s = get('second')
      const elapsedSec = h * 3600 + m * 60 + s
      const remainSec = Math.max(0, 86400 - elapsedSec)
      const rh = Math.floor(remainSec / 3600)
      const rm = Math.floor((remainSec % 3600) / 60)
      return `${rh}h ${String(rm).padStart(2, '0')}m`
    } catch {
      return '—'
    }
  }
  const diffSec = Math.max(0, Math.floor((targetMs - now) / 1000))
  const h = Math.floor(diffSec / 3600)
  const m = Math.floor((diffSec % 3600) / 60)
  return `${h}h ${String(m).padStart(2, '0')}m`
}
