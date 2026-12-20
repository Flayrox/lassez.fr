<!-- Panneau Propriétés Linear-flat : sections empilées séparées par des hairlines, zéro carte imbriquée. -->
<template>
  <aside class="flex h-full shrink-0 flex-col overflow-hidden bg-[#0c0c0e]">
    <div class="flex h-9 shrink-0 items-center justify-between border-b border-white/[0.08] px-3.5">
      <span class="text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-500">Propriétés</span>
      <span
        v-if="meta"
        class="rounded border border-white/[0.08] bg-white/[0.04] px-1.5 py-0.5 font-mono text-[9px] font-medium uppercase text-zinc-400"
      >{{ slide?.type.replace(/_/g, ' ') }}</span>
    </div>

    <div v-if="!slide" class="flex flex-1 items-center justify-center px-4 text-center">
      <span class="text-xs text-zinc-500">Sélectionne une slide</span>
    </div>

    <template v-else-if="meta">
      <div class="shrink-0 border-b border-white/[0.08] bg-white/[0.015] px-3.5 py-2.5">
        <div class="flex items-center justify-between gap-2">
          <p class="m-0 truncate text-xs font-semibold tracking-tight text-zinc-100">{{ meta.name }}</p>
          <span
            v-if="meta.category"
            class="shrink-0 rounded border border-white/[0.08] bg-white/[0.03] px-1.5 py-0.5 text-[9px] font-semibold uppercase tracking-[0.06em] text-zinc-400"
          >{{ meta.category }}</span>
        </div>
        <p v-if="meta.description" class="mt-1 text-[11px] leading-snug text-zinc-500">{{ meta.description }}</p>
      </div>

      <div class="sb flex-1 overflow-y-auto px-3.5">
        <!-- Format de la slide -->
        <section class="border-b border-white/[0.08] py-3.5">
          <h4 class="mb-2 text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-500">Format</h4>
          <div class="grid grid-cols-4 gap-1">
            <button
              v-for="f in formats"
              :key="f.id"
              type="button"
              class="format-btn"
              :class="{ 'is-active': slide.format === f.id }"
              :title="`${f.label} (${f.width}×${f.height})`"
              @click="setFormat(f.id)"
            >{{ f.id }}</button>
          </div>
        </section>

        <SchemaForm :schema="schema" :state="slide.templateState" />

        <!-- Sélection multiple -->
        <section v-if="multiCount > 1" class="border-t border-white/[0.08] py-3.5">
          <h4 class="mb-2.5 text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-500">
            {{ multiCount }} couches
          </h4>
          <div class="flex flex-col gap-2.5">
            <div>
              <div class="mb-1.5 text-[10px] font-medium text-zinc-500">Aligner sur la slide</div>
              <div class="grid grid-cols-6 gap-1">
                <button
                  v-for="a in ALIGN_BUTTONS"
                  :key="a.pos"
                  type="button"
                  class="align-btn"
                  :title="a.label"
                  @click="alignAll(a.pos)"
                >
                  <component :is="a.icon" class="size-3.5" />
                </button>
              </div>
            </div>
            <div class="grid grid-cols-2 gap-1.5">
              <button type="button" class="layer-btn" title="Espacements horizontaux égaux" @click="distribute('x')">
                <AlignHorizontalDistributeCenterIcon class="size-3" />
                <span>Distribuer H</span>
              </button>
              <button type="button" class="layer-btn" title="Espacements verticaux égaux" @click="distribute('y')">
                <AlignVerticalDistributeCenterIcon class="size-3" />
                <span>Distribuer V</span>
              </button>
            </div>
            <div class="grid grid-cols-2 gap-1.5">
              <button type="button" class="layer-btn" @click="duplicateAll">Dupliquer ({{ multiCount }})</button>
              <button type="button" class="layer-btn danger" @click="removeAll">Supprimer ({{ multiCount }})</button>
            </div>
          </div>
        </section>

        <!-- Couche active -->
        <section v-else-if="activeLayer" class="border-t border-white/[0.08] py-3.5">
          <h4 class="mb-2.5 truncate text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-500">
            Couche — {{ activeLayer.name }}
          </h4>
          <div class="flex flex-col gap-3">
            <div class="grid grid-cols-2 gap-1.5">
              <label class="layer-num">X <input type="number" :value="Math.round(activeLayer.x)" @focus="gesture.onBegin" @input="gesture.liveLayer(activeLayer.id, { x: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /></label>
              <label class="layer-num">Y <input type="number" :value="Math.round(activeLayer.y)" @focus="gesture.onBegin" @input="gesture.liveLayer(activeLayer.id, { y: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /></label>
              <label class="layer-num">L <input type="number" :value="Math.round(activeLayer.w)" @focus="gesture.onBegin" @input="gesture.liveLayer(activeLayer.id, { w: Math.max(20, numVal($event)) })" @change="gesture.onEnd" @blur="gesture.onEnd" /></label>
              <label class="layer-num">H <input type="number" :value="Math.round(activeLayer.h)" @focus="gesture.onBegin" @input="gesture.liveLayer(activeLayer.id, { h: Math.max(20, numVal($event)) })" @change="gesture.onEnd" @blur="gesture.onEnd" /></label>
            </div>
            <label class="layer-slider">Rotation <input type="range" min="-180" max="180" step="1" :value="activeLayer.rotation" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="gesture.liveLayer(activeLayer.id, { rotation: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(activeLayer.rotation) }}°</span></label>
            <label class="layer-slider">Opacité <input type="range" min="0" max="1" step="0.01" :value="activeLayer.opacity" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="gesture.liveLayer(activeLayer.id, { opacity: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(activeLayer.opacity * 100) }}%</span></label>

            <!-- Typographie libre (couches texte) -->
            <div v-if="textData" class="flex flex-col gap-3 border-t border-white/[0.08] pt-3">
              <label class="layer-slider">Taille <input type="range" min="8" max="200" step="1" :value="textData.fontSize ?? 32" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="typo({ fontSize: clampTextSize(numVal($event)) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(textData.fontSize ?? 32) }}px</span></label>
              <label class="layer-field">Police
                <select class="si" :value="textData.fontFamily ?? ''" @change="typoDiscrete({ fontFamily: ($event.target as HTMLSelectElement).value || undefined })">
                  <option value="">Défaut du template</option>
                  <option v-for="f in BRAND_FONTS" :key="f.name" :value="f.family">{{ f.name }}</option>
                </select>
              </label>
              <label class="layer-field">Graisse
                <select class="si" :value="String(textData.fontWeight ?? '')" @change="typoDiscrete({ fontWeight: weightVal(($event.target as HTMLSelectElement).value) })">
                  <option value="">Défaut</option>
                  <option value="400">Normal 400</option>
                  <option value="500">Medium 500</option>
                  <option value="700">Bold 700</option>
                  <option value="900">Black 900</option>
                </select>
              </label>
              <label class="layer-slider">Interligne <input type="range" min="0.8" max="2" step="0.05" :value="textData.lineHeight ?? 1.2" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="typo({ lineHeight: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ (textData.lineHeight ?? 1.2).toFixed(2) }}</span></label>
              <label class="layer-slider">Interlettre <input type="range" min="-0.1" max="0.5" step="0.01" :value="textData.letterSpacing ?? 0" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="typo({ letterSpacing: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ (textData.letterSpacing ?? 0).toFixed(2) }}em</span></label>
              <div class="grid grid-cols-4 gap-1">
                <button
                  v-for="a in TEXT_ALIGN_BUTTONS"
                  :key="a.value"
                  type="button"
                  class="align-btn"
                  :class="{ 'is-active': (textData.align ?? 'left') === a.value }"
                  :title="`Aligner ${a.label}`"
                  @click="typoDiscrete({ align: a.value })"
                >
                  <component :is="a.icon" class="size-3.5" />
                </button>
              </div>
              <div class="flex items-center justify-between gap-2">
                <span class="text-[11px] font-medium text-zinc-400">Couleur</span>
                <div class="flex items-center gap-1.5">
                  <button
                    v-for="s in EDITORIAL_SWATCHES"
                    :key="s.value"
                    type="button"
                    class="editorial-swatch"
                    :style="{ backgroundColor: s.value }"
                    :title="`${s.name} (${s.value})`"
                    :aria-label="s.name"
                    @click="typoDiscrete({ color: s.value })"
                  />
                  <input
                    type="color"
                    class="typo-color"
                    :value="textColor"
                    @pointerdown="gesture.onBegin"
                    @focus="gesture.onBegin"
                    @input="typo({ color: ($event.target as HTMLInputElement).value })"
                    @change="gesture.onEnd"
                    @blur="gesture.onEnd"
                  />
                </div>
              </div>
              <BrandSwatches :value="textData.color" @select="(c) => typoDiscrete({ color: c })" />
              <label class="layer-field">Liaison IA
                <select class="si" :value="textData.bind ?? ''" @change="typoDiscrete({ bind: ($event.target as HTMLSelectElement).value || undefined })">
                  <option v-for="o in BIND_OPTIONS" :key="o.value" :value="o.value">{{ o.label }}</option>
                </select>
              </label>
            </div>

            <!-- Image : recadrage + miroirs + filtres -->
            <div v-if="imageData" class="flex flex-col gap-3 border-t border-white/[0.08] pt-3">
              <label class="layer-slider">Zoom <input type="range" min="0.2" max="3" step="0.05" :value="imageData.zoom ?? 1" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ zoom: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>×{{ (imageData.zoom ?? 1).toFixed(2) }}</span></label>
              <label class="layer-slider">Focal X <input type="range" min="0" max="100" step="1" :value="imageData.focalX ?? 50" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ focalX: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(imageData.focalX ?? 50) }}%</span></label>
              <label class="layer-slider">Focal Y <input type="range" min="0" max="100" step="1" :value="imageData.focalY ?? 50" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ focalY: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(imageData.focalY ?? 50) }}%</span></label>
              <div class="grid grid-cols-2 gap-1.5">
                <button type="button" class="layer-btn" :class="{ 'is-active': imageData.flipH }" @click="photoDiscrete({ flipH: !imageData.flipH })">
                  <FlipHorizontal2Icon class="size-3" />
                  <span>Miroir H</span>
                </button>
                <button type="button" class="layer-btn" :class="{ 'is-active': imageData.flipV }" @click="photoDiscrete({ flipV: !imageData.flipV })">
                  <FlipVertical2Icon class="size-3" />
                  <span>Miroir V</span>
                </button>
              </div>
              <label class="layer-slider">Lumière <input type="range" min="0" max="200" step="1" :value="imageData.brightness ?? 100" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ brightness: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(imageData.brightness ?? 100) }}%</span></label>
              <label class="layer-slider">Contraste <input type="range" min="0" max="200" step="1" :value="imageData.contrast ?? 100" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ contrast: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(imageData.contrast ?? 100) }}%</span></label>
              <label class="layer-slider">Saturation <input type="range" min="0" max="200" step="1" :value="imageData.saturate ?? 100" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ saturate: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(imageData.saturate ?? 100) }}%</span></label>
              <label class="layer-slider">Grisaille <input type="range" min="0" max="100" step="1" :value="imageData.grayscale ?? 0" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ grayscale: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ Math.round(imageData.grayscale ?? 0) }}%</span></label>
              <label class="layer-slider">Flou <input type="range" min="0" max="10" step="0.5" :value="imageData.blur ?? 0" @pointerdown="gesture.onBegin" @focus="gesture.onBegin" @input="photo({ blur: numVal($event) })" @change="gesture.onEnd" @blur="gesture.onEnd" /><span>{{ (imageData.blur ?? 0).toFixed(1) }}px</span></label>
            </div>

            <div class="grid grid-cols-3 gap-1.5 border-t border-white/[0.08] pt-3">
              <button type="button" class="layer-btn" @click="toggleBehind">{{ activeLayer.behind ? 'Devant' : 'Derrière' }}</button>
              <button type="button" class="layer-btn" @click="duplicateLayer">Dupliquer</button>
              <button type="button" class="layer-btn danger" @click="removeLayer">Supprimer</button>
            </div>

            <div>
              <div class="mb-1.5 text-[10px] font-medium text-zinc-500">Aligner sur la slide</div>
              <div class="grid grid-cols-6 gap-1">
                <button
                  v-for="a in ALIGN_BUTTONS"
                  :key="a.pos"
                  type="button"
                  class="align-btn"
                  :title="a.label"
                  @click="align(a.pos)"
                >
                  <component :is="a.icon" class="size-3.5" />
                </button>
              </div>
            </div>
          </div>
        </section>
      </div>

      <div class="flex h-7 shrink-0 items-center gap-2 border-t border-white/[0.08] px-3.5">
        <span class="size-1.5 shrink-0 rounded-full bg-emerald-500" />
        <span class="text-[10px] text-zinc-500">Sauvegarde automatique active</span>
      </div>
    </template>
  </aside>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import {
  AlignCenterHorizontalIcon,
  AlignCenterIcon,
  AlignCenterVerticalIcon,
  AlignEndHorizontalIcon,
  AlignEndVerticalIcon,
  AlignHorizontalDistributeCenterIcon,
  AlignJustifyIcon,
  AlignLeftIcon,
  AlignRightIcon,
  AlignStartHorizontalIcon,
  AlignStartVerticalIcon,
  AlignVerticalDistributeCenterIcon,
  FlipHorizontal2Icon,
  FlipVertical2Icon,
} from '@lucide/vue'
import { getTemplate, resolveTemplateSchema } from '../registry'
import { FORMAT_IDS, FORMATS } from '../formats'
import type { FormatId, ImageLayerData, TextLayerData } from '../types'
import { BRAND_FONTS, clampTextSize } from '../brand'
import { BIND_OPTIONS } from '../article'
import { useSlideDeckStore, type AlignPosition } from '../store/deck'
import { useGestureInput } from '../engine/gestures'
import SchemaForm from './SchemaForm.vue'
import BrandSwatches from './BrandSwatches.vue'

