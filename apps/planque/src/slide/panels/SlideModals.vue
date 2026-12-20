<!-- Modales Linear-flat : génération depuis article et import JSON. -->
<template>
  <div
    v-if="showArticle || showJson"
    class="fixed inset-0 z-[200] flex items-center justify-center bg-black/75 p-6 backdrop-blur-sm"
    @click.self="close"
  >
    <div
      class="flex w-full max-w-2xl flex-col overflow-hidden rounded-lg border border-white/[0.12] bg-[#0e0e10] shadow-2xl"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-start justify-between gap-4 border-b border-white/[0.08] px-5 py-3.5">
        <div>
          <h3 class="flex items-center gap-2 text-sm font-semibold tracking-tight text-zinc-100">
            <SparklesIcon v-if="showArticle" class="size-4 text-[#FF1E00]" />
            <FileJsonIcon v-else class="size-4 text-zinc-400" />
            <span>{{ title }}</span>
          </h3>
          <p v-if="subtitle" class="mt-0.5 text-xs text-zinc-500">{{ subtitle }}</p>
        </div>
        <button
          type="button"
          class="flex size-7 items-center justify-center rounded-md text-zinc-500 transition-colors hover:bg-white/[0.08] hover:text-zinc-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#FF1E00]/50"
          aria-label="Fermer"
          @click="close"
        >
          <XIcon class="size-4" />
        </button>
      </div>

      <div class="sb flex flex-col gap-4 overflow-y-auto p-5" style="max-height: 78vh;">
        <!-- Article → deck -->
        <template v-if="showArticle">
          <div class="flex flex-col gap-1.5">
            <label class="text-[11px] font-medium text-zinc-400">Contenu de l'article</label>
            <textarea
              v-model="articleText"
              class="h-40 w-full resize-none rounded-md border border-white/[0.1] bg-[#09090b] p-3 text-xs leading-relaxed text-zinc-100 outline-none placeholder:text-zinc-600 focus:border-white/30"
              placeholder="Colle ton texte ici…"
            />
          </div>
          <div class="flex flex-col gap-2">
            <label class="text-[11px] font-medium text-zinc-400">Templates autorisés</label>
            <div class="grid grid-cols-2 gap-1.5 sm:grid-cols-3">
              <button
                v-for="t in allTemplates"
                :key="t.id"
                type="button"
                class="tpl-chip"
                :class="{ 'is-active': enabledTypes.includes(t.id) }"
                @click="toggleType(t.id)"
              >
                <span class="shrink-0 opacity-80">{{ t.icon }}</span>
                <span class="truncate">{{ t.name }}</span>
              </button>
            </div>
          </div>
          <div v-if="customs.length > 0" class="flex flex-col gap-2">
            <label class="text-[11px] font-medium text-zinc-400">Mes templates</label>
            <div class="grid grid-cols-2 gap-1.5 sm:grid-cols-3">
              <button
                v-for="t in customs"
                :key="t.id"
                type="button"
                class="tpl-chip"
                :class="{ 'is-active': enabledCustoms.includes(t.id) }"
                @click="toggleCustom(t.id)"
              >
                <BookmarkIcon class="size-3 shrink-0 opacity-80" />
                <span class="truncate">{{ t.name }}</span>
              </button>
            </div>
          </div>
          <button type="button" class="modal-cta" :disabled="aiLoading || !articleText.trim()" @click="generate">
            <SparklesIcon class="size-3.5" />
            <span>{{ aiLoading ? 'Génération en cours…' : 'Générer le deck' }}</span>
          </button>
          <p class="text-center text-[11px] text-zinc-500">
            La génération IA sera branchée sur le daemon (Gemini) en phase pipeline.
          </p>
        </template>

        <!-- Import JSON -->
        <template v-else>
          <div class="flex flex-col gap-1.5">
            <label class="text-[11px] font-medium text-zinc-400">Deck JSON (format legacy accepté)</label>
            <textarea
              v-model="jsonText"
              class="h-56 w-full resize-y rounded-md border border-white/[0.1] bg-[#09090b] p-3 font-mono text-[11px] leading-relaxed text-zinc-100 outline-none placeholder:text-zinc-600 focus:border-white/30"
              placeholder='{ "deck": [ { "type": "COVER", "state": { … } } ] }'
            />
          </div>
          <p v-if="jsonError" class="text-xs text-red-400">{{ jsonError }}</p>
          <button type="button" class="modal-cta" :disabled="!jsonText.trim()" @click="importJson">Importer</button>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { BookmarkIcon, FileJsonIcon, SparklesIcon, XIcon } from '@lucide/vue'
