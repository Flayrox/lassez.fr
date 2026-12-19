<template>
  <div class="space-y-3">
    <p class="text-xs text-muted-foreground">
      Affaires regroupées automatiquement par le robot pour éviter les doublons. Mets un sujet en sourdine 24h s'il tourne en boucle.
    </p>

    <div v-if="error" class="border-destructive/40 bg-destructive/10 text-destructive rounded-lg border px-4 py-3 text-xs">
      Impossible de charger les sujets suivis ({{ error }}).
    </div>

    <div class="overflow-hidden rounded-lg border border-border bg-background">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b px-3 py-2">
        <div class="inline-flex items-center rounded-md bg-muted/50 p-0.5 text-xs">
          <button
            v-for="opt in filterOptions"
            :key="opt.value"
            type="button"
            class="rounded-sm px-2.5 py-1 transition-colors cursor-pointer"
            :class="filter === opt.value ? 'bg-background text-foreground font-medium shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
            @click="filter = opt.value"
          >
            {{ opt.label }} ({{ opt.count }})
          </button>
        </div>

        <div class="flex items-center gap-1.5 w-full sm:w-auto">
          <div class="relative flex-1 sm:w-56">
            <SearchIcon class="text-muted-foreground pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2" />
            <Input v-model="query" class="h-7 pl-8 text-xs" placeholder="Filtrer un sujet…" />
          </div>
          <Button variant="ghost" size="icon-xs" class="size-7 shrink-0" :disabled="loading" title="Actualiser" @click="load">
            <RefreshCwIcon class="size-3.5" />
          </Button>
        </div>
      </div>

      <Table v-if="!loading && filtered.length > 0">
        <TableHeader>
          <TableRow class="hover:bg-transparent">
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
            @click="selectedThread = t"
          >
            <TableCell class="py-2.5">
              <p class="text-xs font-medium leading-snug">{{ t.title || `Sujet #${t.id}` }}</p>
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
                class="h-7 text-xs"
                :disabled="busyId === t.id"
                @click="toggleMute(t, true)"
              >
                Réactiver
              </Button>
              <Button
                v-else
                variant="ghost"
                size="sm"
                class="h-7 text-xs"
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

      <div v-else class="py-12 text-center text-xs text-muted-foreground">
        Aucun sujet suivi pour l'instant.
      </div>
    </div>

    <!-- Aperçu rapide d'un sujet en tiroir latéral Sheet -->
    <Sheet :open="!!selectedThread" @update:open="(v: boolean) => { if (!v) selectedThread = null }">
      <SheetContent side="right" class="flex w-full flex-col gap-0 p-0 sm:max-w-md">
        <SheetHeader v-if="selectedThread" class="border-b px-5 py-4 pr-12">
          <SheetTitle class="text-sm leading-snug">{{ selectedThread.title || `Sujet #${selectedThread.id}` }}</SheetTitle>
          <SheetDescription class="flex flex-wrap items-center gap-2 pt-1 text-xs">
            <Badge v-if="isMuted(selectedThread)" variant="outline" class="border-warning/40 bg-warning/10 text-warning text-[10px]">
              En sourdine
            </Badge>
            <Badge v-else variant="outline" class="border-emerald-500/40 bg-emerald-500/10 text-emerald-400 text-[10px]">
              Actif
            </Badge>
            <span class="font-mono text-[11px] text-muted-foreground">
              {{ selectedThread.source_count || 1 }} source{{ (selectedThread.source_count || 1) > 1 ? 's' : '' }}
            </span>
          </SheetDescription>
        </SheetHeader>
        <div v-if="selectedThread" class="flex-1 overflow-y-auto space-y-4 px-5 py-4 text-xs">
          <p v-if="selectedThread.summary" class="leading-relaxed text-muted-foreground whitespace-pre-line">
            {{ selectedThread.summary }}
          </p>
          <p v-else class="text-muted-foreground">Aucun résumé disponible pour ce sujet.</p>
          <div class="border-t pt-3 text-[11px] text-muted-foreground">
            Mis à jour : <span class="font-mono text-foreground">{{ formatDate(selectedThread.updated_at || selectedThread.created_at) }}</span>
          </div>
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
import { computed, onMounted, ref } from 'vue'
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
  title: string
  summary?: string
  source_count: number
  cooldown_until?: string | null
  created_at?: string
  updated_at?: string
}

const threads = ref<StoryThread[]>([])
const loading = ref(false)
const error = ref<string | null>(null)
const filter = ref('all')
const query = ref('')
const busyId = ref<number | null>(null)
const selectedThread = ref<StoryThread | null>(null)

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
    return `${t.title || ''} ${t.summary || ''}`.toLowerCase().includes(needle)
  })
})

function formatDate(iso?: string) {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString('fr-FR', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' })
}

async function load() {
  loading.value = true
  error.value = null
  try {
    const res = await api('/api/threads')
    const json = await res.json()
    if (!res.ok) throw new Error(json.error || `HTTP ${res.status}`)
    threads.value = Array.isArray(json.data) ? json.data : []
  } catch (e: any) {
    error.value = e.message
    threads.value = []
  } finally {
    loading.value = false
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
