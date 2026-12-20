<template>
  <div :class="props.embedded ? 'space-y-3' : 'space-y-5'">
    <div class="flex flex-wrap items-center justify-end gap-1.5">
      <Button variant="ghost" size="sm" @click="importOpen = true"><DownloadIcon class="size-3.5" /> Importer</Button>
      <Button variant="ghost" size="sm" :class="editMode ? 'text-emerald-400' : ''" @click="editMode = !editMode">
        <PencilIcon class="size-3.5" /> {{ editMode ? 'Terminer' : 'Éditer' }}
      </Button>
      <Button variant="outline" size="sm" :disabled="testingAll" @click="testAllSources">
        <RadioIcon class="size-3.5" /> {{ testingAll ? `${bulkTest?.done ?? 0}/${bulkTest?.total ?? 0}` : 'Tester' }}
      </Button>
      <Button size="sm" @click="startAdd">+ Ajouter</Button>
    </div>

    <div class="overflow-hidden rounded-md border border-border bg-background">
      <!-- Toolbar -->
      <div class="flex flex-wrap items-center gap-2" :class="props.embedded ? 'px-3 py-2' : 'px-4 py-2.5'">
        <div class="flex h-7 max-w-xs flex-1 items-center gap-2 rounded-md border border-input bg-input/25 px-2.5 transition-colors focus-within:border-ring focus-within:ring-1 focus-within:ring-ring">
          <SearchIcon class="size-3.5 text-muted-foreground" />
          <input v-model="search" placeholder="Rechercher une source…" class="w-full bg-transparent text-xs outline-none placeholder:text-muted-foreground" />
        </div>
        <div class="flex h-7 items-center overflow-hidden rounded-md border border-input bg-input/25 p-0.5">
          <button
            v-for="f in trustFilters"
            :key="f.key"
            type="button"
            class="inline-flex h-6 items-center gap-1.5 rounded-sm px-2 text-[11px] font-medium cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
            :class="trustFilter === f.key ? 'bg-muted text-foreground' : 'text-muted-foreground hover:text-foreground'"
            @click="trustFilter = f.key"
          >
            <span v-if="f.key !== 'all'" class="size-1.5 rounded-full" :class="dotClass(f.key)"></span>{{ f.label }}
          </button>
        </div>
        <span class="text-muted-foreground ml-auto flex flex-wrap items-center gap-2 text-[11px]">
          <span v-if="cacheStats.total > 0" class="font-mono text-[10px]">
            <span class="text-emerald-400">{{ cacheStats.hit304 }}</span> cache · {{ cacheStats.fresh200 }} frais
          </span>
          <span>{{ filtered.length }}/{{ store.sources.list.length }} source{{ store.sources.list.length > 1 ? 's' : '' }} · {{ activeCount }} active{{ activeCount > 1 ? 's' : '' }}</span>
        </span>
      </div>

      <!-- Table -->
      <table class="w-full border-collapse text-left">
        <thead>
          <tr class="text-muted-foreground border-y border-border text-[10px] tracking-wider uppercase">
            <th class="w-24 py-2 pl-4 pr-3 font-medium">Fiabilité</th>
            <th class="py-2 pr-3 font-medium">Source</th>
            <th class="hidden py-2 pr-3 font-medium lg:table-cell">Biais</th>
            <th class="hidden py-2 pr-3 font-medium md:table-cell">Santé</th>
            <th class="py-2 pr-3 font-medium">Active</th>
            <th class="py-2 pl-3 pr-4"></th>
          </tr>
        </thead>
        <tbody>
          <!-- Ligne d'ajout inline : Entrée = valider, Échap = annuler -->
          <tr v-if="adding" class="border-emerald-500/40 bg-emerald-500/10 border-b">
            <td colspan="6" class="py-2 pl-4 pr-4">
              <div class="flex items-center gap-2">
                <input ref="addInput" v-model="newUrl" placeholder="https://exemple.com/rss (Entrée pour valider)"
                  class="h-8 min-w-0 flex-1 rounded-md border border-input bg-transparent px-2.5 font-mono text-xs outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-ring"
                  @keydown.enter="confirmAdd" @keydown.esc="adding = false" />
                <span v-if="newUrl.trim() && !duplicateError" class="text-muted-foreground shrink-0 whitespace-nowrap text-[11px]">
                  <span class="inline-block size-2 rounded-full align-middle" :class="dotClass(detectTrust(newUrl))"></span>
                  <span class="align-middle capitalize">{{ trustLabel(detectTrust(newUrl)) }}</span>
                </span>
                <Button size="sm" :disabled="!newUrl.trim() || !!duplicateError" @click="confirmAdd" title="Ajouter"><CheckIcon /></Button>
                <Button size="sm" variant="ghost" @click="adding = false" title="Annuler"><XIcon /></Button>
              </div>
              <p v-if="duplicateError" class="text-destructive mt-1 text-[11px]">{{ duplicateError }}</p>
            </td>
          </tr>
          <tr v-for="s in filtered" :key="s.id" class="hover:bg-muted/50 focus-within:bg-muted/30 group border-b border-border/50 transition-colors" :class="editMode ? 'bg-emerald-500/5' : ''">
            <!-- Trust dot : clic pour cycler -->
            <td class="py-2 pl-4">
              <button type="button" @click="cycleTrust(s.id)" :title="`Fiabilité ${trustLabel(s.trust)} · cliquer pour changer`"
                class="inline-flex items-center gap-1.5 rounded-md px-1.5 py-0.5 cursor-pointer transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring">
                <span class="size-2 rounded-full" :class="dotClass(s.trust)"></span>
                <span class="text-[11px] capitalize text-muted-foreground">{{ trustLabel(s.trust) }}</span>
              </button>
            </td>
            <td class="min-w-0 py-2.5 pr-3">
              <input
                v-if="editMode"
                :value="s.url"
                @input="setUrl(s.id, ($event.target as HTMLInputElement).value)"
                placeholder="https://…"
                class="h-7 w-full rounded-md border border-input bg-transparent px-2 font-mono text-xs outline-none placeholder:text-muted-foreground focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-ring"
              />
              <template v-else>
                <p class="truncate text-xs font-medium" :title="hostOf(s.url)">{{ hostOf(s.url) }}</p>
                <a :href="s.url" target="_blank" rel="noopener" class="text-muted-foreground hover:text-info line-clamp-1 text-[11px]">{{ s.url }}</a>
              </template>
            </td>
            <td class="hidden py-2.5 pr-3 lg:table-cell">
              <Select :model-value="s.bias" @update:model-value="(v) => setBias(s.id, String(v ?? ''))">
                <SelectTrigger size="sm" class="max-w-[150px]"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="b in BIAS_VALUES" :key="b" :value="b">{{ b }}</SelectItem>
                </SelectContent>
              </Select>
            </td>
            <td class="hidden py-2.5 pr-3 md:table-cell">
              <div class="flex flex-wrap items-center gap-1">
                <Badge :class="healthOf(s.url).cls" :title="healthTitle(s.url)" class="border">{{ healthOf(s.url).label }}</Badge>
                <Badge
                  v-if="cacheBadgeOf(s.url)"
                  variant="outline"
                  class="font-mono text-[10px]"
                  :class="cacheBadgeOf(s.url)!.cls"
                >
                  {{ cacheBadgeOf(s.url)!.label }}
                </Badge>
              </div>
            </td>
            <td class="py-2.5 pr-3"><Switch :model-value="s.active" @update:model-value="(v: boolean) => setActive(s.id, v)" /></td>
            <td class="py-2.5 pl-3 pr-4">
              <div class="group-hover:opacity-100 group-focus-within:opacity-100 flex justify-end gap-1 opacity-0 transition-opacity">
                <Button variant="ghost" size="icon-xs" :class="s.allowImages ? 'text-emerald-400' : 'text-muted-foreground/50'" :title="s.allowImages ? 'Images autorisées (cliquer pour couper)' : 'Images désactivées (cliquer pour autoriser)'" @click="toggleImages(s.id)">
                  <ImageIcon />
                </Button>
                <Button variant="ghost" size="icon-xs" :disabled="testingId === s.id" :title="testingId === s.id ? 'Test en cours…' : 'Tester ce flux (aspiration isolée, sans lancer un cycle)'" @click="testSource(s)">
                  <RadioIcon v-if="testingId !== s.id" />
                  <span v-else>…</span>
                </Button>
                <Button variant="ghost" size="icon-xs" class="hover:text-destructive" @click="removeOne(s.id)" title="Supprimer"><Trash2Icon /></Button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>

      <div v-if="filtered.length === 0" class="m-3 rounded-md border border-dashed border-border/70 py-14 text-center">
        <p class="text-sm font-medium">Aucune source</p>
        <p class="mt-1 text-xs text-muted-foreground">Ajoute des flux RSS ou importe une liste d’un coup.</p>
        <Button size="sm" class="mt-4" @click="startAdd">+ Ajouter une source</Button>
      </div>
    </div>

    <!-- Modal résultat du test de flux -->
    <Dialog v-model:open="testModal">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Test du flux</DialogTitle>
        </DialogHeader>
        <div v-if="testError" class="border-destructive/40 bg-destructive/10 mb-3 rounded-lg border p-3">
          <p class="text-destructive text-xs font-medium">❌ Aspiration impossible</p>
          <p class="text-muted-foreground mt-1 break-all font-mono text-[11px]">{{ testError }}</p>
          <p class="text-muted-foreground mt-2 text-[11px]">Vérifie l'URL et que le site répond.</p>
        </div>
        <template v-else-if="testResult">
          <div class="mb-1 flex items-center justify-between gap-2">
            <p class="truncate text-sm font-semibold" :title="testResult.title">{{ testResult.title || 'Flux sans titre' }}</p>
            <span class="text-muted-foreground shrink-0 whitespace-nowrap text-[11px]">{{ testResult.fetchMs }} ms</span>
          </div>
          <p class="text-muted-foreground mb-3 truncate font-mono text-[11px]" :title="testResult.url">{{ testResult.url }}</p>
          <p class="text-muted-foreground mb-2 text-xs">{{ testResult.articles.length }} article{{ testResult.articles.length > 1 ? 's' : '' }} récent{{ testResult.articles.length > 1 ? 's' : '' }}<span v-if="testResult.skipped"> · {{ testResult.skipped }} ignoré{{ testResult.skipped > 1 ? 's' : '' }} (sans titre/lien)</span></p>
          <ul v-if="testResult.articles.length" class="max-h-80 space-y-2 overflow-y-auto pr-1">
            <li v-for="(a, i) in testResult.articles" :key="i" class="border-border bg-input/30 rounded-lg border p-2.5">
              <a :href="a.link" target="_blank" rel="noopener" class="line-clamp-2 text-xs font-medium hover:text-info">{{ a.title }}</a>
              <p class="text-muted-foreground mt-0.5 text-[11px]">{{ a.publishedAt ? new Date(a.publishedAt).toLocaleString('fr-FR') : 'date inconnue' }}</p>
            </li>
          </ul>
          <p v-else class="text-muted-foreground text-xs">Le flux répond mais ne contient aucun article exploitable (titre + lien requis).</p>
        </template>
        <DialogFooter>
          <Button variant="outline" @click="testModal = false">Fermer</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Modal test de tous les flux -->
    <Dialog v-model:open="bulkModal">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Test des flux RSS</DialogTitle>
        </DialogHeader>
        <template v-if="!bulkResults">
          <p class="text-muted-foreground mb-2 text-xs">Test isolé de chaque flux (aucun effet sur le pipeline)…</p>
          <div class="flex items-center gap-3">
            <div class="border-input bg-input/30 h-2 flex-1 overflow-hidden rounded border">
              <div class="bg-emerald-500 h-full transition-all duration-200" :style="{ width: pct + '%' }"></div>
            </div>
            <span class="text-muted-foreground whitespace-nowrap text-xs">{{ bulkTest?.done ?? 0 }}/{{ bulkTest?.total ?? 0 }}</span>
          </div>
        </template>
        <template v-else>
          <div class="mb-3 flex items-center gap-4">
            <span class="text-emerald-400 text-xs font-medium">{{ okCount }} opérationnel{{ okCount > 1 ? 's' : '' }}</span>
            <span class="text-destructive text-xs font-medium">{{ failCount }} en échec</span>
          </div>
          <ul class="max-h-96 space-y-1.5 overflow-y-auto pr-1">
            <li v-for="r in sortedBulk" :key="r.url" class="border-border/60 bg-input/30 flex items-start justify-between gap-3 rounded-lg border px-3 py-2">
              <div class="min-w-0">
                <p class="truncate text-xs font-medium" :title="r.url">{{ hostOf(r.url) }}</p>
                <p class="text-muted-foreground truncate font-mono text-[11px]">{{ r.url }}</p>
              </div>
              <div class="shrink-0 text-right">
                <template v-if="r.ok">
                  <span class="text-emerald-400 text-[11px] font-semibold">OK</span>
                  <p class="text-muted-foreground text-[10px]">{{ r.articles ?? 0 }} article{{ (r.articles ?? 0) > 1 ? 's' : '' }} · {{ r.fetchMs }} ms</p>
                </template>
                <template v-else>
                  <span class="text-destructive text-[11px] font-semibold">ÉCHEC</span>
                  <p class="text-muted-foreground max-w-[220px] truncate text-[10px]" :title="r.error">{{ r.error }}</p>
                </template>
              </div>
            </li>
          </ul>
          <p class="text-muted-foreground mt-2 text-[11px]">Astuce : désactive dans la colonne « Active » les flux marqués en échec, puis vérifie leurs URLs.</p>
        </template>
        <DialogFooter>
          <Button variant="outline" @click="bulkModal = false" :disabled="testingAll">Fermer</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Modal importer -->
    <Dialog v-model:open="importOpen">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>Importer des sources</DialogTitle>
          <DialogDescription>Colle une liste d'URLs (une par ligne). Les doublons sont ignorés, la fiabilité détectée automatiquement.</DialogDescription>
        </DialogHeader>
        <Textarea v-model="csvPaste" :rows="8" placeholder="https://exemple.com/rss&#10;https://autre.fr/feed" />
        <DialogFooter>
          <Button variant="outline" @click="importOpen = false">Annuler</Button>
          <Button :disabled="csvLines === 0" @click="doImport">Importer {{ csvLines }} URL{{ csvLines > 1 ? 's' : '' }}</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, nextTick } from 'vue'
