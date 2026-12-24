<template>
  <div class="space-y-3">
    <!-- Erreur -->
    <div v-if="store.error" class="rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-2.5 text-xs text-destructive">
      Impossible de joindre le robot ({{ store.error }}).
    </div>

    <SignauxToolbar
      v-model:search="search"
      v-model:geo="geo"
      v-model:format-filter="formatFilter"
      v-model:layout-mode="layoutMode"
      :geo-options="GEO_OPTIONS"
      :format-options="formatOptions"
      :format-label="formatLabel"
      :live-connected="store.liveConnected"
      :loading="store.loading"
      :scanning="system.scanning"
      :embedded="props.embedded"
      @refresh="refresh"
      @open-scan="scanOpen = true"
    />

    <!-- Bandeau scan manuel actif -->
    <div
      v-if="system.scanning"
      class="flex items-center gap-2.5 rounded-md border border-border/70 bg-muted/25 px-3 py-2 text-xs text-muted-foreground"
    >
      <MascotLoader :size="28" mode="sprint" :on-dark="true" />
      <span>Analyse des sources RSS en cours…</span>
    </div>

    <SignauxScheduledBar
      :publications="pendingPublications"
      :headline-of="pubHeadline"
      :format-date-time="formatPubDateTime"
      @reschedule="openReschedulePub"
      @cancel="cancelPublication"
    />

    <!-- Chargement initial -->
    <div v-if="store.loading && store.all.length === 0" class="space-y-3 rounded-md border border-border/70 p-4">
      <div class="flex items-center gap-2.5 text-xs text-muted-foreground">
        <MascotLoader :size="28" mode="sprint" :on-dark="true" />
        <span>Chargement des signaux…</span>
      </div>
      <div class="space-y-2">
        <div v-for="i in 4" :key="i" class="flex items-center gap-3 py-1.5">
          <Skeleton class="size-2 rounded-full" />
          <div class="flex-1 space-y-1.5">
            <Skeleton class="h-3.5 w-3/4" />
            <Skeleton class="h-2.5 w-1/2" />
          </div>
          <Skeleton class="h-3 w-12" />
        </div>
      </div>
    </div>

    <!-- État vide global -->
    <div
      v-else-if="filtered.length === 0"
      class="rounded-md border border-dashed border-border/70 py-14 text-center"
    >
      <p class="text-sm font-medium">Aucun signal</p>
      <p class="mx-auto mt-1 max-w-xs text-xs text-muted-foreground">
        Change les filtres ou lance un scan pour collecter de nouveaux articles.
      </p>
      <Button size="sm" class="mt-4" @click="scanOpen = true">Lancer un scan</Button>
    </div>

    <SignauxStream
      v-else-if="layoutMode === 'stream'"
      :groups="visibleStreamGroups"
      :open-groups="openGroups"
      :displayed-items-for-group="displayedItemsForGroup"
      :selected="selected"
      :expanded-id="expandedId"
      :focused-id="focusedId"
      :show-all-published="showAllPublished"
      :published-limit="PUBLISHED_LIMIT"
      :format-choices="formatChoices"
      :dot-fiabilite="dotFiabilite"
      :time-ago-short="timeAgoShort"
      :short-format="shortFormat"
      :can-reject="canReject"
      :can-correct="canCorrect"
      :can-delete="canDelete"
      @toggle-group="toggleGroup"
      @toggle-expand="toggleExpand"
      @toggle-select="toggle"
      @bulk="bulk"
      @schedule="openScheduleSignal"
      @quote="openQuoteSignal"
      @correct="openCorrectSignal"
      @slide="openInSlide"
      @open-thread="openThread"
      @change-format="changeFormat"
      @mute="muteDossier"
      @delete="delOne"
      @show-all-published="showAllPublished = true"
    />

    <SignauxKanban
      v-else
      :columns="boardColumns"
      :expanded-id="expandedId"
      :dot-fiabilite="dotFiabilite"
      :time-ago-short="timeAgoShort"
      :short-format="shortFormat"
      :can-reject="canReject"
      @toggle-expand="toggleExpand"
      @bulk="bulk"
      @schedule="openScheduleSignal"
      @slide="openInSlide"
    />

    <!-- Bulk bar -->
    <Teleport to="body">
      <Transition name="fadeup">
        <div v-if="selected.length > 0" class="fixed bottom-6 left-1/2 z-50 flex -translate-x-1/2 items-center gap-2 rounded-md border border-border bg-card px-3.5 py-2 shadow-2xl">
          <span class="mr-1 text-xs font-medium">{{ selected.length }} sélectionné{{ selected.length > 1 ? 's' : '' }}</span>
          <Button size="sm" @click="bulk(selected, 'QUEUED')">Valider</Button>
          <Button variant="outline" size="sm" @click="bulk(selected, 'REJECTED')">Rejeter</Button>
          <Button variant="destructive" size="sm" @click="delSelected()">Supprimer</Button>
          <Button variant="ghost" size="icon-sm" title="Tout désélectionner" @click="selected = []">
            <XIcon class="size-3.5" />
          </Button>
        </div>
      </Transition>
    </Teleport>

    <SignauxDialogs
      v-model:scan-open="scanOpen"
      :scanning="system.scanning"
      v-model:schedule-open="scheduleOpen"
      :schedule-is-reschedule="!!scheduleTargetPub"
      :schedule-target-title="scheduleTargetTitle"
      v-model:schedule-date="scheduleDate"
      v-model:schedule-time="scheduleTime"
      :schedule-saving="scheduleSaving"
      v-model:quote-open="quoteOpen"
      :quote-target-title="quoteTarget?.source_title ?? ''"
      v-model:quote-angle="quoteAngle"
      v-model:quote-headline="quoteHeadline"
      v-model:quote-body="quoteBody"
      :quote-generated="quoteGenerated"
      :quote-generating="quoteGenerating"
      :quote-saving="quoteSaving"
      v-model:correct-open="correctOpen"
      v-model:correct-headline="correctHeadline"
      v-model:correct-body="correctBody"
      v-model:correct-reason="correctReason"
      :correct-saving="correctSaving"
      @scan="doScan"
      @schedule-preset="applySchedulePreset"
      @confirm-schedule="confirmSchedule"
      @generate-quote="generateQuote"
      @publish-quote="publishQuote"
      @save-correction="saveCorrection"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { XIcon } from '@lucide/vue'
