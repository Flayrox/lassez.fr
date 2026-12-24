<template>
  <section v-if="publications.length > 0" class="space-y-1.5">
    <div class="flex items-center gap-1.5 px-1 py-0.5 text-[11px] font-medium text-muted-foreground">
      <span class="size-1.5 rounded-full bg-violet-400"></span>
      <span>Programmés</span>
      <span class="font-mono text-[10px] text-muted-foreground/80">{{ publications.length }}</span>
    </div>
    <div class="divide-y divide-border/50 overflow-hidden rounded-lg border border-border/70 bg-background/60">
      <div
        v-for="pub in publications"
        :key="`${pub.pipelineId}-${pub.id}`"
        class="flex items-center gap-2.5 px-3 py-2 text-xs"
      >
        <span class="w-24 shrink-0 font-mono text-[11px] tabular-nums text-violet-300">
          {{ formatDateTime(pub.scheduled_at) }}
        </span>
        <span class="shrink-0 rounded bg-muted/70 px-1.5 py-0.5 font-mono text-[9px] uppercase text-muted-foreground">
          {{ pub.platform }}
        </span>
        <p class="min-w-0 flex-1 truncate font-medium text-foreground">{{ headlineOf(pub) }}</p>
        <div class="flex shrink-0 items-center gap-0.5">
          <Button
            variant="ghost"
            size="icon-xs"
            class="size-6 text-muted-foreground hover:text-foreground"
            title="Changer la date"
            @click="emit('reschedule', pub)"
          >
            <ClockIcon class="size-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon-xs"
            class="size-6 text-muted-foreground hover:text-destructive"
            title="Annuler la programmation"
            @click="emit('cancel', pub)"
          >
            <XIcon class="size-3.5" />
          </Button>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { ClockIcon, XIcon } from '@lucide/vue'
import { Button } from '../ui/button'

defineProps<{
  publications: any[]
  headlineOf: (pub: any) => string
  formatDateTime: (iso: string) => string
}>()

const emit = defineEmits<{
  reschedule: [pub: any]
  cancel: [pub: any]
}>()
</script>
