import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '../lib/api'

export interface Signal {
  id: number
  source_title: string
  flash_content: string
  source_url: string
  status: string
  geo: 'france' | 'international'
  type_ouverture: string
  fiabilite: string
  tags: string
  parent_signal_id?: number | null
  is_update?: boolean
  thread_id?: number | null
  triage_action?: string
  triage_score?: number
  source_count?: number
  created_at: string
}

export const useSignalsStore = defineStore('signals', () => {
  const all = ref<Signal[]>([])
  const counts = ref<Record<string, number>>({})
  const loading = ref(false)
  const error = ref<string | null>(null)
  const liveConnected = ref(false)

  async function fetchSignals(status = 'ALL', geo = 'all', q = '') {
    loading.value = true
    error.value = null
    try {
      const params = new URLSearchParams({ status, geo })
      if (q.trim()) params.set('q', q.trim())
      params.set('limit', '150')
      const res = await api(`/api/signals?${params}`)
      const json = await res.json()
      if (!res.ok) throw new Error(json.error || `HTTP ${res.status}`)
      all.value = json.data ?? []
      counts.value = json.counts ?? {}
    } catch (e: any) {
      error.value = e.message
      all.value = []
    } finally {
      loading.value = false
    }
  }

  async function bulkUpdate(ids: number[], status: string) {
    await api('/api/signals', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids, status }),
    })
  }

  async function remove(ids: number[]) {
    await api('/api/signals', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids, delete: true }),
    })
  }

  async function muteThread(threadId: number, hours = 24) {
    const res = await api('/api/threads/mute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: threadId, hours }),
    })
    const json = await res.json()
    if (!res.ok) throw new Error(json.error || `HTTP ${res.status}`)
    return json
  }

  return { all, counts, loading, error, liveConnected, fetchSignals, bulkUpdate, remove, muteThread }
})

export const SIGNAL_TABS = [
  { key: 'inbox', label: 'À valider', statuses: ['PENDING'] },
  { key: 'toPublish', label: 'À publier', statuses: ['QUEUED'] },
  { key: 'published', label: 'Publiés', statuses: ['PUBLISHED'] },
  { key: 'rejected', label: 'Rejetés', statuses: ['REJECTED', 'REJECTED_ERROR'] },
] as const

export type SignalGroupKey = 'inbox' | 'toPublish' | 'published' | 'rejected'

export function groupOfStatus(status: string): SignalGroupKey {
  if (status === 'PENDING') return 'inbox'
  if (status === 'QUEUED') return 'toPublish'
  if (status === 'PUBLISHED') return 'published'
  if (status === 'REJECTED' || status === 'REJECTED_ERROR') return 'rejected'
  return 'toPublish'
}

export function tabToStatus(tab: string): string {
  const t = SIGNAL_TABS.find((t) => t.key === tab)
  return t ? t.statuses.join(',') : tab
}
