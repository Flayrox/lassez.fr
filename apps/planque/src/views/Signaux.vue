<template>
  <div class="space-y-3">
    <!-- Erreur -->
    <div v-if="store.error" class="rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-2.5 text-xs text-destructive">
      Impossible de joindre le robot ({{ store.error }}).
    </div>

    <!-- Barre d'outils unique et fine -->
    <div class="flex flex-wrap items-center gap-2">
      <div class="flex h-7 max-w-[240px] flex-1 items-center gap-1.5 rounded-md border border-transparent bg-muted/40 px-2.5 transition-colors focus-within:border-ring focus-within:ring-1 focus-within:ring-ring">
        <SearchIcon class="size-3.5 shrink-0 text-muted-foreground" />
        <input
          v-model="search"
          placeholder="Rechercher un signal…"
          class="w-full bg-transparent text-xs outline-none placeholder:text-muted-foreground"
        />
        <button
          v-if="search"
          type="button"
          class="rounded-sm text-muted-foreground transition-colors hover:text-foreground cursor-pointer focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
          @click="search = ''"
        >
          <XIcon class="size-3" />
        </button>
      </div>

      <!-- Zone -->
      <div class="inline-flex h-7 items-center rounded-md bg-muted/40 p-0.5 text-[11px]">
        <button
          v-for="g in GEO_OPTIONS"
          :key="g.value"
          type="button"
          class="h-6 rounded-sm px-2 font-medium cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
          :class="geo === g.value ? 'bg-background text-foreground shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
          @click="geo = g.value"
        >
          {{ g.label }}
        </button>
      </div>

      <!-- Format (affiché seulement s'il y a plus d'un format) -->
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
                <CommandItem v-for="f in formatOptions" :key="f.value" :value="f.label" @select="formatFilter = f.value; formatSearch = ''">
                  {{ f.label }}
                </CommandItem>
              </CommandGroup>
            </CommandList>
          </Command>
        </PopoverContent>
      </Popover>

      <!-- Droite : bascule Flux / Colonnes + Direct + Actualiser -->
      <div class="ml-auto flex items-center gap-1.5">
        <span
          class="inline-flex items-center gap-1 px-1 text-[10px] font-medium"
          :class="store.liveConnected ? 'text-emerald-400' : 'text-muted-foreground'"
          :title="store.liveConnected ? 'Connecté en direct' : 'Hors direct'"
        >
          <span class="size-1.5 rounded-full" :class="store.liveConnected ? 'bg-emerald-500' : 'bg-muted-foreground/60'"></span>
          <span class="hidden sm:inline">{{ store.liveConnected ? 'Direct' : 'Hors direct' }}</span>
        </span>

        <Button
          variant="ghost"
          size="icon-sm"
          :disabled="store.loading"
          title="Actualiser"
          @click="refresh"
        >
          <RefreshCwIcon class="size-3.5" :class="store.loading ? 'animate-spin' : ''" />
        </Button>

        <div class="inline-flex h-7 items-center rounded-md bg-muted/50 p-0.5 text-[11px]">
          <button
            type="button"
            class="inline-flex h-6 items-center gap-1 rounded-sm px-2 cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
            :class="layoutMode === 'stream' ? 'bg-background text-foreground font-medium shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
            title="Vue flux groupé"
            @click="layoutMode = 'stream'"
          >
            <ListIcon class="size-3" />
            <span class="hidden sm:inline">Flux</span>
          </button>
          <button
            type="button"
            class="inline-flex h-6 items-center gap-1 rounded-sm px-2 cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
            :class="layoutMode === 'board' ? 'bg-background text-foreground font-medium shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
            title="Vue colonnes"
            @click="layoutMode = 'board'"
          >
            <Columns3Icon class="size-3" />
            <span class="hidden sm:inline">Colonnes</span>
          </button>
        </div>

        <Button v-if="!props.embedded" size="sm" :disabled="system.scanning" @click="scanOpen = true">
          <Spinner v-if="system.scanning" class="size-3" />
          <PlayIcon v-else class="size-3" />
          {{ system.scanning ? 'Scan…' : 'Scan' }}
        </Button>
      </div>
    </div>

    <!-- Bandeau scan manuel actif -->
    <div
      v-if="system.scanning"
      class="flex items-center gap-2.5 rounded-md border border-border/70 bg-muted/25 px-3 py-2 text-xs text-muted-foreground"
    >
      <MascotLoader :size="28" mode="sprint" :on-dark="true" />
      <span>Analyse des sources RSS en cours…</span>
    </div>

    <!-- Section Programmés (affichée uniquement s'il y a des posts datés en attente) -->
    <section v-if="pendingPublications.length > 0" class="space-y-1.5">
      <div class="flex items-center gap-1.5 px-1 py-0.5 text-[11px] font-medium text-muted-foreground">
        <span class="size-1.5 rounded-full bg-violet-400"></span>
        <span>Programmés</span>
        <span class="font-mono text-[10px] text-muted-foreground/80">{{ pendingPublications.length }}</span>
      </div>
      <div class="divide-y divide-border/50 overflow-hidden rounded-lg border border-border/70 bg-background/60">
        <div
          v-for="pub in pendingPublications"
          :key="`${pub.pipelineId}-${pub.id}`"
          class="flex items-center gap-2.5 px-3 py-2 text-xs"
        >
          <span class="w-24 shrink-0 font-mono text-[11px] tabular-nums text-violet-300">
            {{ formatPubDateTime(pub.scheduled_at) }}
          </span>
          <span class="shrink-0 rounded bg-muted/70 px-1.5 py-0.5 font-mono text-[9px] uppercase text-muted-foreground">
            {{ pub.platform }}
          </span>
          <p class="min-w-0 flex-1 truncate font-medium text-foreground">{{ pubHeadline(pub) }}</p>
          <div class="flex shrink-0 items-center gap-0.5">
            <Button
              variant="ghost"
              size="icon-xs"
              class="size-6 text-muted-foreground hover:text-foreground"
              title="Changer la date"
              @click="openReschedulePub(pub)"
            >
              <ClockIcon class="size-3.5" />
            </Button>
            <Button
              variant="ghost"
              size="icon-xs"
              class="size-6 text-muted-foreground hover:text-destructive"
              title="Annuler la programmation"
              @click="cancelPublication(pub)"
            >
              <XIcon class="size-3.5" />
            </Button>
          </div>
        </div>
      </div>
    </section>

    <!-- Chargement initial -->
    <div v-if="store.loading && store.all.length === 0" class="space-y-3 rounded-md border border-border/70 p-4">
      <div class="flex items-center gap-2.5 text-xs text-muted-foreground">
        <MascotLoader :size="28" mode="sprint" :on-dark="true" />
        <span>Chargement des signaux…</span>
      </div>
      <div class="space-y-2">
        <div v-for="i in 4" :key="i" class="flex items-center gap-3 py-1.5">
          <Skeleton class="size-2 rounded-full" />
          <div class="flex-1 space-y-1.5">
            <Skeleton class="h-3.5 w-3/4" />
            <Skeleton class="h-2.5 w-1/2" />
          </div>
          <Skeleton class="h-3 w-12" />
        </div>
      </div>
    </div>

    <!-- État vide global -->
    <div
      v-else-if="filtered.length === 0"
      class="rounded-md border border-dashed border-border/70 py-14 text-center"
    >
      <p class="text-sm font-medium">Aucun signal</p>
      <p class="mx-auto mt-1 max-w-xs text-xs text-muted-foreground">
        Change les filtres ou lance un scan pour collecter de nouveaux articles.
      </p>
      <Button size="sm" class="mt-4" @click="scanOpen = true">Lancer un scan</Button>
    </div>

    <!-- ══ VUE FLUX (tous les statuts visibles sans onglets forcés) ══ -->
    <div v-else-if="layoutMode === 'stream'" class="space-y-4">
      <template v-for="g in visibleStreamGroups" :key="g.key">
        <section class="space-y-1.5">
          <button
            type="button"
            class="flex w-full items-center justify-between px-1 py-0.5 text-[11px] font-medium text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
            @click="toggleGroup(g.key)"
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
                  <!-- Ligne principale -->
                  <div
                    class="group flex items-start gap-2.5 px-3 py-2.5 hover:bg-muted/30 cursor-pointer"
                    @click="toggleExpand(s.id)"
                  >
                    <div class="flex items-center gap-2 pt-1 shrink-0" @click.stop>
                      <input
                        type="checkbox"
                        :checked="selected.includes(s.id)"
                        class="accent-primary transition-opacity cursor-pointer"
                        :class="selected.includes(s.id) ? 'opacity-100' : 'opacity-0 group-hover:opacity-100'"
                        @change="toggle(s.id)"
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
                          @click.stop="openThread(s.thread_id)"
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
                        @click="bulk([s.id], 'QUEUED')"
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
                        @click="openScheduleSignal(s)"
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
                        @click="bulk([s.id], 'REJECTED')"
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
                          <DropdownMenuItem v-if="s.status === 'PENDING'" @select="bulk([s.id], 'QUEUED')">
                            <CheckIcon data-icon="inline-start" /> Valider
                          </DropdownMenuItem>
                          <DropdownMenuItem v-if="s.status === 'REJECTED' || s.status === 'REJECTED_ERROR'" @select="bulk([s.id], 'PENDING')">
                            <RefreshCwIcon data-icon="inline-start" /> Remettre à valider
                          </DropdownMenuItem>
                          <DropdownMenuItem v-if="canReject(s.status)" class="text-destructive focus:text-destructive" @select="bulk([s.id], 'REJECTED')">
                            <XIcon data-icon="inline-start" /> Rejeter
                          </DropdownMenuItem>
                          <DropdownMenuItem v-if="s.status !== 'PUBLISHED'" @select="openScheduleSignal(s)">
                            <ClockIcon data-icon="inline-start" /> Programmer…
                          </DropdownMenuItem>
                          <DropdownMenuItem v-if="s.status === 'PUBLISHED'" @select="openQuoteSignal(s)">
                            <QuoteIcon data-icon="inline-start" /> Citer & analyser
                          </DropdownMenuItem>
                          <DropdownMenuItem v-if="canCorrect(s.status)" @select="openCorrectSignal(s)">
                            <PencilIcon data-icon="inline-start" /> Corriger
                          </DropdownMenuItem>
                          <DropdownMenuItem @select="openInSlide(s)">
                            <ClapperboardIcon data-icon="inline-start" /> Créer un visuel
                          </DropdownMenuItem>
                          <DropdownMenuSeparator />
                          <DropdownMenuLabel class="px-2 py-1 text-[10px] font-medium text-muted-foreground">
                            Changer de format
                          </DropdownMenuLabel>
                          <DropdownMenuItem
                            v-for="fmt in formatChoices"
                            :key="fmt.id"
                            @select="changeFormat(s.id, fmt.id)"
                          >
                            <span class="size-2 shrink-0 rounded-full" :style="{ background: fmt.couleur }"></span>
                            <span class="truncate">{{ fmt.label }}</span>
                          </DropdownMenuItem>
                          <DropdownMenuSeparator />
                          <DropdownMenuItem v-if="s.thread_id" @select="muteDossier(s.thread_id)">
                            <XIcon data-icon="inline-start" /> Muter ce sujet (24h)
                          </DropdownMenuItem>
                          <DropdownMenuItem v-if="canDelete(s.status)" class="text-destructive focus:text-destructive" @select="delOne(s.id)">
                            <Trash2Icon data-icon="inline-start" /> Supprimer
                          </DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </div>
                  </div>

                  <!-- Lecture inline dépliable sur place (ne recouvre jamais l'agenda) -->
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
                      <Button v-if="s.status === 'PENDING'" size="sm" class="h-7 gap-1 px-2.5 text-xs" @click="bulk([s.id], 'QUEUED')">
                        <CheckIcon class="size-3" /> Valider
                      </Button>
                      <Button
                        v-if="s.status === 'REJECTED' || s.status === 'REJECTED_ERROR'"
                        variant="outline"
                        size="sm"
                        class="h-7 gap-1 px-2.5 text-xs"
                        @click="bulk([s.id], 'PENDING')"
                      >
                        Remettre à valider
                      </Button>
                      <Button
                        v-if="s.status !== 'PUBLISHED'"
                        variant="outline"
                        size="sm"
                        class="h-7 gap-1 px-2.5 text-xs"
                        @click="openScheduleSignal(s)"
                      >
                        <ClockIcon class="size-3" /> Programmer…
                      </Button>
                      <Button v-if="canReject(s.status)" variant="outline" size="sm" class="h-7 gap-1 px-2.5 text-xs hover:text-destructive" @click="bulk([s.id], 'REJECTED')">
                        <XIcon class="size-3" /> Rejeter
                      </Button>
                      <Button
                        v-if="s.status === 'PUBLISHED'"
                        variant="outline"
                        size="sm"
                        class="h-7 gap-1 px-2.5 text-xs"
                        @click="openQuoteSignal(s)"
                      >
                        <QuoteIcon class="size-3" /> Citer & analyser
                      </Button>
                      <Button
                        v-if="canCorrect(s.status)"
                        variant="outline"
                        size="sm"
                        class="h-7 gap-1 px-2.5 text-xs"
                        @click="openCorrectSignal(s)"
                      >
                        <PencilIcon class="size-3" /> Corriger
                      </Button>
                      <Button variant="ghost" size="sm" class="h-7 gap-1 px-2 text-xs" @click="openInSlide(s)">
                        <ClapperboardIcon class="size-3" /> Visuel
                      </Button>
                      <Select
                        v-if="formatChoices.length"
                        :model-value="String(s.type_ouverture ?? '').toUpperCase()"
                        @update:model-value="(v) => { if (v) changeFormat(s.id, String(v)) }"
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
                        @click="muteDossier(s.thread_id)"
                      >
                        Muter 24h
                      </Button>
                      <Button
                        v-if="canDelete(s.status)"
                        variant="ghost"
                        size="sm"
                        class="ml-auto h-7 px-2 text-xs text-muted-foreground hover:text-destructive"
                        @click="delOne(s.id)"
                      >
                        Supprimer
                      </Button>
                    </div>
                  </div>
                </div>
              </ContextMenuTrigger>
              <ContextMenuContent class="w-48">
                <ContextMenuItem v-if="s.status === 'PENDING'" @select="bulk([s.id], 'QUEUED')">
                  <CheckIcon data-icon="inline-start" /> Valider
                </ContextMenuItem>
                <ContextMenuItem v-if="canReject(s.status)" class="text-destructive focus:text-destructive" @select="bulk([s.id], 'REJECTED')">
                  <XIcon data-icon="inline-start" /> Rejeter
                </ContextMenuItem>
                <ContextMenuItem v-if="canDelete(s.status)" class="text-destructive focus:text-destructive" @select="delOne(s.id)">
                  <Trash2Icon data-icon="inline-start" /> Supprimer
                </ContextMenuItem>
                <ContextMenuSeparator />
                <ContextMenuItem
                  v-for="fmt in formatChoices"
                  :key="fmt.id"
                  @select="changeFormat(s.id, fmt.id)"
                >
                  <span class="size-2 shrink-0 rounded-full" :style="{ background: fmt.couleur }"></span>
                  <span>Format : {{ fmt.label }}</span>
                </ContextMenuItem>
                <ContextMenuSeparator />
                <ContextMenuItem @select="openInSlide(s)">
                  <ClapperboardIcon data-icon="inline-start" /> Créer un visuel
                </ContextMenuItem>
              </ContextMenuContent>
            </ContextMenu>

            <button
              v-if="g.key === 'published' && !showAllPublished && g.items.length > PUBLISHED_LIMIT"
              type="button"
              class="w-full py-2 text-center text-[11px] text-muted-foreground hover:bg-muted/20 hover:text-foreground transition-colors cursor-pointer"
              @click="showAllPublished = true"
            >
              Voir tout (+{{ g.items.length - PUBLISHED_LIMIT }})
            </button>
          </div>
        </section>
      </template>

      <p class="px-1 text-[10px] text-muted-foreground/60">
        Raccourcis : <kbd class="font-mono">j</kbd>/<kbd class="font-mono">k</kbd> naviguer · <kbd class="font-mono">Entrée</kbd> lire · <kbd class="font-mono">v</kbd> valider · <kbd class="font-mono">x</kbd> rejeter
      </p>
    </div>

    <!-- ══ VUE COLONNES (Kanban 3 colonnes) ══ -->
    <div v-else class="grid items-start gap-3 md:grid-cols-3">
      <div v-for="col in boardColumns" :key="col.key" class="space-y-2">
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
            @click="toggleExpand(s.id)"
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
                  @click="bulk([s.id], 'QUEUED')"
                >
                  Valider →
                </Button>
                <Button
                  v-if="s.status !== 'PUBLISHED'"
                  variant="ghost"
                  size="icon-xs"
                  class="size-6 text-muted-foreground hover:text-violet-300"
                  title="Programmer…"
                  @click="openScheduleSignal(s)"
                >
                  <ClockIcon class="size-3" />
                </Button>
                <Button
                  v-if="canReject(s.status)"
                  variant="ghost"
                  size="icon-xs"
                  class="size-6 text-muted-foreground hover:bg-destructive/15 hover:text-destructive"
                  title="Rejeter"
                  @click="bulk([s.id], 'REJECTED')"
                >
                  <XIcon class="size-3" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon-xs"
                  class="size-6 text-muted-foreground hover:text-foreground"
                  title="Créer un visuel"
                  @click="openInSlide(s)"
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

    <!-- Bulk bar -->
    <Teleport to="body">
      <Transition name="fadeup">
        <div v-if="selected.length > 0" class="fixed bottom-6 left-1/2 z-50 flex -translate-x-1/2 items-center gap-2 rounded-md border border-border bg-card px-3.5 py-2 shadow-2xl">
          <span class="mr-1 text-xs font-medium">{{ selected.length }} sélectionné{{ selected.length > 1 ? 's' : '' }}</span>
          <Button size="sm" @click="bulk(selected, 'QUEUED')">Valider</Button>
          <Button variant="outline" size="sm" @click="bulk(selected, 'REJECTED')">Rejeter</Button>
          <Button variant="destructive" size="sm" @click="delSelected()">Supprimer</Button>
          <Button variant="ghost" size="icon-sm" title="Tout désélectionner" @click="selected = []">
            <XIcon class="size-3.5" />
          </Button>
        </div>
      </Transition>
    </Teleport>

    <!-- Scan modal -->
    <Dialog v-model:open="scanOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Lancer un scan maintenant</DialogTitle>
          <DialogDescription>Le robot va parcourir tes sources RSS et ramener les nouveaux articles. Ça prend quelques secondes.</DialogDescription>
        </DialogHeader>
        <DialogFooter class="flex sm:justify-end">
          <Button variant="outline" @click="scanOpen = false">Annuler</Button>
          <Button :disabled="system.scanning" @click="doScan">
            <Spinner v-if="system.scanning" class="mr-1 size-3" />
            <PlayIcon v-else data-icon="inline-start" />
            Lancer
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Dialog léger : Programmer un signal à une date/heure précise -->
    <Dialog v-model:open="scheduleOpen">
      <DialogContent class="sm:max-w-xs">
        <DialogHeader>
          <DialogTitle class="text-sm">{{ scheduleTargetPub ? 'Reprogrammer' : 'Programmer la publication' }}</DialogTitle>
          <DialogDescription class="truncate text-xs">
            {{ scheduleTargetTitle }}
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-3 text-xs">
          <div class="grid grid-cols-3 gap-1.5">
            <Button variant="outline" size="xs" class="h-7 text-[11px]" @click="applySchedulePreset('1h')">Dans 1 h</Button>
            <Button variant="outline" size="xs" class="h-7 text-[11px]" @click="applySchedulePreset('tonight')">Ce soir 18h</Button>
            <Button variant="outline" size="xs" class="h-7 text-[11px]" @click="applySchedulePreset('tomorrow')">Dem. 08h30</Button>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <div class="space-y-1">
              <p class="font-medium text-muted-foreground">Date</p>
              <Input v-model="scheduleDate" type="date" class="h-8 text-xs" />
            </div>
            <div class="space-y-1">
              <p class="font-medium text-muted-foreground">Heure</p>
              <Input v-model="scheduleTime" type="time" class="h-8 text-xs" />
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" @click="scheduleOpen = false">Annuler</Button>
          <Button size="sm" :disabled="scheduleSaving || !scheduleDate || !scheduleTime" @click="confirmSchedule">
            <Spinner v-if="scheduleSaving" class="mr-1 size-3" />
            Programmer
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Dialog manuel : Citer & analyser (Quote-Analyse lié au signal parent) -->
    <Dialog v-model:open="quoteOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="text-sm">Citer & analyser</DialogTitle>
          <DialogDescription class="text-xs leading-relaxed">
            {{ quoteTarget?.source_title }}
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-3 text-xs">
          <div class="space-y-1.5">
            <p class="font-medium text-muted-foreground">Angle voulu (optionnel)</p>
            <Input
              v-model="quoteAngle"
              placeholder="Ex : angle Michaël Zemmour, garantie sans capital, syndrome Doliprane"
              class="h-8 text-xs"
            />
          </div>

          <div class="flex items-center gap-2">
            <Button
              size="sm"
              variant="outline"
              class="h-7 gap-1.5 px-2.5 text-xs"
              :disabled="quoteGenerating || quoteSaving"
              @click="generateQuote"
            >
              <Spinner v-if="quoteGenerating" class="size-3" />
              {{ quoteGenerated ? 'Regénérer l’analyse' : 'Générer l’analyse' }}
            </Button>
          </div>

          <div v-if="quoteGenerated" class="space-y-2.5 border-t border-border/60 pt-3">
            <div class="space-y-1">
              <p class="font-medium text-muted-foreground">Titre</p>
              <Input v-model="quoteHeadline" class="h-8 text-xs" />
            </div>
            <div class="space-y-1">
              <p class="font-medium text-muted-foreground">Analyse (modifiable avant publication)</p>
              <Textarea v-model="quoteBody" rows="5" class="text-xs leading-relaxed" />
            </div>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" @click="quoteOpen = false">Annuler</Button>
          <Button
            size="sm"
            :disabled="!quoteGenerated || quoteSaving || quoteGenerating || !quoteHeadline.trim() || !quoteBody.trim()"
            @click="publishQuote"
          >
            <Spinner v-if="quoteSaving" class="mr-1 size-3" />
            Publier l'analyse
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Dialog : Corriger un signal (mémoire Avant / Après pour le bot) -->
    <Dialog v-model:open="correctOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="text-sm">Corriger & apprendre au bot</DialogTitle>
          <DialogDescription class="text-xs leading-relaxed">
            La correction met à jour le texte et s'enregistre dans la mémoire vectorielle du bot.
          </DialogDescription>
        </DialogHeader>
        <div class="space-y-3 text-xs">
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Titre corrigé</p>
            <Input v-model="correctHeadline" class="h-8 text-xs" />
          </div>
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Texte corrigé</p>
            <Textarea v-model="correctBody" rows="5" class="text-xs leading-relaxed" />
          </div>
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Pourquoi ? (optionnel)</p>
            <Input
              v-model="correctReason"
              placeholder="Ex : ne jamais reprendre un titre qui diabolise LFI"
              class="h-8 text-xs"
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" @click="correctOpen = false">Annuler</Button>
          <Button
            size="sm"
            :disabled="correctSaving || (!correctHeadline.trim() && !correctBody.trim())"
            @click="saveCorrection"
          >
            <Spinner v-if="correctSaving" class="mr-1 size-3" />
            Enregistrer la correction
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import {
  CheckIcon,
  ChevronRightIcon,
  ChevronsUpDownIcon,
  ClapperboardIcon,
  ClockIcon,
  Columns3Icon,
  ExternalLinkIcon,
  ListIcon,
  MoreHorizontalIcon,
  PencilIcon,
  PlayIcon,
  QuoteIcon,
  RefreshCwIcon,
  SearchIcon,
  Trash2Icon,
  XIcon,
} from '@lucide/vue'
import { Button } from '../components/ui/button'
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '../components/ui/command'
import { ContextMenu, ContextMenuContent, ContextMenuItem, ContextMenuSeparator, ContextMenuTrigger } from '../components/ui/context-menu'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '../components/ui/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '../components/ui/dropdown-menu'
import { Input } from '../components/ui/input'
import { Popover, PopoverContent, PopoverTrigger } from '../components/ui/popover'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Skeleton } from '../components/ui/skeleton'
import { Spinner } from '../components/ui/spinner'
import { Textarea } from '../components/ui/textarea'
import MascotLoader from '@/components/MascotLoader.vue'
import { toast } from 'vue-sonner'
import { useRouter } from 'vue-router'
import { useSignalsStore, groupOfStatus, type Signal, type SignalGroupKey } from '../stores/signals'
import { useConfigStore } from '../stores/config'
import { usePipelinesStore } from '../stores/pipelines'
import { useSystemStore } from '../stores/system'
import { api, apiFor, getApiBase, pipelineApiBase, withDaemonAuthQuery } from '../lib/api'

const props = withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const router = useRouter()
const store = useSignalsStore()
const cfg = useConfigStore()
const pipes = usePipelinesStore()
const system = useSystemStore()

const PUBLISHED_LIMIT = 8
const BOARD_PUBLISHED_LIMIT = 15

const GEO_OPTIONS = [
  { value: 'all', label: 'Tout' },
  { value: 'france', label: 'FR' },
  { value: 'international', label: 'Int.' },
]

const GROUP_META: { key: SignalGroupKey; label: string; dotClass: string }[] = [
  { key: 'inbox', label: 'À valider', dotClass: 'bg-amber-400' },
  { key: 'inProgress', label: 'En cours', dotClass: 'bg-violet-400' },
  { key: 'toPublish', label: 'À publier', dotClass: 'bg-sky-400' },
  { key: 'published', label: 'Publiés', dotClass: 'bg-emerald-500' },
  { key: 'rejected', label: 'Rejetés', dotClass: 'bg-muted-foreground/60' },
]

const layoutMode = ref<'stream' | 'board'>('stream')
const geo = ref('all')
const search = ref('')
const selected = ref<number[]>([])
const expandedId = ref<number | null>(null)
const focusedId = ref<number | null>(null)
const showAllPublished = ref(false)
const scanOpen = ref(false)

const openGroups = reactive<Record<SignalGroupKey, boolean>>({
  inbox: true,
  inProgress: true,
  toPublish: true,
  published: true,
  rejected: false,
})

// Filtre format côté client
const formatFilter = ref('all')
const formatSearch = ref('')
const formatOptions = computed(() => {
  const set = new Map<string, string>()
  for (const s of store.all) {
    const raw = String(s.type_ouverture ?? '').trim()
    if (!raw) continue
    const key = raw.toUpperCase()
    if (!set.has(key)) set.set(key, shortFormat(raw) || raw)
  }
  return [{ value: 'all', label: 'Tout' }, ...[...set.entries()].map(([value, label]) => ({ value, label }))]
})
const formatLabel = computed(() =>
  formatFilter.value === 'all'
    ? 'Format'
    : (formatOptions.value.find(f => f.value === formatFilter.value)?.label ?? formatFilter.value),
)

const pendingPublications = computed(() => {
  const pid = cfg.activePipelineId
  return pipes.publications
    .filter(p => (!pid || p.pipelineId === pid) && p.status === 'PENDING')
    .sort((a, b) => new Date(a.scheduled_at).getTime() - new Date(b.scheduled_at).getTime())
})

function pubHeadline(pub: any): string {
  try {
    const sig = JSON.parse(pub.signal ?? '{}')
    return sig?.headline ?? sig?.title ?? 'Publication programmée'
  } catch {
    return 'Publication programmée'
  }
}

function formatPubDateTime(iso: string) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const now = new Date()
  const tom = new Date(now)
  tom.setDate(now.getDate() + 1)
  const hhmm = d.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })
  if (d.toDateString() === now.toDateString()) return `Auj. ${hhmm}`
  if (d.toDateString() === tom.toDateString()) return `Dem. ${hhmm}`
  return `${d.toLocaleDateString('fr-FR', { day: '2-digit', month: 'short' })} ${hhmm}`
}

