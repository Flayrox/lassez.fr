<template>
  <div class="space-y-3">
    <p class="text-xs text-muted-foreground">
      Affaires regroupées automatiquement par le robot pour éviter les doublons. Fusionne, sépare ou mets en sourdine un sujet.
    </p>

    <div v-if="error" class="rounded-md border border-destructive/40 bg-destructive/10 px-4 py-2.5 text-xs text-destructive">
      Impossible de charger les sujets suivis ({{ error }}).
    </div>

    <!-- Barre de fusion groupée -->
    <div
      v-if="selectedIds.length >= 2"
      class="flex flex-wrap items-center justify-between gap-2 rounded-md border border-border bg-muted/40 px-3 py-2 text-xs"
    >
      <span class="font-medium">{{ selectedIds.length }} sujets sélectionnés</span>
      <div class="flex flex-wrap items-center gap-2">
        <span class="text-muted-foreground">Cible :</span>
        <select
          v-model.number="bulkTargetId"
          class="h-7 rounded-md border border-input bg-background px-2 text-xs outline-none transition-colors focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-ring"
        >
          <option v-for="id in selectedIds" :key="id" :value="id">
            #{{ id }} · {{ titleOfId(id) }}
          </option>
        </select>
        <Button size="sm" :disabled="merging" @click="confirmBulkMerge">
          {{ merging ? 'Fusion…' : 'Fusionner' }}
        </Button>
        <Button variant="ghost" size="sm" @click="selectedIds = []">Annuler</Button>
      </div>
    </div>

    <div class="overflow-hidden rounded-md border border-border bg-background">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b px-3 py-2">
        <div class="inline-flex h-7 items-center rounded-md bg-muted/50 p-0.5 text-[11px]">
          <button
            v-for="opt in filterOptions"
            :key="opt.value"
            type="button"
            class="h-6 rounded-sm px-2.5 cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
            :class="filter === opt.value ? 'bg-background text-foreground font-medium shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
            @click="filter = opt.value"
          >
            {{ opt.label }} ({{ opt.count }})
          </button>
        </div>

        <div class="flex w-full items-center gap-1.5 sm:w-auto">
          <div class="relative flex-1 sm:w-56">
            <SearchIcon class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input v-model="query" class="h-7 pl-8 text-xs" placeholder="Filtrer un sujet…" />
          </div>
          <Button variant="ghost" size="icon-sm" class="shrink-0" :disabled="loading" title="Actualiser" @click="load">
            <RefreshCwIcon class="size-3.5" :class="loading ? 'animate-spin' : ''" />
          </Button>
        </div>
      </div>

      <Table v-if="!loading && filtered.length > 0">
        <TableHeader>
          <TableRow class="hover:bg-transparent">
            <TableHead class="w-8 pl-3"></TableHead>
            <TableHead class="text-[11px]">Sujet</TableHead>
            <TableHead class="text-[11px] w-24">Sources</TableHead>
            <TableHead class="text-[11px] w-28 hidden sm:table-cell">Statut</TableHead>
            <TableHead class="text-[11px] w-32 hidden md:table-cell">Mis à jour</TableHead>
            <TableHead class="text-[11px] w-28 text-right">Action</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="t in filtered"
            :key="t.id"
            class="cursor-pointer"
            @click="openThread(t)"
          >
            <TableCell class="py-2.5 pl-3 pr-0" @click.stop>
              <input
                type="checkbox"
                :checked="selectedIds.includes(t.id)"
                class="accent-primary cursor-pointer"
                :aria-label="`Sélectionner ${threadTitle(t)}`"
                @change="toggleSelect(t.id)"
              />
            </TableCell>
            <TableCell class="py-2.5">
              <p class="text-xs font-medium leading-snug">{{ threadTitle(t) }}</p>
              <p v-if="t.summary" class="text-muted-foreground mt-0.5 line-clamp-1 text-[11px]">{{ t.summary }}</p>
            </TableCell>
            <TableCell class="py-2.5 font-mono text-xs">
              {{ t.source_count || 1 }} source{{ (t.source_count || 1) > 1 ? 's' : '' }}
            </TableCell>
            <TableCell class="py-2.5 hidden sm:table-cell">
              <Badge v-if="isMuted(t)" variant="outline" class="border-warning/40 bg-warning/10 text-warning text-[10px]">
                En sourdine
              </Badge>
              <Badge v-else variant="outline" class="border-emerald-500/40 bg-emerald-500/10 text-emerald-400 text-[10px]">
                Actif
              </Badge>
            </TableCell>
            <TableCell class="py-2.5 text-muted-foreground text-[11px] hidden md:table-cell">
              {{ formatDate(t.updated_at || t.created_at) }}
            </TableCell>
            <TableCell class="py-2.5 text-right" @click.stop>
              <Button
                v-if="isMuted(t)"
                variant="outline"
                size="sm"
                :disabled="busyId === t.id"
                @click="toggleMute(t, true)"
              >
                Réactiver
              </Button>
              <Button
                v-else
                variant="ghost"
                size="sm"
                :disabled="busyId === t.id"
                @click="toggleMute(t, false)"
              >
                Muter 24h
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>

      <div v-else-if="loading" class="space-y-2.5 p-4">
        <Skeleton v-for="i in 5" :key="i" class="h-8 w-full" />
      </div>

      <div v-else class="m-3 rounded-md border border-dashed border-border/70 py-12 text-center text-xs text-muted-foreground">
        Aucun sujet suivi pour l’instant.
      </div>
    </div>

    <!-- Aperçu enrichi d'un sujet en tiroir latéral Sheet -->
    <Sheet :open="!!selectedThread" @update:open="(v: boolean) => { if (!v) closeSheet() }">
      <SheetContent side="right" class="flex w-full flex-col gap-0 p-0 sm:max-w-lg">
        <SheetHeader v-if="selectedThread" class="border-b px-5 py-4 pr-12">
          <SheetTitle class="text-sm leading-snug">{{ threadTitle(selectedThread) }}</SheetTitle>
          <SheetDescription class="flex flex-wrap items-center gap-2 pt-1 text-xs">
            <Badge v-if="isMuted(selectedThread)" variant="outline" class="border-warning/40 bg-warning/10 text-warning text-[10px]">
              En sourdine
            </Badge>
            <Badge v-else variant="outline" class="border-emerald-500/40 bg-emerald-500/10 text-emerald-400 text-[10px]">
              Actif
            </Badge>
            <span class="font-mono text-[11px] text-muted-foreground">
              #{{ selectedThread.id }} · {{ selectedThread.source_count || 1 }} source{{ (selectedThread.source_count || 1) > 1 ? 's' : '' }}
            </span>
            <Badge v-if="threadDetail?.cluster_label" variant="outline" class="text-[10px]">
              {{ threadDetail.cluster_label }}
            </Badge>
          </SheetDescription>
        </SheetHeader>

        <div v-if="selectedThread" class="flex-1 overflow-y-auto space-y-5 px-5 py-4 text-xs">
          <p v-if="selectedThread.summary" class="leading-relaxed text-muted-foreground whitespace-pre-line">
            {{ selectedThread.summary }}
          </p>
          <p v-else class="text-muted-foreground">Aucun résumé disponible pour ce sujet.</p>

          <div class="text-[11px] text-muted-foreground">
            Mis à jour : <span class="font-mono text-foreground">{{ formatDate(selectedThread.updated_at || selectedThread.created_at) }}</span>
          </div>

          <div v-if="detailLoading" class="space-y-2 border-t pt-4">
            <Skeleton v-for="i in 3" :key="i" class="h-10 w-full" />
          </div>

          <template v-else-if="threadDetail">
            <!-- Signaux / articles liés -->
            <section class="space-y-2 border-t pt-4">
              <div class="flex items-center justify-between">
                <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
                  Signaux liés ({{ threadDetail.signals.length }})
                </h3>
              </div>
              <ul v-if="threadDetail.signals.length > 0" class="divide-y divide-border/60 rounded-md border border-border/70">
                <li
                  v-for="sig in threadDetail.signals"
                  :key="sig.id"
                  class="flex items-start justify-between gap-2 px-3 py-2"
                >
                  <div class="min-w-0 flex-1 space-y-0.5">
                    <p class="text-xs font-medium leading-snug text-foreground line-clamp-2">{{ sig.title }}</p>
                    <div class="flex flex-wrap items-center gap-2 text-[10px] text-muted-foreground">
                      <span v-if="sig.status" class="font-mono">{{ sig.status }}</span>
                      <a v-if="sig.url" :href="sig.url" target="_blank" rel="noopener" class="text-info hover:underline truncate max-w-[200px]">
                        Source
                      </a>
                    </div>
                  </div>
                  <Button
                    v-if="threadDetail.signals.length > 1"
                    variant="ghost"
                    size="sm"
                    class="h-6 shrink-0 px-2 text-[10px] text-muted-foreground hover:text-foreground"
                    :disabled="splittingId === sig.id"
                    title="Détacher ce signal dans un nouveau sujet"
                    @click="splitSignal(sig.id)"
                  >
                    {{ splittingId === sig.id ? '…' : 'Séparer' }}
                  </Button>
                </li>
              </ul>
              <p v-else class="text-[11px] text-muted-foreground">Aucun signal détaillé rattaché.</p>
            </section>

            <!-- Voisins cosinus les plus proches -->
            <section class="space-y-2 border-t pt-4">
              <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
                Sujets proches ({{ threadDetail.neighbors.length }})
              </h3>
              <ul v-if="threadDetail.neighbors.length > 0" class="divide-y divide-border/60 rounded-md border border-border/70">
                <li
                  v-for="nb in threadDetail.neighbors"
                  :key="nb.id"
                  class="flex items-center justify-between gap-2 px-3 py-2"
                >
                  <div class="min-w-0 flex-1">
                    <p class="truncate text-xs font-medium text-foreground">{{ nb.title }}</p>
                    <p class="font-mono text-[10px] text-muted-foreground">
                      #{{ nb.id }}
                      <template v-if="nb.similarity !== null"> · cos {{ nb.similarity.toFixed(2) }}</template>
                      <template v-if="nb.source_count"> · {{ nb.source_count }} src</template>
                    </p>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    class="h-6 shrink-0 px-2 text-[10px]"
                    :disabled="merging"
                    @click="mergeThreads([nb.id], selectedThread.id)"
                  >
                    Fusionner
                  </Button>
                </li>
              </ul>
              <p v-else class="text-[11px] text-muted-foreground">Aucun voisin vectoriel détecté.</p>
            </section>
          </template>
        </div>

        <SheetFooter v-if="selectedThread" class="flex-row justify-end gap-2 border-t px-5 py-3">
          <Button
            v-if="isMuted(selectedThread)"
            variant="outline"
            size="sm"
            :disabled="busyId === selectedThread.id"
            @click="toggleMute(selectedThread, true)"
          >
            Réactiver
          </Button>
          <Button
            v-else
            variant="outline"
            size="sm"
            :disabled="busyId === selectedThread.id"
            @click="toggleMute(selectedThread, false)"
          >
            Muter 24h
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RefreshCwIcon, SearchIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { api } from '../lib/api'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '../components/ui/sheet'
import { Skeleton } from '../components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui/table'

