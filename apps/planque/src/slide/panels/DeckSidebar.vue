<!-- Sidebar Deck : rail compact Linear-flat avec drag & drop, miniatures format et sélecteur de templates. -->
<template>
  <aside ref="rootEl" class="relative flex h-full shrink-0 flex-col overflow-visible border-r border-white/[0.08] bg-[#0c0c0e]">
    <div class="flex h-9 shrink-0 items-center justify-between border-b border-white/[0.08] px-3">
      <span class="text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-500">
        Deck — {{ slides.length }}
      </span>
      <div class="relative">
        <button
          type="button"
          class="add-btn"
          :class="{ 'is-open': showMenu }"
          title="Ajouter une slide"
          aria-label="Ajouter une slide"
          :aria-expanded="showMenu"
          @click="showMenu = !showMenu"
        >
          <PlusIcon class="size-3.5" />
        </button>

        <div v-if="showMenu" class="add-menu sb" role="menu">
          <div v-if="customTemplates.length > 0" class="border-b border-white/[0.06] pb-1">
            <div class="add-group">Mes templates</div>
            <button
              v-for="t in customTemplates"
              :key="t.id"
              type="button"
              class="add-item custom-item group/custom"
              role="menuitem"
              @click="applyCustom(t.id)"
            >
              <img v-if="t.thumbnail" :src="t.thumbnail" alt="" class="custom-thumb" />
              <BookmarkIcon v-else class="size-3.5 shrink-0 text-zinc-500" />
              <span class="flex-1 truncate">{{ t.name }}</span>
              <span
                class="custom-del"
                title="Supprimer ce template"
                @click.stop="deleteCustom(t.id, t.name)"
              >
                <XIcon class="size-3" />
              </span>
            </button>
          </div>
          <div v-for="(group, gIdx) in groups" :key="group.name" :class="gIdx > 0 ? 'border-t border-white/[0.06]' : ''" class="pb-1">
            <div class="add-group">{{ group.name }}</div>
            <button
              v-for="t in group.templates"
              :key="t.id"
              type="button"
              class="add-item"
              role="menuitem"
              @click="add(t.id)"
            >
              <span class="w-4 shrink-0 text-center text-[11px] opacity-80">{{ t.icon }}</span>
              <span class="truncate">{{ t.name }}</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <div ref="listEl" class="sb flex-1 overflow-y-auto py-1.5">
      <div
        v-for="(slide, i) in slides"
        :key="slide.id"
        class="slide-row group"
        :class="{ 'is-active': slide.id === activeId }"
        @pointerdown="select(slide.id)"
      >
        <span class="drag-handle" title="Réordonner">
          <GripVerticalIcon class="size-3" />
        </span>

        <!-- Miniature légère fidèle au format + accent de la slide -->
        <div
          class="thumb-chip"
          :class="[thumbRatioClass(slide.format), { 'is-active': slide.id === activeId }]"
          :style="thumbStyle(slide)"
          aria-hidden="true"
        >
          <span class="thumb-index">{{ String(i + 1).padStart(2, '0') }}</span>
        </div>

        <div class="min-w-0 flex-1">
          <input
            class="row-label"
            :class="{ 'is-active': slide.id === activeId }"
            :value="slide.label"
            :aria-label="`Titre slide ${i + 1}`"
            @change="rename(slide.id, ($event.target as HTMLInputElement).value)"
            @pointerdown.stop
          />
          <div class="truncate text-[10px] text-zinc-500">
            {{ templateName(slide.type) }}
          </div>
        </div>

        <div class="flex shrink-0 items-center gap-0.5 opacity-0 transition-opacity group-hover:opacity-100 group-focus-within:opacity-100">
          <button type="button" class="row-btn" title="Dupliquer" aria-label="Dupliquer la slide" @click.stop="duplicate(slide.id)">
            <CopyIcon class="size-3" />
          </button>
          <button type="button" class="row-btn danger" title="Supprimer" aria-label="Supprimer la slide" @click.stop="remove(slide.id)">
            <Trash2Icon class="size-3" />
          </button>
        </div>
      </div>
    </div>

    <div class="flex shrink-0 flex-col gap-1.5 border-t border-white/[0.08] p-2.5">
      <button type="button" class="gen-btn" :disabled="aiLoading" @click="emit('generate')">
        <span v-if="aiLoading" class="size-2 animate-ping rounded-full bg-[#FF1E00]" />
        <SparklesIcon v-else class="size-3.5 text-[#FF1E00]" />
        <span>{{ aiLoading ? 'Génération…' : 'Générer le deck' }}</span>
      </button>
      <button
        type="button"
        class="save-btn"
        title="Figer la slide active en template réutilisable"
        @click="emit('save-template')"
      >
        <BookmarkPlusIcon class="size-3.5" />
        <span>Sauver comme template</span>
      </button>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import Sortable from 'sortablejs'