// ── Programmation rapide à une date/heure précise ──
const scheduleOpen = ref(false)
const scheduleSaving = ref(false)
const scheduleTargetSignal = ref<Signal | null>(null)
const scheduleTargetPub = ref<any | null>(null)
const scheduleDate = ref('')
const scheduleTime = ref('08:30')

const quoteOpen = ref(false)
const quoteTarget = ref<Signal | null>(null)
const quoteAngle = ref('')
const quoteHeadline = ref('')
const quoteBody = ref('')
const quoteTags = ref<string[]>([])
const quoteGenerated = ref(false)
const quoteGenerating = ref(false)
const quoteSaving = ref(false)

function openQuoteSignal(s: Signal) {
  quoteTarget.value = s
  quoteAngle.value = ''
  quoteHeadline.value = ''
  quoteBody.value = ''
  quoteTags.value = []
  quoteGenerated.value = false
  quoteOpen.value = true
}

async function generateQuote() {
  if (!quoteTarget.value) return
  quoteGenerating.value = true
  try {
    const res = await api('/api/signals/quote', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        parent_id: quoteTarget.value.id,
        angle: quoteAngle.value,
        save: false,
      }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    quoteHeadline.value = json.headline || ''
    quoteBody.value = json.body || ''
    quoteTags.value = Array.isArray(json.tags) ? json.tags : []
    quoteGenerated.value = true
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de générer l’analyse')
  } finally {
    quoteGenerating.value = false
  }
}