interface StoryThread {
  id: number
  canonical_title?: string
  title?: string
  summary?: string
  source_count: number
  cooldown_until?: string | null
  created_at?: string
  updated_at?: string
}

interface ThreadSignalItem {
  id: number
  title: string
  url?: string
  status?: string
}

interface ThreadNeighborItem {
  id: number
  title: string
  similarity: number | null
  source_count?: number
}

interface ThreadDetail {
  cluster_label: string | null
  signals: ThreadSignalItem[]
  neighbors: ThreadNeighborItem[]
}

const route = useRoute()
const router = useRouter()

const threads = ref<StoryThread[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const filter = ref('all')
const query = ref('')
const busyId = ref<number | null>(null)
const selectedThread = ref<StoryThread | null>(null)
const threadDetail = ref<ThreadDetail | null>(null)
const detailLoading = ref(false)
const merging = ref(false)
const splittingId = ref<number | null>(null)
const selectedIds = ref<number[]>([])
const bulkTargetId = ref<number | null>(null)

function threadTitle(t: Pick<StoryThread, 'id' | 'canonical_title' | 'title'>): string {
  return t.canonical_title?.trim() || t.title?.trim() || `Sujet #${t.id}`
}

function titleOfId(id: number): string {
  const found = threads.value.find((t) => t.id === id)
  return found ? threadTitle(found) : `Sujet #${id}`
}

function isMuted(t: StoryThread) {
  if (!t.cooldown_until) return false
  const ts = new Date(t.cooldown_until).getTime()
  return Number.isFinite(ts) && ts > Date.now()
}

const activeCount = computed(() => threads.value.filter((t) => !isMuted(t)).length)
const mutedCount = computed(() => threads.value.filter((t) => isMuted(t)).length)
const filterOptions = computed(() => [
  { value: 'all', label: 'Tous', count: threads.value.length },
  { value: 'active', label: 'Actifs', count: activeCount.value },
  { value: 'muted', label: 'En sourdine', count: mutedCount.value },
])

const filtered = computed(() => {
  const needle = query.value.trim().toLowerCase()
  return threads.value.filter((t) => {
    if (filter.value === 'active' && isMuted(t)) return false
    if (filter.value === 'muted' && !isMuted(t)) return false
    if (!needle) return true
    return `${threadTitle(t)} ${t.summary || ''}`.toLowerCase().includes(needle)
  })
})

function formatDate(iso?: string) {
  if (!iso) return 'n/d'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return 'n/d'
  return d.toLocaleString('fr-FR', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })
}