import { CheckIcon, DownloadIcon, ImageIcon, PencilIcon, RadioIcon, SearchIcon, Trash2Icon, XIcon } from '@lucide/vue'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '../components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Switch } from '../components/ui/switch'
import { Textarea } from '../components/ui/textarea'
import { useConfigStore, detectTrust, hostOf, BIAS_VALUES } from '../stores/config'
import { api } from '../lib/api'

const props = withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const store = useConfigStore()
const search = ref('')
const trustFilter = ref<'all' | 'high' | 'medium' | 'low'>('all')
const adding = ref(false)
const addInput = ref<HTMLInputElement | null>(null)
const importOpen = ref(false)
const newUrl = ref('')
const csvPaste = ref('')
const editMode = ref(false)

// Test isolé d'un flux (bouton ▶ par ligne) — POST /api/sources/test.
interface SourceTestArticle {
  title: string
  link: string
  publishedAt?: string
  snippet?: string
}
interface SourceTestResult {
  url: string
  title?: string
  articles: SourceTestArticle[]
  skipped?: number
  fetchMs?: number
}
const testingId = ref<string | null>(null)
const testModal = ref(false)
const testResult = ref<SourceTestResult | null>(null)
const testError = ref('')

async function testSource(s: { id: string; url: string }) {
  testingId.value = s.id
  testError.value = ''
  testResult.value = null
  try {
    const res = await api('/api/sources/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url: s.url, type: 'RSS' }),
    })
    const data = await res.json()
    if (data.ok && data.result) {
      testResult.value = data.result
    } else {
      testError.value = data.error || 'Erreur inconnue du daemon'
    }
  } catch {
    testError.value = 'Impossible de contacter le daemon (il est peut-être arrêté)'
  } finally {
    testingId.value = null
    testModal.value = true
  }
}

