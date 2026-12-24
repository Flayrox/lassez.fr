<template>
  <div class="grid items-start gap-3 md:grid-cols-3">
    <div v-for="col in columns" :key="col.key" class="space-y-2">
      <div class="flex items-center gap-1.5 px-1 text-[11px] font-medium text-muted-foreground">
        <span class="size-1.5 rounded-full" :class="col.dotClass"></span>
        <span>{{ col.label }}</span>
        <span class="font-mono text-[10px] text-muted-foreground/80">{{ col.items.length }}</span>
      </div>

      <div class="space-y-2">
        <div
          v-for="s in col.items"
          :key="s.id"
          class="space-y-1.5 rounded-lg border border-border/70 bg-background p-2.5 transition-colors hover:border-border cursor-pointer"
          :class="expandedId === s.id ? 'border-foreground/30 bg-muted/20' : ''"
          @click="emit('toggleExpand', s.id)"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="flex min-w-0 items-start gap-1.5">
              <span class="mt-1.5 size-1.5 shrink-0 rounded-full" :class="dotFiabilite(s.fiabilite)"></span>
              <p class="text-xs font-medium leading-snug line-clamp-2">{{ s.source_title }}</p>
            </div>
            <span class="shrink-0 font-mono text-[10px] text-muted-foreground tabular-nums">
              {{ timeAgoShort(s.created_at) }}
            </span>
          </div>

          <p
            class="text-[11px] leading-relaxed text-muted-foreground"
            :class="expandedId === s.id ? 'whitespace-pre-line' : 'line-clamp-2'"
          >
            {{ s.flash_content || 'Aucun résumé' }}
          </p>

          <a
            v-if="expandedId === s.id && s.source_url"
            :href="s.source_url"
            target="_blank"
            rel="noopener"
            class="inline-flex max-w-full items-center gap-1 text-[10px] text-info hover:underline"
            @click.stop
          >
            <ExternalLinkIcon class="size-2.5 shrink-0" />
            <span class="truncate">{{ s.source_url }}</span>
          </a>

          <div class="flex items-center justify-between gap-1 pt-1" @click.stop>
            <span v-if="s.type_ouverture" class="truncate rounded bg-muted/70 px-1.5 py-0.5 text-[9px] text-muted-foreground">
              {{ shortFormat(s.type_ouverture) }}
            </span>
            <span v-else></span>

            <div class="flex items-center gap-1">
              <Button
                v-if="s.status === 'PENDING'"
                variant="ghost"
                size="xs"
                class="h-6 px-1.5 text-[10px] text-emerald-400 hover:bg-emerald-500/15 hover:text-emerald-300"
                @click="emit('bulk', [s.id], 'QUEUED')"
              >
                Valider →
              </Button>
              <Button
                v-if="s.status !== 'PUBLISHED'"
                variant="ghost"
                size="icon-xs"
                class="size-6 text-muted-foreground hover:text-violet-300"
                title="Programmer…"
                @click="emit('schedule', s)"
              >
                <ClockIcon class="size-3" />
              </Button>
              <Button
                v-if="canReject(s.status)"
                variant="ghost"
                size="icon-xs"
                class="size-6 text-muted-foreground hover:bg-destructive/15 hover:text-destructive"
                title="Rejeter"
                @click="emit('bulk', [s.id], 'REJECTED')"
              >
                <XIcon class="size-3" />
              </Button>
              <Button
                variant="ghost"
                size="icon-xs"
                class="size-6 text-muted-foreground hover:text-foreground"
                title="Créer un visuel"
                @click="emit('slide', s)"
              >
                <ClapperboardIcon class="size-3" />
              </Button>
            </div>
          </div>
        </div>

        <div
          v-if="col.items.length === 0"
          class="rounded-lg border border-dashed border-border/60 py-6 text-center text-[11px] text-muted-foreground"
        >
          Vide
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ClapperboardIcon, ClockIcon, ExternalLinkIcon, XIcon } from '@lucide/vue'
import { Button } from '../ui/button'
import type { Signal } from '../../stores/signals'

defineProps<{
  columns: { key: string; label: string; dotClass: string; items: Signal[] }[]
  expandedId: number | null
  dotFiabilite: (f: string) => string
  timeAgoShort: (iso: string) => string
  shortFormat: (raw: string) => string
  canReject: (status: string) => boolean
}>()

const emit = defineEmits<{
  toggleExpand: [id: number]
  bulk: [ids: number[], status: string]
  schedule: [s: Signal]
  slide: [s: Signal]
}>()
</script>
