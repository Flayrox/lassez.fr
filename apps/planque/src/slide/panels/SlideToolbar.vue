<!-- Toolbar supérieure Linear-flat : marque, IA, JSON, compteur, undo/redo, format, reset et exports. -->
<template>
  <header class="flex h-11 shrink-0 items-center justify-between gap-2 border-b border-white/[0.08] bg-[#0c0c0e] px-3 z-[100]">
    <!-- Gauche : identité + génération + import -->
    <div class="flex min-w-0 items-center gap-1.5">
      <div class="flex shrink-0 items-center gap-2 pr-1">
        <span class="flex size-5 items-center justify-center rounded-[4px] bg-[#FF1E00]" aria-hidden="true">
          <span class="size-1.5 bg-[#FAF9F6]" />
        </span>
        <span class="text-xs font-semibold tracking-tight text-zinc-100">Studio</span>
      </div>

      <span class="mx-1 h-4 w-px shrink-0 bg-white/[0.08]" aria-hidden="true" />

      <button type="button" class="tb-primary" @click="emit('ai')">
        <SparklesIcon class="size-3.5 text-[#FF1E00]" />
        <span>Générer avec l'IA</span>
      </button>
      <button type="button" class="tb-ghost" @click="emit('importJson')">Importer JSON</button>
    </div>

    <!-- Centre : compteur discret + zoom -->
    <div class="hidden items-center gap-2 xl:flex">
      <span class="inline-flex h-6 items-center rounded-full border border-white/[0.08] bg-white/[0.03] px-2.5 font-mono text-[10px] font-medium tabular-nums text-zinc-400">
        {{ deckCount }} slide{{ deckCount > 1 ? 's' : '' }}
      </span>
      <span v-if="zoomPercent !== null" class="font-mono text-[10px] tabular-nums text-zinc-500">
        {{ zoomPercent }}%
      </span>
    </div>

    <!-- Droite : historique, format, maintenance, exports -->
    <div class="flex shrink-0 items-center gap-1">
      <span class="mr-1 inline-flex h-6 items-center rounded-full border border-white/[0.08] bg-white/[0.03] px-2 font-mono text-[10px] tabular-nums text-zinc-400 xl:hidden">
        {{ deckCount }} slide{{ deckCount > 1 ? 's' : '' }}<template v-if="zoomPercent !== null"> · {{ zoomPercent }}%</template>
      </span>

      <button type="button" class="tb-icon" title="Annuler (Ctrl+Z)" :disabled="!canUndo" @click="emit('undo')">
        <Undo2Icon class="size-3.5" />
      </button>
      <button type="button" class="tb-icon" title="Rétablir (Ctrl+Y)" :disabled="!canRedo" @click="emit('redo')">
        <Redo2Icon class="size-3.5" />
      </button>

      <span class="mx-1 h-4 w-px shrink-0 bg-white/[0.08]" aria-hidden="true" />

      <select
        class="tb-select"
        title="Format du deck"
        :value="deckFormat"
        @change="emit('format', ($event.target as HTMLSelectElement).value)"
      >
        <option v-for="f in formats" :key="f.id" :value="f.id">{{ f.id }} · {{ f.width }}×{{ f.height }}</option>
      </select>

      <button type="button" class="tb-ghost hidden md:inline-flex" title="Nettoyer les mises en forme du template" @click="emit('clean')">
        Nettoyer styles
      </button>
      <button type="button" class="tb-ghost danger hidden md:inline-flex" title="Réinitialiser la slide active" @click="emit('reset')">
        Reset slide
      </button>

      <span class="mx-1 h-4 w-px shrink-0 bg-white/[0.08]" aria-hidden="true" />

      <button type="button" class="tb-primary px-2" title="Exporter le deck en JSON" @click="emit('exportJson')">JSON</button>
      <button type="button" class="tb-primary px-2" title="Exporter tout le deck en ZIP" @click="emit('exportZip')">ZIP</button>
      <button type="button" class="tb-primary px-2" title="JPEG léger pour les réseaux" @click="emit('exportJpg')">JPG</button>
      <button type="button" class="tb-export" @click="emit('exportPng')">
        <DownloadIcon class="size-3.5" />
        <span>Export PNG</span>
      </button>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { DownloadIcon, Redo2Icon, SparklesIcon, Undo2Icon } from '@lucide/vue'
import { FORMAT_IDS, FORMATS } from '../formats'

withDefaults(
  defineProps<{
    deckCount?: number
    canUndo?: boolean
    canRedo?: boolean
    deckFormat?: string
    zoomPercent?: number | null
  }>(),
  { deckCount: 0, canUndo: false, canRedo: false, deckFormat: '4:5', zoomPercent: null },
)

const emit = defineEmits<{
  (e: 'ai'): void
  (e: 'importJson'): void
  (e: 'undo'): void
  (e: 'redo'): void
  (e: 'format', format: string): void
  (e: 'clean'): void
  (e: 'reset'): void
  (e: 'exportJson'): void
  (e: 'exportZip'): void
  (e: 'exportJpg'): void
  (e: 'exportPng'): void
}>()

const formats = computed(() => FORMAT_IDS.map((id) => FORMATS[id]))
</script>

<style scoped>
.tb-primary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  height: 28px;
  padding: 0 10px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #e4e4e7;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  border-radius: 6px;
  white-space: nowrap;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.tb-primary:hover {
  background: rgba(255, 255, 255, 0.09);
  border-color: rgba(255, 255, 255, 0.2);
  color: #ffffff;
}
.tb-primary:active {
  transform: scale(0.985);
}
.tb-primary:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}

.tb-ghost {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 28px;
  padding: 0 8px;
  background: transparent;
  border: 1px solid transparent;
  border-radius: 6px;
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
  color: #a1a1aa;
  white-space: nowrap;
  transition: background-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.tb-ghost:hover {
  background: rgba(255, 255, 255, 0.06);
  color: #fafafa;
}
.tb-ghost:active {
  transform: scale(0.985);
}
.tb-ghost:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}
.tb-ghost.danger:hover {
  background: rgba(239, 68, 68, 0.12);
  color: #f87171;
}

.tb-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  background: transparent;
  border: 1px solid transparent;
  cursor: pointer;
  color: #a1a1aa;
  border-radius: 6px;
  transition: background-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.tb-icon:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.08);
  color: #fafafa;
}
.tb-icon:active:not(:disabled) {
  transform: scale(0.96);
}
.tb-icon:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}
.tb-icon:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

.tb-select {
  height: 28px;
  padding: 0 8px;
  background: #141417;
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #d4d4d8;
  font-size: 11px;
  font-weight: 500;
  cursor: pointer;
  border-radius: 6px;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
  outline: none;
  transition: border-color 0.12s ease, color 0.12s ease;
}
.tb-select:hover {
  border-color: rgba(255, 255, 255, 0.22);
  color: #fafafa;
}
.tb-select:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.55);
  outline-offset: 1px;
}

.tb-export {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  height: 28px;
  padding: 0 11px;
  background: #fafafa;
  color: #09090b;
  border: 1px solid #fafafa;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  border-radius: 6px;
  white-space: nowrap;
  transition: background-color 0.12s ease, transform 0.08s ease;
}
.tb-export:hover {
  background: #e4e4e7;
}
.tb-export:active {
  transform: scale(0.985);
}
.tb-export:focus-visible {
  outline: 2px solid rgba(255, 30, 0, 0.65);
  outline-offset: 1px;
}
</style>