const store = useSlideDeckStore()
const gesture = useGestureInput()

const EDITORIAL_SWATCHES = [
  { name: 'Rouge L\'Assez', value: '#FF1E00' },
  { name: 'Noir éditorial', value: '#0B0B0D' },
  { name: 'Papier ivoire', value: '#FAF9F6' },
]

const TEXT_ALIGN_BUTTONS: { value: 'left' | 'center' | 'right' | 'justify'; label: string; icon: Component }[] = [
  { value: 'left', label: 'à gauche', icon: AlignLeftIcon },
  { value: 'center', label: 'au centre', icon: AlignCenterIcon },
  { value: 'right', label: 'à droite', icon: AlignRightIcon },
  { value: 'justify', label: 'justifié', icon: AlignJustifyIcon },
]

const ALIGN_BUTTONS: { pos: AlignPosition; icon: Component; label: string }[] = [
  { pos: 'left', icon: AlignStartVerticalIcon, label: 'Bord gauche' },
  { pos: 'center-x', icon: AlignCenterVerticalIcon, label: 'Centrer horizontalement' },
  { pos: 'right', icon: AlignEndVerticalIcon, label: 'Bord droit' },
  { pos: 'top', icon: AlignStartHorizontalIcon, label: 'Haut' },
  { pos: 'middle', icon: AlignCenterHorizontalIcon, label: 'Centrer verticalement' },
  { pos: 'bottom', icon: AlignEndHorizontalIcon, label: 'Bas' },
]

