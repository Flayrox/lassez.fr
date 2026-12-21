<!-- RobotSettings — configuration claire et plate du robot (1 colonne, 4 onglets
     underline sans emojis, réglages avancés repliés, prompts édités en large Dialog). -->
<template>
  <div class="space-y-6">
    <!-- 4 onglets underline plats -->
    <div class="flex items-center gap-5 overflow-x-auto border-b text-xs font-medium">
      <button
        v-for="t in TABS"
        :key="t.key"
        type="button"
        class="relative rounded-t-sm pb-2.5 whitespace-nowrap cursor-pointer transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
        :class="activeTab === t.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
        @click="activeTab = t.key"
      >
        {{ t.label }}
        <span
          v-if="activeTab === t.key"
          class="absolute inset-x-0 bottom-0 h-[2px] rounded-t bg-foreground"
        ></span>
      </button>
    </div>

    <!-- ══ 1. COLLECTE & TRI ══ -->
    <div v-show="activeTab === 'collecte'" class="space-y-7">
      <section class="space-y-2">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Étapes actives</h3>
        <div class="divide-y divide-border/70 border-y border-border/70">
          <div
            v-for="st in collecteSteps"
            :key="st.type"
            class="flex items-center justify-between gap-4 py-2.5"
          >
            <div class="min-w-0">
              <p class="text-xs font-medium text-foreground">{{ st.title }}</p>
              <p class="text-[11px] text-muted-foreground">{{ st.desc }}</p>
            </div>
            <Switch
              :model-value="nodeEnabled(st.type)"
              @update:model-value="(v: boolean) => setNodeEnabled(st.type, v)"
            />
          </div>
        </div>
      </section>

      <section class="space-y-2">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Paramètres essentiels</h3>
        <div class="divide-y divide-border/70 border-y border-border/70 text-xs">
          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Fenêtre de collecte</p>
              <p class="text-[11px] text-muted-foreground">Ancienneté maximale des articles lus</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Input
                type="number"
                min="1"
                max="48"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.sources.lookbackHours"
                @update:model-value="(v) => { store.sources.lookbackHours = clampNum(v, 1, 48); store.markDirty() }"
              />
              <span class="w-4 text-muted-foreground">h</span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Max articles par passage</p>
              <p class="text-[11px] text-muted-foreground">Limite pour garder des scans rapides</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Input
                type="number"
                min="5"
                max="50"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.sources.maxArticlesPerScan"
                @update:model-value="(v) => { store.sources.maxArticlesPerScan = clampNum(v, 5, 50); store.markDirty() }"
              />
              <span class="w-4"></span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Seuil anti-doublons</p>
              <p class="text-[11px] text-muted-foreground">Au-delà, l'article est considéré comme déjà traité</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Input
                type="number"
                min="10"
                max="90"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.filtres.seuilRessemblance"
                @update:model-value="(v) => { store.filtres.seuilRessemblance = clampNum(v, 10, 90); store.markDirty() }"
              />
              <span class="w-4 text-muted-foreground">%</span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Mémoire anti-doublons</p>
              <p class="text-[11px] text-muted-foreground">Durée de comparaison avec les articles récents</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Input
                type="number"
                min="1"
                max="72"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.filtres.fenetreDoublonsHeures"
                @update:model-value="(v) => { store.filtres.fenetreDoublonsHeures = clampNum(v, 1, 72); store.markDirty() }"
              />
              <span class="w-4 text-muted-foreground">h</span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Note minimale au tri</p>
              <p class="text-[11px] text-muted-foreground">En dessous, le sujet est écarté automatiquement</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Input
                type="number"
                min="0"
                max="100"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.ecriture.scoreMini"
                @update:model-value="(v) => { store.ecriture.scoreMini = clampNum(v, 0, 100); store.markDirty() }"
              />
              <span class="w-8 text-muted-foreground">/100</span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Recherche web avant rédaction</p>
              <p class="text-[11px] text-muted-foreground">Vérifie les faits en ligne avant d'écrire</p>
            </div>
            <Switch
              :model-value="store.ecriture.webSearchEnabled"
              @update:model-value="(v: boolean) => { store.ecriture.webSearchEnabled = v; store.markDirty() }"
            />
          </div>
        </div>
      </section>

      <section class="space-y-2">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Consignes de tri</h3>
        <div class="divide-y divide-border/70 border-y border-border/70">
          <button
            v-for="b in triPrompts"
            :key="b.key"
            type="button"
            class="flex w-full items-center gap-3 py-2.5 text-left hover:bg-muted/30 px-2 -mx-2 rounded-md transition-colors cursor-pointer"
            @click="editBlock = b"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <span class="text-xs font-medium text-foreground">{{ b.label }}</span>
                <span v-if="b.get() !== b.resetTo" class="rounded bg-muted px-1.5 py-0.5 text-[9px] text-muted-foreground">Modifié</span>
              </div>
              <p class="truncate text-[11px] text-muted-foreground">{{ previewOf(b) }}</p>
            </div>
            <PencilIcon class="size-3.5 shrink-0 text-muted-foreground" />
          </button>
        </div>
      </section>

      <details class="border-t pt-3">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground select-none">
          Réglages avancés
        </summary>
        <div class="mt-3 divide-y divide-border/70 border-y border-border/70 text-xs">
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium">Modèle orchestrateur</span>
            <div class="w-56">
              <ModelSelect
                :model-value="store.ecriture.modeleOrchestrateur"
                @update:model-value="(v: string) => { store.ecriture.modeleOrchestrateur = v; store.markDirty() }"
              />
            </div>
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium">Raisonnement orchestrateur</span>
            <Select
              :model-value="String(store.ecriture.thinkingOrchestrateur)"
              @update:model-value="(v) => { store.ecriture.thinkingOrchestrateur = Number(v); store.markDirty() }"
            >
              <SelectTrigger size="sm" class="h-7 w-40"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="2048">Moyen (2048)</SelectItem>
                <SelectItem value="8192">Élevé (8192)</SelectItem>
                <SelectItem value="16384">Très élevé (16384)</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium">Modèle de tri</span>
            <div class="w-56">
              <ModelSelect
                :model-value="store.ecriture.modeleRapide"
                @update:model-value="(v: string) => { store.ecriture.modeleRapide = v; store.markDirty() }"
              />
            </div>
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium">Raisonnement tri</span>
            <Select
              :model-value="String(store.ecriture.thinkingRapide)"
              @update:model-value="(v) => { store.ecriture.thinkingRapide = Number(v); store.markDirty() }"
            >
              <SelectTrigger size="sm" class="h-7 w-40"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="0">Rapide (0)</SelectItem>
                <SelectItem value="2048">Moyen (2048)</SelectItem>
                <SelectItem value="8192">Élevé (8192)</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium">Sources lues en parallèle</span>
            <Input
              type="number"
              min="1"
              max="15"
              class="h-7 w-20 text-right text-xs"
              :model-value="store.sources.concurrency"
              @update:model-value="(v) => { store.sources.concurrency = clampNum(v, 1, 15); store.markDirty() }"
            />
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium">Sujets lus par cycle</span>
            <Input
              type="number"
              min="10"
              max="100"
              class="h-7 w-20 text-right text-xs"
              :model-value="store.ecriture.maxSujetsOrchestrateur"
              @update:model-value="(v) => { store.ecriture.maxSujetsOrchestrateur = clampNum(v, 10, 100); store.markDirty() }"
            />
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium">Tri en parallèle</span>
            <Input
              type="number"
              min="1"
              max="10"
              class="h-7 w-20 text-right text-xs"
              :model-value="store.ecriture.tachesEnMemeTempsRapide"
              @update:model-value="(v) => { store.ecriture.tachesEnMemeTempsRapide = clampNum(v, 1, 10); store.markDirty() }"
            />
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium">Pause nocturne</p>
              <p class="text-[11px] text-muted-foreground">Met en attente les posts la nuit (heure de Paris) ; tout part au matin espacé de 5 min</p>
            </div>
            <Switch
              :model-value="store.partage.quietHoursEnabled"
              @update:model-value="(v: boolean) => { store.partage.quietHoursEnabled = v; store.markDirty() }"
            />
          </div>
          <div v-if="store.partage.quietHoursEnabled" class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium">Plage de nuit</p>
              <p class="text-[11px] text-muted-foreground">Ex. 0 h à 8 h : en dehors de cette plage, publication immédiate</p>
            </div>
            <div class="flex items-center gap-1.5">
              <Input
                type="number"
                min="0"
                max="23"
                class="h-7 w-16 text-right text-xs"
                :model-value="store.partage.quietHoursStart"
                @update:model-value="(v) => { store.partage.quietHoursStart = clampNum(v, 0, 23); store.markDirty() }"
              />
              <span class="text-muted-foreground">h →</span>
              <Input
                type="number"
                min="0"
                max="23"
                class="h-7 w-16 text-right text-xs"
                :model-value="store.partage.quietHoursEnd"
                @update:model-value="(v) => { store.partage.quietHoursEnd = clampNum(v, 0, 23); store.markDirty() }"
              />
              <span class="text-muted-foreground">h</span>
            </div>
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium">Délai publication</p>
              <p class="text-[11px] text-muted-foreground">Minutes d'attente après un scan (0 = immédiat)</p>
            </div>
            <div class="flex items-center gap-2">
              <Input
                type="number"
                min="0"
                max="1440"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.planning.publishOffsetMinutes"
                @update:model-value="(v) => setScheduleOffset(Number(v))"
              />
              <span class="text-muted-foreground">min</span>
            </div>
          </div>
        </div>
      </details>
    </div>

    <!-- ══ 2. RÉDACTION ══ -->
    <div v-show="activeTab === 'redaction'" class="space-y-7">
      <section class="space-y-2">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Paramètres essentiels</h3>
        <div class="divide-y divide-border/70 border-y border-border/70 text-xs">
          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Rédaction automatique</p>
              <p class="text-[11px] text-muted-foreground">Écrit et vérifie l'article en un passage</p>
            </div>
            <Switch
              :model-value="nodeEnabled('editor')"
              @update:model-value="(v: boolean) => setNodeEnabled('editor', v)"
            />
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Modèle de rédaction</p>
              <p class="text-[11px] text-muted-foreground">Modèle principal pour écrire les posts</p>
            </div>
            <div class="w-56 shrink-0">
              <ModelSelect
                :model-value="store.ecriture.modeleRedaction"
                @update:model-value="(v: string) => { store.ecriture.modeleRedaction = v; store.markDirty() }"
              />
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Nom du rédacteur</p>
              <p class="text-[11px] text-muted-foreground">Injecté automatiquement dans les consignes</p>
            </div>
            <Input
              class="h-7 w-56 shrink-0 text-xs"
              placeholder="Le Mécanicien"
              :model-value="store.ecriture.personaName"
              @update:model-value="(v) => { store.ecriture.personaName = String(v); store.markDirty() }"
            />
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Mémoire éditoriale</p>
              <p class="text-[11px] text-muted-foreground">Évite les redites et repère les contradictions</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Select
                :model-value="String(store.ecriture.memoireJours)"
                @update:model-value="(v) => { store.ecriture.memoireJours = Number(v); store.markDirty() }"
              >
                <SelectTrigger size="sm" class="h-7 w-28"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="7">7 jours</SelectItem>
                  <SelectItem value="30">30 jours</SelectItem>
                  <SelectItem value="90">90 jours</SelectItem>
                </SelectContent>
              </Select>
              <Switch
                :model-value="store.ecriture.memoireActivee"
                @update:model-value="(v: boolean) => { store.ecriture.memoireActivee = v; store.markDirty() }"
              />
            </div>
          </div>
        </div>
      </section>

      <section class="space-y-2">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Ligne éditoriale</h3>
        <div class="divide-y divide-border/70 border-y border-border/70">
          <button
            v-for="b in redactionPrompts"
            :key="b.key"
            type="button"
            class="flex w-full items-center gap-3 py-2.5 text-left hover:bg-muted/30 px-2 -mx-2 rounded-md transition-colors cursor-pointer"
            @click="editBlock = b"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <span class="text-xs font-medium text-foreground">{{ b.label }}</span>
                <span v-if="b.get() !== b.resetTo" class="rounded bg-muted px-1.5 py-0.5 text-[9px] text-muted-foreground">Modifié</span>
              </div>
              <p class="truncate text-[11px] text-muted-foreground">{{ previewOf(b) }}</p>
            </div>
            <PencilIcon class="size-3.5 shrink-0 text-muted-foreground" />
          </button>
        </div>
      </section>

      <details class="border-t pt-3">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground select-none">
          Réglages avancés &amp; Modèles IA ({{ store.modelRegistry.length }})
        </summary>
        <div class="mt-4 space-y-5 text-xs">
          <div class="flex items-center justify-between gap-4 border-y border-border/70 py-2.5">
            <span class="font-medium">Articles rédigés en parallèle</span>
            <Select
              :model-value="String(store.ecriture.tachesEnMemeTempsRedaction)"
              @update:model-value="(v) => { store.ecriture.tachesEnMemeTempsRedaction = Number(v); store.markDirty() }"
            >
              <SelectTrigger size="sm" class="h-7 w-40"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="n in [1, 2, 3, 4, 6, 8]" :key="n" :value="String(n)">
                  {{ n }} article{{ n > 1 ? 's' : '' }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex items-center justify-between gap-4 border-b border-border/70 py-2.5">
            <div>
              <p class="font-medium">Raisonnement rédaction</p>
              <p class="text-[11px] text-muted-foreground">Budget tokens (défaut 8192) ou niveau pour Gemini 4 / Helium</p>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <Select
                :model-value="store.ecriture.thinkingLevel || 'auto'"
                @update:model-value="(v) => { store.ecriture.thinkingLevel = (v === 'low' || v === 'medium' || v === 'high') ? v : ''; store.markDirty() }"
              >
                <SelectTrigger size="sm" class="h-7 w-28"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="auto">Budget</SelectItem>
                  <SelectItem value="low">Low</SelectItem>
                  <SelectItem value="medium">Medium</SelectItem>
                  <SelectItem value="high">High</SelectItem>
                </SelectContent>
              </Select>
              <Input
                v-if="!store.ecriture.thinkingLevel"
                type="number"
                min="0"
                max="32768"
                step="512"
                class="h-7 w-24 text-right font-mono text-xs"
                :model-value="store.ecriture.thinkingBudget ?? 8192"
                @update:model-value="(v) => { store.ecriture.thinkingBudget = clampNum(v, 0, 32768); store.markDirty() }"
              />
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <p class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Registre des modèles</p>
              <Button variant="outline" size="xs" class="h-6 text-[11px]" @click="openNewModel">
                <PlusIcon class="mr-1 size-3" /> Ajouter
              </Button>
            </div>
            <div class="divide-y divide-border/70 border-y border-border/70">
              <div
                v-for="(m, i) in store.modelRegistry"
                :key="m.label"
                class="flex items-center justify-between gap-3 py-2"
              >
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="font-medium text-foreground">{{ m.label }}</span>
                    <span
                      v-for="role in usedBy(m.label)"
                      :key="role"
                      class="rounded bg-muted px-1.5 py-0.5 text-[9px] text-muted-foreground"
                    >
                      {{ role }}
                    </span>
                  </div>
                  <p class="truncate font-mono text-[10px] text-muted-foreground">{{ m.value }}</p>
                </div>
                <div class="flex shrink-0 items-center gap-1">
                  <Button variant="ghost" size="icon-xs" class="size-6" title="Modifier" @click="openEditModel(i)">
                    <PencilIcon class="size-3" />
                  </Button>
                  <Button variant="ghost" size="icon-xs" class="size-6 hover:text-destructive" title="Supprimer" @click="removeModel(i)">
                    <Trash2Icon class="size-3" />
                  </Button>
                </div>
              </div>
              <p v-if="!store.modelRegistry.length" class="py-4 text-center text-muted-foreground">Aucun modèle configuré.</p>
            </div>
          </div>
        </div>
      </details>
    </div>

    <!-- ══ 3. FORMATS ══ -->
    <div v-show="activeTab === 'formats'" class="space-y-4">
      <div class="flex items-center justify-between gap-2">
        <p class="text-xs text-muted-foreground">Choisis les formats actifs, leur style et où chacun est publié.</p>
        <Button size="sm" class="h-7 px-2.5 text-xs" @click="addFormat">
          <PlusIcon class="mr-1 size-3.5" /> Nouveau format
        </Button>
      </div>

      <div v-if="store.formats.length" class="divide-y divide-border/70 border-y border-border/70">
        <div
          v-for="f in store.formats"
          :key="f.id"
          class="space-y-2 py-3 transition-opacity"
          :class="f.actif ? '' : 'opacity-55'"
        >
          <div class="flex items-center gap-2.5">
            <input
              type="color"
              :value="f.couleur"
              class="size-3.5 shrink-0 cursor-pointer rounded-full border-0 bg-transparent p-0"
              title="Couleur du format"
              @input="(e) => { f.couleur = (e.target as HTMLInputElement).value; store.markDirty() }"
            />
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <p class="truncate text-xs font-semibold text-foreground">{{ cleanFormatName(f.nom) }}</p>
                <span class="font-mono text-[10px] text-muted-foreground">{{ f.exemples.length }} ex.</span>
              </div>
              <p v-if="f.description" class="truncate text-[11px] text-muted-foreground">{{ f.description }}</p>
            </div>
            <div class="flex shrink-0 items-center gap-1.5">
              <Switch
                :model-value="f.actif"
                @update:model-value="(v: boolean) => { f.actif = v; store.markDirty() }"
              />
              <Button variant="ghost" size="sm" class="h-7 px-2 text-xs" @click="editingFormat = f">
                Éditer
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button variant="ghost" size="icon-xs" class="size-7 text-muted-foreground">
                    <MoreHorizontalIcon class="size-3.5" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem @select="duplicateFormat(f)">
                    <CopyIcon class="size-3.5" /> Dupliquer
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem variant="destructive" @select="removeFormat(f.id)">
                    <Trash2Icon class="size-3.5" /> Supprimer
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>

          <!-- Pilules de canaux cliquables en 1 clic -->
          <div class="flex flex-wrap items-center gap-1 pl-6">
            <button
              v-for="p in PLATFORMS"
              :key="p.key"
              type="button"
              class="rounded-md border px-2 py-0.5 text-[10px] font-medium cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
              :class="matrixOf(f.id, p.key)
                ? 'border-foreground/30 bg-muted text-foreground'
                : 'border-border/60 bg-transparent text-muted-foreground/60 hover:text-foreground'"
              @click="setMatrix(f.id, p.key, !matrixOf(f.id, p.key))"
            >
              {{ p.shortLabel }}
            </button>
          </div>
        </div>
      </div>

      <div v-else class="rounded-md border border-dashed border-border/70 py-12 text-center">
        <p class="text-xs font-medium">Aucun format</p>
        <p class="mt-1 text-[11px] text-muted-foreground">Crée ton premier format : Alerte, Décryptage, Flash…</p>
        <Button size="sm" class="mt-3" @click="addFormat">Nouveau format</Button>
      </div>
    </div>

    <!-- ══ 4. VISUELS ══ -->
    <div v-show="activeTab === 'visuels'" class="space-y-7">
      <section class="space-y-2">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Réglages d'image</h3>
        <div class="divide-y divide-border/70 border-y border-border/70 text-xs">
          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Génération d'images</p>
              <p class="text-[11px] text-muted-foreground">Active la recherche et la mise en forme des visuels</p>
            </div>
            <Switch
              :model-value="nodeEnabled('media')"
              @update:model-value="(v: boolean) => setNodeEnabled('media', v)"
            />
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <div>
              <p class="font-medium text-foreground">Overlay sombre</p>
              <p class="text-[11px] text-muted-foreground">Assombrit la photo pour garder le texte lisible</p>
            </div>
            <Switch
              :model-value="store.media.overlayEnabled"
              @update:model-value="(v: boolean) => { store.media.overlayEnabled = v; store.markDirty() }"
            />
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium text-foreground">Opacité de l'overlay</span>
            <div class="flex items-center gap-2">
              <Input
                type="number"
                min="10"
                max="90"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.media.overlayOpacity"
                @update:model-value="(v) => { store.media.overlayOpacity = clampNum(v, 10, 90); store.markDirty() }"
              />
              <span class="w-4 text-muted-foreground">%</span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium text-foreground">Zone image 16:9</span>
            <div class="flex items-center gap-2">
              <Input
                type="number"
                min="50"
                max="95"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.media.boxScale169"
                @update:model-value="(v) => { store.media.boxScale169 = clampNum(v, 50, 95); store.markDirty() }"
              />
              <span class="w-4 text-muted-foreground">%</span>
            </div>
          </div>

          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="font-medium text-foreground">Zone image carrée</span>
            <div class="flex items-center gap-2">
              <Input
                type="number"
                min="50"
                max="95"
                class="h-7 w-20 text-right text-xs"
                :model-value="store.media.boxScale11"
                @update:model-value="(v) => { store.media.boxScale11 = clampNum(v, 50, 95); store.markDirty() }"
              />
              <span class="w-4 text-muted-foreground">%</span>
            </div>
          </div>
        </div>
      </section>

      <section class="space-y-2">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Consigne</h3>
        <div class="divide-y divide-border/70 border-y border-border/70">
          <button
            type="button"
            class="flex w-full items-center gap-3 py-2.5 text-left hover:bg-muted/30 px-2 -mx-2 rounded-md transition-colors cursor-pointer"
            @click="editBlock = mediaPrompt"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <span class="text-xs font-medium text-foreground">{{ mediaPrompt.label }}</span>
                <span v-if="mediaPrompt.get() !== mediaPrompt.resetTo" class="rounded bg-muted px-1.5 py-0.5 text-[9px] text-muted-foreground">Modifié</span>
              </div>
              <p class="truncate text-[11px] text-muted-foreground">{{ previewOf(mediaPrompt) }}</p>
            </div>
            <PencilIcon class="size-3.5 shrink-0 text-muted-foreground" />
          </button>
        </div>
      </section>
    </div>

    <!-- Dialog confortable d'édition de prompt -->
    <Dialog :open="!!editBlock" @update:open="(v: boolean) => { if (!v) editBlock = null }">
      <DialogContent class="sm:max-w-3xl">
        <DialogHeader>
          <DialogTitle class="text-sm">{{ editBlock?.label }}</DialogTitle>
          <DialogDescription class="text-xs">{{ editBlock?.help }}</DialogDescription>
        </DialogHeader>
        <div v-if="editBlock" class="space-y-2">
          <Textarea
            :model-value="editBlock.get()"
            class="h-[55vh] text-xs leading-relaxed"
            @update:model-value="(v) => editBlock?.set(String(v))"
          />
          <div class="flex items-center justify-between text-[11px] text-muted-foreground">
            <Button
              v-if="editBlock.resetTo"
              variant="ghost"
              size="xs"
              class="h-6 text-[11px] text-muted-foreground hover:text-destructive"
              @click="editBlock.set(editBlock.resetTo)"
            >
              Remettre par défaut
            </Button>
            <span class="ml-auto font-mono">{{ editBlock.get().length }} caractères</span>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" @click="editBlock = null">Fermer</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Dialog épuré d'édition d'un format (4 champs humains + Technique replié) -->
    <Dialog :open="!!editingFormat" @update:open="(v: boolean) => { if (!v) editingFormat = null }">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle class="text-sm">{{ editingFormat ? cleanFormatName(editingFormat.nom) : '' }}</DialogTitle>
          <DialogDescription class="text-xs">Décris quand utiliser ce format, son style et ses canaux de sortie.</DialogDescription>
        </DialogHeader>
        <div v-if="editingFormat" class="flex max-h-[70vh] flex-col gap-4 overflow-y-auto pr-1 text-xs">
          <div class="grid gap-3 sm:grid-cols-[1fr_auto]">
            <div class="space-y-1">
              <p class="font-medium text-muted-foreground">Nom</p>
              <Input
                class="h-8 text-xs"
                :model-value="editingFormat.nom"
                @update:model-value="(v) => { if (editingFormat) { editingFormat.nom = String(v); store.markDirty() } }"
              />
            </div>
            <div class="space-y-1">
              <p class="font-medium text-muted-foreground">Couleur</p>
              <input
                type="color"
                :value="editingFormat.couleur"
                class="h-8 w-12 cursor-pointer rounded border border-border bg-transparent p-0.5"
                @input="(e) => { if (editingFormat) { editingFormat.couleur = (e.target as HTMLInputElement).value; store.markDirty() } }"
              />
            </div>
          </div>

          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Quand l'utiliser</p>
            <Input
              class="h-8 text-xs"
              placeholder="Ex : info courte et factuelle, événement immédiat…"
              :model-value="editingFormat.description"
              @update:model-value="(v) => { if (editingFormat) { editingFormat.description = String(v); store.markDirty() } }"
            />
          </div>

          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Consigne de style</p>
            <Textarea
              :rows="5"
              class="text-xs leading-relaxed"
              placeholder="Ex : 2 lignes max, brut, factuel, angle critique…"
              :model-value="editingFormat.consigne"
              @update:model-value="(v) => { if (editingFormat) { editingFormat.consigne = String(v); store.markDirty() } }"
            />
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <p class="font-medium text-muted-foreground">Exemples</p>
              <Button variant="outline" size="xs" class="h-6 text-[11px]" @click="addExample(editingFormat)">+ Exemple</Button>
            </div>
            <div v-for="(ex, i) in editingFormat.exemples" :key="i" class="relative">
              <Textarea
                :rows="2"
                class="pr-8 text-xs"
                :placeholder="`Exemple #${i + 1}`"
                :model-value="ex"
                @update:model-value="(v) => { if (editingFormat) { editingFormat.exemples[i] = String(v); store.markDirty() } }"
              />
              <Button
                variant="ghost"
                size="icon-xs"
                class="absolute top-1.5 right-1.5 size-6 text-muted-foreground"
                title="Retirer"
                @click="removeExample(editingFormat, i)"
              >
                <XIcon class="size-3" />
              </Button>
            </div>
            <p v-if="!editingFormat.exemples.length" class="text-[11px] text-muted-foreground italic">Aucun exemple pour l'instant.</p>
          </div>

          <div class="flex flex-wrap items-center gap-x-4 gap-y-2 border-t pt-3">
            <span class="font-medium text-muted-foreground">Canaux de sortie</span>
            <label v-for="p in PLATFORMS" :key="p.key" class="flex cursor-pointer items-center gap-1.5">
              <Switch
                :model-value="matrixOf(editingFormat.id, p.key)"
                @update:model-value="(v: boolean) => { if (editingFormat) setMatrix(editingFormat.id, p.key, v) }"
              />
              <span>{{ p.label }}</span>
            </label>
          </div>

          <details class="border-t pt-3">
            <summary class="cursor-pointer list-none text-xs text-muted-foreground hover:text-foreground select-none">
              Technique (modèle spécifique &amp; schéma JSON)
            </summary>
            <div class="mt-3 space-y-3">
              <div class="flex items-center justify-between gap-4">
                <span class="font-medium text-muted-foreground">Modèle spécifique (optionnel)</span>
                <div class="w-56">
                  <ModelSelect
                    :model-value="modelOf(editingFormat.id)"
                    @update:model-value="setModel(editingFormat.id, $event)"
                  />
                </div>
              </div>
              <div class="space-y-1">
                <div class="flex items-center justify-between">
                  <p class="font-medium text-muted-foreground">Schéma JSON de sortie</p>
                  <span v-if="!isValidJson(editingFormat.schema)" class="text-[10px] text-warning">JSON invalide</span>
                  <span v-else class="text-[10px] text-emerald-400">JSON valide</span>
                </div>
                <Textarea
                  :rows="5"
                  class="font-mono text-[10px]"
                  :model-value="editingFormat.schema"
                  @update:model-value="(v) => { if (editingFormat) { editingFormat.schema = String(v); store.markDirty() } }"
                />
              </div>
            </div>
          </details>
        </div>
        <DialogFooter>
          <span class="mr-auto text-[11px] text-muted-foreground">Sauvegarde automatique</span>
          <Button size="sm" @click="editingFormat = null">Fermer</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- Dialog : ajouter / modifier un modèle IA -->
    <Dialog v-model:open="modelOpen">
      <DialogContent class="sm:max-w-sm">
        <DialogHeader>
          <DialogTitle class="text-sm">{{ modelIndex >= 0 ? 'Modifier le modèle' : 'Ajouter un modèle' }}</DialogTitle>
          <DialogDescription class="text-xs">Nom affiché et identifiant API utilisé par le robot.</DialogDescription>
        </DialogHeader>
        <div class="space-y-3 text-xs">
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Nom affiché</p>
            <Input v-model="modelLabel" placeholder="Gemini Flash…" class="h-8 text-xs" />
          </div>
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">ID API</p>
            <Input v-model="modelValue" placeholder="gemini-3.8-flash…" class="h-8 font-mono text-xs" />
          </div>
          <p v-if="modelError" class="text-xs text-destructive">{{ modelError }}</p>
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" @click="modelOpen = false">Annuler</Button>
          <Button size="sm" :disabled="!modelLabel.trim() || !modelValue.trim()" @click="saveModel">Enregistrer</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { CopyIcon, MoreHorizontalIcon, PencilIcon, PlusIcon, Trash2Icon, XIcon } from '@lucide/vue'
import { Button } from './ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from './ui/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from './ui/dropdown-menu'
import { Input } from './ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'
import { Switch } from './ui/switch'
import { Textarea } from './ui/textarea'
import ModelSelect from './ModelSelect.vue'
import { useConfigStore, type FormatItem } from '../stores/config'
import { usePipelinesStore } from '../stores/pipelines'
import { FACTORY_PROMPTS } from '../stores/factory'

type SettingsTab = 'collecte' | 'redaction' | 'formats' | 'visuels'
const TABS: { key: SettingsTab; label: string }[] = [
  { key: 'collecte', label: 'Collecte & Tri' },
  { key: 'redaction', label: 'Rédaction' },
  { key: 'formats', label: 'Formats' },
  { key: 'visuels', label: 'Visuels' },
]

const store = useConfigStore()
const pipes = usePipelinesStore()
const activeTab = ref<SettingsTab>('collecte')

const activePipeline = computed(() => store.activePipeline ?? store.pipelines[0] ?? null)

function setScheduleOffset(minutes: number) {
  if (Number.isNaN(minutes) || minutes < 0) return
  store.planning.publishOffsetMinutes = minutes
  const p = activePipeline.value
  if (p && pipes.schedules[p.id]) pipes.schedules[p.id].publishOffsetMinutes = minutes
  store.markDirty()
}

onMounted(() => {
  pipes.refresh()
})

const collecteSteps = [
  { type: 'ingestion', title: 'Collecte RSS', desc: 'Lit les sources actives pour ramener les nouveaux articles' },
  { type: 'dedup', title: 'Anti-doublons', desc: 'Regroupe les dépêches proches pour éviter les répétitions' },
  { type: 'orchestrator', title: 'Orchestrateur', desc: 'Sélectionne les sujets prioritaires du cycle' },
  { type: 'research', title: 'Tri automatique', desc: 'Note chaque sujet et filtre le hors-sujet' },
]

function nodeEnabled(type: string) {
  return !!store.atelier.find(x => x.type === type)?.enabled
}
function setNodeEnabled(type: string, v: boolean) {
  const n = store.atelier.find(x => x.type === type)
  if (n) {
    n.enabled = v
    store.markDirty()
  }
}

function clampNum(raw: string | number, min: number, max: number) {
  const n = Number(raw)
  if (Number.isNaN(n)) return min
  return Math.max(min, Math.min(max, n))
}

// ── Prompts éditoriaux ──
interface PromptBlock {
  key: string
  label: string
  help: string
  resetTo: string
  get: () => string
  set: (v: string) => void
}

const setKey = (key: keyof typeof store.ecriture) => (v: string) => {
  ;(store.ecriture as any)[key] = v
  store.markDirty()
}
const getKey = (key: keyof typeof store.ecriture) => () => String((store.ecriture as any)[key] ?? '')

const triPrompts: PromptBlock[] = [
  { key: 'consigneTri', label: 'Ce que le robot garde', help: 'La ligne éditoriale appliquée au tri automatique.', resetTo: FACTORY_PROMPTS.consigneTri, get: getKey('consigneTri'), set: setKey('consigneTri') },
  { key: 'criteresRejet', label: 'Ce que le robot écarte', help: 'Les sujets ignorés d’office lors du tri.', resetTo: FACTORY_PROMPTS.criteresRejet, get: getKey('criteresRejet'), set: setKey('criteresRejet') },
]

const redactionPrompts: PromptBlock[] = [
  { key: 'identite', label: 'Ton du média', help: 'La voix et le positionnement du rédacteur.', resetTo: FACTORY_PROMPTS.identite, get: getKey('identite'), set: setKey('identite') },
  { key: 'mission', label: "Enquête avant d'écrire", help: 'Vérifications demandées avant la rédaction finale.', resetTo: FACTORY_PROMPTS.mission, get: getKey('mission'), set: setKey('mission') },
  { key: 'vocabulaire', label: 'Vocabulaire et formulations', help: 'Expressions à privilégier et tournures à éviter.', resetTo: FACTORY_PROMPTS.vocabulaire, get: getKey('vocabulaire'), set: setKey('vocabulaire') },
  { key: 'consigneGlobale', label: 'Consigne temporaire', help: 'Ajoutée à chaque article (ex : priorité de la semaine).', resetTo: '', get: getKey('consigneGlobale'), set: setKey('consigneGlobale') },
]

const mediaPrompt: PromptBlock = {
  key: 'consignesImages',
  label: "Consignes de choix d'images",
  help: 'Comment le robot sélectionne et recherche les visuels.',
  resetTo: FACTORY_PROMPTS.consignesImages,
  get: getKey('consignesImages'),
  set: setKey('consignesImages'),
}

const editBlock = ref<PromptBlock | null>(null)
const previewOf = (b: PromptBlock) => b.get().trim() || 'Vide (texte par défaut utilisé)'

// ── Formats ──
const PLATFORMS = [
  { key: 'qoe', label: 'Site (qoe.fi)', shortLabel: 'Site' },
  { key: 'discord', label: 'Discord', shortLabel: 'Discord' },
  { key: 'x', label: 'X', shortLabel: 'X' },
  { key: 'bluesky', label: 'Bluesky', shortLabel: 'Bluesky' },
  { key: 'mastodon', label: 'Mastodon', shortLabel: 'Mastodon' },
] as const

function cleanFormatName(raw: string) {
  return raw.replace(/[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}\uFE0F]/gu, '').trim() || raw
}

