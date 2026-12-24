<template>
  <div class="space-y-4">
    <template v-for="g in groups" :key="g.key">
      <section class="space-y-1.5">
        <button
          type="button"
          class="flex w-full items-center justify-between px-1 py-0.5 text-[11px] font-medium text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
          @click="emit('toggleGroup', g.key)"
        >
          <span class="inline-flex items-center gap-1.5">
            <ChevronRightIcon
              class="size-3.5 transition-transform"
              :class="openGroups[g.key] ? 'rotate-90' : ''"
            />
            <span class="size-1.5 rounded-full" :class="g.dotClass"></span>
            <span>{{ g.label }}</span>
            <span class="font-mono text-[10px] text-muted-foreground/80">{{ g.items.length }}</span>
          </span>
        </button>

        <div
          v-if="openGroups[g.key]"
          class="divide-y divide-border/50 overflow-hidden rounded-lg border border-border/70 bg-background/60"
        >
          <ContextMenu v-for="s in displayedItemsForGroup(g)" :key="s.id">
            <ContextMenuTrigger as-child>
              <div
                class="transition-colors"
                :class="[
                  selected.includes(s.id) ? 'bg-muted/50' : '',
                  expandedId === s.id ? 'bg-muted/25' : '',
                  focusedId === s.id && expandedId !== s.id ? 'ring-1 ring-inset ring-foreground/15' : '',
                ]"
              >
                <div
                  class="group flex items-start gap-2.5 px-3 py-2.5 hover:bg-muted/30 cursor-pointer"
                  @click="emit('toggleExpand', s.id)"
                >
                  <div class="flex items-center gap-2 pt-1 shrink-0" @click.stop>
                    <input
                      type="checkbox"
                      :checked="selected.includes(s.id)"
                      class="accent-primary transition-opacity cursor-pointer"
                      :class="selected.includes(s.id) ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'"
                      @change="emit('toggleSelect', s.id)"
                    />
                    <span
                      class="size-1.5 rounded-full"
                      :class="dotFiabilite(s.fiabilite)"
                      :title="`Fiabilité ${s.fiabilite}`"
                    ></span>
                  </div>

                  <div class="min-w-0 flex-1 space-y-0.5">
                    <div class="flex items-center gap-1.5">
                      <p class="min-w-0 flex-1 truncate text-[13px] font-medium leading-snug text-foreground">
                        {{ s.source_title }}
                      </p>
                      <span
                        v-if="s.is_update"
                        class="shrink-0 rounded bg-amber-500/15 px-1.5 py-0.5 text-[9px] font-semibold text-amber-400"
                      >
                        MÀJ
                      </span>
                      <span
                        v-if="s.triage_action === 'PUBLISH_NOW'"
                        class="shrink-0 rounded bg-emerald-500/15 px-1.5 py-0.5 text-[9px] font-semibold text-emerald-400"
                      >
                        IMMÉDIAT
                      </span>
                      <span
                        v-if="s.type_ouverture"
                        class="hidden shrink-0 rounded bg-muted/70 px-1.5 py-0.5 text-[10px] text-muted-foreground sm:inline"
                      >
                        {{ shortFormat(s.type_ouverture) }}
                      </span>
                    </div>
                    <p class="line-clamp-1 text-[11px] leading-relaxed text-muted-foreground">
                      <span v-if="s.flash_content">{{ s.flash_content }}</span>
                      <span v-else class="italic opacity-60">Aucun résumé</span>
                    </p>
                    <div class="flex flex-wrap items-center gap-x-2.5 gap-y-0.5 text-[10px] text-muted-foreground/80">
                      <button
                        v-if="s.thread_id"
                        type="button"
                        class="inline-flex items-center gap-1 rounded bg-muted/70 px-1.5 py-0.5 font-mono text-[9px] text-foreground/80 hover:bg-muted hover:text-foreground transition-colors cursor-pointer"
                        title="Ouvrir le sujet dans Sujets suivis"
                        @click.stop="emit('openThread', s.thread_id)"
                      >
                        Sujet #{{ s.thread_id }}
                      </button>
                      <span v-if="s.source_count && s.source_count > 1" class="font-mono text-emerald-400">
                        {{ s.source_count }} sources
                      </span>
                      <span v-if="s.triage_score && s.triage_score > 0" class="font-mono">
                        score {{ Math.round(s.triage_score) }}
                      </span>
                      <span>{{ s.geo === 'france' ? 'FR' : 'Int.' }}</span>
                      <span v-if="s.tags" class="truncate">{{ s.tags.split(',').map(t => '#' + t.trim()).join(' ') }}</span>
                    </div>
                  </div>

                  <div class="flex shrink-0 items-center gap-0.5 pt-0.5" @click.stop>
                    <span
                      class="mr-1 whitespace-nowrap font-mono text-[10px] tabular-nums text-muted-foreground transition-opacity"
                      :class="expandedId === s.id ? 'opacity-100' : 'group-hover:hidden'"
                    >
                      {{ timeAgoShort(s.created_at) }}
                    </span>
                    <Button
                      v-if="s.status === 'PENDING'"
                      variant="ghost"
                      size="icon-xs"
                      class="size-6 text-emerald-400 hover:bg-emerald-500/15 hover:text-emerald-300"
                      :class="expandedId === s.id ? 'opacity-100' : 'hidden group-hover:inline-flex'"
                      title="Valider (v)"
                      @click="emit('bulk', [s.id], 'QUEUED')"
                    >
                      <CheckIcon class="size-3.5" />
                    </Button>
                    <Button
                      v-if="s.status !== 'PUBLISHED'"
                      variant="ghost"
                      size="icon-xs"
                      class="size-6 text-muted-foreground hover:text-violet-300"
                      :class="expandedId === s.id ? 'opacity-100' : 'hidden group-hover:inline-flex'"
                      title="Programmer à une date précise"
                      @click="emit('schedule', s)"
                    >
                      <ClockIcon class="size-3.5" />
                    </Button>
                    <Button
                      v-if="canReject(s.status)"
                      variant="ghost"
                      size="icon-xs"
                      class="size-6 text-muted-foreground hover:bg-destructive/15 hover:text-destructive"
                      :class="expandedId === s.id ? 'opacity-100' : 'hidden group-hover:inline-flex'"
                      title="Rejeter (x)"
                      @click="emit('bulk', [s.id], 'REJECTED')"
                    >
                      <XIcon class="size-3.5" />
                    </Button>
                    <DropdownMenu>
                      <DropdownMenuTrigger as-child>
                        <Button variant="ghost" size="icon-xs" class="size-6 text-muted-foreground hover:text-foreground">
                          <MoreHorizontalIcon class="size-3.5" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" class="w-44">
                        <DropdownMenuItem v-if="s.status === 'PENDING'" @select="emit('bulk', [s.id], 'QUEUED')">
                          <CheckIcon data-icon="inline-start" /> Valider
                        </DropdownMenuItem>
                        <DropdownMenuItem v-if="s.status === 'REJECTED' || s.status === 'REJECTED_ERROR'" @select="emit('bulk', [s.id], 'PENDING')">
                          <RefreshCwIcon data-icon="inline-start" /> Remettre à valider
                        </DropdownMenuItem>
                        <DropdownMenuItem v-if="canReject(s.status)" class="text-destructive focus:text-destructive" @select="emit('bulk', [s.id], 'REJECTED')">
                          <XIcon data-icon="inline-start" /> Rejeter
                        </DropdownMenuItem>
                        <DropdownMenuItem v-if="s.status !== 'PUBLISHED'" @select="emit('schedule', s)">
                          <ClockIcon data-icon="inline-start" /> Programmer…
                        </DropdownMenuItem>
                        <DropdownMenuItem v-if="s.status === 'PUBLISHED'" @select="emit('quote', s)">
                          <QuoteIcon data-icon="inline-start" /> Citer & analyser
                        </DropdownMenuItem>
                        <DropdownMenuItem v-if="canCorrect(s.status)" @select="emit('correct', s)">
                          <PencilIcon data-icon="inline-start" /> Corriger
                        </DropdownMenuItem>
                        <DropdownMenuItem @select="emit('slide', s)">
                          <ClapperboardIcon data-icon="inline-start" /> Créer un visuel
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuLabel class="px-2 py-1 text-[10px] font-medium text-muted-foreground">
                          Changer de format
                        </DropdownMenuLabel>
                        <DropdownMenuItem
                          v-for="fmt in formatChoices"
                          :key="fmt.id"
                          @select="emit('changeFormat', s.id, fmt.id)"
                        >
                          <span class="size-2 shrink-0 rounded-full" :style="{ background: fmt.couleur }"></span>
                          <span class="truncate">{{ fmt.label }}</span>
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem v-if="s.thread_id" @select="emit('mute', s.thread_id)">
                          <XIcon data-icon="inline-start" /> Muter ce sujet (24h)
                        </DropdownMenuItem>
                        <DropdownMenuItem v-if="canDelete(s.status)" class="text-destructive focus:text-destructive" @select="emit('delete', s.id)">
                          <Trash2Icon data-icon="inline-start" /> Supprimer
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                </div>

                <div v-if="expandedId === s.id" class="border-t border-border/40 bg-muted/15 px-3 py-3 pl-9 space-y-3">
                  <p class="max-w-2xl whitespace-pre-line text-xs leading-relaxed text-foreground/90">
                    {{ s.flash_content || 'Aucun contenu résumé disponible pour ce signal.' }}
                  </p>
                  <a
                    v-if="s.source_url"
                    :href="s.source_url"
                    target="_blank"
                    rel="noopener"
                    class="inline-flex max-w-full items-center gap-1 text-[11px] text-info hover:underline"
                  >
                    <ExternalLinkIcon class="size-3 shrink-0" />
                    <span class="truncate">{{ s.source_url }}</span>
                  </a>
                  <div class="flex flex-wrap items-center gap-1.5 pt-0.5">
                    <Button v-if="s.status === 'PENDING'" size="sm" class="h-7 gap-1 px-2.5 text-xs" @click="emit('bulk', [s.id], 'QUEUED')">
                      <CheckIcon class="size-3" /> Valider
                    </Button>
                    <Button
                      v-if="s.status === 'REJECTED' || s.status === 'REJECTED_ERROR'"
                      variant="outline"
                      size="sm"
                      class="h-7 gap-1 px-2.5 text-xs"
                      @click="emit('bulk', [s.id], 'PENDING')"
                    >
                      Remettre à valider
                    </Button>
                    <Button
                      v-if="s.status !== 'PUBLISHED'"
                      variant="outline"
                      size="sm"
                      class="h-7 gap-1 px-2.5 text-xs"
                      @click="emit('schedule', s)"
                    >
                      <ClockIcon class="size-3" /> Programmer…
                    </Button>
                    <Button v-if="canReject(s.status)" variant="outline" size="sm" class="h-7 gap-1 px-2.5 text-xs hover:text-destructive" @click="emit('bulk', [s.id], 'REJECTED')">
                      <XIcon class="size-3" /> Rejeter
                    </Button>
                    <Button
                      v-if="s.status === 'PUBLISHED'"
                      variant="outline"
                      size="sm"
                      class="h-7 gap-1 px-2.5 text-xs"
                      @click="emit('quote', s)"
                    >
                      <QuoteIcon class="size-3" /> Citer & analyser
                    </Button>
                    <Button
                      v-if="canCorrect(s.status)"
                      variant="outline"
                      size="sm"
                      class="h-7 gap-1 px-2.5 text-xs"
                      @click="emit('correct', s)"
                    >
                      <PencilIcon class="size-3" /> Corriger
                    </Button>
                    <Button variant="ghost" size="sm" class="h-7 gap-1 px-2 text-xs" @click="emit('slide', s)">
                      <ClapperboardIcon class="size-3" /> Visuel
                    </Button>
                    <Select
                      v-if="formatChoices.length"
                      :model-value="String(s.type_ouverture ?? '').toUpperCase()"
                      @update:model-value="(v) => { if (v) emit('changeFormat', s.id, String(v)) }"
                    >
                      <SelectTrigger size="sm" class="h-7 w-auto min-w-[110px] gap-1.5 px-2 text-xs">
                        <SelectValue placeholder="Format…" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem v-for="fmt in formatChoices" :key="fmt.id" :value="fmt.id">
                          {{ fmt.label }}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                    <Button
                      v-if="s.thread_id"
                      variant="ghost"
                      size="sm"
                      class="h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
                      @click="emit('mute', s.thread_id)"
                    >
                      Muter 24h
                    </Button>
                    <Button
                      v-if="canDelete(s.status)"
                      variant="ghost"
                      size="sm"
                      class="ml-auto h-7 px-2 text-xs text-muted-foreground hover:text-destructive"
                      @click="emit('delete', s.id)"
                    >
                      Supprimer
                    </Button>
                  </div>
                </div>
              </div>
            </ContextMenuTrigger>
            <ContextMenuContent class="w-48">
              <ContextMenuItem v-if="s.status === 'PENDING'" @select="emit('bulk', [s.id], 'QUEUED')">
                <CheckIcon data-icon="inline-start" /> Valider
              </ContextMenuItem>
              <ContextMenuItem v-if="canReject(s.status)" class="text-destructive focus:text-destructive" @select="emit('bulk', [s.id], 'REJECTED')">
                <XIcon data-icon="inline-start" /> Rejeter
              </ContextMenuItem>
              <ContextMenuItem v-if="canDelete(s.status)" class="text-destructive focus:text-destructive" @select="emit('delete', s.id)">
                <Trash2Icon data-icon="inline-start" /> Supprimer
              </ContextMenuItem>
              <ContextMenuSeparator />
              <ContextMenuItem
                v-for="fmt in formatChoices"
                :key="fmt.id"
                @select="emit('changeFormat', s.id, fmt.id)"
              >
                <span class="size-2 shrink-0 rounded-full" :style="{ background: fmt.couleur }"></span>
                <span>Format : {{ fmt.label }}</span>
              </ContextMenuItem>
              <ContextMenuSeparator />
              <ContextMenuItem @select="emit('slide', s)">
                <ClapperboardIcon data-icon="inline-start" /> Créer un visuel
              </ContextMenuItem>
            </ContextMenuContent>
          </ContextMenu>

          <button
            v-if="g.key === 'published' && !showAllPublished && g.items.length > publishedLimit"
            type="button"
            class="w-full py-2 text-center text-[11px] text-muted-foreground hover:bg-muted/20 hover:text-foreground transition-colors cursor-pointer"
            @click="emit('showAllPublished')"
          >
            Voir tout (+{{ g.items.length - publishedLimit }})
          </button>
        </div>
      </section>
    </template>

    <p class="px-1 text-[10px] text-muted-foreground/60">
      Raccourcis : <kbd class="font-mono">j</kbd>/<kbd class="font-mono">k</kbd> naviguer · <kbd class="font-mono">Entrée</kbd> lire · <kbd class="font-mono">v</kbd> valider · <kbd class="font-mono">x</kbd> rejeter
    </p>
  </div>