const slide = computed(() => store.activeSlide)
const meta = computed(() => (slide.value ? getTemplate(slide.value.type) : undefined))
const schema = computed(() =>
  meta.value && slide.value ? resolveTemplateSchema(meta.value, slide.value.templateState) : [],
)
const formats = computed(() => FORMAT_IDS.map((id) => FORMATS[id]))
const activeLayer = computed(() => store.getActiveLayer())
const multiCount = computed(() => store.selectedLayers.length)
const textData = computed<TextLayerData | null>(() => {
  const layer = activeLayer.value
  if (!layer || layer.kind !== 'text') return null
  return layer.data as TextLayerData
})
const imageData = computed<ImageLayerData | null>(() => {
  const layer = activeLayer.value
  if (!layer || layer.kind !== 'image') return null
  return layer.data as ImageLayerData
})
const textColor = computed(() =>
  typeof textData.value?.color === 'string' && /^#[0-9a-f]{6}$/i.test(textData.value.color)
    ? textData.value.color
    : '#ffffff',
)

function setFormat(format: FormatId) {
  if (slide.value) store.setSlideFormat(slide.value.id, format)
}

function numVal(e: Event): number {
  const v = parseFloat((e.target as HTMLInputElement).value)
  return Number.isNaN(v) ? 0 : v
}

