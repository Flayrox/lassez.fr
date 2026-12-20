<!-- Panneau Calques : ordre z, visibilité, verrou, renommage et actions en style Linear-flat. -->
<template>
  <div class="flex h-full flex-col bg-[#0c0c0e]">
    <div class="flex h-9 shrink-0 items-center justify-between border-b border-white/[0.08] px-3">
      <span class="text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-500">
        Calques — {{ layers.length }}
      </span>
      <div class="flex items-center gap-1">
        <button type="button" class="layer-add" title="Ajouter un texte" @click="addText">
          <TypeIcon class="size-3.5" />
        </button>
        <button type="button" class="layer-add" title="Ajouter une image" @click="pickImage">
          <ImageIcon class="size-3.5" />
        </button>
        <button type="button" class="layer-add" title="Ajouter une forme" @click="addShape">
          <SquareIcon class="size-3.5" />
        </button>
        <input ref="fileInput" type="file" accept="image/*" class="hidden" @change="onFile" />
      </div>
    </div>

    <div class="sb flex-1 overflow-y-auto py-1">
      <div v-if="layers.length === 0" class="px-4 py-8 text-center text-xs leading-relaxed text-zinc-500">
        Aucune couche libre.<br />Ajoute du texte, une image ou une forme par-dessus le template.
      </div>
      <div
        v-for="layer in ordered"
        :key="layer.id"
        class="layer-row group"
        :class="{ 'is-active': isSelected(layer.id), 'is-hidden': !layer.visible }"
        @click="select(layer.id, $event.shiftKey || $event.ctrlKey || $event.metaKey)"
        @dblclick="startRename(layer)"
      >
        <span class="layer-kind">
          <ImageIcon v-if="layer.kind === 'image'" class="size-3" />
          <SquareIcon v-else-if="layer.kind === 'shape'" class="size-3" />
          <TypeIcon v-else class="size-3" />
        </span>
        <div class="min-w-0 flex-1">
          <input
            v-if="renamingId === layer.id"
            v-model="renameValue"
            class="si !h-6 !py-0 !text-[11px]"
            @click.stop
            @keydown.enter="commitRename(layer.id)"
            @keydown.escape="renamingId = null"
            @blur="commitRename(layer.id)"
          />
          <template v-else>
            <div class="flex items-center gap-1 truncate text-xs" :class="isSelected(layer.id) ? 'font-medium text-zinc-50' : 'text-zinc-300'">
              <span v-if="layerBind(layer)" title="Champ lié (rempli par l'IA)" class="shrink-0 text-[10px]">🔗</span>
              <span class="truncate">{{ layer.name }}</span>
            </div>
            <div class="truncate font-mono text-[9px] text-zinc-500">
              {{ kindLabel(layer.kind) }} · z{{ layer.z }}
              <span v-if="layer.behind"> · derrière template</span>
              <span v-if="layer.locked"> · verrouillé</span>
            </div>
          </template>
        </div>
        <div class="layer-actions flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-hover:opacity-100 group-focus-within:opacity-100">
          <button type="button" :title="layer.visible ? 'Masquer' : 'Afficher'" @click.stop="toggleVisibility(layer.id)">
            <EyeIcon v-if="layer.visible" class="size-3" />
            <EyeOffIcon v-else class="size-3" />
          </button>
          <button type="button" :title="layer.locked ? 'Déverrouiller' : 'Verrouiller'" @click.stop="toggleLock(layer.id)">
            <LockIcon v-if="layer.locked" class="size-3 text-amber-400" />
            <UnlockIcon v-else class="size-3" />
          </button>
          <button type="button" title="Monter" @click.stop="moveZ(layer.id, 1)">
            <ChevronUpIcon class="size-3" />
          </button>
          <button type="button" title="Descendre" @click.stop="moveZ(layer.id, -1)">
            <ChevronDownIcon class="size-3" />
          </button>
          <button type="button" title="Dupliquer" @click.stop="duplicate(layer.id)">
            <CopyIcon class="size-3" />
          </button>
          <button type="button" title="Supprimer" class="hover:!bg-red-500/15 hover:!text-red-400" @click.stop="remove(layer.id)">
            <XIcon class="size-3" />
          </button>
        </div>
      </div>
    </div>

    <div class="shrink-0 border-t border-white/[0.08] px-3 py-2 text-[10px] text-zinc-500">
      Utilise Descendre pour placer un calque derrière le template.
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, getCurrentInstance, inject, ref, type Ref } from 'vue'
import {
  ChevronDownIcon,
  ChevronUpIcon,
  CopyIcon,
  EyeIcon,
  EyeOffIcon,
  ImageIcon,
  LockIcon,
  SquareIcon,
  TypeIcon,
  UnlockIcon,
  XIcon,
} from '@lucide/vue'
import { useSlideDeckStore } from '../store/deck'
import { ASSETS_KEY, type AssetStore } from '../assets'
import type { Layer, LayerKind } from '../types'

