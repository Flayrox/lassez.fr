<!-- Slide : studio de création visuelle Linear-flat + DA L'Assez.
     Moteur préservé : viewport pan/zoom, couches Tiptap, assets, exports multi-format. -->
<template>
  <div
    class="slide-root -mx-5 -my-4 flex flex-col overflow-hidden sm:-mx-6"
    style="height: calc(100dvh - 48px);"
  >
    <SlideToolbar
      :deck-count="store.slides.length"
      :can-undo="store.canUndo"
      :can-redo="store.canRedo"
      :deck-format="store.deckFormat"
      :zoom-percent="zoomPercent"
      @ai="showArticle = true"
      @import-json="showJson = true"
      @undo="store.undo()"
      @redo="store.redo()"
      @format="onDeckFormat"
      @clean="onCleanStyles"
      @reset="onResetSlide"
      @export-json="onExportJSON"
      @export-zip="onExportZIP"
      @export-jpg="onExportJPG"
      @export-png="onExportPNG"
    />

    <div class="relative flex flex-1 overflow-hidden">
      <!-- Rail gauche : deck & templates -->
      <div class="flex shrink-0" :style="{ width: `${sidebarWidth}px`, minWidth: '200px' }">
        <DeckSidebar :ai-loading="aiLoading" class="flex-1" @generate="showArticle = true" @save-template="showSaveTpl = true" />
      </div>
      <div class="slide-resizer" aria-hidden="true" @mousedown="(e) => startResize(e, 'sidebar')" />

      <!-- Scène centrale : desk mat #09090b + dock flottant minimal -->
      <main class="relative flex min-w-0 flex-1 flex-col overflow-hidden bg-[#09090b]">
        <Viewport
          v-if="store.activeSlide"
          ref="viewportRef"
          :stage-w="stageW"
          :stage-h="stageH"
          @zoom="zoomPercent = Math.round($event * 100)"
        >
          <SlideStage
            :key="store.activeSlide.id + store.activeSlide.format"
            ref="stageRef"
            :slide="store.activeSlide"
          />
        </Viewport>

        <!-- Popover raccourcis clavier -->
        <div
          v-if="showShortcuts"
          class="absolute bottom-14 left-1/2 z-40 w-72 -translate-x-1/2 rounded-lg border border-white/[0.12] bg-[#0e0e10]/95 p-3 shadow-2xl backdrop-blur-md"
          role="dialog"
          aria-label="Raccourcis clavier"
        >
          <div class="mb-2 flex items-center justify-between border-b border-white/[0.08] pb-1.5">
            <span class="text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-400">Raccourcis</span>
            <button
              type="button"
              class="flex size-5 items-center justify-center rounded text-zinc-500 hover:bg-white/[0.08] hover:text-zinc-100"
              aria-label="Fermer les raccourcis"
              @click="showShortcuts = false"
            >
              <XIcon class="size-3" />
            </button>
          </div>
          <dl class="space-y-1.5 text-[11px]">
            <div v-for="sc in SHORTCUTS" :key="sc.keys" class="flex items-center justify-between gap-3">
              <dt class="text-zinc-400">{{ sc.label }}</dt>
              <dd class="rounded border border-white/[0.1] bg-white/[0.04] px-1.5 py-0.5 font-mono text-[10px] text-zinc-200">{{ sc.keys }}</dd>
            </div>
          </dl>
        </div>

        <!-- Dock flottant minimal en bas de scène -->
        <div class="pointer-events-none absolute inset-x-0 bottom-3 z-30 flex justify-center px-4">
          <div class="pointer-events-auto flex h-9 items-center gap-1 rounded-full border border-white/[0.1] bg-[#0c0c0e]/90 px-2 shadow-xl backdrop-blur-md">
            <button
              type="button"
              class="dock-btn"
              title="Slide précédente"
              aria-label="Slide précédente"
              :disabled="!canPrevSlide"
              @click="goSlide(-1)"
            >
              <ChevronLeftIcon class="size-3.5" />
            </button>
            <span class="min-w-[42px] text-center font-mono text-[11px] tabular-nums text-zinc-300">
              {{ activeSlideNumber }} / {{ store.slides.length }}
            </span>
            <button
              type="button"
              class="dock-btn"
              title="Slide suivante"
              aria-label="Slide suivante"
              :disabled="!canNextSlide"
              @click="goSlide(1)"
            >
              <ChevronRightIcon class="size-3.5" />
            </button>
            <button
              type="button"
              class="dock-btn"
              title="Ajouter une slide"
              aria-label="Ajouter une slide"
              @click="onQuickAddSlide"
            >
              <PlusIcon class="size-3.5" />
            </button>

            <span class="mx-1 h-4 w-px bg-white/[0.1]" aria-hidden="true" />

            <span class="hidden px-1.5 font-mono text-[10px] tabular-nums text-zinc-500 sm:inline">
              {{ formatLabel }}
            </span>

            <span class="mx-1 hidden h-4 w-px bg-white/[0.1] sm:inline-block" aria-hidden="true" />

            <button type="button" class="dock-btn" title="Zoom arrière" aria-label="Zoom arrière" @click="viewportRef?.zoomStep(-1)">
              <MinusIcon class="size-3.5" />
            </button>
            <button
              type="button"
              class="dock-btn dock-zoom"
              :title="`Zoom ${zoomPercent ?? 100}% : cliquer pour ajuster`"
              @click="viewportRef?.fit()"
            >
              {{ zoomPercent ?? 100 }}%
            </button>
            <button type="button" class="dock-btn" title="Zoom avant" aria-label="Zoom avant" @click="viewportRef?.zoomStep(1)">
              <PlusIcon class="size-3.5" />
            </button>
            <button type="button" class="dock-btn" title="Ajuster à l'écran" aria-label="Ajuster à l'écran" @click="viewportRef?.fit()">
              <Maximize2Icon class="size-3" />
            </button>

            <span class="mx-1 h-4 w-px bg-white/[0.1]" aria-hidden="true" />

            <button
              type="button"
              class="dock-btn"
              :class="{ 'text-zinc-100 bg-white/[0.1]': showShortcuts }"
              title="Raccourcis clavier"
              aria-label="Raccourcis clavier"
              @click="showShortcuts = !showShortcuts"
            >
              <KeyboardIcon class="size-3.5" />
            </button>
          </div>
        </div>
      </main>

      <div class="slide-resizer" aria-hidden="true" @mousedown="(e) => startResize(e, 'props')" />

      <!-- Inspecteur droit : onglets Propriétés / Calques -->
      <div
        class="flex shrink-0 flex-col border-l border-white/[0.08] bg-[#0c0c0e]"
        :style="{ width: `${propsWidth}px`, minWidth: '256px' }"
      >
        <div class="flex h-9 shrink-0 border-b border-white/[0.08]">
          <button
            v-for="tab in (['props', 'layers'] as const)"
            :key="tab"
            type="button"
            class="right-tab"
            :class="{ 'is-active': rightTab === tab }"
            @click="rightTab = tab"
          >{{ tab === 'props' ? 'Propriétés' : `Calques (${layerCount})` }}</button>
        </div>
        <div class="flex flex-1 flex-col overflow-hidden">
          <PropsPanel v-show="rightTab === 'props'" class="flex-1 overflow-hidden" />
          <LayersPanel v-show="rightTab === 'layers'" class="flex-1 overflow-hidden" @import-image="showAssets = true" />
        </div>
      </div>
    </div>

    <!-- Barre de progression export -->
    <div
      v-if="exportProgress"
      class="flex h-8 shrink-0 items-center justify-center gap-2.5 border-t border-white/[0.08] bg-[#0c0c0e] text-xs font-medium text-zinc-100"
    >
      <span class="size-1.5 animate-ping rounded-full bg-[#FF1E00]" />
      <span>{{ exportProgress }}</span>
    </div>

    <SlideModals
      :show-article="showArticle"
      :show-json="showJson"
      :ai-loading="aiLoading"
      :initial-article="store.articleInput"
      :customs="tplStore.items.map((t) => ({ id: t.id, name: t.name }))"
      @close="showArticle = false; showJson = false"
      @generate="onGenerate"
      @import="onImportJson"
    />

    <SaveTemplateModal
      :show="showSaveTpl"
      @close="showSaveTpl = false"
      @save="onSaveTemplate"
    />

    <AssetsModal
      v-if="showAssets && assetStore"
      :store="assetStore"
      @close="showAssets = false"
      @insert="onInsertAsset"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { toast } from 'vue-sonner'
