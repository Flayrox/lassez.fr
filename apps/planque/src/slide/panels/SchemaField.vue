<!-- Champ unique du schema (récursif pour les listes). Style Linear plat compact. -->
<template>
  <div>
    <!-- Texte court / long : RichText compact (préserve les marques) -->
    <template v-if="field.type === 'text' || field.type === 'longtext'">
      <label class="schema-label">{{ field.label }}</label>
      <RichText
        :doc="docValue"
        label="TEXTE"
        sticker-pos="-top-4 right-0"
        :content-class="field.type === 'longtext' ? 'si si-rich' : 'si si-rich si-single'"
        @focus="onFocus" @blur="onBlur" @update:doc="(d) => emit('live', d)"
      />
    </template>

    <!-- Couleur (+ nuancier brand) -->
    <template v-else-if="field.type === 'color'">
      <div class="flex items-center justify-between gap-2">
        <label class="schema-label !mb-0">{{ field.label }}</label>
        <div class="schema-colorbox">
          <input
            type="color" :value="colorValue"
            @pointerdown="gesture.onBegin" @focus="gesture.onBegin"
            @input="gesture.liveTemplate({ [field.key]: ($event.target as HTMLInputElement).value })"
            @change="gesture.onEnd" @blur="gesture.onEnd"
          />
          <span>{{ colorValue.toUpperCase() }}</span>
        </div>
      </div>
      <BrandSwatches :value="colorValue" class="mt-2" @select="(c) => emit('patch', c)" />
    </template>

    <!-- Nombre : slider + saisie (geste groupé) -->
    <template v-else-if="field.type === 'number'">
      <div class="mb-1.5 flex items-center justify-between gap-2">
        <label class="schema-label !mb-0">{{ field.label }}</label>
        <input
          type="text" class="schema-minibox" :value="numberValue"
          @focus="gesture.onBegin"
          @input="gesture.liveTemplate({ [field.key]: toNumber(($event.target as HTMLInputElement).value) })"
          @change="gesture.onEnd" @blur="gesture.onEnd"
        />
      </div>
      <input
        v-if="!field.props?.hideSlider"
        type="range" class="w-full"
        :min="field.props?.min ?? 0" :max="field.props?.max ?? 100" :step="field.props?.step ?? 1"
        :value="numberValue"
        @pointerdown="gesture.onBegin" @focus="gesture.onBegin"
        @input="gesture.liveTemplate({ [field.key]: toNumber(($event.target as HTMLInputElement).value) })"
        @change="gesture.onEnd" @blur="gesture.onEnd"
      />
    </template>

    <!-- Image : URL + import local -->
    <template v-else-if="field.type === 'image'">
      <div class="mb-1.5 flex items-center justify-between gap-2">
        <label class="schema-label !mb-0">{{ field.label }}</label>
        <button type="button" class="schema-mini-btn" :disabled="uploading" @click="fileInput?.click()">
          {{ uploading ? 'Upload…' : 'Importer' }}
        </button>
        <input ref="fileInput" type="file" accept="image/*" class="hidden" @change="onFile" />
      </div>
      <input
        type="text" class="si" placeholder="https://…" :value="stringValue"
        @focus="gesture.onBegin"
        @input="gesture.liveTemplate({ [field.key]: ($event.target as HTMLInputElement).value })"
        @change="gesture.onEnd" @blur="gesture.onEnd"
      />
      <img
        v-if="stringValue"
        :src="stringValue"
        alt=""
        class="mt-2 h-20 w-full rounded-md border border-white/[0.08] object-cover"
      />
    </template>

    <!-- Select -->
    <template v-else-if="field.type === 'select'">
      <label class="schema-label">{{ field.label }}</label>
      <select class="si cursor-pointer" :value="stringValue" @change="emit('patch', ($event.target as HTMLSelectElement).value)">
        <option v-for="opt in field.options ?? []" :key="String(opt.value)" :value="String(opt.value)">{{ opt.label }}</option>
      </select>
    </template>

    <!-- Booléen : toggle -->
    <template v-else-if="field.type === 'boolean'">
      <div class="flex items-center justify-between gap-2">
        <label class="schema-label !mb-0">{{ field.label }}</label>
        <button
          type="button"
          role="switch"
          :aria-checked="boolValue"
          class="schema-toggle"
          :class="{ 'is-on': boolValue }"
          @click="emit('patch', !boolValue)"
        >
          <div class="schema-knob" />
        </button>
      </div>
    </template>

    <!-- Liste : items récursifs + ajout/suppression/réordre -->
    <template v-else-if="field.type === 'list'">
      <div class="mb-2 flex items-center justify-between gap-2">
        <label class="schema-label !mb-0">{{ field.label }}</label>
        <button type="button" class="schema-mini-btn" @click="addItem">
          <PlusIcon class="size-3" />
          <span>Ajouter</span>
        </button>
      </div>
      <div class="flex flex-col gap-2">
        <div v-for="(item, i) in listValue" :key="i" class="schema-list-item">
          <div class="absolute right-1.5 top-1.5 z-10 flex items-center gap-0.5">
            <button v-if="i > 0" type="button" class="schema-icon-btn" title="Monter" @click="moveItem(i, -1)">
              <ChevronUpIcon class="size-3" />
            </button>
            <button v-if="i < listValue.length - 1" type="button" class="schema-icon-btn" title="Descendre" @click="moveItem(i, 1)">
              <ChevronDownIcon class="size-3" />
            </button>
            <button type="button" class="schema-icon-btn hover:!text-red-400" title="Supprimer" @click="removeItem(i)">
              <XIcon class="size-3" />
            </button>
          </div>
          <SchemaField
            v-for="sub in field.itemSchema ?? []"
            :key="sub.key"
            :field="sub"
            :value="(item as Record<string, unknown>)[sub.key]"
            @patch="(v) => patchSub(i, sub.key, v)"
            @live="(v) => patchSub(i, sub.key, v)"
          />
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, inject, ref, type Ref } from 'vue'
import { ChevronDownIcon, ChevronUpIcon, PlusIcon, XIcon } from '@lucide/vue'
import type { TemplateField } from '../types'
import RichText from '../text/RichText.vue'
import BrandSwatches from './BrandSwatches.vue'
import { fieldDoc } from '../text/fields'
import { useTemplateFields } from '../templates/useTemplateFields'
import { useGestureInput } from '../engine/gestures'
import { ASSETS_KEY, type AssetStore } from '../assets'