async function publishQuote() {
  if (!quoteTarget.value || !quoteHeadline.value.trim() || !quoteBody.value.trim()) return
  quoteSaving.value = true
  try {
    const res = await api('/api/signals/quote', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        parent_id: quoteTarget.value.id,
        angle: quoteAngle.value,
        save: true,
        headline: quoteHeadline.value.trim(),
        body: quoteBody.value.trim(),
        tags: quoteTags.value,
      }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    toast.success('Analyse mise en file de publication')
    quoteOpen.value = false
    await load()
  } catch (err: any) {
    toast.error(err?.message || 'Publication impossible')
  } finally {
    quoteSaving.value = false
  }
}

const correctOpen = ref(false)
const correctTarget = ref<Signal | null>(null)
const correctHeadline = ref('')
const correctBody = ref('')
const correctReason = ref('')
const correctSaving = ref(false)

function canCorrect(status: string) {
  return status === 'PUBLISHED' || status === 'QUEUED' || status === 'DRAFTED'
}

function openCorrectSignal(s: Signal) {
  correctTarget.value = s
  correctHeadline.value = s.source_title || ''
  correctBody.value = s.flash_content || ''
  correctReason.value = ''
  correctOpen.value = true
}

async function saveCorrection() {
  if (!correctTarget.value || (!correctHeadline.value.trim() && !correctBody.value.trim())) return
  correctSaving.value = true
  try {
    const res = await api('/api/signals/correct', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        signal_id: correctTarget.value.id,
        after_headline: correctHeadline.value.trim(),
        after_body: correctBody.value.trim(),
        reason: correctReason.value.trim(),
      }),
    })
    const json = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(json?.error || `HTTP ${res.status}`)
    toast.success('Correction enregistrée dans la mémoire du bot')
    correctOpen.value = false
    await load()
  } catch (err: any) {
    toast.error(err?.message || 'Impossible d’enregistrer la correction')
  } finally {
    correctSaving.value = false
  }
}