</template>

<script setup lang="ts">
import {
  CheckIcon,
  ChevronRightIcon,
  ClapperboardIcon,
  ClockIcon,
  ExternalLinkIcon,
  MoreHorizontalIcon,
  PencilIcon,
  QuoteIcon,
  RefreshCwIcon,
  Trash2Icon,
  XIcon,
} from '@lucide/vue'
import { Button } from '../ui/button'
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from '../ui/context-menu'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '../ui/dropdown-menu'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../ui/select'
import type { Signal, SignalGroupKey } from '../../stores/signals'

interface GroupedSignals {
  key: SignalGroupKey
  label: string
  dotClass: string
  items: Signal[]
}

defineProps<{
  groups: GroupedSignals[]
  openGroups: Record<SignalGroupKey, boolean>
  displayedItemsForGroup: (g: GroupedSignals) => Signal[]
  selected: number[]
  expandedId: number | null
  focusedId: number | null
  showAllPublished: boolean
  publishedLimit: number
  formatChoices: { id: string; label: string; couleur: string }[]
  dotFiabilite: (f: string) => string
  timeAgoShort: (iso: string) => string
  shortFormat: (raw: string) => string
  canReject: (status: string) => boolean
  canCorrect: (status: string) => boolean
  canDelete: (status: string) => boolean
}>()

const emit = defineEmits<{
  toggleGroup: [key: SignalGroupKey]
  toggleExpand: [id: number]
  toggleSelect: [id: number]
  bulk: [ids: number[], status: string]
  schedule: [s: Signal]
  quote: [s: Signal]
  correct: [s: Signal]
  slide: [s: Signal]
  openThread: [threadId: number]
  changeFormat: [id: number, fmtId: string]
  mute: [threadId: number]
  delete: [id: number]
  showAllPublished: []
}>()
</script>