import {
  ChevronLeftIcon,
  ChevronRightIcon,
  KeyboardIcon,
  Maximize2Icon,
  MinusIcon,
  PlusIcon,
  XIcon,
} from '@lucide/vue'
import '../slide/slide.css'
import { useSlideDeckStore } from '../slide/store/deck'
import { getFormat } from '../slide/formats'
import type { FormatId, SlideType } from '../slide/types'
import { buildDeckFromSpecs, type DeckSpec } from '../slide/article'
import { ASSETS_KEY, createAssetStore, type AssetStore } from '../slide/assets'
import {
  buildDeckZip,
  deckFileName,
  downloadBlob,
  downloadDataUrl,
  renderStagePNG,
  slideFileName,
} from '../slide/exporter'
import { stripMarksFromState } from '../slide/text/tiptap'
import { useSlideShortcuts } from '../slide/engine/shortcuts'
import Viewport from '../slide/engine/Viewport.vue'
import SlideStage from '../slide/layers/SlideStage.vue'
import DeckSidebar from '../slide/panels/DeckSidebar.vue'
import PropsPanel from '../slide/panels/PropsPanel.vue'
import LayersPanel from '../slide/layers/LayersPanel.vue'
import SlideToolbar from '../slide/panels/SlideToolbar.vue'
import SlideModals from '../slide/panels/SlideModals.vue'
import SaveTemplateModal from '../slide/panels/SaveTemplateModal.vue'
import AssetsModal from '../slide/panels/AssetsModal.vue'
import { useUserTemplatesStore } from '../slide/store/userTemplates'