const scheduleTargetTitle = computed(() => {
  if (scheduleTargetPub.value) return pubHeadline(scheduleTargetPub.value)
  return scheduleTargetSignal.value?.source_title ?? ''
})

function toDateInputValue(d: Date) {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}
function toTimeInputValue(d: Date) {
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

function applySchedulePreset(preset: '1h' | 'tonight' | 'tomorrow') {
  const d = new Date()
  if (preset === '1h') {
    d.setHours(d.getHours() + 1)
    d.setMinutes(Math.ceil(d.getMinutes() / 5) * 5, 0, 0)
  } else if (preset === 'tonight') {
    d.setHours(18, 0, 0, 0)
    if (d.getTime() <= Date.now()) d.setDate(d.getDate() + 1)
  } else {
    d.setDate(d.getDate() + 1)
    d.setHours(8, 30, 0, 0)
  }
  scheduleDate.value = toDateInputValue(d)
  scheduleTime.value = toTimeInputValue(d)
}

function openScheduleSignal(s: Signal) {
  scheduleTargetPub.value = null
  scheduleTargetSignal.value = s
  applySchedulePreset('tomorrow')
  scheduleOpen.value = true
}

function openReschedulePub(pub: any) {
  scheduleTargetSignal.value = null
  scheduleTargetPub.value = pub
  const d = new Date(pub.scheduled_at)
  if (Number.isNaN(d.getTime())) {
    applySchedulePreset('tomorrow')
  } else {
    scheduleDate.value = toDateInputValue(d)
    scheduleTime.value = toTimeInputValue(d)
  }
  scheduleOpen.value = true
}

async function confirmSchedule() {
  if (!scheduleDate.value || !scheduleTime.value) return
  const when = new Date(`${scheduleDate.value}T${scheduleTime.value}:00`)
  if (Number.isNaN(when.getTime())) {
    toast.error('Date ou heure invalide')
    return
  }
  scheduleSaving.value = true
  try {
    if (scheduleTargetPub.value) {
      const p = cfg.pipelines.find(x => x.id === scheduleTargetPub.value.pipelineId)
      const base = p ? pipelineApiBase(p.port) : getApiBase()
      const res = await apiFor(base, '/api/publications', {
        method: 'PATCH',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ id: String(scheduleTargetPub.value.id), scheduled_at: when.toISOString() }),
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      toast.success('Publication reprogrammée')
    } else if (scheduleTargetSignal.value) {
      const res = await api('/api/signals/schedule', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ signal_id: scheduleTargetSignal.value.id, scheduled_at: when.toISOString() }),
      })
      if (!res.ok) throw new Error(`HTTP ${res.status}`)
      toast.success(`Programmé pour ${formatPubDateTime(when.toISOString())}`)
    }
    scheduleOpen.value = false
    await Promise.all([load(), pipes.refresh(true)])
  } catch (err: any) {
    toast.error(err?.message || 'Programmation impossible')
  } finally {
    scheduleSaving.value = false
  }
}

