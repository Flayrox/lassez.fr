import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../lib/api'
import { normalizeQuotas, type QuotaSnapshot } from '../lib/quotas'

// Santé du système — télémétrie réelle du daemon (GET /api/system-health) :
// état de chaque brique du pipeline + infos daemon + compteurs réels.

export interface Brick {
  type: string
  label: string
  status: 'idle' | 'ok' | 'warning' | 'danger'
  lastRun?: string
  durationMs?: number
  lastError?: string
  errors?: number
}

export interface DaemonInfo {
  startedAt?: string
  uptimeSeconds: number
  lastCycleAt?: string
  lastCycleDurationMs?: number
  lastCycleError?: string
  cycleCount: number
  qoeMock: boolean
  qoePublicationId?: string
}

export interface CycleStep {
  type: string
  label: string
  status: 'ok' | 'error' | 'skipped'
  durationMs?: number
  error?: string
  detail?: string
}

export interface Cycle {
  id: number
  started_at: string
  ended_at?: string
  durationMs: number
  source: 'pipeline' | 'publisher'
  error?: string
  steps: CycleStep[]
}

export interface LogEntry {
  ts: string
  level: string
  node: string
  message: string
}

export interface OrchestrationDecision {
  id: number
  cycle_id: number
  signal_id: number
  source_title: string
  decision: 'keep' | 'drop'
  taxonomy: string
  geo: string
  angle: string
  reason: string
  created_at: string
}

export interface DaemonErrorItem {
  id: number
  fingerprint: string
  severity: 'error' | 'warn' | string
  component: string
  operation: string
  signal_id?: number
  model?: string
  key_index?: number
  http_status?: number
  message: string
  detail?: string
  occurrences: number
  first_seen_at: string
  last_seen_at: string
  resolved: boolean
}

export interface DaemonErrorSummary {
  open_count: number
  error_count: number
  warn_count: number
  by_component: Record<string, number>
}

export const useSystemStore = defineStore('system', () => {
  const bricks = ref<Brick[]>([])
  const daemon = ref<DaemonInfo | null>(null)
  const counts = ref<Record<string, number>>({})
  const loading = ref(false)
  const error = ref<string | null>(null)
  const scanning = ref(false)
  const scanDone = ref(false)
  // Historique des cycles (mode « Suivi ») + journal du daemon (panneau logs)
  // + Agenda du jour (décisions de l'orchestrateur).
  const cycles = ref<Cycle[]>([])
  const logs = ref<LogEntry[]>([])
  const orchestration = ref<OrchestrationDecision[]>([])
  const quotas = ref<QuotaSnapshot | null>(null)
  const quotasLoading = ref(false)
  const quotasError = ref<string | null>(null)
  const daemonErrors = ref<DaemonErrorItem[]>([])
  const daemonErrorsSummary = ref<DaemonErrorSummary | null>(null)
  const daemonErrorsLoading = ref(false)
  const daemonErrorsError = ref<string | null>(null)
  let lastIncludeResolved = false
  let scanPollTimer: ReturnType<typeof setInterval> | null = null

  async function fetchHealth() {
    loading.value = true
    try {
      const res = await api('/api/system-health')
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const y = await res.json()
      bricks.value = y?.data?.bricks ?? []
      daemon.value = y?.data?.daemon ?? null
      counts.value = y?.data?.counts ?? {}
      error.value = null
    } catch (e: any) {
      error.value = e?.message || String(e)
      daemon.value = null
      bricks.value = []
    } finally {
      loading.value = false
    }
  }

  async function triggerScan() {
    if (scanning.value) return
    scanning.value = true
    scanDone.value = false
    error.value = null
    try {
      const res = await api('/api/scan', { method: 'POST' })
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body?.error || `HTTP ${res.status}`)
      }
      const prevCycleCount = daemon.value?.cycleCount ?? 0
      const startedAt = Date.now()
      // Suivi de l'avancement réel du cycle en arrière-plan (max 45s).
      if (scanPollTimer) clearInterval(scanPollTimer)
      scanPollTimer = setInterval(async () => {
        await fetchHealth()
        const advanced = (daemon.value?.cycleCount ?? 0) > prevCycleCount
        const timedOut = Date.now() - startedAt > 45_000
        if (advanced || timedOut || !daemon.value) {
          if (scanPollTimer) {
            clearInterval(scanPollTimer)
            scanPollTimer = null
          }
          scanning.value = false
          scanDone.value = advanced
        }
      }, 2500)
    } catch (e: any) {
      scanning.value = false
      const msg = e?.message || String(e)
      error.value = msg
      throw e instanceof Error ? e : new Error(msg)
    }
  }

  async function fetchQuotas() {
    quotasLoading.value = true
    try {
      const res = await api('/api/quotas')
      if (res.status === 404 || res.status === 501) {
        quotas.value = null
        quotasError.value = null
        return
      }
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const payload = await res.json()
      quotas.value = normalizeQuotas(payload)
      quotasError.value = null
    } catch (e: any) {
      quotasError.value = e?.message || String(e)
    } finally {
      quotasLoading.value = false
    }
  }

  async function fetchCycles() {
    try {
      const res = await api('/api/cycles?limit=12')
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const y = await res.json()
      cycles.value = y?.data ?? []
    } catch { /* daemon down → historique vide */ }
  }

  async function fetchLogs() {
    try {
      const res = await api('/api/logs?limit=150')
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const y = await res.json()
      logs.value = y?.data ?? []
    } catch { /* daemon down → journal vide */ }
  }

  async function fetchOrchestration() {
    try {
      const res = await api('/api/orchestration?limit=50')
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const y = await res.json()
      orchestration.value = y?.data ?? []
    } catch { /* daemon down → agenda vide */ }
  }

  async function fetchErrors(includeResolved = false) {
    lastIncludeResolved = includeResolved
    daemonErrorsLoading.value = true
    try {
      const res = await api(`/api/errors?resolved=${includeResolved}&limit=50`)
      if (res.status === 404 || res.status === 501) {
        daemonErrors.value = []
        daemonErrorsSummary.value = null
        daemonErrorsError.value = null
        return
      }
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      const payload = await res.json()
      daemonErrors.value = payload?.data ?? []
      daemonErrorsSummary.value = payload?.summary ?? null
      daemonErrorsError.value = null
    } catch (e: any) {
      daemonErrorsError.value = e?.message || String(e)
    } finally {
      daemonErrorsLoading.value = false
    }
  }

  async function resolveError(id: number) {
    const res = await api(`/api/errors/${id}/resolve`, { method: 'POST' })
    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      throw new Error(body?.error || `HTTP ${res.status}`)
    }
    const target = daemonErrors.value.find((e) => e.id === id)
    if (target && !target.resolved && daemonErrorsSummary.value) {
      daemonErrorsSummary.value = {
        ...daemonErrorsSummary.value,
        open_count: Math.max(0, daemonErrorsSummary.value.open_count - 1),
      }
    }
    if (lastIncludeResolved) {
      daemonErrors.value = daemonErrors.value.map((e) => (e.id === id ? { ...e, resolved: true } : e))
    } else {
      daemonErrors.value = daemonErrors.value.filter((e) => e.id !== id)
    }
  }

  return {
    bricks, daemon, counts, loading, error, scanning, scanDone,
    cycles, logs, orchestration, quotas, quotasLoading, quotasError,
    daemonErrors, daemonErrorsSummary, daemonErrorsLoading, daemonErrorsError,
    fetchHealth, triggerScan, fetchCycles, fetchLogs, fetchOrchestration, fetchQuotas,
    fetchErrors, resolveError,
  }
})
