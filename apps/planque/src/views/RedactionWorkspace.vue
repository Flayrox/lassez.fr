<!-- RedactionWorkspace — poste Rédaction plein cadre centré sur la veille continue :
     2 onglets (Signaux, Sujets suivis), 2 bascules simples (Veille active / En pause,
     Publi auto / Validation manuelle) et 4 tiroirs (Sources, Diffusion, Robot, Pilote IA). -->
<template>
  <div class="space-y-4 pb-8">
    <!-- Barre de contrôle plate unique -->
    <div class="flex flex-wrap items-center justify-between gap-3 border-b">
      <div class="flex items-center gap-5 text-xs font-medium">
        <button
          v-for="v in MAIN_VIEWS"
          :key="v.key"
          type="button"
          class="relative inline-flex items-center gap-1.5 rounded-t-sm pb-2.5 whitespace-nowrap cursor-pointer transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
          :class="mainView === v.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
          @click="selectMainView(v.key)"
        >
          <span>{{ v.label }}</span>
          <span
            v-if="v.key === 'signaux' && pendingCount > 0"
            class="rounded-md bg-warning/15 px-1.5 font-mono text-[10px] text-warning"
          >
            {{ pendingCount }}
          </span>
          <span
            v-if="mainView === v.key"
            class="absolute inset-x-0 bottom-0 h-[2px] rounded-t bg-foreground"
          ></span>
        </button>
      </div>

      <div class="flex flex-wrap items-center gap-1.5 pb-1.5">
        <span
          v-if="system.scanning"
          class="inline-flex h-7 items-center gap-1.5 rounded-md border border-border/70 bg-muted/30 px-2 text-[11px] font-medium text-muted-foreground"
          title="Scan en cours"
        >
          <MascotLoader :size="20" mode="walk" :on-dark="true" />
          <span class="hidden sm:inline">Scan…</span>
        </span>

        <!-- Bascule simple : Veille RSS continue / planning réel -->
        <button
          type="button"
          class="inline-flex h-7 items-center gap-1.5 rounded-md border px-2.5 text-[11px] font-medium cursor-pointer transition-all duration-150 active:scale-[0.985] focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
          :class="watchActive
            ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-400 hover:bg-emerald-500/15'
            : 'border-border bg-muted/40 text-muted-foreground hover:text-foreground'"
          :title="watchActive ? 'Cliquer pour mettre en pause la veille RSS' : 'Cliquer pour activer la veille RSS'"
          @click="toggleWatch"
        >
          <span class="size-1.5 rounded-full" :class="watchActive ? 'bg-emerald-500' : 'bg-muted-foreground/60'"></span>
          <span>{{ schedulePillLabel }}</span>
        </button>

        <!-- Jauge compacte quota IA 4 clés -->
        <Popover @update:open="(open: boolean) => { if (open) system.fetchQuotas() }">
          <PopoverTrigger as-child>
            <button
              type="button"
              class="inline-flex h-7 items-center gap-1.5 rounded-md border px-2.5 font-mono text-[11px] cursor-pointer transition-all duration-150 active:scale-[0.985] focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
              :class="quotaPillClass"
              title="Quotas IA en direct (4 clés)"
            >
              <span class="size-1.5 rounded-full" :class="quotaDotClass"></span>
              <span>{{ quotaPillLabel }}</span>
            </button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-80 space-y-3 p-3 text-xs">
            <div class="flex items-center justify-between gap-2">
              <div>
                <p class="font-medium text-foreground">Cascade IA (4 clés)</p>
                <p class="text-[10px] text-muted-foreground">Reset PT dans {{ resetCountdown }}</p>
              </div>
              <Button variant="ghost" size="icon-xs" class="size-6" aria-label="Rafraîchir les quotas" title="Rafraîchir les quotas" :disabled="system.quotasLoading" @click="system.fetchQuotas()">
                <RefreshCwIcon class="size-3" :class="system.quotasLoading ? 'animate-spin' : ''" />
              </Button>
            </div>
            <div v-if="cascadeRows.length > 0" class="space-y-2.5">
              <div v-for="row in cascadeRows" :key="row.id" class="space-y-1">
                <div class="flex items-center justify-between gap-2 text-[11px]">
                  <span class="truncate font-medium text-foreground">{{ row.label }}</span>
                  <span class="shrink-0 font-mono text-[10px]" :class="row.exhausted ? 'text-destructive' : row.cooldown ? 'text-warning' : 'text-muted-foreground'">
                    {{ row.limit > 0 ? `${row.used}/${row.limit}` : `${row.used}` }}
                    <template v-if="row.exhausted"> · épuisé</template>
                    <template v-else-if="row.cooldown"> · pause</template>
                  </span>
                </div>
                <Progress
                  :model-value="row.pct"
                  class="h-1.5"
                  :class="row.exhausted ? '[&>[data-slot=progress-indicator]]:bg-destructive' : row.pct >= 80 ? '[&>[data-slot=progress-indicator]]:bg-warning' : '[&>[data-slot=progress-indicator]]:bg-emerald-500'"
                />
              </div>
            </div>
            <p v-else class="text-[11px] text-muted-foreground">
              {{ system.quotasError ? `Indisponible (${system.quotasError})` : 'Aucun relevé de quota reçu du daemon.' }}
            </p>
            <div class="flex items-center justify-between border-t pt-2 text-[10px] text-muted-foreground">
              <span>{{ cascadeOrderLabel }}</span>
              <router-link to="/settings" class="text-foreground hover:underline">Détails</router-link>
            </div>
          </PopoverContent>
        </Popover>

        <!-- Bascule simple : Publication auto / Validation manuelle -->
        <button
          type="button"
          class="inline-flex h-7 items-center gap-1.5 rounded-md border px-2.5 text-[11px] font-medium cursor-pointer transition-all duration-150 active:scale-[0.985] focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
          :class="autoPublish
            ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-400 hover:bg-emerald-500/15'
            : 'border-amber-500/35 bg-amber-500/10 text-amber-400 hover:bg-amber-500/15'"
          :title="autoPublish ? 'Les nouveaux sujets validés partent automatiquement' : 'Les nouveaux sujets attendent ta validation dans Signaux'"
          @click="toggleAutoPublish"
        >
          <span>{{ autoPublish ? 'Publi auto' : 'Validation manuelle' }}</span>
        </button>

        <span class="mx-0.5 hidden h-4 w-px bg-border sm:inline-block"></span>

        <Button :variant="activeDrawer === 'sources' ? 'outline' : 'ghost'" size="sm" :aria-pressed="activeDrawer === 'sources'" @click="openDrawer('sources')">
          Sources
        </Button>
        <Button :variant="activeDrawer === 'diffusion' ? 'outline' : 'ghost'" size="sm" :aria-pressed="activeDrawer === 'diffusion'" @click="openDrawer('diffusion')">
          Diffusion
        </Button>
        <Button :variant="activeDrawer === 'robot' ? 'outline' : 'ghost'" size="sm" :aria-pressed="activeDrawer === 'robot'" @click="openDrawer('robot')">
          Robot
        </Button>
        <Button :variant="activeDrawer === 'cerveau' ? 'outline' : 'ghost'" size="sm" :aria-pressed="activeDrawer === 'cerveau'" @click="openDrawer('cerveau')">
          Cerveau
        </Button>
        <Button variant="outline" size="sm" class="ml-0.5" :aria-pressed="activeDrawer === 'ai'" @click="openDrawer('ai')">
          <SparklesIcon class="size-3.5" />
          <span>Pilote IA</span>
        </Button>
      </div>
    </div>

    <!-- Zone principale plein cadre -->
    <div class="max-w-5xl">
      <Signaux v-if="mainView === 'signaux'" embedded />
      <Dossiers v-else />
    </div>

    <!-- Tiroir Sources -->
    <Sheet :open="activeDrawer === 'sources'" @update:open="(v: boolean) => { if (!v) closeDrawer() }">
      <SheetContent side="right" class="flex w-full flex-col gap-0 p-0 sm:max-w-3xl">
        <SheetHeader class="border-b px-5 py-3.5 pr-12">
          <div class="flex items-center gap-2">
            <SheetTitle class="text-sm">Sources</SheetTitle>
            <span v-if="saveBadgeLabel" class="text-[10px] font-medium" :class="saveBadgeClass">{{ saveBadgeLabel }}</span>
          </div>
          <SheetDescription class="text-xs">
            Flux RSS collectés par le robot et vérification de santé.
          </SheetDescription>
        </SheetHeader>
        <div class="min-h-0 flex-1 overflow-y-auto p-5">
          <Sources embedded />
        </div>
      </SheetContent>
    </Sheet>

    <!-- Tiroir Diffusion -->
    <Sheet :open="activeDrawer === 'diffusion'" @update:open="(v: boolean) => { if (!v) closeDrawer() }">
      <SheetContent side="right" class="flex w-full flex-col gap-0 p-0 sm:max-w-3xl">
        <SheetHeader class="border-b px-5 py-3.5 pr-12">
          <div class="flex items-center gap-2">
            <SheetTitle class="text-sm">Diffusion</SheetTitle>
            <span v-if="saveBadgeLabel" class="text-[10px] font-medium" :class="saveBadgeClass">{{ saveBadgeLabel }}</span>
          </div>
          <SheetDescription class="text-xs">
            Plateformes actives et espacement des envois.
          </SheetDescription>
        </SheetHeader>
        <div class="min-h-0 flex-1 overflow-y-auto p-5">
          <Diffusion embedded />
        </div>
      </SheetContent>
    </Sheet>

    <!-- Tiroir Robot -->
    <Sheet :open="activeDrawer === 'robot'" @update:open="(v: boolean) => { if (!v) closeDrawer() }">
      <SheetContent side="right" class="flex w-full flex-col gap-0 p-0 sm:max-w-2xl">
        <SheetHeader class="border-b px-5 py-3.5 pr-12">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <SheetTitle class="text-sm">Réglages robot</SheetTitle>
              <span v-if="saveBadgeLabel" class="text-[10px] font-medium" :class="saveBadgeClass">{{ saveBadgeLabel }}</span>
            </div>
            <div v-if="store.dirty" class="flex items-center gap-1.5">
              <Button
                variant="outline"
                size="xs"
                class="h-6 px-2 text-[11px]"
                :disabled="store.saveState === 'saving'"
                @click="store.discardChanges()"
              >
                Annuler
              </Button>
              <Button
                size="xs"
                class="h-6 px-2 text-[11px]"
                :disabled="store.saveState === 'saving'"
                @click="store.save()"
              >
                Enregistrer
              </Button>
            </div>
          </div>
          <SheetDescription class="text-xs">
            Collecte, tri, ligne éditoriale, formats et visuels. Clique sur Enregistrer pour appliquer.
          </SheetDescription>
        </SheetHeader>
        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
          <RobotSettings />
        </div>
      </SheetContent>
    </Sheet>

    <!-- Tiroir Cerveau & Radar -->
    <Sheet :open="activeDrawer === 'cerveau'" @update:open="(v: boolean) => { if (!v) closeDrawer() }">
      <SheetContent side="right" class="flex w-full flex-col gap-0 p-0 sm:max-w-2xl">
        <SheetHeader class="border-b px-5 py-3.5 pr-12">
          <SheetTitle class="text-sm">Cerveau & Radar</SheetTitle>
          <SheetDescription class="text-xs">
            Boussole humaine (@xnaowb), flux radar temps réel, réflexions du desk et tâches de veille autonomes.
          </SheetDescription>
        </SheetHeader>
        <div class="min-h-0 flex-1 overflow-y-auto p-5">
          <CerveauRadar />
        </div>
      </SheetContent>
    </Sheet>

    <!-- Tiroir Pilote IA -->
    <Sheet :open="activeDrawer === 'ai'" @update:open="(v: boolean) => { if (!v) closeDrawer() }">
      <SheetContent side="right" class="flex w-full flex-col gap-0 p-0 sm:max-w-lg">
        <SheetHeader class="border-b px-5 py-3.5 pr-12">
          <SheetTitle class="text-sm">Pilote IA</SheetTitle>
          <SheetDescription class="text-xs">
            Pilote le robot ou programme une alerte en langage naturel.
          </SheetDescription>
        </SheetHeader>
        <CalendarAIAssistant class="min-h-0 flex-1" />
      </SheetContent>
    </Sheet>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RefreshCwIcon, SparklesIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { Button } from '../components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '../components/ui/popover'