async function cancelPublication(pub: any) {
  try {
    const p = cfg.pipelines.find(x => x.id === pub.pipelineId)
    const base = p ? pipelineApiBase(p.port) : getApiBase()
    const res = await apiFor(base, '/api/publications', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id: String(pub.id), delete: true }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    toast.success('Programmation annulée')
    await pipes.refresh(true)
  } catch {
    toast.error('Annulation impossible : daemon injoignable')
  }
}

function load() {
  store.fetchSignals('ALL', geo.value, search.value)
}

const filtered = computed(() => {
  const all = store.all
  if (formatFilter.value === 'all') return all
  return all.filter(s => String(s.type_ouverture ?? '').toUpperCase() === formatFilter.value)
})

interface GroupedSignals {
  key: SignalGroupKey
  label: string
  dotClass: string
  items: Signal[]
}

const grouped = computed<GroupedSignals[]>(() => {
  const buckets: Record<SignalGroupKey, Signal[]> = {
    inbox: [],
    inProgress: [],
    toPublish: [],
    published: [],
    rejected: [],
  }
  for (const s of filtered.value) {
    buckets[groupOfStatus(s.status)].push(s)
  }
  return GROUP_META.map(m => ({ ...m, items: buckets[m.key] }))
})

const visibleStreamGroups = computed(() =>
  grouped.value.filter(g => g.items.length > 0),
)

