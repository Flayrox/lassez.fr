<template>
  <section class="space-y-2">
    <div class="flex flex-wrap items-center justify-between gap-2 pb-1">
      <div class="flex items-center gap-2">
        <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Erreurs pipeline</h2>
        <span
          class="inline-flex items-center rounded-full border px-2 py-0.5 text-[10px] font-medium"
          :class="openCount === 0
            ? 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400'
            : hasHardError
              ? 'border-destructive/30 bg-destructive/10 text-destructive'
              : 'border-warning/30 bg-warning/10 text-warning'"
        >
          {{ openCount === 0 ? 'Aucune erreur ouverte' : `${openCount} ouverte${openCount > 1 ? 's' : ''}` }}
        </span>
      </div>
      <div class="flex items-center gap-1.5">
        <Button
          variant="ghost"
          size="sm"
          class="h-7 px-2 text-[11px]"
          :class="showResolved ? 'bg-muted text-foreground' : 'text-muted-foreground'"
          @click="toggleResolved"
        >
          Résolues
        </Button>
        <Button
          variant="ghost"
          size="sm"
          class="h-7 px-2 text-[11px]"
          :disabled="system.daemonErrorsLoading"
          @click="reload"
        >
          <RefreshCwIcon class="size-3" :class="system.daemonErrorsLoading ? 'animate-spin' : ''" />
        </Button>
      </div>
    </div>

    <p v-if="system.daemonErrorsError" class="text-xs text-destructive">
      Impossible de charger les erreurs ({{ system.daemonErrorsError }}).
    </p>

    <div
      v-else-if="system.daemonErrors.length === 0"
      class="border-y border-border/60 py-3 text-xs text-muted-foreground"
    >
      Rien à signaler.
    </div>

    <div v-else class="divide-y divide-border/60 border-y border-border/60">
      <div
        v-for="item in system.daemonErrors"
        :key="item.id"
        class="space-y-1.5 py-3"
        :class="item.resolved ? 'opacity-60' : ''"
      >
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex flex-wrap items-center gap-1.5 text-[11px]">
              <span
                class="size-1.5 shrink-0 rounded-full"
                :class="item.resolved ? 'bg-muted-foreground' : item.severity === 'error' ? 'bg-destructive' : 'bg-warning'"
              ></span>
              <span class="font-medium text-foreground">{{ item.component }} / {{ item.operation }}</span>
              <span v-if="item.signal_id" class="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">
                #{{ item.signal_id }}
              </span>
              <span v-if="item.model" class="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground">
                {{ item.model }}<template v-if="item.key_index"> · clé #{{ item.key_index }}</template>
              </span>
              <span v-if="item.http_status" class="rounded bg-muted px-1.5 py-0.5 text-[10px] font-mono text-muted-foreground">
                HTTP {{ item.http_status }}
              </span>
              <span v-if="item.occurrences > 1" class="rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium text-foreground">
                ×{{ item.occurrences }}
              </span>
              <span class="text-[10px] text-muted-foreground">{{ formatDate(item.last_seen_at) }}</span>
            </div>
            <p class="break-words text-xs text-foreground/90">{{ item.message }}</p>
            <details v-if="item.detail" class="group text-[11px] text-muted-foreground">
              <summary class="inline-flex cursor-pointer items-center gap-1 hover:text-foreground">
                <ChevronDownIcon class="size-3 transition-transform group-open:rotate-180" />
                Détails
              </summary>
              <pre class="mt-1.5 max-h-48 overflow-auto rounded border border-border/60 bg-muted/30 p-2 font-mono text-[10px] leading-relaxed text-foreground/85">{{ formatDetail(item.detail) }}</pre>
            </details>
          </div>
          <Button
            v-if="!item.resolved"
            variant="outline"
            size="sm"
            class="h-7 shrink-0 px-2.5 text-[11px]"
            :disabled="busyIds.has(item.id)"
            @click="onResolve(item.id)"
          >
            <CheckIcon class="size-3" />
            Résoudre
          </Button>
          <span v-else class="shrink-0 text-[10px] text-muted-foreground">Résolue</span>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { CheckIcon, ChevronDownIcon, RefreshCwIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { useSystemStore } from '../stores/system'
import { Button } from './ui/button'

const system = useSystemStore()
const showResolved = ref(false)
const busyIds = ref(new Set<number>())

const openCount = computed(() => system.daemonErrorsSummary?.open_count ?? system.daemonErrors.filter((e) => !e.resolved).length)
const hasHardError = computed(() => (system.daemonErrorsSummary?.error_count ?? 0) > 0 || system.daemonErrors.some((e) => !e.resolved && e.severity === 'error'))

async function reload() {
  await system.fetchErrors(showResolved.value)
}

async function toggleResolved() {
  showResolved.value = !showResolved.value
  await system.fetchErrors(showResolved.value)
}

async function onResolve(id: number) {
  const next = new Set(busyIds.value)
  next.add(id)
  busyIds.value = next
  try {
    await system.resolveError(id)
    toast.success('Erreur résolue')
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de résoudre l’erreur')
  } finally {
    const done = new Set(busyIds.value)
    done.delete(id)
    busyIds.value = done
  }
}

function formatDate(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString('fr-FR', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function formatDetail(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}
</script>
