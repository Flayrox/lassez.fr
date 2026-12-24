<template>
  <div class="flex flex-wrap items-center gap-2">
    <div class="flex h-7 max-w-[240px] flex-1 items-center gap-1.5 rounded-md border border-transparent bg-muted/40 px-2.5 transition-colors focus-within:border-ring focus-within:ring-1 focus-within:ring-ring">
      <SearchIcon class="size-3.5 shrink-0 text-muted-foreground" />
      <input
        :value="search"
        placeholder="Rechercher un signal…"
        class="w-full bg-transparent text-xs outline-none placeholder:text-muted-foreground"
        @input="emit('update:search', ($event.target as HTMLInputElement).value)"
      />
      <button
        v-if="search"
        type="button"
        class="rounded-sm text-muted-foreground transition-colors hover:text-foreground cursor-pointer focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
        @click="emit('update:search', '')"
      >
        <XIcon class="size-3" />
      </button>
    </div>

    <div class="inline-flex h-7 items-center rounded-md bg-muted/40 p-0.5 text-[11px]">
      <button
        v-for="g in geoOptions"
        :key="g.value"
        type="button"
        class="h-6 rounded-sm px-2 font-medium cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
        :class="geo === g.value ? 'bg-background text-foreground shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
        @click="emit('update:geo', g.value)"
      >
        {{ g.label }}
      </button>
    </div>

    <Popover v-if="formatOptions.length > 2">
      <PopoverTrigger as-child>
        <Button variant="ghost" size="sm" class="h-7 gap-1 px-2 text-[11px] font-normal text-muted-foreground hover:text-foreground">
          <span>{{ formatLabel }}</span>
          <ChevronsUpDownIcon class="size-3 opacity-60" />
        </Button>
      </PopoverTrigger>
      <PopoverContent class="w-48 p-0" align="start">
        <Command>
          <CommandInput v-model="formatSearch" placeholder="Format…" class="h-8" />
          <CommandList>
            <CommandEmpty>Aucun format</CommandEmpty>
            <CommandGroup>
              <CommandItem
                v-for="f in formatOptions"
                :key="f.value"
                :value="f.label"
                @select="emit('update:formatFilter', f.value); formatSearch = ''"
              >
                {{ f.label }}
              </CommandItem>
            </CommandGroup>
          </CommandList>
        </Command>
      </PopoverContent>
    </Popover>

    <div class="ml-auto flex items-center gap-1.5">
      <span
        class="inline-flex items-center gap-1 px-1 text-[10px] font-medium"
        :class="liveConnected ? 'text-emerald-400' : 'text-muted-foreground'"
        :title="liveConnected ? 'Connecté en direct' : 'Hors direct'"
      >
        <span class="size-1.5 rounded-full" :class="liveConnected ? 'bg-emerald-500' : 'bg-muted-foreground/60'"></span>
        <span class="hidden sm:inline">{{ liveConnected ? 'Direct' : 'Hors direct' }}</span>
      </span>

      <Button
        variant="ghost"
        size="icon-sm"
        :disabled="loading"
        title="Actualiser"
        @click="emit('refresh')"
      >
        <RefreshCwIcon class="size-3.5" :class="loading ? 'animate-spin' : ''" />
      </Button>

      <div class="inline-flex h-7 items-center rounded-md bg-muted/50 p-0.5 text-[11px]">
        <button
          type="button"
          class="inline-flex h-6 items-center gap-1 rounded-sm px-2 cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
          :class="layoutMode === 'stream' ? 'bg-background text-foreground font-medium shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
          title="Vue flux groupé"
          @click="emit('update:layoutMode', 'stream')"
        >
          <ListIcon class="size-3" />
          <span class="hidden sm:inline">Flux</span>
        </button>
        <button
          type="button"
          class="inline-flex h-6 items-center gap-1 rounded-sm px-2 cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
          :class="layoutMode === 'board' ? 'bg-background text-foreground font-medium shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
          title="Vue colonnes"
          @click="emit('update:layoutMode', 'board')"
        >
          <Columns3Icon class="size-3" />
          <span class="hidden sm:inline">Colonnes</span>
        </button>
      </div>

      <Button v-if="!embedded" size="sm" :disabled="scanning" @click="emit('openScan')">
        <Spinner v-if="scanning" class="size-3" />
        <PlayIcon v-else class="size-3" />
        {{ scanning ? 'Scan…' : 'Scan' }}
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ChevronsUpDownIcon, Columns3Icon, ListIcon, PlayIcon, RefreshCwIcon, SearchIcon, XIcon } from '@lucide/vue'
import { Button } from '../ui/button'
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '../ui/command'
import { Popover, PopoverContent, PopoverTrigger } from '../ui/popover'
import { Spinner } from '../ui/spinner'

defineProps<{
  search: string
  geo: string
  geoOptions: { value: string; label: string }[]
  formatFilter: string
  formatOptions: { value: string; label: string }[]
  formatLabel: string
  layoutMode: 'stream' | 'board'
  liveConnected: boolean
  loading: boolean
  scanning: boolean
  embedded: boolean
}>()

const emit = defineEmits<{
  'update:search': [v: string]
  'update:geo': [v: string]
  'update:formatFilter': [v: string]
  'update:layoutMode': [v: 'stream' | 'board']
  refresh: []
  openScan: []
}>()

const formatSearch = ref('')
</script>