// ── Test en masse : tous les flux (actifs + désactivés) — le daemon aspire
// isolément chaque URL, on affiche lesquels répondent / échouent. ──
interface BulkResult {
  url: string
  ok: boolean
  error?: string
  articles?: number | null
  fetchMs?: number
}
const testingAll = ref(false)
const bulkModal = ref(false)
const bulkTest = ref<{ done: number; total: number } | null>(null)
const bulkResults = ref<BulkResult[] | null>(null)

async function runSourceTest(url: string): Promise<BulkResult> {
  try {
    const res = await api('/api/sources/test', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url, type: 'RSS' }),
    })
    const data = await res.json()
    if (data.ok && data.result) {
      return {
        url,
        ok: true,
        articles: data.result.articles?.length ?? 0,
        fetchMs: data.result.fetchMs,
      }
    }
    return { url, ok: false, error: data.error || 'Erreur inconnue du daemon' }
  } catch {
    return { url, ok: false, error: 'Impossible de contacter le daemon (il est peut-être arrêté)' }
  }
}

async function testAllSources() {
  if (testingAll.value) return
  const urls = store.sources.list.map(s => s.url)
  if (urls.length === 0) return
  testingAll.value = true
  bulkResults.value = null
  bulkTest.value = { done: 0, total: urls.length }
  bulkModal.value = true
  const results: BulkResult[] = new Array(urls.length)
  let next = 0
  const CONCURRENCY = 3
  async function worker() {
    while (true) {
      const i = next++
      if (i >= urls.length) return
      results[i] = await runSourceTest(urls[i])
      bulkTest.value = { done: results.filter(Boolean).length, total: urls.length }
    }
  }
  await Promise.all(Array.from({ length: Math.min(CONCURRENCY, urls.length) }, worker))
  bulkResults.value = results
  testingAll.value = false
}

