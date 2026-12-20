<!-- Formulaire généré depuis le schema template, groupé en sections plates séparées par un hairline. -->
<template>
  <div class="flex flex-col">
    <section
      v-for="([group, fields], idx) in groups"
      :key="group"
      class="py-3.5"
      :class="idx === 0 ? 'pt-3.5' : 'border-t border-white/[0.08]'"
    >
      <h4 class="mb-2.5 text-[10px] font-semibold uppercase tracking-[0.08em] text-zinc-500">
        {{ group }}
      </h4>
      <div class="flex flex-col gap-3">
        <SchemaField
          v-for="field in fields"
          :key="field.key"
          :field="field"
          :value="state[field.key]"
          @patch="(v) => onFieldPatch(field.key, v)"
          @live="(v) => onFieldLive(field.key, v)"
        />
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { TemplateField } from '../types'
import { useTemplateFields } from '../templates/useTemplateFields'
import SchemaField from './SchemaField.vue'

const props = defineProps<{
  schema: TemplateField[]
  state: Record<string, unknown>
}>()

const { patch, live } = useTemplateFields()

const groups = computed(() => {
  const map = new Map<string, TemplateField[]>()
  for (const f of props.schema) {
    const g = f.group ?? 'Général'
    if (!map.has(g)) map.set(g, [])
    map.get(g)!.push(f)
  }
  return [...map.entries()]
})

function onFieldPatch(key: string, value: unknown) {
  patch({ [key]: value })
}

function onFieldLive(key: string, value: unknown) {
  live({ [key]: value })
}
</script>