const emit = defineEmits<{ (e: 'import-image'): void }>()

const store = useSlideDeckStore()
const fileInput = ref<HTMLInputElement | null>(null)
const renamingId = ref<string | null>(null)
const renameValue = ref('')
const assetStore = inject<Ref<AssetStore | null>>(ASSETS_KEY, ref(null))

const layers = computed(() => store.activeSlide?.layers ?? [])
const ordered = computed(() => [...layers.value].sort((a, b) => b.z - a.z))
const selectedIds = computed(() => new Set(store.selectedLayerIds))

function isSelected(id: string): boolean {
  return selectedIds.value.has(id)
}

function kindLabel(kind: LayerKind): string {
  return kind === 'image' ? 'Image' : kind === 'shape' ? 'Forme' : 'Texte'
}

function layerBind(layer: Layer): string {
  if (layer.kind !== 'text') return ''
  const bind = (layer.data as { bind?: unknown }).bind
  return typeof bind === 'string' ? bind : ''
}

function select(id: string, additive: boolean) {
  if (additive) store.toggleLayerSelection(id)
  else store.selectLayer(id)
}

function addText() {
  store.addTextLayer('Nouveau texte')
}

function addShape() {
  store.addShapeLayer('rect')
}

function pickImage() {
  emit('import-image')
  if (!hasImportListener()) fileInput.value?.click()
}

function hasImportListener(): boolean {
  const props = getCurrentInstance()?.vnode.props
  return typeof props?.['onImportImage'] === 'function'
}

async function onFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (assetStore.value) {
    try {
      const asset = await assetStore.value.add(file, file.name)
      store.addImageLayer(asset.url)
    } catch {
      /* import annulé, rien à faire */
    }
  } else {
    const url = URL.createObjectURL(file)
    store.addImageLayer(url)
  }
  if (fileInput.value) fileInput.value.value = ''
}

function toggleVisibility(id: string) {
  store.toggleLayerVisibility(id)
}

function toggleLock(id: string) {
  store.toggleLayerLock(id)
}

function moveZ(id: string, dir: 1 | -1) {
  store.moveLayerZ(id, dir)
}

function duplicate(id: string) {
  store.duplicateLayer(id)
}

function remove(id: string) {
  store.removeLayer(id)
}

function startRename(layer: { id: string; name: string }) {
  renamingId.value = layer.id
  renameValue.value = layer.name
}

function commitRename(id: string) {
  if (renamingId.value !== id) return
  renamingId.value = null
  const name = renameValue.value.trim()
  if (name) store.updateLayer(id, { name })
}
</script>

<style scoped>
.layer-add {
  width: 24px;
  height: 24px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #d4d4d8;
  cursor: pointer;
  border-radius: 5px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.layer-add:hover {
  color: #fafafa;
  border-color: rgba(255, 255, 255, 0.22);
  background: rgba(255, 255, 255, 0.09);
}
.layer-add:active {
  transform: scale(0.95);
}
.layer-add:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}

.layer-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px 6px 10px;
  cursor: pointer;
  user-select: none;
  border-left: 2px solid transparent;
  transition: background-color 0.1s ease, border-color 0.12s ease;
}
.layer-row:hover {
  background: rgba(255, 255, 255, 0.04);
}
.layer-row.is-active {
  background: rgba(255, 255, 255, 0.06);
  border-left-color: #ff1e00;
}
.layer-row.is-hidden {
  opacity: 0.5;
}
.layer-kind {
  width: 22px;
  height: 22px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 5px;
  color: #a1a1aa;
}
.layer-actions button {
  background: transparent;
  border: none;
  cursor: pointer;
  color: #71717a;
  width: 20px;
  height: 20px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  transition: background-color 0.1s ease, color 0.1s ease;
}
.layer-actions button:hover {
  background: rgba(255, 255, 255, 0.1);
  color: #fafafa;
}
.layer-actions button:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 0;
}
</style>
