<!-- Nuancier brand kit : points de couleur charte, sélection visuelle. -->
<template>
  <div class="flex flex-wrap gap-1.5">
    <button
      v-for="c in BRAND_COLORS"
      :key="c.value"
      type="button"
      class="brand-dot"
      :class="{ 'is-active': isActive(c.value) }"
      :style="{ backgroundColor: c.value }"
      :title="c.name"
      :aria-label="`Couleur ${c.name}`"
      @click="emit('select', c.value)"
    />
  </div>
</template>

<script setup lang="ts">
import { BRAND_COLORS } from '../brand'

const props = defineProps<{ value?: string }>()

const emit = defineEmits<{ (e: 'select', color: string): void }>()

function isActive(hex: string): boolean {
  return (props.value ?? '').toLowerCase() === hex.toLowerCase()
}
</script>

<style scoped>
.brand-dot {
  width: 18px;
  height: 18px;
  border-radius: 9999px;
  border: 1px solid rgba(255, 255, 255, 0.22);
  cursor: pointer;
  padding: 0;
  transition: transform 0.12s ease, box-shadow 0.12s ease;
}
.brand-dot:hover {
  transform: scale(1.12);
}
.brand-dot:active {
  transform: scale(0.95);
}
.brand-dot:focus-visible {
  outline: 2px solid #ff1e00;
  outline-offset: 2px;
}
.brand-dot.is-active {
  box-shadow: 0 0 0 2px #0c0c0e, 0 0 0 3.5px #fafafa;
}
</style>