import { Progress } from '../components/ui/progress'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '../components/ui/sheet'
import MascotLoader from '@/components/MascotLoader.vue'
import Signaux from './Signaux.vue'
const Dossiers = defineAsyncComponent(() => import('./Dossiers.vue'))
const Sources = defineAsyncComponent(() => import('./Sources.vue'))
const Diffusion = defineAsyncComponent(() => import('./Diffusion.vue'))
const RobotSettings = defineAsyncComponent(() => import('../components/RobotSettings.vue'))
const CerveauRadar = defineAsyncComponent(() => import('./CerveauRadar.vue'))
const CalendarAIAssistant = defineAsyncComponent(() => import('../components/calendar/CalendarAIAssistant.vue'))
import { useConfigStore } from '../stores/config'
import { useSystemStore } from '../stores/system'
import { CASCADE_MODELS, formatPTResetCountdown, isSlotCoolingDown, quotaPct } from '../lib/quotas'

type MainView = 'signaux' | 'dossiers'
type DrawerKind = 'sources' | 'diffusion' | 'robot' | 'cerveau' | 'ai' | null

const MAIN_VIEWS: { key: MainView; label: string; to: string }[] = [
  { key: 'signaux', label: 'Signaux', to: '/' },
  { key: 'dossiers', label: 'Sujets suivis', to: '/dossiers' },
]