function weightVal(raw: string): number | undefined {
  const v = parseInt(raw, 10)
  return Number.isFinite(v) ? v : undefined
}

/** Patch typo continu (groupé par geste). */
function typo(patch: Partial<TextLayerData>) {
  const layer = activeLayer.value
  if (layer) gesture.liveLayerData(layer.id, patch as Record<string, unknown>)
}

/** Patch typo discret (clic/select : 1 undo). */
function typoDiscrete(patch: Partial<TextLayerData>) {
  const layer = activeLayer.value
  if (layer) store.updateLayerData(layer.id, patch as Record<string, unknown>)
}

/** Patch data image continu (groupé par geste). */
function photo(patch: Partial<ImageLayerData>) {
  const layer = activeLayer.value
  if (layer) gesture.liveLayerData(layer.id, patch as Record<string, unknown>)
}

/** Patch data image discret (clic : 1 undo). */
function photoDiscrete(patch: Partial<ImageLayerData>) {
  const layer = activeLayer.value
  if (layer) store.updateLayerData(layer.id, patch as Record<string, unknown>)
}

function toggleBehind() {
  const layer = activeLayer.value
  if (!layer) return
  if (layer.behind) store.bringLayerToFront(layer.id)
  else store.sendLayerToBack(layer.id)
}