const props = defineProps<{ field: TemplateField; value: unknown }>()

const emit = defineEmits<{
  (e: 'patch', value: unknown): void
  (e: 'live', value: unknown): void
}>()

const { onFocus, onBlur } = useTemplateFields()
// Gestes continus (sliders, color, URL) : 1 undo par geste, jamais de
// checkpoint par tick (voir engine/gestures.ts).
const gesture = useGestureInput()
const fileInput = ref<HTMLInputElement | null>(null)
const uploading = ref(false)
// Bibliothèque fournie par Slide.vue : les imports deviennent des assets
// persistés (reload-safe). Sans provider (tests) : repli objectURL session.
const assetStore = inject<Ref<AssetStore | null>>(ASSETS_KEY, ref(null))

const docValue = computed(() => fieldDoc({ v: props.value }, 'v'))
const stringValue = computed(() => (typeof props.value === 'string' ? props.value : ''))
const boolValue = computed(() => props.value === true)
const numberValue = computed(() => (typeof props.value === 'number' && Number.isFinite(props.value) ? props.value : 0))
const colorValue = computed(() => (typeof props.value === 'string' && /^#[0-9a-f]{6}$/i.test(props.value) ? props.value : '#000000'))
const listValue = computed(() => (Array.isArray(props.value) ? (props.value as Record<string, unknown>[]) : []))

function toNumber(raw: string): number {
  const v = parseFloat(raw.replace(/[^0-9.\-]/g, ''))
  return Number.isNaN(v) ? 0 : v
}

async function onFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploading.value = true
  try {
    if (assetStore.value) {
      const asset = await assetStore.value.add(file, file.name)
      emit('patch', asset.url)
    } else {
      emit('patch', URL.createObjectURL(file))
    }
  } catch {
    /* l'URL manuelle reste disponible dans le champ */
  } finally {
    uploading.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}

function addItem() {
  const item: Record<string, unknown> = {}
  for (const f of props.field.itemSchema ?? []) {
    item[f.key] = f.type === 'color' ? '#888888' : f.type === 'number' ? 0 : f.type === 'boolean' ? false : ''
  }
  emit('patch', [...listValue.value, item])
}

function removeItem(i: number) {
  emit('patch', listValue.value.filter((_, idx) => idx !== i))
}

function moveItem(i: number, dir: 1 | -1) {
  const next = [...listValue.value]
  const j = i + dir
  if (j < 0 || j >= next.length) return
  ;[next[i], next[j]] = [next[j], next[i]]
  emit('patch', next)
}

function patchSub(i: number, key: string, v: unknown) {
  const next = [...listValue.value]
  next[i] = { ...next[i], [key]: v }
  emit('patch', next)
}
</script>

<style scoped>
.schema-label {
  display: block;
  font-size: 11px;
  font-weight: 500;
  color: #a1a1aa;
  margin-bottom: 5px;
  font-family: 'Inter', system-ui, sans-serif;
}
.schema-colorbox {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  background: #09090b;
  border: 1px solid rgba(255, 255, 255, 0.1);
  padding: 0 8px 0 4px;
  border-radius: 6px;
}
.schema-colorbox input[type='color'] {
  width: 20px;
  height: 20px;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0;
  border-radius: 4px;
}
.schema-colorbox span {
  font-size: 10px;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
  color: #d4d4d8;
  text-transform: uppercase;
  font-weight: 500;
}
.schema-minibox {
  width: 52px;
  height: 24px;
  background: #09090b;
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #fafafa;
  font-size: 11px;
  padding: 0 6px;
  border-radius: 5px;
  text-align: right;
  font-family: 'JetBrains Mono', ui-monospace, monospace;
  outline: none;
}
.schema-minibox:focus {
  border-color: rgba(255, 255, 255, 0.35);
}
.schema-mini-btn {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  height: 24px;
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #d4d4d8;
  font-size: 11px;
  font-weight: 500;
  padding: 0 8px;
  border-radius: 5px;
  cursor: pointer;
  transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease, transform 0.08s ease;
}
.schema-mini-btn:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.1);
  border-color: rgba(255, 255, 255, 0.2);
  color: #fafafa;
}
.schema-mini-btn:active:not(:disabled) {
  transform: scale(0.985);
}
.schema-mini-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.schema-toggle {
  width: 34px;
  height: 19px;
  position: relative;
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 9999px;
  cursor: pointer;
  flex-shrink: 0;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}
.schema-toggle:focus-visible {
  outline: 2px solid #ff1e00;
  outline-offset: 2px;
}
.schema-toggle.is-on {
  background: #fafafa;
  border-color: #fafafa;
}
.schema-knob {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 13px;
  height: 13px;
  border-radius: 50%;
  background: #a1a1aa;
  transition: left 0.15s ease, background-color 0.15s ease;
}
.schema-toggle.is-on .schema-knob {
  left: 17px;
  background: #09090b;
}
.schema-list-item {
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  padding: 10px 2px 2px;
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.schema-icon-btn {
  width: 20px;
  height: 20px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  background: transparent;
  border: none;
  color: #71717a;
  cursor: pointer;
  transition: background-color 0.12s ease, color 0.12s ease;
}
.schema-icon-btn:hover {
  background: rgba(255, 255, 255, 0.08);
  color: #fafafa;
}
.si-rich {
  min-height: 60px;
}
.si-rich.si-single {
  min-height: 32px;
}
</style>