import { Button } from '../components/ui/button'
import { Skeleton } from '../components/ui/skeleton'
import MascotLoader from '@/components/MascotLoader.vue'
import SignauxToolbar from '../components/signaux/SignauxToolbar.vue'
import SignauxScheduledBar from '../components/signaux/SignauxScheduledBar.vue'
import SignauxStream from '../components/signaux/SignauxStream.vue'
import SignauxKanban from '../components/signaux/SignauxKanban.vue'
import SignauxDialogs from '../components/signaux/SignauxDialogs.vue'
import { toast } from 'vue-sonner'
import { useRouter } from 'vue-router'
import { useSignalsStore, groupOfStatus, type Signal, type SignalGroupKey } from '../stores/signals'
import { useConfigStore } from '../stores/config'
import { usePipelinesStore } from '../stores/pipelines'
import { useSystemStore } from '../stores/system'
import { api, apiFor, getApiBase, pipelineApiBase, withDaemonAuthQuery } from '../lib/api'

const props = withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const router = useRouter()
const store = useSignalsStore()
const cfg = useConfigStore()
const pipes = usePipelinesStore()
const system = useSystemStore()

const PUBLISHED_LIMIT = 8
const BOARD_PUBLISHED_LIMIT = 15

const GEO_OPTIONS = [
  { value: 'all', label: 'Tout' },
  { value: 'france', label: 'FR' },
  { value: 'international', label: 'Int.' },
]