const route = useRoute()
const router = useRouter()
const store = useConfigStore()
const system = useSystemStore()

const mainView = ref<MainView>('signaux')
const activeDrawer = ref<DrawerKind>(null)

const pendingCount = computed(() => system.counts.PENDING ?? 0)

const saveBadgeLabel = computed(() => {
  if (store.saveState === 'saving') return 'Enregistrement…'
  if (store.dirty) return 'Non enregistré'
  if (store.saveState === 'saved') return 'Enregistré'
  return ''
})
const saveBadgeClass = computed(() => {
  if (store.saveState === 'saving') return 'text-muted-foreground'
  if (store.dirty) return 'text-amber-400'
  return 'text-emerald-400'
})

const watchActive = computed(() => {
  const ing = store.atelier.find(n => n.type === 'ingestion')
  return ing ? ing.enabled : true
})
const autoPublish = computed(() => Boolean(store.partage.auto))

const schedulePillLabel = computed(() => {
  if (!watchActive.value) return 'Veille en pause'
  const p = store.planning
  const mins = p.intervalleMinutes || 1
  const annex = p.weeklySlots?.length ?? 0
  return annex > 0 ? `Veille continue · ${mins} min · ${annex} annexe${annex > 1 ? 's' : ''}` : `Veille continue · ${mins} min`
})