import {
  BookmarkIcon,
  BookmarkPlusIcon,
  CopyIcon,
  GripVerticalIcon,
  PlusIcon,
  SparklesIcon,
  Trash2Icon,
  XIcon,
} from '@lucide/vue'
import { getTemplate, getTemplateGroups } from '../registry'
import type { FormatId, Slide, SlideType } from '../types'
import { useSlideDeckStore } from '../store/deck'
import { useUserTemplatesStore } from '../store/userTemplates'

defineProps<{ aiLoading?: boolean }>()

const emit = defineEmits<{ (e: 'generate'): void; (e: 'save-template'): void }>()

const store = useSlideDeckStore()
const tplStore = useUserTemplatesStore()
const showMenu = ref(false)
const rootEl = ref<HTMLElement | null>(null)
const listEl = ref<HTMLElement | null>(null)
let sortable: Sortable | null = null

const slides = computed(() => store.slides)
const activeId = computed(() => store.activeId)
const groups = computed(() => getTemplateGroups())
const customTemplates = computed(() => tplStore.items)

function templateName(type: SlideType): string {
  return getTemplate(type)?.name ?? type.replace(/_/g, ' ')
}

function thumbRatioClass(format: FormatId): string {
  if (format === '1:1') return 'h-6 w-6'
  if (format === '9:16') return 'h-7 w-4'
  if (format === '16:9') return 'h-4 w-7'
  return 'h-7 w-[22px]'
}

function thumbStyle(slide: Slide): Record<string, string> {
  const accent = typeof slide.templateState.accent === 'string' && /^#[0-9a-f]{3,8}$/i.test(slide.templateState.accent)
    ? slide.templateState.accent
    : '#FF1E00'
  const isDark = slide.templateState.dark === true || slide.templateState.theme === 'dark'
  return {
    background: isDark ? '#0B0B0D' : '#18181b',
    borderBottomColor: accent,
  }
}

function select(id: string) {
  store.setActiveId(id)
}

function add(type: SlideType) {
  store.addSlide(type)
  showMenu.value = false
}

function applyCustom(id: string) {
  const tpl = tplStore.get(id)
  if (!tpl) return
  store.insertSlide(tplStore.instantiate(tpl, store.slides.length + 1))
  showMenu.value = false
}

function deleteCustom(id: string, name: string) {
  if (!window.confirm(`Supprimer le template « ${name} » ?`)) return
  void tplStore.remove(id)
}

function duplicate(id: string) {
  store.duplicateSlide(id)
}

function remove(id: string) {
  store.deleteSlide(id)
}

function rename(id: string, label: string) {
  if (label.trim()) store.renameSlide(id, label.trim())
}

function onOutsidePointer(e: PointerEvent) {
  if (!showMenu.value) return
  if (rootEl.value && !rootEl.value.contains(e.target as Node)) {
    showMenu.value = false
  }
}

function onMenuKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && showMenu.value) {
    showMenu.value = false
  }
}

onMounted(() => {
  window.addEventListener('pointerdown', onOutsidePointer)
  window.addEventListener('keydown', onMenuKey)
  if (!listEl.value) return
  try {
    sortable = Sortable.create(listEl.value, {
      animation: 150,
      handle: '.drag-handle',
      draggable: '.slide-row',
      onEnd: (evt) => {
        if (evt.oldIndex === undefined || evt.newIndex === undefined) return
        store.reorder(evt.oldIndex, evt.newIndex)
      },
    })
  } catch {
    sortable = null // jsdom / SSR : le DnD est optionnel, la liste reste cliquable
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('pointerdown', onOutsidePointer)
  window.removeEventListener('keydown', onMenuKey)
  sortable?.destroy()
  sortable = null
})
</script>

<style scoped>
.add-btn {
  width: 24px;
  height: 24px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #d4d4d8;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 6px;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.add-btn:hover {
  background: rgba(255, 255, 255, 0.1);
  color: #fafafa;
}
.add-btn:active {
  transform: scale(0.95);
}
.add-btn:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}
.add-btn.is-open {
  background: #fafafa;
  border-color: #fafafa;
  color: #09090b;
}