function displayedItemsForGroup(g: GroupedSignals): Signal[] {
  if (g.key === 'published' && !showAllPublished.value) {
    return g.items.slice(0, PUBLISHED_LIMIT)
  }
  return g.items
}

const boardColumns = computed(() =>
  grouped.value
    .filter(g => g.key !== 'rejected')
    .map(g => ({
      ...g,
      items: g.key === 'published' ? g.items.slice(0, BOARD_PUBLISHED_LIMIT) : g.items,
    })),
)

const flatVisibleSignals = computed<Signal[]>(() => {
  const out: Signal[] = []
  for (const g of visibleStreamGroups.value) {
    if (!openGroups[g.key]) continue
    out.push(...displayedItemsForGroup(g))
  }
  return out
})

function toggleGroup(key: SignalGroupKey) {
  openGroups[key] = !openGroups[key]
}

function toggleExpand(id: number) {
  focusedId.value = id
  expandedId.value = expandedId.value === id ? null : id
}

function toggle(id: number) {
  selected.value = selected.value.includes(id)
    ? selected.value.filter(i => i !== id)
    : [...selected.value, id]
}

// ── Raccourcis clavier (j/k/↓/↑, Entrée, v, x) ──
function isTypingTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

function onKeydown(e: KeyboardEvent) {
  if (layoutMode.value !== 'stream') return
  if (e.metaKey || e.ctrlKey || e.altKey) return
  if (isTypingTarget(e.target)) return
  const list = flatVisibleSignals.value
  if (!list.length) return

  if (e.key === 'j' || e.key === 'ArrowDown') {
    e.preventDefault()
    const idx = list.findIndex(s => s.id === focusedId.value)
    const next = idx < 0 ? 0 : Math.min(list.length - 1, idx + 1)
    focusedId.value = list[next].id
  } else if (e.key === 'k' || e.key === 'ArrowUp') {
    e.preventDefault()
    const idx = list.findIndex(s => s.id === focusedId.value)
    const prev = idx < 0 ? 0 : Math.max(0, idx - 1)
    focusedId.value = list[prev].id
  } else if (e.key === 'Enter' && focusedId.value !== null) {
    e.preventDefault()
    expandedId.value = expandedId.value === focusedId.value ? null : focusedId.value
  } else if (e.key === 'v' && focusedId.value !== null) {
    const cur = list.find(s => s.id === focusedId.value)
    if (cur && cur.status === 'PENDING') {
      e.preventDefault()
      bulk([cur.id], 'QUEUED')
    }
  } else if (e.key === 'x' && focusedId.value !== null) {
    const cur = list.find(s => s.id === focusedId.value)
    if (cur && canReject(cur.status)) {
      e.preventDefault()
      bulk([cur.id], 'REJECTED')
    }
  }
}