const pct = computed(() => {
  const d = bulkTest.value
  if (!d || d.total === 0) return 0
  return Math.round((d.done / d.total) * 100)
})
const okCount = computed(() => bulkResults.value?.filter(r => r.ok).length ?? 0)
const failCount = computed(() => bulkResults.value?.filter(r => !r.ok).length ?? 0)
const sortedBulk = computed(() => {
  if (!bulkResults.value) return []
  return [...bulkResults.value].sort((a, b) => (a.ok === b.ok ? 0 : a.ok ? 1 : -1))
})

async function startAdd() {
  adding.value = true
  newUrl.value = ''
  await nextTick()
  addInput.value?.focus()
}

function setUrl(id: string, v: string) {
  const s = store.sources.list.find(x => x.id === id)
  if (!s) return
  s.url = v
  store.markDirty()
}

const filtered = computed(() =>
  store.sources.list.filter(s => {
    if (trustFilter.value !== 'all' && s.trust !== trustFilter.value) return false
    if (search.value.trim()) {
      const hay = `${hostOf(s.url)} ${s.url}`.toLowerCase()
      if (!hay.includes(search.value.toLowerCase())) return false
    }
    return true
  })
)
const activeCount = computed(() => store.sources.list.filter(s => s.active).length)
const csvLines = computed(() => csvPaste.value.split('\n').filter(s => s.trim()).length)
const duplicateError = computed(() => {
  const u = newUrl.value.trim().toLowerCase()
  if (!u) return ''
  return store.sources.list.some(s => s.url.toLowerCase() === u) ? 'Cette source existe déjà.' : ''
})