import { getAllTemplates } from '../registry'
import type { SlideType } from '../types'

const props = withDefaults(
  defineProps<{
    showArticle?: boolean
    showJson?: boolean
    aiLoading?: boolean
    initialArticle?: string
    customs?: { id: string; name: string }[]
  }>(),
  { showArticle: false, showJson: false, aiLoading: false, initialArticle: '', customs: () => [] },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'generate', payload: { text: string; types: SlideType[]; customs: string[] }): void
  (e: 'import', payload: { raw: string }): void
}>()

const title = computed(() => (props.showArticle ? 'Générer le deck depuis un article' : 'Importer un deck JSON'))
const subtitle = computed(() =>
  props.showArticle ? "Colle ton article ou ton flash info. L'IA crée un deck complet." : 'Formats V1 legacy {deck:[…]} et V2 {slides:[…]} acceptés.',
)

const articleText = ref(props.initialArticle)
const enabledTypes = ref<SlideType[]>(['NEWS', 'INFO', 'VERSUS', 'BIG_NUM', 'IMPACT_QUOTE', 'OUTRO'])
const enabledCustoms = ref<string[]>([])
const jsonText = ref('')
const jsonError = ref('')
const allTemplates = computed(() => getAllTemplates())

// Par défaut : tous les customs cochés à l'ouverture.
watch(
  () => props.showArticle,
  (open) => {
    if (open) enabledCustoms.value = props.customs.map((c) => c.id)
  },
)

function toggleType(id: string) {
  const t = id as SlideType
  enabledTypes.value = enabledTypes.value.includes(t)
    ? enabledTypes.value.filter((x) => x !== t)
    : [...enabledTypes.value, t]
}

function toggleCustom(id: string) {
  enabledCustoms.value = enabledCustoms.value.includes(id)
    ? enabledCustoms.value.filter((x) => x !== id)
    : [...enabledCustoms.value, id]
}

function close() {
  jsonError.value = ''
  emit('close')
}

// Échap ferme la modale (capture + stopPropagation pour ne pas
// déclencher aussi la désélection des couches en arrière-plan).
function onKey(e: KeyboardEvent) {
  if (e.key !== 'Escape') return
  const target = e.target as HTMLElement | null
  if (target instanceof HTMLSelectElement) return
  e.stopPropagation()
  close()
}

watch(
  () => props.showArticle || props.showJson,
  (open) => {
    if (open) window.addEventListener('keydown', onKey, true)
    else window.removeEventListener('keydown', onKey, true)
  },
  { immediate: true },
)

onBeforeUnmount(() => window.removeEventListener('keydown', onKey, true))

function generate() {
  if (!articleText.value.trim()) return
  emit('generate', {
    text: articleText.value,
    types: [...enabledTypes.value],
    customs: [...enabledCustoms.value],
  })
}

function importJson() {
  try {
    JSON.parse(jsonText.value)
  } catch {
    jsonError.value = 'JSON invalide : vérifie la syntaxe (guillemets, virgules).'
    return
  }
  jsonError.value = ''
  emit('import', { raw: jsonText.value })
}
</script>

<style scoped>
.tpl-chip {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 10px;
  text-align: left;
  border-radius: 6px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  background: transparent;
  color: #a1a1aa;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease;
}
.tpl-chip:hover {
  border-color: rgba(255, 255, 255, 0.22);
  color: #fafafa;
}
.tpl-chip.is-active {
  border-color: rgba(255, 255, 255, 0.45);
  background: rgba(255, 255, 255, 0.08);
  color: #fafafa;
}
.modal-cta {
  width: 100%;
  height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  background: #fafafa;
  color: #09090b;
  border: 1px solid #fafafa;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  border-radius: 6px;
  transition: background-color 0.12s ease, transform 0.08s ease;
}
.modal-cta:hover:not(:disabled) {
  background: #e4e4e7;
}
.modal-cta:active:not(:disabled) {
  transform: scale(0.985);
}
.modal-cta:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
</style>