// ── SSE direct (auth token + backoff exponentiel + reconnexion sur changement de pipeline) ──
let eventSource: EventSource | null = null
let sseReloadTimer: ReturnType<typeof setTimeout> | null = null
let sseReconnectTimer: ReturnType<typeof setTimeout> | null = null
let sseRetryDelay = 1000
let sseStopped = false

function scheduleLiveReload() {
  if (sseReloadTimer) clearTimeout(sseReloadTimer)
  sseReloadTimer = setTimeout(() => load(), 250)
}

function closeEvents() {
  if (sseReconnectTimer) {
    clearTimeout(sseReconnectTimer)
    sseReconnectTimer = null
  }
  if (eventSource) {
    eventSource.close()
    eventSource = null
  }
}

function scheduleReconnect() {
  if (sseStopped || sseReconnectTimer) return
  const delay = sseRetryDelay
  sseRetryDelay = Math.min(30_000, sseRetryDelay * 2)
  sseReconnectTimer = setTimeout(() => {
    sseReconnectTimer = null
    if (!sseStopped) connectEvents()
  }, delay)
}

function connectEvents() {
  if (typeof EventSource === 'undefined' || sseStopped) return
  closeEvents()
  const url = withDaemonAuthQuery(`${getApiBase()}/api/events`)
  const es = new EventSource(url)
  eventSource = es

  const onOpen = () => {
    store.liveConnected = true
    sseRetryDelay = 1000
  }
  es.addEventListener('open', onOpen)
  es.addEventListener('connected', onOpen)
  es.addEventListener('error', () => {
    store.liveConnected = false
    if (eventSource === es) {
      es.close()
      eventSource = null
      scheduleReconnect()
    }
  })

  for (const evName of [
    'signal_ready',
    'signal_auto_published',
    'signal_scheduled',
    'duplicate_merged',
    'signal_dropped',
    'thread_muted',
  ]) {
    es.addEventListener(evName, (evt: MessageEvent) => {
      if (evName === 'signal_auto_published') {
        try {
          const payload = JSON.parse(evt.data || '{}')
          toast.success(payload.title ? `Publié en direct : ${payload.title}` : 'Signal publié en direct')
        } catch {
          toast.success('Signal publié en direct')
        }
      }
      if (evName === 'signal_scheduled') {
        pipes.refresh(true)
      }
      scheduleLiveReload()
    })
  }
}