const GROUP_META: { key: SignalGroupKey; label: string; dotClass: string }[] = [
  { key: 'inbox', label: 'À valider', dotClass: 'bg-amber-400' },
  { key: 'inProgress', label: 'En cours', dotClass: 'bg-violet-400' },
  { key: 'toPublish', label: 'À publier', dotClass: 'bg-sky-400' },
  { key: 'published', label: 'Publiés', dotClass: 'bg-emerald-500' },
  { key: 'rejected', label: 'Rejetés', dotClass: 'bg-muted-foreground/60' },
]

const layoutMode = ref<'stream' | 'board'>('stream')
const geo = ref('all')
const search = ref('')
const selected = ref<number[]>([])
const expandedId = ref<number | null>(null)
const focusedId = ref<number | null>(null)
const showAllPublished = ref(false)
const scanOpen = ref(false)

const openGroups = reactive<Record<SignalGroupKey, boolean>>({
  inbox: true,
  inProgress: true,
  toPublish: true,
  published: true,
  rejected: false,
})

// Filtre format côté client
const formatFilter = ref('all')
const formatOptions = computed(() => {
  const set = new Map<string, string>()
  for (const s of store.all) {
    const raw = String(s.type_ouverture ?? '').trim()
    if (!raw) continue
    const key = raw.toUpperCase()
    if (!set.has(key)) set.set(key, shortFormat(raw) || raw)
  }
  return [{ value: 'all', label: 'Tout' }, ...[...set.entries()].map(([value, label]) => ({ value, label }))]
})
const formatLabel = computed(() =>
  formatFilter.value === 'all'
    ? 'Format'
    : (formatOptions.value.find(f => f.value === formatFilter.value)?.label ?? formatFilter.value),
)

const pendingPublications = computed(() => {
  const pid = cfg.activePipelineId
  return pipes.publications
    .filter(p => (!pid || p.pipelineId === pid) && p.status === 'PENDING')
    .sort((a, b) => new Date(a.scheduled_at).getTime() - new Date(b.scheduled_at).getTime())
})

function pubHeadline(pub: any): string {
  try {
    const sig = JSON.parse(pub.signal ?? '{}')
    return sig?.headline ?? sig?.title ?? 'Publication programmée'
  } catch {
    return 'Publication programmée'
  }
}

function formatPubDateTime(iso: string) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const now = new Date()
  const tom = new Date(now)
  tom.setDate(now.getDate() + 1)
  const hhmm = d.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })
  if (d.toDateString() === now.toDateString()) return `Auj. ${hhmm}`
  if (d.toDateString() === tom.toDateString()) return `Dem. ${hhmm}`
  return `${d.toLocaleDateString('fr-FR', { day: '2-digit', month: 'short' })} ${hhmm}`
}

// ── Programmation rapide à une date/heure précise ──
const scheduleOpen = ref(false)
const scheduleSaving = ref(false)
const scheduleTargetSignal = ref<Signal | null>(null)
const scheduleTargetPub = ref<any | null>(null)
const scheduleDate = ref('')
const scheduleTime = ref('08:30')

const quoteOpen = ref(false)
const quoteTarget = ref<Signal | null>(null)
const quoteAngle = ref('')
const quoteHeadline = ref('')
const quoteBody = ref('')
const quoteTags = ref<string[]>([])
const quoteGenerated = ref(false)
const quoteGenerating = ref(false)
const quoteSaving = ref(false)

function openQuoteSignal(s: Signal) {
  quoteTarget.value = s
  quoteAngle.value = ''
  quoteHeadline.value = ''
  quoteBody.value = ''
  quoteTags.value = []
  quoteGenerated.value = false
  quoteOpen.value = true
}