const SHORTCUTS = [
  { label: 'Annuler / Rétablir', keys: 'Ctrl+Z / Y' },
  { label: 'Dupliquer calques', keys: 'Ctrl+D' },
  { label: 'Supprimer sélection', keys: 'Suppr' },
  { label: 'Éditer le texte', keys: 'Entrée' },
  { label: 'Déplacer (10px avec Maj)', keys: 'Flèches' },
  { label: 'Quitter / désélectionner', keys: 'Échap' },
  { label: 'Déplacer la vue', keys: 'Espace + glisser' },
  { label: 'Zoom au curseur', keys: 'Ctrl + molette' },
]

const store = useSlideDeckStore()
const tplStore = useUserTemplatesStore()
const route = useRoute()

const viewportRef = ref<InstanceType<typeof Viewport> | null>(null)
const stageRef = ref<{ stageEl: HTMLElement | null } | null>(null)

const showArticle = ref(false)
const showJson = ref(false)
const showAssets = ref(false)
const showSaveTpl = ref(false)
const showShortcuts = ref(false)
const aiLoading = ref(false)
const exportProgress = ref<string | null>(null)
const zoomPercent = ref<number | null>(null)
const rightTab = ref<'props' | 'layers'>('props')
const assetStore = ref<AssetStore | null>(null)
// Bibliothèque partagée (champs image des templates + panneau calques).
provide(ASSETS_KEY, assetStore)

// Panneaux redimensionnables compacts (discipline Linear).
const sidebarWidth = ref(232)
const propsWidth = ref(288)
let resizing: 'sidebar' | 'props' | null = null

const stageW = computed(() => getFormat(store.activeSlide?.format ?? '4:5').width)
const stageH = computed(() => getFormat(store.activeSlide?.format ?? '4:5').height)
const formatLabel = computed(() => {
  const f = getFormat(store.activeSlide?.format ?? '4:5')
  return `${f.width} × ${f.height} px`
})
const layerCount = computed(() => store.activeSlide?.layers.length ?? 0)

const activeIndex = computed(() =>
  Math.max(0, store.slides.findIndex((s) => s.id === store.activeId)),
)
const activeSlideNumber = computed(() => (store.slides.length > 0 ? activeIndex.value + 1 : 0))
const canPrevSlide = computed(() => activeIndex.value > 0)
const canNextSlide = computed(() => activeIndex.value < store.slides.length - 1)

function goSlide(delta: -1 | 1) {
  const next = store.slides[activeIndex.value + delta]
  if (next) store.setActiveId(next.id)
}

function onQuickAddSlide() {
  store.addSlide(store.activeSlide?.type ?? 'NEWS')
}

useSlideShortcuts({
  onDeleteSlide: () => {
    if (store.activeSlide && store.slides.length > 1) {
      store.deleteSlide(store.activeSlide.id)
      toast.success('Slide supprimée')
    }
  },
})

function startResize(e: MouseEvent, which: 'sidebar' | 'props') {
  e.preventDefault()
  resizing = which
  document.body.style.cursor = 'col-resize'
  window.addEventListener('mousemove', onResizeMove)
  window.addEventListener('mouseup', onResizeUp, { once: true })
}