const trustFilters = [
  { key: 'all', label: 'Toutes' },
  { key: 'high', label: 'Haute' },
  { key: 'medium', label: 'Moyenne' },
  { key: 'low', label: 'Faible' },
] as const

function dotClass(t: string) {
  return t === 'high' ? 'bg-emerald-500' : t === 'medium' ? 'bg-warning' : 'bg-destructive'
}
function trustLabel(t: string) {
  return t === 'high' ? 'haute' : t === 'medium' ? 'moyenne' : 'faible'
}
function cycleTrust(id: string) {
  const s = store.sources.list.find(x => x.id === id)
  if (!s) return
  s.trust = s.trust === 'high' ? 'medium' : s.trust === 'medium' ? 'low' : 'high'
  store.markDirty()
}
function setActive(id: string, v: boolean) {
  const s = store.sources.list.find(x => x.id === id)
  if (s) { s.active = v; store.markDirty() }
}
function toggleImages(id: string) {
  const s = store.sources.list.find(x => x.id === id)
  if (s) { s.allowImages = !s.allowImages; store.markDirty() }
}
function setBias(id: string, v: string) {
  const s = store.sources.list.find(x => x.id === id)
  if (s && BIAS_VALUES.includes(v)) { s.bias = v; store.markDirty() }
}
function removeOne(id: string) {
  store.sources.list = store.sources.list.filter(x => x.id !== id)
  store.markDirty()
}
function confirmAdd() {
  const url = newUrl.value.trim()
  if (!url || duplicateError.value) return
  store.sources.list.unshift({
    id: Math.random().toString(36).slice(2, 9),
    url,
    trust: detectTrust(url),
    bias: 'Indépendant',
    allowImages: true,
    active: true,
  })
  store.markDirty()
  newUrl.value = ''
  adding.value = false
}
function doImport() {
  const urls = csvPaste.value.split('\n').map(u => u.trim()).filter(Boolean)
  const existing = new Set(store.sources.list.map(s => s.url.toLowerCase()))
  let added = 0
  for (const url of urls) {
    if (existing.has(url.toLowerCase())) continue
    existing.add(url.toLowerCase())
    store.sources.list.push({
      id: Math.random().toString(36).slice(2, 9),
      url,
      trust: detectTrust(url),
      bias: 'Indépendant',
      allowImages: true,
      active: true,
    })
    added++
  }
  if (added > 0) store.markDirty()
  csvPaste.value = ''
  importOpen.value = false
}

