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
          class="relative inline-flex items-center gap-1.5 pb-2.5 transition-colors cursor-pointer whitespace-nowrap"
          :class="mainView === v.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
          @click="selectMainView(v.key)"
        >
          <span>{{ v.label }}</span>
          <span
            v-if="v.key === 'signaux' && pendingCount > 0"
            class="rounded-full bg-warning/15 px-1.5 font-mono text-[10px] text-warning"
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
        <!-- Bascule simple : Veille RSS continue -->
        <button
          type="button"
          class="inline-flex h-7 items-center gap-1.5 rounded-full border px-2.5 text-[11px] font-medium transition-colors cursor-pointer"
          :class="watchActive
            ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-400 hover:bg-emerald-500/15'
            : 'border-border bg-muted/40 text-muted-foreground hover:text-foreground'"
          :title="watchActive ? 'Cliquer pour mettre en pause la veille RSS' : 'Cliquer pour activer la veille RSS (toutes les 60s)'"
          @click="toggleWatch"
        >
          <span class="size-1.5 rounded-full" :class="watchActive ? 'bg-emerald-500' : 'bg-muted-foreground/60'"></span>
          <span>{{ watchActive ? 'Veille active · 60s' : 'Veille en pause' }}</span>
        </button>

        <!-- Bascule simple : Publication auto / Validation manuelle -->
        <button
          type="button"
          class="inline-flex h-7 items-center gap-1.5 rounded-full border px-2.5 text-[11px] font-medium transition-colors cursor-pointer"
          :class="autoPublish
            ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-400 hover:bg-emerald-500/15'
            : 'border-amber-500/35 bg-amber-500/10 text-amber-400 hover:bg-amber-500/15'"
          :title="autoPublish ? 'Les nouveaux sujets validés partent automatiquement' : 'Les nouveaux sujets attendent ta validation dans Signaux'"
          @click="toggleAutoPublish"
        >
          <span>{{ autoPublish ? 'Publi auto' : 'Validation manuelle' }}</span>
        </button>

        <span class="mx-0.5 hidden h-4 w-px bg-border sm:inline-block"></span>

        <Button
          variant="ghost"
          size="sm"
          class="h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
          @click="openDrawer('sources')"
        >
          Sources
        </Button>
        <Button
          variant="ghost"
          size="sm"
          class="h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
          @click="openDrawer('diffusion')"
        >
          Diffusion
        </Button>
        <Button
          variant="ghost"
          size="sm"
          class="h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
          @click="openDrawer('robot')"
        >
          Robot
        </Button>
        <Button
          variant="outline"
          size="sm"
          class="ml-0.5 h-7 gap-1.5 px-2.5 text-xs"
          @click="openDrawer('ai')"
        >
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
          <div class="flex items-center gap-2">
            <SheetTitle class="text-sm">Réglages robot</SheetTitle>
            <span v-if="saveBadgeLabel" class="text-[10px] font-medium" :class="saveBadgeClass">{{ saveBadgeLabel }}</span>
          </div>
          <SheetDescription class="text-xs">
            Collecte, tri, ligne éditoriale, formats et visuels. Sauvegarde automatique.
          </SheetDescription>
        </SheetHeader>
        <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
          <RobotSettings />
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
import { computed, defineAsyncComponent, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { SparklesIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { Button } from '../components/ui/button'
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '../components/ui/sheet'
import Signaux from './Signaux.vue'
const Dossiers = defineAsyncComponent(() => import('./Dossiers.vue'))
const Sources = defineAsyncComponent(() => import('./Sources.vue'))
const Diffusion = defineAsyncComponent(() => import('./Diffusion.vue'))
const RobotSettings = defineAsyncComponent(() => import('../components/RobotSettings.vue'))
const CalendarAIAssistant = defineAsyncComponent(() => import('../components/calendar/CalendarAIAssistant.vue'))
import { useConfigStore } from '../stores/config'
import { useSystemStore } from '../stores/system'

type MainView = 'signaux' | 'dossiers'
type DrawerKind = 'sources' | 'diffusion' | 'robot' | 'ai' | null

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
  if (store.dirty || store.saveState === 'saving') return 'Sauvegarde…'
  if (store.saveState === 'saved') return 'Enregistré'
  return ''
})
const saveBadgeClass = computed(() =>
  store.dirty || store.saveState === 'saving' ? 'text-muted-foreground' : 'text-emerald-400',
)

const watchActive = computed(() => {
  const ing = store.atelier.find(n => n.type === 'ingestion')
  return ing ? ing.enabled : true
})
const autoPublish = computed(() => Boolean(store.partage.auto))

function toggleWatch() {
  const ing = store.atelier.find(n => n.type === 'ingestion')
  if (!ing) return
  ing.enabled = !ing.enabled
  store.markDirty()
  toast.success(ing.enabled ? 'Veille RSS activée' : 'Veille RSS mise en pause')
}

function toggleAutoPublish() {
  store.partage.auto = !store.partage.auto
  store.markDirty()
  toast.success(store.partage.auto ? 'Publication automatique activée' : 'Validation manuelle activée')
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