function duplicateLayer() {
  const layer = activeLayer.value
  if (layer) store.duplicateLayer(layer.id)
}

function removeLayer() {
  const layer = activeLayer.value
  if (layer) store.removeLayer(layer.id)
}

function align(pos: AlignPosition) {
  const layer = activeLayer.value
  if (layer) store.alignLayer(layer.id, pos)
}

function alignAll(pos: AlignPosition) {
  store.alignLayers(store.selectedLayerIds, pos)
}

function distribute(axis: 'x' | 'y') {
  store.distributeSelected(axis)
}

function duplicateAll() {
  store.duplicateLayers([...store.selectedLayerIds])
}

function removeAll() {
  store.removeLayers([...store.selectedLayerIds])
}
</script>

<style scoped>
.format-btn {
  height: 28px;
  background: #09090b;
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #a1a1aa;
  font-size: 10px;
  font-weight: 600;
  cursor: pointer;
  border-radius: 6px;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.format-btn:hover {
  border-color: rgba(255, 255, 255, 0.22);
  color: #fafafa;
}
.format-btn:active {
  transform: scale(0.98);
}
.format-btn:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}
.format-btn.is-active {
  background: #fafafa;
  color: #09090b;
  border-color: #fafafa;
}

.layer-num {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  font-size: 10px;
  font-weight: 600;
  color: #71717a;
  background: #09090b;
  border: 1px solid rgba(255, 255, 255, 0.1);
  padding: 0 8px;
  border-radius: 6px;
  transition: border-color 0.12s ease;
}
.layer-num:focus-within {
  border-color: rgba(255, 255, 255, 0.3);
}
.layer-num input {
  width: 100%;
  background: transparent;
  border: none;
  outline: none;
  color: #fafafa;
  font-size: 11px;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
  text-align: right;
}

.layer-slider {
  display: grid;
  grid-template-columns: 58px 1fr 40px;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  font-weight: 500;
  color: #a1a1aa;
}
.layer-slider span {
  text-align: right;
  color: #d4d4d8;
  font-size: 10px;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
}

.layer-field {
  display: flex;
  flex-direction: column;
  gap: 5px;
  font-size: 11px;
  font-weight: 500;
  color: #a1a1aa;
}

.align-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 28px;
  background: #09090b;
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #a1a1aa;
  cursor: pointer;
  border-radius: 5px;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.align-btn:hover {
  border-color: rgba(255, 255, 255, 0.24);
  color: #fafafa;
}
.align-btn:active {
  transform: scale(0.96);
}
.align-btn:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}
.align-btn.is-active {
  background: #fafafa;
  color: #09090b;
  border-color: #fafafa;
}

.editorial-swatch {
  width: 16px;
  height: 16px;
  border-radius: 4px;
  border: 1px solid rgba(255, 255, 255, 0.22);
  cursor: pointer;
  padding: 0;
  transition: transform 0.1s ease;
}
.editorial-swatch:hover {
  transform: scale(1.14);
}
.editorial-swatch:focus-visible {
  outline: 2px solid #ff1e00;
  outline-offset: 1px;
}

.typo-color {
  width: 36px;
  height: 24px;
  background: #09090b;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 5px;
  cursor: pointer;
  padding: 2px 3px;
}

.layer-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  height: 28px;
  padding: 0 6px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #d4d4d8;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  border-radius: 6px;
  white-space: nowrap;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.layer-btn:hover {
  background: rgba(255, 255, 255, 0.09);
  border-color: rgba(255, 255, 255, 0.2);
  color: #fafafa;
}
.layer-btn:active {
  transform: scale(0.985);
}
.layer-btn:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}
.layer-btn.is-active {
  background: #fafafa;
  color: #09090b;
  border-color: #fafafa;
}
.layer-btn.danger:hover {
  background: rgba(239, 68, 68, 0.14);
  color: #f87171;
  border-color: rgba(239, 68, 68, 0.35);
}
</style>