// Santé réelle enregistrée par le daemon à chaque scan (daemon_source_health).
function cacheBadgeOf(url: string): { cls: string; label: string } | null {
  const h = store.sourceHealth[url]
  if (!h) return null
  const code = h.last_http_status ?? h.http_status
  const is304 = h.cache_hit === true || code === 304 || /^304\b/.test(h.last_status || '')
  if (is304) return { cls: 'border-emerald-500/35 bg-emerald-500/10 text-emerald-400', label: '304 · Cache' }
  if (code === 200 || /^200\b/.test(h.last_status || '')) return { cls: 'border-border bg-muted/40 text-muted-foreground', label: '200 · Frais' }
  return null
}

const cacheStats = computed(() => {
  let hit304 = 0
  let fresh200 = 0
  for (const s of store.sources.list) {
    const b = cacheBadgeOf(s.url)
    if (!b) continue
    if (b.label.startsWith('304')) hit304++
    else if (b.label.startsWith('200')) fresh200++
  }
  return { hit304, fresh200, total: hit304 + fresh200 }
})

function healthOf(url: string): { cls: string; label: string } {
  const h = store.sourceHealth[url]
  if (h) {
    if (h.status === 'DISABLED') return { cls: 'border-destructive/40 bg-destructive/10 text-destructive', label: `Quarantaine (${h.consecutive_failures} échec${h.consecutive_failures > 1 ? 's' : ''})` }
    if (h.status === 'DEGRADED') return { cls: 'border-warning/40 bg-warning/10 text-warning', label: `En échec (${h.consecutive_failures})` }
    return { cls: 'border-emerald-500/40 bg-emerald-500/10 text-emerald-400', label: 'OK' }
  }
  if (!url.startsWith('https://')) return { cls: 'border-warning/40 bg-warning/10 text-warning', label: 'HTTP' }
  return { cls: 'border-muted bg-muted/40 text-muted-foreground', label: 'En attente' }
}
function healthTitle(url: string): string {
  const h = store.sourceHealth[url]
  if (!h) return 'Aucune donnée du daemon'
  const lines = [
    `Dernier check : ${h.last_check_at ? new Date(h.last_check_at).toLocaleString('fr-FR') : 'n/d'}`,
    h.last_status ? `Statut : ${h.last_status}` : '',
    h.last_error ? `Erreur : ${h.last_error}` : '',
  ]
  return lines.filter(Boolean).join('\n')
}
</script>