const resetCountdown = computed(() => formatPTResetCountdown(system.quotas?.resetAtPT ?? null))

const cascadeOrderLabel = computed(() =>
  (system.quotas?.models?.length ? system.quotas.models : CASCADE_MODELS)
    .slice(0, 3)
    .map((m) => m.label.replace(/^Gemini\s+/i, ''))
    .join(' → '),
)

const cascadeRows = computed(() => {
  const q = system.quotas
  if (!q || !q.keys.length) return []
  const catalog = q.models?.length ? q.models : CASCADE_MODELS
  const byModel = new Map<string, { id: string; label: string; used: number; limit: number; exhausted: boolean; cooldown: boolean }>()
  for (const m of catalog) {
    byModel.set(m.id, { id: m.id, label: m.label, used: 0, limit: 0, exhausted: false, cooldown: false })
  }
  for (const key of q.keys) {
    for (const slot of key.models) {
      const lower = slot.model.toLowerCase()
      const meta = catalog.find((m) => m.id === lower || lower.includes(m.id.replace('gemini-', '')))
      const id = meta?.id ?? slot.model
      const cur = byModel.get(id) ?? { id, label: slot.label || meta?.label || id, used: 0, limit: 0, exhausted: false, cooldown: false }
      cur.used += slot.used
      cur.limit += slot.limit
      if (isSlotCoolingDown(slot)) cur.cooldown = true
      byModel.set(id, cur)
    }
  }
  return Array.from(byModel.values())
    .filter((r) => r.limit > 0 || r.used > 0)
    .map((r) => ({
      ...r,
      pct: quotaPct(r.used, r.limit),
      exhausted: r.limit > 0 && r.used >= r.limit,
    }))
})