async function generateQuote() {
  if (!quoteTarget.value) return
  quoteGenerating.value = true
  try {
    const res = await api('/api/signals/quote', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        parent_id: quoteTarget.value.id,
        angle: quoteAngle.value,
        save: false,
      }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    quoteHeadline.value = json.headline || ''
    quoteBody.value = json.body || ''
    quoteTags.value = Array.isArray(json.tags) ? json.tags : []
    quoteGenerated.value = true
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de générer l’analyse')
  } finally {
    quoteGenerating.value = false
  }
}

async function publishQuote() {
  if (!quoteTarget.value || !quoteHeadline.value.trim() || !quoteBody.value.trim()) return
  quoteSaving.value = true
  try {
    const res = await api('/api/signals/quote', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        parent_id: quoteTarget.value.id,
        angle: quoteAngle.value,
        save: true,
        headline: quoteHeadline.value.trim(),
        body: quoteBody.value.trim(),
        tags: quoteTags.value,
      }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    toast.success('Analyse mise en file de publication')
    quoteOpen.value = false
    await load()
  } catch (err: any) {
    toast.error(err?.message || 'Publication impossible')
  } finally {
    quoteSaving.value = false
  }
}

const correctOpen = ref(false)
const correctTarget = ref<Signal | null>(null)
const correctHeadline = ref('')
const correctBody = ref('')
const correctReason = ref('')
const correctSaving = ref(false)

function canCorrect(status: string) {
  return status === 'PUBLISHED' || status === 'QUEUED' || status === 'DRAFTED'
}

function openCorrectSignal(s: Signal) {
  correctTarget.value = s
  correctHeadline.value = s.source_title || ''
  correctBody.value = s.flash_content || ''
  correctReason.value = ''
  correctOpen.value = true
}

async function saveCorrection() {
  if (!correctTarget.value || (!correctHeadline.value.trim() && !correctBody.value.trim())) return
  correctSaving.value = true
  try {
    const res = await api('/api/signals/correct', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        signal_id: correctTarget.value.id,
        after_headline: correctHeadline.value.trim(),
        after_body: correctBody.value.trim(),
        reason: correctReason.value.trim(),
      }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    toast.success('Correction enregistrée dans la mémoire du bot')
    correctOpen.value = false
    await load()
  } catch (err: any) {
    toast.error(err?.message || 'Impossible d’enregistrer la correction')
  } finally {
    correctSaving.value = false
  }
}

const scheduleTargetTitle = computed(() => {
  if (scheduleTargetPub.value) return pubHeadline(scheduleTargetPub.value)
  return scheduleTargetSignal.value?.source_title ?? ''
})

function toDateInputValue(d: Date) {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}
function toTimeInputValue(d: Date) {
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function applySchedulePreset(preset: '1h' | 'tonight' | 'tomorrow') {
  const d = new Date()
  if (preset === '1h') {
    d.setHours(d.getHours() + 1)
    d.setMinutes(Math.ceil(d.getMinutes() / 5) * 5, 0, 0)
  } else if (preset === 'tonight') {
    d.setHours(18, 0, 0, 0)
    if (d.getTime() <= Date.now()) d.setDate(d.getDate() + 1)
  } else {
    d.setDate(d.getDate() + 1)
    d.setHours(8, 30, 0, 0)
  }
  scheduleDate.value = toDateInputValue(d)
  scheduleTime.value = toTimeInputValue(d)
}

function openScheduleSignal(s: Signal) {
  scheduleTargetPub.value = null
  scheduleTargetSignal.value = s
  applySchedulePreset('tomorrow')
  scheduleOpen.value = true
}

function openReschedulePub(pub: any) {
  scheduleTargetSignal.value = null
  scheduleTargetPub.value = pub
  const d = new Date(pub.scheduled_at)
  if (Number.isNaN(d.getTime())) {
    applySchedulePreset('tomorrow')
  } else {
    scheduleDate.value = toDateInputValue(d)
    scheduleTime.value = toTimeInputValue(d)
  }
  scheduleOpen.value = true
}

async function confirmSchedule() {
  if (!scheduleDate.value || !scheduleTime.value) return
  const when = new Date(`${scheduleDate.value}T${scheduleTime.value}:00`)
  if (Number.isNaN(when.getTime())) {
    toast.error('Date ou heure invalide')
    return
  }
  scheduleSaving.value = true
  try {
    if (scheduleTargetPub.value) {
      const p = cfg.pipelines.find(x => x.id === scheduleTargetPub.value.pipelineId)
      const base = p ? pipelineApiBase(p.port) : getApiBase()
      const res = await apiFor(base, '/api/publications', {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: String(scheduleTargetPub.value.id), scheduled_at: when.toISOString() }),
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      toast.success('Publication reprogrammée')
    } else if (scheduleTargetSignal.value) {
      const res = await api('/api/signals/schedule', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ signal_id: scheduleTargetSignal.value.id, scheduled_at: when.toISOString() }),
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      toast.success(`Programmé pour ${formatPubDateTime(when.toISOString())}`)
    }
    scheduleOpen.value = false
    await Promise.all([load(), pipes.refresh(true)])
  } catch (err: any) {
    toast.error(err?.message || 'Programmation impossible')
  } finally {
    scheduleSaving.value = false
  }
}

