<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-lg font-semibold">Dossiers</h1>
        <p class="text-muted-foreground mt-0.5 text-xs">
          Regroupement vectoriel en cours : suis les affaires actives, le nombre de sources et les mises en sourdine.
        </p>
      </div>
      <Button variant="outline" size="sm" :disabled="loading" @click="load">
        <RefreshCwIcon data-icon="inline-start" />
        Actualiser
      </Button>
    </div>

    <div v-if="error" class="border-destructive/40 bg-destructive/10 text-destructive rounded-lg border px-4 py-3 text-xs">
      Impossible de charger les dossiers ({{ error }}).
    </div>

    <Card class="gap-0 overflow-hidden py-0">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b px-3 py-2.5">
        <Tabs v-model="filter">
          <TabsList class="h-8">
            <TabsTrigger value="all" class="text-xs px-2.5">Tous ({{ threads.length }})</TabsTrigger>
            <TabsTrigger value="active" class="text-xs px-2.5">Actifs ({{ activeCount }})</TabsTrigger>
            <TabsTrigger value="muted" class="text-xs px-2.5">En sourdine ({{ mutedCount }})</TabsTrigger>
          </TabsList>
        </Tabs>

        <div class="relative w-full sm:w-64">
          <SearchIcon class="text-muted-foreground pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2" />
          <Input v-model="query" class="h-8 pl-8 text-xs" placeholder="Filtrer un dossier…" />
        </div>
      </div>

      <Table v-if="!loading && filtered.length > 0">
        <TableHeader>
          <TableRow>
            <TableHead class="text-[11px]">Dossier</TableHead>
            <TableHead class="text-[11px] w-28">Sources</TableHead>
            <TableHead class="text-[11px] w-36 hidden sm:table-cell">Statut</TableHead>
            <TableHead class="text-[11px] w-36 hidden md:table-cell">Mis à jour</TableHead>
            <TableHead class="text-[11px] w-36 text-right">Action</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="t in filtered" :key="t.id">
            <TableCell class="py-2.5">
              <p class="text-xs font-medium leading-snug">{{ t.title || `Dossier #${t.id}` }}</p>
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
            <TableCell class="py-2.5 text-right">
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
        Aucun dossier ne correspond à ce filtre.
      </div>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RefreshCwIcon, SearchIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { api } from '../lib/api'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card } from '../components/ui/card'
import { Input } from '../components/ui/input'
import { Skeleton } from '../components/ui/skeleton'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '../components/ui/tabs'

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

function isMuted(t: StoryThread) {
  if (!t.cooldown_until) return false
  const ts = new Date(t.cooldown_until).getTime()
  return Number.isFinite(ts) && ts > Date.now()
}

const activeCount = computed(() => threads.value.filter((t) => !isMuted(t)).length)
const mutedCount = computed(() => threads.value.filter((t) => isMuted(t)).length)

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
    toast.success(unmute ? 'Dossier réactivé' : 'Dossier mis en sourdine pour 24h')
    await load()
  } catch (e: any) {
    toast.error(e?.message || 'Action impossible')
  } finally {
    busyId.value = null
  }
}

onMounted(load)
</script>