function onResizeMove(e: MouseEvent) {
  if (resizing === 'sidebar') {
    const parentLeft = document.querySelector('.slide-root')?.getBoundingClientRect().left ?? 0
    sidebarWidth.value = Math.max(200, Math.min(420, e.clientX - parentLeft))
  } else if (resizing === 'props') {
    propsWidth.value = Math.max(256, Math.min(460, window.innerWidth - e.clientX))
  }
}

function onResizeUp() {
  resizing = null
  document.body.style.cursor = ''
  window.removeEventListener('mousemove', onResizeMove)
}

// Persistance (debounce 600ms)
let saveTimer: number | null = null
let quotaWarned = false
watch(
  () => store.serialize(),
  () => {
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = window.setTimeout(() => {
      if (!store.saveToStorage() && !quotaWarned) {
        quotaWarned = true
        toast.error('Stockage local plein : exporte ton deck en JSON pour ne rien perdre')
      }
    }, 600)
  },
  { deep: true },
)

// Actions
function onDeckFormat(format: string) {
  store.setDeckFormat(format as FormatId)
  toast.success(`Format du deck : ${format}`)
}

function onCleanStyles() {
  const slide = store.activeSlide
  if (!slide) return
  store.patchTemplateState(stripMarksFromState(slide.templateState))
  toast.success('Styles nettoyés')
}

function onResetSlide() {
  const slide = store.activeSlide
  if (!slide) return
  if (!window.confirm('Remettre cette slide à zéro ?')) return
  if (store.resetSlide(slide.id)) toast.success('Slide réinitialisée')
}

function onGenerate(payload: { text: string; types: SlideType[]; customs?: string[] }) {
  aiLoading.value = true
  try {
    store.setArticleInput(payload.text)
    const specs: DeckSpec[] = [
      ...payload.types.map((type) => ({ kind: 'builtin' as const, type })),
      ...(payload.customs ?? [])
        .map((id) => tplStore.get(id))
        .filter((t): t is NonNullable<typeof t> => t !== undefined)
        .map((template) => ({ kind: 'user' as const, template })),
    ]
    const { slides, activeId } = buildDeckFromSpecs(specs, payload.text)
    store.loadDoc({ deck: slides.map((s) => ({ ...s, state: s.templateState })), activeId })
    showArticle.value = false
    toast.success(`${slides.length} slides générées : l'IA Gemini prendra le relais`)
  } finally {
    aiLoading.value = false
  }
}

async function onSaveTemplate(payload: { name: string; category: string }) {
  const slide = store.activeSlide
  if (!slide) return
  let thumbnail: string | undefined
  try {
    const el = stageEl()
    if (el) {
      const f = getFormat(slide.format)
      thumbnail = await renderStagePNG(el, {
        width: f.width,
        height: f.height,
        pixelRatio: 0.25,
        format: 'jpeg',
        quality: 0.7,
      })
    }
  } catch {
    thumbnail = undefined // miniature optionnelle : on sauve quand même
  }
  const tpl = await tplStore.saveFromSlide(slide, { ...payload, thumbnail })
  showSaveTpl.value = false
  if (tpl) toast.success(`Template « ${tpl.name} » sauvé`)
  else toast.error('Nom invalide : template non sauvé')
}

function onImportJson(payload: { raw: string }) {
  try {
    const data = JSON.parse(payload.raw) as unknown
    if (store.loadDoc(data)) {
      showJson.value = false
      toast.success('Deck importé')
    } else {
      toast.error('Deck vide ou format non reconnu (attendu : {deck:[…]} ou {slides:[…]})')
    }
  } catch {
    toast.error('JSON invalide')
  }
}

function stageEl(): HTMLElement | null {
  return stageRef.value?.stageEl ?? null
}

async function settleEditors(ms = 250) {
  await new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r)))
  await new Promise((r) => window.setTimeout(r, ms))
}

async function onExportPNG() {
  await exportSingle('png')
}

async function onExportJPG() {
  await exportSingle('jpeg')
}