async function cancelPublication(pub: any) {
  try {
    const p = cfg.pipelines.find(x => x.id === pub.pipelineId)
    const base = p ? pipelineApiBase(p.port) : getApiBase()
    const res = await apiFor(base, '/api/publications', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: String(pub.id), delete: true }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    toast.success('Programmation annulée')
    await pipes.refresh(true)
  } catch {
    toast.error('Annulation impossible : daemon injoignable')
  }
}

function load() {
  store.fetchSignals('ALL', geo.value, search.value)
}

const filtered = computed(() => {
  const all = store.all
  if (formatFilter.value === 'all') return all
  return all.filter(s => String(s.type_ouverture ?? '').toUpperCase() === formatFilter.value)
})

interface GroupedSignals {
  key: SignalGroupKey
  label: string
  dotClass: string
  items: Signal[]
}

const grouped = computed<GroupedSignals[]>(() => {
  const buckets: Record<SignalGroupKey, Signal[]> = {
    inbox: [],
    inProgress: [],
    toPublish: [],
    published: [],
    rejected: [],
  }
  for (const s of filtered.value) {
    buckets[groupOfStatus(s.status)].push(s)
  }
  return GROUP_META.map(m => ({ ...m, items: buckets[m.key] }))
})

const visibleStreamGroups = computed(() =>
  grouped.value.filter(g => g.items.length > 0),
)

function displayedItemsForGroup(g: GroupedSignals): Signal[] {
  if (g.key === 'published' && !showAllPublished.value) {
    return g.items.slice(0, PUBLISHED_LIMIT)
  }
  return g.items
}

const boardColumns = computed(() =>
  grouped.value
    .filter(g => g.key !== 'rejected')
    .map(g => ({
      ...g,
      items: g.key === 'published' ? g.items.slice(0, BOARD_PUBLISHED_LIMIT) : g.items,
    })),
)

const flatVisibleSignals = computed<Signal[]>(() => {
  const out: Signal[] = []
  for (const g of visibleStreamGroups.value) {
    if (!openGroups[g.key]) continue
    out.push(...displayedItemsForGroup(g))
  }
  return out
})

function toggleGroup(key: SignalGroupKey) {
  openGroups[key] = !openGroups[key]
}

function toggleExpand(id: number) {
  focusedId.value = id
  expandedId.value = expandedId.value === id ? null : id
}

function toggle(id: number) {
  selected.value = selected.value.includes(id)
    ? selected.value.filter(i => i !== id)
    : [...selected.value, id]
}

// ── Raccourcis clavier (j/k/↓/↑, Entrée, v, x) ──
function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