.add-menu {
  position: absolute;
  top: 32px;
  left: 0;
  background: #111113;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  z-index: 1000;
  width: 220px;
  max-height: 62vh;
  overflow-y: auto;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.65);
}
.add-group {
  padding: 8px 10px 4px;
  font-size: 9px;
  font-weight: 700;
  color: #71717a;
  text-transform: uppercase;
  letter-spacing: 0.09em;
}
.add-item {
  width: 100%;
  text-align: left;
  background: transparent;
  border: none;
  cursor: pointer;
  padding: 6px 10px;
  font-size: 12px;
  color: #d4d4d8;
  display: flex;
  align-items: center;
  gap: 8px;
  transition: background-color 0.1s ease, color 0.1s ease;
}
.add-item:hover {
  background: rgba(255, 255, 255, 0.07);
  color: #fafafa;
}
.add-item:focus-visible {
  outline: none;
  background: rgba(255, 255, 255, 0.1);
  color: #fafafa;
}
.custom-item {
  align-items: center;
  gap: 8px;
}
.custom-thumb {
  width: 22px;
  height: 28px;
  object-fit: cover;
  flex-shrink: 0;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 3px;
  background: #000;
}
.custom-del {
  color: #71717a;
  padding: 2px;
  border-radius: 4px;
  opacity: 0;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition: opacity 0.1s ease, color 0.1s ease, background-color 0.1s ease;
}
.add-item:hover .custom-del {
  opacity: 1;
}
.custom-del:hover {
  background: rgba(239, 68, 68, 0.15);
  color: #f87171;
}

.slide-row {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 6px 8px 6px 4px;
  cursor: pointer;
  user-select: none;
  border-left: 2px solid transparent;
  position: relative;
  transition: background-color 0.1s ease, border-color 0.12s ease;
}
.slide-row:hover {
  background: rgba(255, 255, 255, 0.04);
}
.slide-row.is-active {
  background: rgba(255, 255, 255, 0.06);
  border-left-color: #ff1e00;
}
.drag-handle {
  cursor: grab;
  display: flex;
  align-items: center;
  color: #3f3f46;
  opacity: 0;
  transition: opacity 0.12s ease, color 0.12s ease;
}
.slide-row:hover .drag-handle,
.slide-row.is-active .drag-handle,
.slide-row:focus-within .drag-handle {
  opacity: 1;
}
.drag-handle:hover {
  color: #a1a1aa;
}
.thumb-chip {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-bottom-width: 2px;
  border-radius: 3px;
}
.thumb-chip.is-active {
  border-color: rgba(255, 255, 255, 0.35);
}
.thumb-index {
  font-family: 'JetBrains Mono', ui-monospace, monospace;
  font-size: 8px;
  font-weight: 600;
  color: #a1a1aa;
  line-height: 1;
}
.row-label {
  background: transparent;
  border: none;
  outline: none;
  width: 100%;
  font-size: 12px;
  color: #d4d4d8;
  cursor: text;
  letter-spacing: -0.01em;
  padding: 0;
  line-height: 1.3;
}
.row-label:focus {
  color: #ffffff;
}
.row-label.is-active {
  color: #fafafa;
  font-weight: 600;
}
.row-btn {
  background: transparent;
  border: none;
  cursor: pointer;
  color: #71717a;
  width: 22px;
  height: 22px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 5px;
  transition: background-color 0.1s ease, color 0.1s ease;
}
.row-btn:hover {
  background: rgba(255, 255, 255, 0.1);
  color: #fafafa;
}
.row-btn:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 0;
}
.row-btn.danger:hover {
  background: rgba(239, 68, 68, 0.15);
  color: #f87171;
}

.gen-btn {
  width: 100%;
  height: 30px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  color: #fafafa;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  transition: background-color 0.12s ease, border-color 0.12s ease, transform 0.08s ease;
}
.gen-btn:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.11);
  border-color: rgba(255, 255, 255, 0.22);
}
.gen-btn:active:not(:disabled) {
  transform: scale(0.985);
}
.gen-btn:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.save-btn {
  width: 100%;
  height: 28px;
  background: transparent;
  border: 1px dashed rgba(255, 255, 255, 0.14);
  color: #a1a1aa;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.save-btn:hover {
  border-color: rgba(255, 255, 255, 0.28);
  color: #fafafa;
  background: rgba(255, 255, 255, 0.04);
}
.save-btn:active {
  transform: scale(0.985);
}
</style>