function toggleSelect(id: number) {
  if (selectedIds.value.includes(id)) {
    selectedIds.value = selectedIds.value.filter((x) => x !== id)
    if (bulkTargetId.value === id) bulkTargetId.value = selectedIds.value[0] ?? null
  } else {
    selectedIds.value = [...selectedIds.value, id]
    if (!bulkTargetId.value) bulkTargetId.value = id
  }
}

function normalizeDetail(payload: any): ThreadDetail {
  const root = payload?.data ?? payload ?? {}
  const rawSignals = Array.isArray(root.signals)
    ? root.signals
    : Array.isArray(root.articles)
      ? root.articles
      : []
  const rawNeighbors = Array.isArray(root.neighbors)
    ? root.neighbors
    : Array.isArray(root.nearest_neighbors)
      ? root.nearest_neighbors
      : Array.isArray(root.similar_threads)
        ? root.similar_threads
        : []
  const cluster = root.cluster?.label ?? root.cluster_label ?? root.event_cluster?.label ?? null
  return {
    cluster_label: typeof cluster === 'string' && cluster.trim() ? cluster.trim() : null,
    signals: rawSignals
      .filter((s: any) => s && (typeof s.id === 'number' || typeof s.id === 'string'))
      .map((s: any) => ({
        id: Number(s.id),
        title: String(s.source_title ?? s.title ?? `Signal #${s.id}`),
        url: typeof (s.source_url ?? s.url) === 'string' ? (s.source_url ?? s.url) : undefined,
        status: typeof s.status === 'string' ? s.status : undefined,
      })),
    neighbors: rawNeighbors
      .filter((n: any) => n && (typeof n.id === 'number' || typeof n.id === 'string'))
      .map((n: any) => ({
        id: Number(n.id),
        title: String(n.canonical_title ?? n.title ?? `Sujet #${n.id}`),
        similarity: typeof (n.similarity ?? n.cosine ?? n.score) === 'number'
          ? Number(n.similarity ?? n.cosine ?? n.score)
          : null,
        source_count: typeof n.source_count === 'number' ? n.source_count : undefined,
      })),
  }
}