function onKeydown(e: KeyboardEvent) {
  if (layoutMode.value !== 'stream') return
  if (e.metaKey || e.ctrlKey || e.altKey) return
  if (isTypingTarget(e.target)) return
  const list = flatVisibleSignals.value
  if (!list.length) return

  if (e.key === 'j' || e.key === 'ArrowDown') {
    e.preventDefault()
    const idx = list.findIndex(s => s.id === focusedId.value)
    const next = idx < 0 ? 0 : Math.min(list.length - 1, idx + 1)
    focusedId.value = list[next].id
  } else if (e.key === 'k' || e.key === 'ArrowUp') {
    e.preventDefault()
    const idx = list.findIndex(s => s.id === focusedId.value)
    const prev = idx < 0 ? 0 : Math.max(0, idx - 1)
    focusedId.value = list[prev].id
  } else if (e.key === 'Enter' && focusedId.value !== null) {
    e.preventDefault()
    expandedId.value = expandedId.value === focusedId.value ? null : focusedId.value
  } else if (e.key === 'v' && focusedId.value !== null) {
    const cur = list.find(s => s.id === focusedId.value)
    if (cur && cur.status === 'PENDING') {
      e.preventDefault()
      bulk([cur.id], 'QUEUED')
    }
  } else if (e.key === 'x' && focusedId.value !== null) {
    const cur = list.find(s => s.id === focusedId.value)
    if (cur && canReject(cur.status)) {
      e.preventDefault()
      bulk([cur.id], 'REJECTED')
    }
  }
}

// ── SSE direct (auth token + backoff exponentiel + reconnexion sur changement de pipeline) ──
let eventSource: EventSource | null = null
let sseReloadTimer: ReturnType<typeof setTimeout> | null = null
let sseReconnectTimer: ReturnType<typeof setTimeout> | null = null
let sseRetryDelay = 1000
let sseStopped = false

function scheduleLiveReload() {
  if (sseReloadTimer) clearTimeout(sseReloadTimer)
  sseReloadTimer = setTimeout(() => load(), 250)
}

function closeEvents() {
  if (sseReconnectTimer) {
    clearTimeout(sseReconnectTimer)
    sseReconnectTimer = null
  }
  if (eventSource) {
    eventSource.close()
    eventSource = null
  }
}

function scheduleReconnect() {
  if (sseStopped || sseReconnectTimer) return
  const delay = sseRetryDelay
  sseRetryDelay = Math.min(30_000, sseRetryDelay * 2)
  sseReconnectTimer = setTimeout(() => {
    sseReconnectTimer = null
    if (!sseStopped) connectEvents()
  }, delay)
}

function connectEvents() {
  if (typeof EventSource === 'undefined' || sseStopped) return
  closeEvents()
  const url = withDaemonAuthQuery(`${getApiBase()}/api/events`)
  const es = new EventSource(url)
  eventSource = es

  const onOpen = () => {
    store.liveConnected = true
    sseRetryDelay = 1000
  }
  es.addEventListener('open', onOpen)
  es.addEventListener('connected', onOpen)
  es.addEventListener('error', () => {
    store.liveConnected = false
    if (eventSource === es) {
      es.close()
      eventSource = null
      scheduleReconnect()
    }
  })

  for (const evName of [
    'signal_ready',
    'signal_auto_published',
    'signal_scheduled',
    'duplicate_merged',
    'signal_dropped',
    'thread_muted',
  ]) {
    es.addEventListener(evName, (evt: MessageEvent) => {
      if (evName === 'signal_auto_published') {
        try {
          const payload = JSON.parse(evt.data || '{}')
          toast.success(payload.title ? `Publié en direct : ${payload.title}` : 'Signal publié en direct')
        } catch {
          toast.success('Signal publié en direct')
        }
      }
      if (evName === 'signal_scheduled') {
        pipes.refresh(true)
      }
      scheduleLiveReload()
    })
  }
}

onMounted(() => {
  sseStopped = false
  load()
  pipes.refresh()
  connectEvents()
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  sseStopped = true
  window.removeEventListener('keydown', onKeydown)
  if (sseReloadTimer) clearTimeout(sseReloadTimer)
  if (searchTimer) clearTimeout(searchTimer)
  closeEvents()
  store.liveConnected = false
})

