<!-- Sauvegarde de la slide active comme template custom (nom + catégorie). -->
<template>
  <div
    v-if="show"
    class="fixed inset-0 z-[200] flex items-center justify-center bg-black/75 p-6 backdrop-blur-sm"
    @click.self="emit('close')"
  >
    <div
      class="flex w-full max-w-md flex-col overflow-hidden rounded-lg border border-white/[0.12] bg-[#0e0e10] shadow-2xl"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-start justify-between gap-4 border-b border-white/[0.08] px-5 py-3.5">
        <div>
          <h3 class="flex items-center gap-2 text-sm font-semibold tracking-tight text-zinc-100">
            <BookmarkPlusIcon class="size-4 text-zinc-400" />
            <span>Sauver comme template</span>
          </h3>
          <p class="mt-0.5 text-xs text-zinc-500">La slide active (état, couches et format) devient réutilisable.</p>
        </div>
        <button
          type="button"
          class="flex size-7 items-center justify-center rounded-md text-zinc-500 transition-colors hover:bg-white/[0.08] hover:text-zinc-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#FF1E00]/50"
          aria-label="Fermer"
          @click="emit('close')"
        >
          <XIcon class="size-4" />
        </button>
      </div>

      <div class="flex flex-col gap-3.5 p-5">
        <div class="flex flex-col gap-1.5">
          <label class="text-[11px] font-medium text-zinc-400">Nom du template</label>
          <input
            v-model="name"
            type="text"
            class="h-8 w-full rounded-md border border-white/[0.1] bg-[#09090b] px-2.5 text-xs text-zinc-100 outline-none placeholder:text-zinc-600 focus:border-white/30"
            placeholder="Ex : Ma couverture enquête"
            maxlength="60"
            @keydown.enter="save"
          />
        </div>
        <div class="flex flex-col gap-1.5">
          <label class="text-[11px] font-medium text-zinc-400">Catégorie</label>
          <select
            v-model="category"
            class="h-8 w-full cursor-pointer rounded-md border border-white/[0.1] bg-[#09090b] px-2.5 text-xs text-zinc-100 outline-none focus:border-white/30"
          >
            <option v-for="c in categories" :key="c" :value="c">{{ c }}</option>
          </select>
        </div>
        <button type="button" class="modal-cta mt-1" :disabled="!name.trim()" @click="save">
          Sauver le template
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { BookmarkPlusIcon, XIcon } from '@lucide/vue'
import { getTemplateGroups } from '../registry'

defineProps<{ show?: boolean }>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'save', payload: { name: string; category: string }): void
}>()

const name = ref('')
const category = ref('Personnalisé')
const categories = computed(() => [
  'Personnalisé',
  ...getTemplateGroups().map((g) => g.name),
])

function save() {
  if (!name.value.trim()) return
  emit('save', { name: name.value.trim(), category: category.value })
  name.value = ''
}
</script>

<style scoped>
.modal-cta {
  width: 100%;
  height: 34px;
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