const quotaPillLabel = computed(() => {
  const q = system.quotas
  if (!q) return 'IA · n/d'
  if (q.totalLimit > 0) return `IA ${q.totalUsed}/${q.totalLimit}`
  return `IA ${q.totalUsed}`
})

const quotaDotClass = computed(() => {
  const q = system.quotas
  if (!q) return 'bg-muted-foreground/60'
  if (q.exhaustedCount > 0 && q.totalLimit > 0 && q.totalUsed >= q.totalLimit) return 'bg-destructive'
  if (q.cooldownCount > 0 || (q.totalLimit > 0 && q.totalUsed / q.totalLimit >= 0.8)) return 'bg-warning'
  return 'bg-emerald-500'
})

const quotaPillClass = computed(() => {
  const q = system.quotas
  if (!q) return 'border-border bg-muted/30 text-muted-foreground hover:text-foreground'
  if (q.exhaustedCount > 0 && q.totalLimit > 0 && q.totalUsed >= q.totalLimit) return 'border-destructive/40 bg-destructive/10 text-destructive'
  if (q.cooldownCount > 0 || (q.totalLimit > 0 && q.totalUsed / q.totalLimit >= 0.8)) return 'border-warning/40 bg-warning/10 text-warning'
  return 'border-border bg-muted/30 text-foreground hover:bg-muted/60'
})

onMounted(() => {
  system.fetchQuotas()
})

async function toggleWatch() {
  const ing = store.atelier.find(n => n.type === 'ingestion')
  if (!ing) return
  ing.enabled = !ing.enabled
  store.markDirty()
  await store.save()
  toast.success(ing.enabled ? 'Veille RSS activée' : 'Veille RSS mise en pause')
}

async function toggleAutoPublish() {
  store.partage.auto = !store.partage.auto
  store.markDirty()
  await store.save()
  toast.success(store.partage.auto ? 'Publication automatique de la file activée' : 'Publication automatique de la file en pause')
}

function syncFromRoute(path: string) {
  if (path === '/dossiers') {
    mainView.value = 'dossiers'
    if (activeDrawer.value === 'sources' || activeDrawer.value === 'diffusion') activeDrawer.value = null
  } else if (path === '/sources') {
    mainView.value = 'signaux'
    activeDrawer.value = 'sources'
  } else if (path === '/diffusion') {
    mainView.value = 'signaux'
    activeDrawer.value = 'diffusion'
  } else {
    mainView.value = 'signaux'
    if (activeDrawer.value === 'sources' || activeDrawer.value === 'diffusion') activeDrawer.value = null
  }
}

watch(() => route.path, (path) => syncFromRoute(path), { immediate: true })

function selectMainView(view: MainView) {
  mainView.value = view
  const target = MAIN_VIEWS.find(v => v.key === view)?.to ?? '/'
  if (route.path !== target) router.push(target)
}

function openDrawer(kind: DrawerKind) {
  activeDrawer.value = kind
}

function closeDrawer() {
  const wasRouteDrawer = route.path === '/sources' || route.path === '/diffusion'
  activeDrawer.value = null
  if (wasRouteDrawer) router.replace('/')
}
</script>