watch(() => cfg.activePipelineId, () => {
  sseRetryDelay = 1000
  load()
  connectEvents()
})

let searchTimer: ReturnType<typeof setTimeout> | null = null
watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(load, 350)
})
watch(geo, load)

async function bulk(ids: number[], status: string) {
  try {
    await store.bulkUpdate(ids, status)
    selected.value = []
    if (ids.includes(expandedId.value ?? -1)) expandedId.value = null
    load()
    const n = ids.length
    const verb = status === 'QUEUED' ? 'validé' : status === 'PENDING' ? 'remis à valider' : 'rejeté'
    toast.success(`${n} signal${n > 1 ? 's' : ''} ${verb}${n > 1 && status !== 'PENDING' ? 's' : ''}`)
  } catch {
    toast.error('Impossible de mettre à jour : daemon injoignable')
  }
}

async function delOne(id: number) {
  try {
    await store.remove([id])
    if (expandedId.value === id) expandedId.value = null
    load()
    toast.success('Signal supprimé')
  } catch {
    toast.error('Suppression impossible : daemon injoignable')
  }
}

async function delSelected() {
  const n = selected.value.length
  try {
    await store.remove(selected.value)
    selected.value = []
    load()
    toast.success(`${n} signal${n > 1 ? 's' : ''} supprimé${n > 1 ? 's' : ''}`)
  } catch {
    toast.error('Suppression impossible : daemon injoignable')
  }
}

const formatChoices = computed(() =>
  cfg.formats.map(f => ({
    id: String(f.id).toUpperCase(),
    label: shortFormat(f.nom || f.id),
    couleur: f.couleur || '#888',
  })),
)

async function changeFormat(signalId: number, formatId: string) {
  try {
    const res = await api('/api/signals', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids: [signalId], taxonomy: formatId }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    toast.success(`Format mis à jour (${formatId})`)
    load()
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de changer le format')
  }
}

async function muteDossier(threadId: number) {
  try {
    await store.muteThread(threadId, 24)
    toast.success('Sujet mis en sourdine pour 24h')
    load()
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de muter ce sujet')
  }
}

function refresh() { load() }
function openThread(threadId: number) {
  router.push({ path: '/dossiers', query: { thread: String(threadId) } })
}
async function doScan() {
  scanOpen.value = false
  try {
    await system.triggerScan()
    toast.success('Scan lancé')
    setTimeout(() => load(), 2500)
    setTimeout(() => load(), 8000)
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de lancer le scan')
  }
}

function openInSlide(s: { source_title?: string; flash_content?: string }) {
  router.push({
    path: '/slide',
    query: { title: s.source_title ?? '', body: s.flash_content ?? '' },
  })
}

const FINAL_STATUSES = ['PUBLISHED', 'REJECTED', 'REJECTED_ERROR']
function canReject(status: string) { return !FINAL_STATUSES.includes(status) }
function canDelete(status: string) { return !FINAL_STATUSES.includes(status) }

function shortFormat(t: string) {
  return t.replace(/📌|🔴|🔎|🚨|💅/g, '').trim() || t
}
function dotFiabilite(f: string) {
  return f === 'haute' ? 'bg-emerald-500' : f === 'moyenne' ? 'bg-amber-400' : 'bg-destructive'
}
function timeAgoShort(iso: string) {
  const diff = Date.now() - new Date(iso).getTime()
  const m = Math.floor(diff / 60000)
  if (m < 60) return `${Math.max(1, m)} min`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} h`
  return new Date(iso).toLocaleDateString('fr-FR', { day: '2-digit', month: 'short' })
}
</script>

<style scoped>
.fadeup-enter-active,
.fadeup-leave-active {
  transition: all 150ms ease;
}
.fadeup-enter-from,
.fadeup-leave-to {
  opacity: 0;
  transform: translate(-50%, 10px);
}
</style>