async function fetchDetail(id: number) {
  detailLoading.value = true
  threadDetail.value = null
  try {
    const res = await api(`/api/threads/${id}`)
    if (res.status === 404 || res.status === 501) {
      threadDetail.value = null
      return
    }
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const json = await res.json()
    threadDetail.value = normalizeDetail(json)
  } catch {
    threadDetail.value = null
  } finally {
    detailLoading.value = false
  }
}

function openThread(t: StoryThread) {
  selectedThread.value = t
  fetchDetail(t.id)
}

function closeSheet() {
  selectedThread.value = null
  threadDetail.value = null
  if (route.query.thread) {
    const next = { ...route.query }
    delete next.thread
    router.replace({ path: route.path, query: next })
  }
}

async function load() {
  loading.value = true
  error.value = null
  try {
    const res = await api('/api/threads')
    const json = await res.json()
    if (!res.ok) throw new Error(json.error || `HTTP ${res.status}`)
    threads.value = Array.isArray(json.data) ? json.data : []
    maybeOpenFromQuery()
  } catch (e: any) {
    error.value = e.message
    threads.value = []
  } finally {
    loading.value = false
  }
}

function maybeOpenFromQuery() {
  const rawId = Number(route.query.thread)
  if (!Number.isFinite(rawId) || rawId <= 0) return
  const found = threads.value.find((t) => t.id === rawId)
  if (found) openThread(found)
}