const editingFormat = ref<FormatItem | null>(null)

function modelOf(formatId: string) {
  return store.ecriture.modeleParFormat[formatId] ?? store.ecriture.modeleRedaction
}
function setModel(formatId: string, v: string) {
  store.ecriture.modeleParFormat[formatId] = v
  store.markDirty()
}
function matrixOf(formatId: string, key: string): boolean {
  const m = store.matrix[formatId]
  if (!m) return key === 'qoe' || key === 'discord'
  return m[key as keyof typeof m] !== false
}
function setMatrix(formatId: string, key: string, v: boolean) {
  if (!store.matrix[formatId]) store.matrix[formatId] = { qoe: true, discord: true, x: false, bluesky: false, mastodon: false }
  ;(store.matrix[formatId] as any)[key] = v
  store.markDirty()
}
function addFormat() {
  const id = 'FORMAT_' + Date.now().toString().slice(-6)
  store.formats.push({
    id,
    nom: 'Nouveau format',
    actif: true,
    couleur: '#3ecf8e',
    description: '',
    consigne: '',
    exemples: [],
    schema: JSON.stringify({
      taxonomie: id,
      geo: 'international | france',
      tags: ['tag1', 'tag2'],
      headline: 'TITRE',
      body: 'Contenu du post.',
      image_search_queries: ['...'],
      metadata: { accent_color: '#3ecf8e' },
    }),
  })
  store.markDirty()
  editingFormat.value = store.formats[store.formats.length - 1]
}
function duplicateFormat(f: FormatItem) {
  store.formats.push({ ...f, id: 'FORMAT_' + Date.now().toString().slice(-6), nom: f.nom + ' (copie)', exemples: [...f.exemples] })
  store.markDirty()
}
function removeFormat(id: string) {
  store.formats = store.formats.filter(f => f.id !== id)
  store.markDirty()
}
function addExample(f: FormatItem) { f.exemples.push(''); store.markDirty() }
function removeExample(f: FormatItem, i: number) { f.exemples.splice(i, 1); store.markDirty() }
function isValidJson(s: string) {
  if (!s.trim()) return true
  try { JSON.parse(s); return true } catch { return false }
}

