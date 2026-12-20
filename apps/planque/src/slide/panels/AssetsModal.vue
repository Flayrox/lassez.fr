<!-- Bibliothèque d'assets : grille compacte Linear-flat, upload, insertion, suppression. -->
<template>
  <div
    class="fixed inset-0 z-[200] flex items-center justify-center bg-black/75 p-6 backdrop-blur-sm"
    @click.self="emit('close')"
  >
    <div
      class="flex w-full max-w-2xl flex-col overflow-hidden rounded-lg border border-white/[0.12] bg-[#0e0e10] shadow-2xl"
      style="max-height: 80vh;"
      role="dialog"
      aria-modal="true"
    >
      <div class="flex items-start justify-between gap-4 border-b border-white/[0.08] px-5 py-3.5">
        <div>
          <h3 class="flex items-center gap-2 text-sm font-semibold tracking-tight text-zinc-100">
            <ImagesIcon class="size-4 text-zinc-400" />
            <span>Bibliothèque d'images</span>
          </h3>
          <p class="mt-0.5 text-xs text-zinc-500">Clique pour insérer sur la slide active (devant par défaut).</p>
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

      <div class="sb flex flex-col gap-4 overflow-y-auto p-5">
        <div class="flex gap-2">
          <button type="button" class="modal-cta" @click="fileInput?.click()">
            <UploadIcon class="size-3.5" />
            <span>Importer une image</span>
          </button>
          <input ref="fileInput" type="file" accept="image/*" multiple class="hidden" data-testid="assets-file-input" @change="onFiles" />
        </div>

        <div v-if="loading" class="py-8 text-center text-xs text-zinc-500">Chargement…</div>
        <div v-else-if="assets.length === 0" class="py-8 text-center text-xs text-zinc-500">
          Aucune image. Importe des visuels pour les placer derrière ou devant tes templates.
        </div>
        <div v-else class="grid grid-cols-2 gap-2.5 sm:grid-cols-3">
          <div
            v-for="a in assets"
            :key="a.id"
            class="asset-card group"
            :title="a.name"
            @click="emit('insert', a.url)"
          >
            <img :src="a.url" :alt="a.name" loading="lazy" decoding="async" />
            <div class="asset-bar">
              <span class="truncate">{{ a.name }}</span>
              <button
                type="button"
                class="asset-del"
                title="Supprimer"
                @click.stop="remove(a.id)"
              >
                <XIcon class="size-3" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ImagesIcon, UploadIcon, XIcon } from '@lucide/vue'
import type { Asset, AssetStore } from '../assets'

const props = defineProps<{ store: AssetStore }>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'insert', url: string): void
}>()

const assets = ref<Asset[]>([])
const loading = ref(true)
const fileInput = ref<HTMLInputElement | null>(null)

async function refresh() {
  loading.value = true
  try {
    assets.value = await props.store.list()
  } finally {
    loading.value = false
  }
}

async function onFiles(e: Event) {
  const files = Array.from((e.target as HTMLInputElement).files ?? [])
  for (const f of files) {
    const asset = await props.store.add(f, f.name)
    assets.value.unshift(asset)
  }
  if (fileInput.value) fileInput.value.value = ''
  await refresh()
}

async function remove(id: string) {
  await props.store.remove(id)
  await refresh()
}

onMounted(refresh)
</script>

<style scoped>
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
.modal-cta:hover {
  background: #e4e4e7;
}
.modal-cta:active {
  transform: scale(0.985);
}
.asset-card {
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 6px;
  overflow: hidden;
  cursor: pointer;
  background: #09090b;
  transition: border-color 0.12s ease;
}
.asset-card:hover {
  border-color: rgba(255, 255, 255, 0.28);
}
.asset-card img {
  width: 100%;
  height: 112px;
  object-fit: cover;
  display: block;
}
.asset-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 5px 8px;
  font-size: 11px;
  color: #a1a1aa;
}
.asset-del {
  background: transparent;
  border: none;
  color: #71717a;
  cursor: pointer;
  width: 18px;
  height: 18px;
  border-radius: 4px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.12s ease, color 0.12s ease, background-color 0.12s ease;
}
.asset-card:hover .asset-del,
.asset-card:focus-within .asset-del {
  opacity: 1;
}
.asset-del:hover {
  background: rgba(239, 68, 68, 0.15);
  color: #f87171;
}
</style>