watch(() => route.query.thread, () => maybeOpenFromQuery())

async function mergeThreads(sourceIds: number[], targetId: number) {
  const filteredSources = sourceIds.filter((id) => id !== targetId)
  if (!filteredSources.length) return
  merging.value = true
  try {
    const res = await api('/api/threads/merge', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ source_ids: filteredSources, target_id: targetId }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    toast.success(`Fusion réussie (${filteredSources.length + 1} sujets)`)
    selectedIds.value = []
    bulkTargetId.value = null
    await load()
    if (selectedThread.value?.id === targetId) await fetchDetail(targetId)
  } catch (e: any) {
    toast.error(e?.message || 'Fusion impossible')
  } finally {
    merging.value = false
  }
}

async function confirmBulkMerge() {
  const target = bulkTargetId.value ?? selectedIds.value[0]
  if (!target) return
  await mergeThreads(selectedIds.value, target)
}

async function splitSignal(signalId: number) {
  splittingId.value = signalId
  try {
    const res = await api('/api/threads/split', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ signal_id: signalId }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    toast.success('Signal détaché dans un nouveau sujet')
    await load()
    if (selectedThread.value) await fetchDetail(selectedThread.value.id)
  } catch (e: any) {
    toast.error(e?.message || 'Séparation impossible')
  } finally {
    splittingId.value = null
  }
}

async function toggleMute(t: StoryThread, unmute: boolean) {
  busyId.value = t.id
  try {
    const res = await api('/api/threads/mute', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(unmute ? { id: t.id, unmute: true } : { id: t.id, hours: 24 }),
    })
    const json = await res.json()
    if (!res.ok) throw new Error(json.error || `HTTP ${res.status}`)
    toast.success(unmute ? 'Sujet réactivé' : 'Sujet mis en sourdine pour 24h')
    await load()
  } catch (e: any) {
    toast.error(e?.message || 'Action impossible')
  } finally {
    busyId.value = null
  }
}

onMounted(load)
</script>