async function exportSingle(format: 'png' | 'jpeg') {
  const slide = store.activeSlide
  const el = stageEl()
  if (!slide || !el) return
  exportProgress.value = format === 'png' ? 'Export PNG…' : 'Export JPG…'
  try {
    const f = getFormat(slide.format)
    const dataUrl = await renderStagePNG(el, {
      width: f.width,
      height: f.height,
      pixelRatio: 2,
      format,
    })
    const ext = format === 'png' ? 'png' : 'jpg'
    const name = slideFileName(slide.label, store.slides.indexOf(slide), ext)
    downloadDataUrl(dataUrl, name)
    toast.success(`Exporté : ${name}`)
  } catch (e) {
    toast.error(`Échec export : ${(e as Error).message}`)
  } finally {
    exportProgress.value = null
  }
}

async function onExportZIP() {
  if (store.slides.length === 0) return
  exportProgress.value = 'Export ZIP…'
  const currentId = store.activeId
  try {
    const entries: { name: string; dataUrl: string }[] = []
    for (let i = 0; i < store.slides.length; i++) {
      const slide = store.slides[i]
      exportProgress.value = `Export ${i + 1}/${store.slides.length}…`
      store.setActiveId(slide.id)
      await settleEditors(200)
      const el = stageEl()
      if (!el) continue
      const f = getFormat(slide.format)
      const dataUrl = await renderStagePNG(el, { width: f.width, height: f.height, pixelRatio: 2 })
      entries.push({ name: slideFileName(slide.label, i), dataUrl })
    }
    const blob = await buildDeckZip(entries)
    downloadBlob(blob, deckFileName('deck', 'zip'))
    toast.success(`${entries.length} slides exportées (ZIP)`)
  } catch (e) {
    toast.error(`Échec export : ${(e as Error).message}`)
  } finally {
    store.setActiveId(currentId)
    exportProgress.value = null
  }
}

function onExportJSON() {
  const ok = downloadBlob(
    new Blob([JSON.stringify(store.serialize(), null, 2)], { type: 'application/json' }),
    deckFileName('deck', 'json'),
  )
  if (ok) toast.success('Deck exporté (JSON)')
  else toast.error('Échec export JSON')
}

async function onInsertAsset(url: string) {
  const layer = store.addImageLayer(url)
  if (layer) {
    rightTab.value = 'layers'
    toast.success('Image insérée : déplace-la, redimensionne-la ou passe-la derrière')
  }
  showAssets.value = false
}

// Init
onMounted(async () => {
  const restored = store.loadFromStorage()
  if (!restored) store.ensureInit()
  assetStore.value = await createAssetStore()
  // Templates customs : daemon si joignable (partagés), sinon local.
  await tplStore.syncWithDaemon().catch(() => 'local' as const)
  // Entrée pipeline : ?title=…&body=… (depuis Signaux/Diffusion).
  const title = typeof route.query.title === 'string' ? route.query.title : ''
  const body = typeof route.query.body === 'string' ? route.query.body : ''
  if (title || body) store.fromSignal(title, body)
})

onBeforeUnmount(() => {
  if (saveTimer) clearTimeout(saveTimer)
  store.saveToStorage()
})
</script>

<style scoped>
.right-tab {
  flex: 1;
  position: relative;
  background: transparent;
  border: none;
  cursor: pointer;
  font-size: 11px;
  font-weight: 500;
  color: #71717a;
  height: 100%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: color 0.12s ease;
}
.right-tab:hover {
  color: #d4d4d8;
}
.right-tab:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: -2px;
}
.right-tab.is-active {
  color: #fafafa;
  font-weight: 600;
}
.right-tab.is-active::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 2px;
  background: #ff1e00;
}

.slide-resizer {
  width: 6px;
  margin-left: -3px;
  margin-right: -3px;
  cursor: col-resize;
  z-index: 50;
  position: relative;
  transition: background-color 0.12s ease;
}
.slide-resizer::after {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 50%;
  width: 2px;
  transform: translateX(-50%);
  background: transparent;
  transition: background-color 0.12s ease;
}
.slide-resizer:hover::after {
  background: rgba(255, 30, 0, 0.65);
}

.dock-btn {
  min-width: 26px;
  height: 26px;
  padding: 0 5px;
  background: transparent;
  border: none;
  color: #a1a1aa;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  border-radius: 9999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.dock-btn:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.1);
  color: #fafafa;
}
.dock-btn:active:not(:disabled) {
  transform: scale(0.95);
}
.dock-btn:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 0;
}
.dock-btn:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}
.dock-btn.dock-zoom {
  min-width: 44px;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
  font-size: 10px;
  font-variant-numeric: tabular-nums;
  color: #e4e4e7;
}
</style>