// ── Registre modèles IA ──
const modelOpen = ref(false)
const modelIndex = ref(-1)
const modelLabel = ref('')
const modelValue = ref('')
const modelError = ref('')

function openNewModel() {
  modelIndex.value = -1
  modelLabel.value = ''
  modelValue.value = ''
  modelError.value = ''
  modelOpen.value = true
}
function openEditModel(i: number) {
  modelIndex.value = i
  modelLabel.value = store.modelRegistry[i].label
  modelValue.value = store.modelRegistry[i].value
  modelError.value = ''
  modelOpen.value = true
}
function saveModel() {
  const l = modelLabel.value.trim()
  const v = modelValue.value.trim()
  if (!l || !v) return
  if (store.modelRegistry.some((m, j) => j !== modelIndex.value && (m.label === l || m.value === v))) {
    modelError.value = 'Nom ou ID API déjà utilisé.'
    return
  }
  if (modelIndex.value >= 0) {
    store.modelRegistry[modelIndex.value].label = l
    store.modelRegistry[modelIndex.value].value = v
  } else {
    store.modelRegistry.push({ label: l, value: v })
  }
  store.markDirty()
  modelOpen.value = false
}
function removeModel(i: number) {
  store.modelRegistry.splice(i, 1)
  store.markDirty()
}
function usedBy(label: string): string[] {
  const roles: string[] = []
  const e = store.ecriture
  if (e.modeleRapide === label) roles.push('Tri')
  if (e.modeleRedaction === label) roles.push('Rédaction')
  if (e.modeleOrchestrateur === label) roles.push('Orchestrateur')
  if (Object.values(e.modeleParFormat).includes(label)) roles.push('Formats')
  return roles
}
</script>