onMounted(() => {
  sseStopped = false
  load()
  pipes.refresh()
  connectEvents()
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  sseStopped = true
  window.removeEventListener('keydown', onKeydown)
  if (sseReloadTimer) clearTimeout(sseReloadTimer)
  if (searchTimer) clearTimeout(searchTimer)
  closeEvents()
  store.liveConnected = false
})

watch(() => cfg.activePipelineId, () => {
  sseRetryDelay = 1000
  load()
  connectEvents()
})

let searchTimer: ReturnType<typeof setTimeout> | null = null
watch(search, () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(load, 350)
})
watch(geo, load)

async function bulk(ids: number[], status: string) {
  try {
    await store.bulkUpdate(ids, status)
    selected.value = []
    if (ids.includes(expandedId.value ?? -1)) expandedId.value = null
    load()
    const n = ids.length
    const verb = status === 'QUEUED' ? 'validé' : status === 'PENDING' ? 'remis à valider' : 'rejeté'
    toast.success(`${n} signal${n > 1 ? 's' : ''} ${verb}${n > 1 && status !== 'PENDING' ? 's' : ''}`)
  } catch {
    toast.error('Impossible de mettre à jour : daemon injoignable')
  }
}

async function delOne(id: number) {
  try {
    await store.remove([id])
    if (expandedId.value === id) expandedId.value = null
    load()
    toast.success('Signal supprimé')
  } catch {
    toast.error('Suppression impossible : daemon injoignable')
  }
}

async function delSelected() {
  const n = selected.value.length
  try {
    await store.remove(selected.value)
    selected.value = []
    load()
    toast.success(`${n} signal${n > 1 ? 's' : ''} supprimé${n > 1 ? 's' : ''}`)
  } catch {
    toast.error('Suppression impossible : daemon injoignable')
  }
}

const formatChoices = computed(() =>
  cfg.formats.map(f => ({
    id: String(f.id).toUpperCase(),
    label: shortFormat(f.nom || f.id),
    couleur: f.couleur || '#888',
  })),
)

async function changeFormat(signalId: number, formatId: string) {
  try {
    const res = await api('/api/signals', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids: [signalId], taxonomy: formatId }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    toast.success(`Format mis à jour (${formatId})`)
    load()
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de changer le format')
  }
}

async function muteDossier(threadId: number) {
  try {
    await store.muteThread(threadId, 24)
    toast.success('Sujet mis en sourdine pour 24h')
    load()
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de muter ce sujet')
  }
}

function refresh() { load() }
function openThread(threadId: number) {
  router.push({ path: '/dossiers', query: { thread: String(threadId) } })
}
async function doScan() {
  scanOpen.value = false
  try {
    await system.triggerScan()
    toast.success('Scan lancé')
    setTimeout(() => load(), 2500)
    setTimeout(() => load(), 8000)
  } catch (err: any) {
    toast.error(err?.message || 'Impossible de lancer le scan')
  }
}

function openInSlide(s: { source_title?: string; flash_content?: string }) {
  router.push({
    path: '/slide',
    query: { title: s.source_title ?? '', body: s.flash_content ?? '' },
  })
}

const FINAL_STATUSES = ['PUBLISHED', 'REJECTED', 'REJECTED_ERROR']
function canReject(status: string) { return !FINAL_STATUSES.includes(status) }
function canDelete(status: string) { return !FINAL_STATUSES.includes(status) }

function shortFormat(t: string) {
  return t.replace(/📌|🔴|🔎|🚨|💅/g, '').trim() || t
}
function dotFiabilite(f: string) {
  return f === 'haute' ? 'bg-emerald-500' : f === 'moyenne' ? 'bg-amber-400' : 'bg-destructive'
}
function timeAgoShort(iso: string) {
  const diff = Date.now() - new Date(iso).getTime()
  const m = Math.floor(diff / 60000)
  if (m < 60) return `${Math.max(1, m)} min`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} h`
  return new Date(iso).toLocaleDateString('fr-FR', { day: '2-digit', month: 'short' })
}
</script>

<style scoped>
.fadeup-enter-active,
.fadeup-leave-active {
  transition: all 150ms ease;
}
.fadeup-enter-from,
.fadeup-leave-to {
  opacity: 0;
  transform: translate(-50%, 10px);
}
</style>
