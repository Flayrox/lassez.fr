<template>
  <div class="mx-auto max-w-3xl space-y-6 pb-20">
    <!-- Barre d'actions compacte -->
    <div class="flex items-center justify-between gap-3">
      <div class="flex items-center gap-2.5 text-xs">
        <span class="size-2 rounded-full" :class="modeDotClass"></span>
        <span class="font-medium text-foreground">lassez.fr</span>
        <span class="text-muted-foreground">{{ modeLabel }}</span>
      </div>
      <div class="flex items-center gap-2">
        <a
          :href="publicSiteUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex h-7 items-center gap-1 rounded-md px-2 text-xs text-muted-foreground transition-colors hover:bg-muted/60 hover:text-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
        >
          <span>Ouvrir</span>
          <ExternalLinkIcon class="size-3" />
        </a>
        <Button size="sm" :disabled="saving || !dirty" @click="save">
          {{ saving ? 'Enregistrement…' : 'Enregistrer' }}
        </Button>
      </div>
    </div>

    <div v-if="loadError" class="rounded-md border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive">
      {{ loadError }}
    </div>

    <!-- Onglets underline plats -->
    <div class="flex items-center gap-5 overflow-x-auto border-b text-xs font-medium">
      <button
        v-for="t in SITE_TABS"
        :key="t.key"
        type="button"
        class="relative inline-flex items-center gap-1.5 rounded-t-sm pb-2.5 whitespace-nowrap cursor-pointer transition-colors focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
        :class="activeTab === t.key ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
        @click="activeTab = t.key"
      >
        <span>{{ t.label }}</span>
        <span
          v-if="t.key === 'legal' && missingLegalFields.length > 0"
          class="size-1.5 rounded-full bg-amber-400"
          :title="`${missingLegalFields.length} champ(s) essentiel(s) manquant(s)`"
        ></span>
        <span v-if="activeTab === t.key" class="absolute inset-x-0 bottom-0 h-[2px] rounded-t bg-foreground"></span>
      </button>
    </div>

    <!-- ═══ 1. ACCUEIL & MENU ═══ -->
    <div v-show="activeTab === 'home'" class="space-y-8">
      <!-- Menu du header -->
      <section class="space-y-3">
        <div class="flex items-center justify-between gap-2">
          <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Menu du haut</h2>
          <div class="flex items-center gap-1">
            <Button variant="ghost" size="sm" @click="importCatalogNav">Importer</Button>
            <Button variant="ghost" size="sm" @click="resetNavAuto">Auto</Button>
            <Button variant="outline" size="sm" @click="addNavItem">+ Lien</Button>
          </div>
        </div>

        <!-- Mini aperçu papier -->
        <div class="flex flex-wrap items-center justify-between gap-3 rounded-md bg-[#FAF9F6] px-4 py-2.5 text-[#0B0B0D]">
          <span class="text-sm font-black tracking-tight select-none"><span class="text-[#FF1E00]">’</span>lassez</span>
          <div class="flex flex-wrap items-center gap-3.5 text-[11px] font-semibold">
            <span v-for="p in previewNavItems" :key="p.key" class="inline-flex items-center gap-1">
              <span v-if="p.highlighted && !p.badge" class="size-1.5 rounded-full bg-[#FF1E00]"></span>
              <span>{{ p.label }}</span>
              <span v-if="p.highlighted && p.badge" class="bg-[#FF1E00] px-1 py-0.5 text-[8px] font-bold uppercase leading-none text-[#FAF9F6]">{{ p.badge }}</span>
            </span>
          </div>
        </div>

        <!-- Lignes plates -->
        <div v-if="headerNav.length > 0" class="divide-y divide-border/60 border-y border-border/60">
          <div
            v-for="(item, idx) in headerNav"
            :key="item.id + '-' + idx"
            class="flex flex-wrap items-center gap-2 py-2"
          >
            <div class="flex items-center">
              <button type="button" class="p-1 text-muted-foreground hover:text-foreground disabled:opacity-30 cursor-pointer" :disabled="idx === 0" title="Monter" @click="moveNav(idx, -1)">
                <ArrowUpIcon class="size-3.5" />
              </button>
              <button type="button" class="p-1 text-muted-foreground hover:text-foreground disabled:opacity-30 cursor-pointer" :disabled="idx === headerNav.length - 1" title="Descendre" @click="moveNav(idx, 1)">
                <ArrowDownIcon class="size-3.5" />
              </button>
            </div>
            <Switch v-model="item.enabled" class="scale-90" />
            <Input v-model="item.label" class="h-7 w-32 sm:w-36 text-xs" placeholder="Libellé" />
            <Input v-model="item.href" class="h-7 flex-1 min-w-[120px] font-mono text-xs" placeholder="/politique" />
            <button
              type="button"
              class="inline-flex h-7 w-7 items-center justify-center rounded-md transition-colors cursor-pointer"
              :class="item.highlighted ? 'text-amber-400 bg-amber-400/10' : 'text-muted-foreground hover:text-foreground'"
              title="Mettre à la une"
              @click="item.highlighted = !item.highlighted"
            >
              <StarIcon class="size-3.5" :fill="item.highlighted ? 'currentColor' : 'none'" />
            </button>
            <Input v-if="item.highlighted" v-model="item.badge" class="h-7 w-20 text-xs" placeholder="Badge" />
            <button type="button" class="p-1 text-muted-foreground hover:text-destructive cursor-pointer" title="Supprimer" @click="removeNavItem(idx)">
              <XIcon class="size-3.5" />
            </button>
          </div>
        </div>
        <p v-else class="text-xs text-muted-foreground">
          Automatique (rubriques qoe.fi). Clique sur <span class="text-foreground font-medium">Importer</span> pour modifier l’ordre.
        </p>
      </section>

      <!-- À la Une -->
      <section class="space-y-1">
        <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground pb-1">À la Une</h2>
        <div class="divide-y divide-border/60 border-y border-border/60">
          <!-- Catégorie prioritaire -->
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Catégorie prioritaire</span>
            <Select
              v-if="catalog.categories.length > 0"
              :model-value="form.featuredCategorySlug || NONE_VALUE"
              @update:model-value="(v) => { form.featuredCategorySlug = v === NONE_VALUE ? '' : String(v ?? '') }"
            >
              <SelectTrigger class="h-8 w-52 text-xs">
                <SelectValue placeholder="Aucune" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem :value="NONE_VALUE">Aucune</SelectItem>
                <SelectItem v-for="c in catalog.categories" :key="c.slug" :value="c.slug">{{ c.name }}</SelectItem>
              </SelectContent>
            </Select>
            <Input v-else v-model="form.featuredCategorySlug" class="h-8 w-52 font-mono text-xs" placeholder="politique" />
          </div>

          <!-- Articles épinglés -->
          <div class="py-3 space-y-2.5">
            <div class="flex items-center justify-between gap-4">
              <span class="text-xs font-medium">Articles épinglés ({{ featuredSlugsList.length }}/3)</span>
              <Select
                v-if="catalog.articles.length > 0 && featuredSlugsList.length < 3"
                model-value=""
                @update:model-value="(v) => addFeaturedSlug(String(v ?? ''))"
              >
                <SelectTrigger class="h-8 w-52 text-xs">
                  <SelectValue placeholder="+ Épingler un article…" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem
                    v-for="art in availableFeaturedArticles"
                    :key="art.slug"
                    :value="art.slug"
                  >
                    {{ shortTitle(art.title) }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <Input v-else-if="catalog.articles.length === 0" v-model="featuredSlugsFallback" class="h-8 w-52 font-mono text-xs" placeholder="slug-1, slug-2" />
            </div>

            <div v-if="featuredSlugsList.length > 0" class="flex flex-wrap gap-1.5">
              <span
                v-for="(slug, i) in featuredSlugsList"
                :key="slug"
                class="inline-flex items-center gap-1.5 rounded-md bg-muted px-2.5 py-1 text-[11px] font-medium"
              >
                <span class="text-muted-foreground tabular-nums">{{ i + 1 }}.</span>
                <span class="max-w-[260px] truncate">{{ articleTitleOf(slug) }}</span>
                <button type="button" class="text-muted-foreground hover:text-foreground cursor-pointer" @click="removeFeaturedSlug(slug)">
                  <XIcon class="size-3" />
                </button>
              </span>
            </div>
          </div>

          <!-- Encadré Soutenir sur la Une -->
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Encadré « Soutenir » à droite du carrousel</span>
            <Switch v-model="support.showHomeSupportCard" />
          </div>
        </div>
      </section>
    </div>

    <!-- ═══ 2. SOUTENIR & RÉSEAUX ═══ -->
    <div v-show="activeTab === 'support'" class="space-y-8">
      <!-- Page /soutenir -->
      <section class="space-y-1">
        <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground pb-1">Page /soutenir</h2>
        <div class="divide-y divide-border/60 border-y border-border/60">
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Mode</span>
            <Select v-model="support.mode">
              <SelectTrigger class="h-8 w-56 text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="communaute">Communauté &amp; réseaux</SelectItem>
                <SelectItem value="qoe_tiers">Abonnements Stripe qoe.fi</SelectItem>
                <SelectItem value="campagne">Campagne externe</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Titre</span>
            <Input v-model="support.headline" class="h-8 w-full max-w-sm text-xs" />
          </div>

          <div class="flex flex-wrap items-center justify-between gap-3 py-3">
            <span class="text-xs font-medium">Blocs affichés</span>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="blk in SUPPORT_BLOCK_OPTIONS"
                :key="blk.key"
                type="button"
                class="rounded-md border px-2.5 py-1 text-[11px] font-medium cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
                :class="support[blk.key] ? 'border-foreground/40 bg-foreground text-background' : 'border-border text-muted-foreground hover:text-foreground'"
                @click="support[blk.key] = !support[blk.key]"
              >
                {{ blk.label }}
              </button>
            </div>
          </div>
        </div>

        <details class="group pt-2">
          <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground py-1 inline-flex items-center gap-1">
            <ChevronRightIcon class="size-3.5 transition-transform group-open:rotate-90" />
            <span>Textes &amp; campagne</span>
          </summary>
          <div class="mt-2 space-y-3 border-l-2 border-border pl-4 py-1">
            <div class="grid gap-3 sm:grid-cols-2">
              <div class="space-y-1">
                <Label class="text-[11px] text-muted-foreground">Surtitre</Label>
                <Input v-model="support.eyebrow" class="h-8 text-xs" />
              </div>
              <div v-if="support.mode === 'campagne'" class="space-y-1">
                <Label class="text-[11px] text-muted-foreground">Bouton campagne</Label>
                <Input v-model="support.campaignCtaLabel" class="h-8 text-xs" placeholder="Participer" />
              </div>
            </div>
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">Introduction</Label>
              <Textarea v-model="support.intro" :rows="2" class="text-xs" />
            </div>
            <div v-if="support.mode === 'campagne'" class="grid gap-3 sm:grid-cols-2">
              <div class="space-y-1">
                <Label class="text-[11px] text-muted-foreground">Lien campagne</Label>
                <Input v-model="support.campaignUrl" class="h-8 font-mono text-xs" placeholder="https://..." />
              </div>
              <div class="space-y-1">
                <Label class="text-[11px] text-muted-foreground">Note courte</Label>
                <Input v-model="support.campaignNote" class="h-8 text-xs" />
              </div>
            </div>
          </div>
        </details>
      </section>

      <!-- Réseaux sociaux -->
      <section class="space-y-2">
        <div class="flex items-center justify-between">
          <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Réseaux sociaux</h2>
          <Button variant="outline" size="sm" @click="addSocial">+ Ajouter</Button>
        </div>
        <div class="divide-y divide-border/60 border-y border-border/60">
          <div
            v-for="(social, idx) in socials"
            :key="social.id + '-' + idx"
            class="flex flex-wrap items-center gap-2 py-2"
          >
            <Switch v-model="social.enabled" class="scale-90" />
            <Input v-model="social.label" class="h-7 w-28 text-xs" placeholder="Nom" :disabled="!isCustomSocial(social.id)" />
            <Input v-model="social.url" class="h-7 flex-1 min-w-[160px] font-mono text-xs" placeholder="https://..." />
            <Input v-model="social.handle" class="h-7 w-28 text-xs" placeholder="@handle" />
            <button v-if="isCustomSocial(social.id)" type="button" class="p-1 text-muted-foreground hover:text-destructive cursor-pointer" @click="removeSocial(idx)">
              <XIcon class="size-3.5" />
            </button>
            <span v-else class="w-5"></span>
          </div>
        </div>
      </section>

      <!-- Dossier Élections (replié) -->
      <details class="group border-t border-border/60 pt-4">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground inline-flex items-center gap-1.5">
          <ChevronRightIcon class="size-3.5 transition-transform group-open:rotate-90" />
          <span>Dossier Élections (/elections)</span>
        </summary>
        <div class="mt-4 divide-y divide-border/60 border-y border-border/60">
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="text-xs font-medium">Actif</span>
            <Switch v-model="elections.enabled" />
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="text-xs font-medium">Titre</span>
            <Input v-model="elections.title" class="h-8 w-full max-w-xs text-xs" />
          </div>
          <div class="flex items-center justify-between gap-4 py-2.5">
            <span class="text-xs font-medium">Mots-clés auto</span>
            <Input v-model="electionsKeywordsText" class="h-8 w-full max-w-xs text-xs" placeholder="municipales, élection" />
          </div>
          <div class="py-2.5 space-y-2">
            <div class="flex items-center justify-between gap-4">
              <span class="text-xs font-medium">Articles épinglés</span>
              <Select
                v-if="catalog.articles.length > 0"
                model-value=""
                @update:model-value="(v) => addElectionSlug(String(v ?? ''))"
              >
                <SelectTrigger class="h-8 w-52 text-xs">
                  <SelectValue placeholder="+ Épingler…" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="art in availableElectionArticles" :key="'el-' + art.slug" :value="art.slug">
                    {{ shortTitle(art.title) }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <Input v-else v-model="electionsPinnedFallback" class="h-8 w-52 font-mono text-xs" placeholder="slug-1, slug-2" />
            </div>
            <div v-if="electionsPinnedList.length > 0" class="flex flex-wrap gap-1.5">
              <span v-for="slug in electionsPinnedList" :key="slug" class="inline-flex items-center gap-1 rounded-md bg-muted px-2 py-0.5 text-[11px]">
                <span class="max-w-[220px] truncate">{{ articleTitleOf(slug) }}</span>
                <button type="button" class="cursor-pointer" @click="removeElectionSlug(slug)"><XIcon class="size-3" /></button>
              </span>
            </div>
          </div>
          <div class="py-2.5 space-y-2">
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium">Raccourcis</span>
              <Button variant="ghost" size="sm" @click="addElectionLink">+ Lien</Button>
            </div>
            <div v-for="(lnk, idx) in elections.featuredLinks" :key="idx" class="flex items-center gap-2">
              <Input v-model="lnk.label" class="h-7 w-36 text-xs" placeholder="Municipales 2026" />
              <Input v-model="lnk.href" class="h-7 flex-1 font-mono text-xs" placeholder="/elections/municipales-2026" />
              <Input v-model="lnk.badge" class="h-7 w-20 text-xs" placeholder="Badge" />
              <button type="button" class="p-1 text-muted-foreground hover:text-destructive cursor-pointer" @click="removeElectionLink(idx)">
                <XIcon class="size-3.5" />
              </button>
            </div>
          </div>
        </div>
      </details>
    </div>

    <!-- ═══ 3. MAINTENANCE ═══ -->
    <div v-show="activeTab === 'maintenance'" class="space-y-4">
      <div class="divide-y divide-border/60 border-y border-border/60">
        <div class="flex items-center justify-between gap-4 py-3">
          <span class="text-xs font-medium">État du site</span>
          <Select v-model="form.mode">
            <SelectTrigger class="h-8 w-52 text-xs">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="normal">En ligne</SelectItem>
              <SelectItem value="degrade">Mode allégé</SelectItem>
              <SelectItem value="maintenance">Maintenance</SelectItem>
              <SelectItem value="incident">Incident</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="py-3 space-y-2.5">
          <div class="flex items-center justify-between gap-4">
            <span class="text-xs font-medium">Bandeau d’info en haut du site</span>
            <Switch v-model="form.bannerEnabled" />
          </div>
          <div v-if="form.bannerEnabled" class="flex flex-wrap items-center gap-2">
            <Input v-model="form.bannerText" class="h-8 flex-1 min-w-[200px] text-xs" placeholder="Message court…" />
            <Select v-model="form.bannerLevel">
              <SelectTrigger class="h-8 w-28 text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="info">Discret</SelectItem>
                <SelectItem value="alerte">Rouge</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3 py-3">
          <span class="text-xs font-medium">Pages coupées</span>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="svc in SERVICE_OPTIONS"
              :key="svc.key"
              type="button"
              class="rounded-md border px-2.5 py-1 text-[11px] font-medium cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
              :class="form.disabledServices.includes(svc.key) ? 'border-destructive/50 bg-destructive/15 text-destructive' : 'border-border text-muted-foreground hover:text-foreground'"
              @click="toggleService(svc.key, !form.disabledServices.includes(svc.key))"
            >
              {{ svc.label }}
            </button>
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3 py-3">
          <span class="text-xs font-medium">Rubriques coupées</span>
          <div v-if="catalog.categories.length > 0" class="flex flex-wrap gap-1.5">
            <button
              v-for="c in catalog.categories"
              :key="c.slug"
              type="button"
              class="rounded-md border px-2.5 py-1 text-[11px] font-medium cursor-pointer transition-all duration-150 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
              :class="disabledCategoriesList.includes(c.slug) ? 'border-destructive/50 bg-destructive/15 text-destructive' : 'border-border text-muted-foreground hover:text-foreground'"
              @click="toggleDisabledCategory(c.slug)"
            >
              {{ c.name }}
            </button>
          </div>
          <Input v-else v-model="disabledCategoriesFallback" class="h-8 w-52 font-mono text-xs" placeholder="politique, societe" />
        </div>
      </div>

      <details class="group pt-1">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground inline-flex items-center gap-1">
          <ChevronRightIcon class="size-3.5 transition-transform group-open:rotate-90" />
          <span>Message &amp; horaires</span>
        </summary>
        <div class="mt-3 space-y-3 border-l-2 border-border pl-4">
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">Heure de retour estimée</Label>
            <Input v-model="form.windowLabel" class="h-8 max-w-xs text-xs" />
          </div>
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">Message maintenance</Label>
            <Textarea v-model="form.message" :rows="2" class="text-xs" />
          </div>
          <div v-if="form.bannerEnabled" class="grid gap-3 sm:grid-cols-2">
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">Début bandeau (ISO)</Label>
              <Input v-model="form.bannerStartsAt" class="h-8 font-mono text-xs" placeholder="2026-12-20T01:00:00Z" />
            </div>
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">Fin bandeau (ISO)</Label>
              <Input v-model="form.bannerEndsAt" class="h-8 font-mono text-xs" placeholder="2026-12-20T04:00:00Z" />
            </div>
          </div>
        </div>
      </details>
    </div>

    <!-- ═══ 4. MENTIONS LÉGALES (LCEN) ═══ -->
    <div v-show="activeTab === 'legal'" class="space-y-8">
      <section class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3 border-b border-border/60 pb-3">
          <div>
            <h2 class="text-xs font-semibold text-foreground">Mentions légales (LCEN)</h2>
            <p class="mt-0.5 text-[11px] text-muted-foreground">
              Informations publiées automatiquement sur <span class="font-mono text-foreground/80">/mentions-legales</span>.
            </p>
          </div>
          <span
            class="inline-flex h-6 items-center gap-1.5 rounded-md border px-2 text-[11px] font-medium"
            :class="missingLegalFields.length === 0
              ? 'border-emerald-500/35 bg-emerald-500/10 text-emerald-400'
              : 'border-amber-500/35 bg-amber-500/10 text-amber-400'"
            :title="missingLegalFields.length > 0 ? `Manquants : ${missingLegalFields.map((f) => f.label).join(', ')}` : 'Toutes les mentions essentielles sont renseignées'"
          >
            <span class="size-1.5 rounded-full" :class="missingLegalFields.length === 0 ? 'bg-emerald-500' : 'bg-amber-400'"></span>
            <span v-if="missingLegalFields.length === 0">{{ REQUIRED_LEGAL_FIELDS.length }}/{{ REQUIRED_LEGAL_FIELDS.length }} essentiels renseignés</span>
            <span v-else>{{ missingLegalFields.length }} champ{{ missingLegalFields.length > 1 ? 's' : '' }} manquant{{ missingLegalFields.length > 1 ? 's' : '' }}</span>
          </span>
        </div>

        <p v-if="missingLegalFields.length > 0" class="text-[11px] text-amber-400/90">
          À compléter avant mise en ligne : {{ missingLegalFields.map((f) => f.label).join(', ') }}.
        </p>
      </section>

      <!-- Éditeur -->
      <section class="space-y-3">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Éditeur</h3>
        <div class="grid gap-3 border-y border-border/60 py-4 sm:grid-cols-2">
          <div class="space-y-1">
            <Label for="legal-site-name" class="text-[11px] text-muted-foreground">Nom du média</Label>
            <Input id="legal-site-name" v-model="legal.siteName" class="h-8 text-xs" placeholder="L’Assez" />
          </div>
          <div class="space-y-1">
            <Label for="legal-domain" class="text-[11px] text-muted-foreground">Domaine</Label>
            <Input id="legal-domain" v-model="legal.domain" class="h-8 font-mono text-xs" placeholder="lassez.fr" />
          </div>
          <div class="space-y-1">
            <Label for="legal-form" class="text-[11px] text-muted-foreground">
              Statut juridique <span class="text-amber-400">*</span>
            </Label>
            <Input id="legal-form" v-model="legal.legalForm" class="h-8 text-xs" placeholder="Association loi 1901, SAS, auto-entreprise…" />
          </div>
          <div class="space-y-1">
            <Label for="legal-reg" class="text-[11px] text-muted-foreground">SIREN / SIRET / RNA</Label>
            <Input id="legal-reg" v-model="legal.registrationNumber" class="h-8 font-mono text-xs" placeholder="Ex : W751234567" />
          </div>
          <div class="space-y-1">
            <Label for="legal-director" class="text-[11px] text-muted-foreground">
              Directeur de publication <span class="text-amber-400">*</span>
            </Label>
            <Input id="legal-director" v-model="legal.publicationDirector" class="h-8 text-xs" placeholder="Prénom Nom" />
          </div>
          <div class="space-y-1">
            <Label for="legal-editorial-email" class="text-[11px] text-muted-foreground">Email de la rédaction</Label>
            <Input id="legal-editorial-email" v-model="legal.editorialEmail" type="email" class="h-8 font-mono text-xs" placeholder="redaction@lassez.fr" />
          </div>
        </div>
      </section>

      <!-- Hébergeur -->
      <section class="space-y-3">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Hébergeur</h3>
        <div class="grid gap-3 border-y border-border/60 py-4 sm:grid-cols-2">
          <div class="space-y-1">
            <Label for="legal-host-name" class="text-[11px] text-muted-foreground">
              Nom de l’hébergeur <span class="text-amber-400">*</span>
            </Label>
            <Input id="legal-host-name" v-model="legal.hostName" class="h-8 text-xs" placeholder="Ex : OVHcloud, Scaleway, Hetzner" />
          </div>
          <div class="space-y-1">
            <Label for="legal-host-phone" class="text-[11px] text-muted-foreground">Téléphone de l’hébergeur</Label>
            <Input id="legal-host-phone" v-model="legal.hostPhone" type="tel" class="h-8 font-mono text-xs" placeholder="+33 …" />
          </div>
          <div class="space-y-1 sm:col-span-2">
            <Label for="legal-host-address" class="text-[11px] text-muted-foreground">
              Adresse de l’hébergeur <span class="text-amber-400">*</span>
            </Label>
            <Input id="legal-host-address" v-model="legal.hostAddress" class="h-8 text-xs" placeholder="2 rue Kellermann, 59100 Roubaix, France" />
          </div>
        </div>
      </section>

      <!-- RGPD & note complémentaire -->
      <section class="space-y-3">
        <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">RGPD &amp; note complémentaire</h3>
        <div class="grid gap-3 border-y border-border/60 py-4 sm:grid-cols-2">
          <div class="space-y-1 sm:col-span-2">
            <Label for="legal-rgpd-email" class="text-[11px] text-muted-foreground">Contact données personnelles (RGPD)</Label>
            <Input id="legal-rgpd-email" v-model="legal.rgpdEmail" type="email" class="h-8 max-w-sm font-mono text-xs" placeholder="redaction@lassez.fr" />
          </div>
          <div class="space-y-1 sm:col-span-2">
            <Label for="legal-extra" class="text-[11px] text-muted-foreground">Mention complémentaire</Label>
            <Textarea
              id="legal-extra"
              v-model="legal.extraNotice"
              :rows="3"
              class="text-xs leading-relaxed"
              placeholder="Précision libre affichée en bas de la page Mentions légales (CPPAP, médiation, crédits…)"
            />
          </div>
        </div>
      </section>
    </div>

    <!-- Barre flottante sticky uniquement si modifié -->
    <Transition name="fadebar">
      <div
        v-if="dirty"
        class="fixed bottom-5 left-1/2 z-50 flex -translate-x-1/2 items-center gap-2.5 rounded-md border border-border bg-card/95 px-3.5 py-2 shadow-xl backdrop-blur"
      >
        <span class="text-xs text-muted-foreground">Non enregistré</span>
        <Button variant="ghost" size="sm" :disabled="saving" @click="load">Annuler</Button>
        <Button size="sm" :disabled="saving" @click="save">
          {{ saving ? '…' : 'Enregistrer' }}
        </Button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import { ArrowDownIcon, ArrowUpIcon, ChevronRightIcon, ExternalLinkIcon, StarIcon, XIcon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { api } from '../lib/api'
import {
  DEFAULT_LEGAL_CONFIG,
  REQUIRED_LEGAL_FIELDS,
  getMissingLegalFields,
  normalizeLegalConfig,
  trimLegalConfig,
  useSiteSettingsStore,
  type LegalConfig,
} from '../stores/siteSettings'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { Label } from '../components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Switch } from '../components/ui/switch'
import { Textarea } from '../components/ui/textarea'

const NONE_VALUE = '__none__'

const SITE_TABS = [
  { key: 'home', label: 'Accueil & Menu' },
  { key: 'support', label: 'Soutenir & Réseaux' },
  { key: 'maintenance', label: 'Maintenance' },
  { key: 'legal', label: 'Mentions légales' },
] as const

interface SocialLink { id: string; label: string; handle: string; url: string; enabled: boolean; description?: string }
interface HeaderNavItem { id: string; label: string; href: string; enabled: boolean; highlighted: boolean; badge?: string }
interface ElectionsLink { label: string; href: string; badge?: string }
interface CatalogCategory { slug: string; name: string }
interface CatalogArticle { slug: string; title: string; categorySlug: string; createdAt: string }

const DEFAULT_SOCIAL_IDS = new Set(['qoefi', 'instagram', 'bluesky', 'x', 'tiktok', 'youtube', 'discord'])

const SUPPORT_BLOCK_OPTIONS = [
  { key: 'showSocials', label: 'Réseaux' },
  { key: 'showNewsletter', label: 'Newsletter' },
  { key: 'showShareBlock', label: 'Partage' },
  { key: 'showBudget', label: 'Budget' },
  { key: 'showFaq', label: 'FAQ' },
] as const

const SERVICE_OPTIONS = [
  { key: 'search', label: 'Recherche' },
  { key: 'soutenir', label: 'Soutenir' },
  { key: 'podcasts', label: 'Podcasts' },
  { key: 'comprendre', label: 'Comprendre' },
]

const siteSettings = useSiteSettingsStore()
const activeTab = ref<'home' | 'support' | 'maintenance' | 'legal'>('home')
const saving = ref(false)
const loadError = ref<string | null>(null)
const disabledCategoriesList = ref<string[]>([])
const disabledCategoriesFallback = ref('')
const featuredSlugsList = ref<string[]>([])
const featuredSlugsFallback = ref('')
const electionsKeywordsText = ref('')
const electionsPinnedList = ref<string[]>([])
const electionsPinnedFallback = ref('')
const socials = ref<SocialLink[]>([])
const headerNav = ref<HeaderNavItem[]>([])
const baselineJson = ref('')

const catalog = reactive({
  categories: [] as CatalogCategory[],
  articles: [] as CatalogArticle[],
})

const publicSiteUrl = computed(() =>
  typeof window !== 'undefined' && window.location.hostname.endsWith('.test')
    ? 'https://lassez.test'
    : 'https://lassez.fr'
)

const form = reactive({
  mode: 'normal' as 'normal' | 'degrade' | 'maintenance' | 'incident',
  message: '',
  windowLabel: '',
  disabledServices: [] as string[],
  featuredCategorySlug: '',
  bannerEnabled: false,
  bannerText: '',
  bannerLevel: 'info' as 'info' | 'alerte',
  bannerStartsAt: '',
  bannerEndsAt: '',
})

const support = reactive({
  mode: 'communaute' as 'communaute' | 'qoe_tiers' | 'campagne',
  eyebrow: 'Rejoindre L’Assez',
  headline: 'Un journal indépendant, ça se porte ensemble.',
  intro: '',
  showHomeSupportCard: true,
  showSocials: true,
  showNewsletter: true,
  showShareBlock: true,
  showBudget: false,
  showFaq: true,
  campaignCtaLabel: '',
  campaignUrl: '',
  campaignNote: '',
})

const elections = reactive({
  enabled: true,
  title: 'Élections & Municipales',
  subtitle: 'Suivi des campagnes, résultats locaux et décryptages électoraux.',
  featuredLinks: [] as ElectionsLink[],
})

const legal = reactive<LegalConfig>({ ...DEFAULT_LEGAL_CONFIG })
const missingLegalFields = computed(() => getMissingLegalFields(legal))

const availableFeaturedArticles = computed(() =>
  catalog.articles.filter((a) => !featuredSlugsList.value.includes(a.slug))
)
const availableElectionArticles = computed(() =>
  catalog.articles.filter((a) => !electionsPinnedList.value.includes(a.slug))
)

const previewNavItems = computed(() => {
  const custom = headerNav.value.filter((item) => item.enabled && item.label.trim())
  if (custom.length > 0) {
    return custom.map((i, idx) => ({
      key: `${i.id}-${idx}`,
      label: i.label.trim(),
      highlighted: i.highlighted,
      badge: i.badge?.trim() || '',
    }))
  }
  return [
    { key: 'home', label: 'À la une', highlighted: false, badge: '' },
    ...catalog.categories.slice(0, 5).map((c) => ({ key: c.slug, label: c.name, highlighted: false, badge: '' })),
    { key: 'podcasts', label: 'Podcasts', highlighted: false, badge: '' },
  ]
})

function shortTitle(t: string) {
  return t.length > 52 ? `${t.slice(0, 50).trimEnd()}…` : t
}
function articleTitleOf(slug: string) {
  return catalog.articles.find((a) => a.slug === slug)?.title ?? slug
}
function splitCsv(raw: string): string[] {
  return raw.split(',').map((s) => s.trim()).filter(Boolean)
}

function buildPayload() {
  const featured = catalog.articles.length > 0 ? featuredSlugsList.value.slice(0, 3) : splitCsv(featuredSlugsFallback.value).slice(0, 3)
  const disabledCats = catalog.categories.length > 0 ? disabledCategoriesList.value : splitCsv(disabledCategoriesFallback.value)
  const pinnedElections = catalog.articles.length > 0 ? electionsPinnedList.value : splitCsv(electionsPinnedFallback.value)

  const payload: Record<string, unknown> = {
    mode: form.mode,
    message: form.message,
    windowLabel: form.windowLabel,
    disabledServices: [...form.disabledServices],
    disabledCategories: [...disabledCats],
    featuredSlugs: [...featured],
    featuredCategorySlug: form.featuredCategorySlug.trim().toLowerCase(),
    headerNav: headerNav.value.map((item) => ({
      id: item.id,
      label: item.label.trim(),
      href: item.href.trim(),
      enabled: Boolean(item.enabled),
      highlighted: Boolean(item.highlighted),
      badge: item.badge?.trim() || '',
    })),
    elections: {
      enabled: Boolean(elections.enabled),
      title: elections.title.trim(),
      subtitle: elections.subtitle.trim(),
      keywords: splitCsv(electionsKeywordsText.value),
      pinnedSlugs: [...pinnedElections],
      featuredLinks: elections.featuredLinks.map((lnk) => ({
        label: lnk.label.trim(),
        href: lnk.href.trim(),
        badge: lnk.badge?.trim() || '',
      })),
    },
    socials: socials.value.map((s) => ({
      id: s.id,
      label: s.label.trim(),
      handle: s.handle.trim(),
      url: s.url.trim(),
      enabled: Boolean(s.enabled),
      description: s.description?.trim() || '',
    })),
    support: {
      mode: support.mode,
      eyebrow: support.eyebrow.trim(),
      headline: support.headline.trim(),
      intro: support.intro.trim(),
      showHomeSupportCard: Boolean(support.showHomeSupportCard),
      showSocials: Boolean(support.showSocials),
      showNewsletter: Boolean(support.showNewsletter),
      showShareBlock: Boolean(support.showShareBlock),
      showBudget: Boolean(support.showBudget),
      showFaq: Boolean(support.showFaq),
      campaignCtaLabel: support.campaignCtaLabel.trim(),
      campaignUrl: support.campaignUrl.trim(),
      campaignNote: support.campaignNote.trim(),
    },
    legal: trimLegalConfig(legal),
  }
  if (form.bannerEnabled) {
    payload.banner = {
      enabled: true,
      text: form.bannerText,
      level: form.bannerLevel,
      startsAt: form.bannerStartsAt,
      endsAt: form.bannerEndsAt,
    }
  } else {
    payload.clearBanner = true
  }
  return payload
}

const dirty = computed(() => Boolean(baselineJson.value) && JSON.stringify(buildPayload()) !== baselineJson.value)
const modeLabel = computed(() => ({ maintenance: 'Maintenance', incident: 'Incident', degrade: 'Mode allégé', normal: 'En ligne' }[form.mode]))
const modeDotClass = computed(() => (form.mode === 'incident' ? 'bg-destructive' : form.mode === 'normal' ? 'bg-emerald-500' : 'bg-warning'))

function toggleService(key: string, enabled: boolean) {
  const set = new Set(form.disabledServices)
  if (enabled) set.add(key); else set.delete(key)
  form.disabledServices = Array.from(set)
}
function toggleDisabledCategory(slug: string) {
  const i = disabledCategoriesList.value.indexOf(slug)
  if (i >= 0) disabledCategoriesList.value.splice(i, 1); else disabledCategoriesList.value.push(slug)
}
function addFeaturedSlug(slug: string) {
  if (!slug || featuredSlugsList.value.includes(slug) || featuredSlugsList.value.length >= 3) return
  featuredSlugsList.value.push(slug)
}
function removeFeaturedSlug(slug: string) {
  featuredSlugsList.value = featuredSlugsList.value.filter((s) => s !== slug)
}
function addElectionSlug(slug: string) {
  if (!slug || electionsPinnedList.value.includes(slug)) return
  electionsPinnedList.value.push(slug)
}
function removeElectionSlug(slug: string) {
  electionsPinnedList.value = electionsPinnedList.value.filter((s) => s !== slug)
}
function isCustomSocial(id: string) { return !DEFAULT_SOCIAL_IDS.has(id) }
function addSocial() { socials.value.push({ id: `custom-${Date.now()}`, label: '', handle: '', url: '', enabled: true, description: '' }) }
function removeSocial(index: number) { socials.value.splice(index, 1) }

function importCatalogNav() {
  const catItems: HeaderNavItem[] = catalog.categories.length > 0
    ? catalog.categories.slice(0, 6).map((c) => ({ id: c.slug, label: c.name, href: `/${c.slug}`, enabled: true, highlighted: false, badge: '' }))
    : [
        { id: 'politique', label: 'Politique', href: '/politique', enabled: true, highlighted: false, badge: '' },
        { id: 'societe', label: 'Société', href: '/societe', enabled: true, highlighted: false, badge: '' },
        { id: 'enquetes', label: 'Enquêtes', href: '/enquetes', enabled: true, highlighted: false, badge: '' },
      ]
  headerNav.value = [
    { id: 'home', label: 'À la une', href: '/', enabled: true, highlighted: false, badge: '' },
    ...catItems,
    { id: 'elections', label: 'Élections', href: '/elections', enabled: true, highlighted: true, badge: '2026' },
    { id: 'podcasts', label: 'Podcasts', href: '/podcasts', enabled: true, highlighted: false, badge: '' },
  ]
}
function resetNavAuto() { headerNav.value = [] }
function addNavItem() { headerNav.value.push({ id: `nav-${Date.now()}`, label: '', href: '/', enabled: true, highlighted: false, badge: '' }) }
function removeNavItem(idx: number) { headerNav.value.splice(idx, 1) }
function moveNav(idx: number, delta: number) {
  const next = idx + delta
  if (next < 0 || next >= headerNav.value.length) return
  const arr = [...headerNav.value]
  const [moved] = arr.splice(idx, 1)
  arr.splice(next, 0, moved)
  headerNav.value = arr
}
function addElectionLink() { elections.featuredLinks.push({ label: '', href: '/elections/', badge: '' }) }
function removeElectionLink(idx: number) { elections.featuredLinks.splice(idx, 1) }

async function load() {
  loadError.value = null
  try {
    const [data, catalogRes] = await Promise.all([
      siteSettings.fetchSettings(),
      api('/api/qoe/catalog').catch(() => null),
    ])
    if (catalogRes && catalogRes.ok) {
      const catData = await catalogRes.json().catch(() => ({}))
      catalog.categories = Array.isArray(catData.categories) ? catData.categories : []
      catalog.articles = Array.isArray(catData.articles) ? catData.articles : []
    }
    const d = data as Record<string, any>
    form.mode = d.mode || 'normal'
    form.message = d.message || ''
    form.windowLabel = d.windowLabel || ''
    form.disabledServices = Array.isArray(d.disabledServices) ? d.disabledServices : []
    const dc = Array.isArray(d.disabledCategories) ? d.disabledCategories : []
    disabledCategoriesList.value = [...dc]
    disabledCategoriesFallback.value = dc.join(', ')
    const fs = Array.isArray(d.featuredSlugs) ? d.featuredSlugs : []
    featuredSlugsList.value = [...fs]
    featuredSlugsFallback.value = fs.join(', ')
    form.featuredCategorySlug = String(d.featuredCategorySlug || '')
    headerNav.value = Array.isArray(d.headerNav)
      ? d.headerNav.map((item: any) => ({
          id: String(item.id || ''),
          label: String(item.label || ''),
          href: String(item.href || ''),
          enabled: item.enabled !== false,
          highlighted: Boolean(item.highlighted),
          badge: String(item.badge || ''),
        }))
      : []
    if (d.banner) {
      form.bannerEnabled = Boolean(d.banner.enabled)
      form.bannerText = d.banner.text || ''
      form.bannerLevel = d.banner.level === 'alerte' ? 'alerte' : 'info'
      form.bannerStartsAt = d.banner.startsAt || ''
      form.bannerEndsAt = d.banner.endsAt || ''
    } else {
      form.bannerEnabled = false
      form.bannerText = ''
    }
    if (Array.isArray(d.socials)) {
      socials.value = d.socials.map((s: any) => ({
        id: String(s.id || ''),
        label: String(s.label || ''),
        handle: String(s.handle || ''),
        url: String(s.url || ''),
        enabled: Boolean(s.enabled),
        description: String(s.description || ''),
      }))
    }
    if (d.support && typeof d.support === 'object') {
      const m = d.support.mode
      support.mode = m === 'qoe_tiers' || m === 'campagne' ? m : 'communaute'
      support.eyebrow = String(d.support.eyebrow || '')
      support.headline = String(d.support.headline || '')
      support.intro = String(d.support.intro || '')
      support.showHomeSupportCard = d.support.showHomeSupportCard !== false
      support.showSocials = d.support.showSocials !== false
      support.showNewsletter = d.support.showNewsletter !== false
      support.showShareBlock = d.support.showShareBlock !== false
      support.showBudget = Boolean(d.support.showBudget)
      support.showFaq = d.support.showFaq !== false
      support.campaignCtaLabel = String(d.support.campaignCtaLabel || '')
      support.campaignUrl = String(d.support.campaignUrl || '')
      support.campaignNote = String(d.support.campaignNote || '')
    }
    if (d.elections && typeof d.elections === 'object') {
      elections.enabled = d.elections.enabled !== false
      elections.title = String(d.elections.title || '')
      elections.subtitle = String(d.elections.subtitle || '')
      electionsKeywordsText.value = Array.isArray(d.elections.keywords) ? d.elections.keywords.join(', ') : ''
      const ep = Array.isArray(d.elections.pinnedSlugs) ? d.elections.pinnedSlugs : []
      electionsPinnedList.value = [...ep]
      electionsPinnedFallback.value = ep.join(', ')
      elections.featuredLinks = Array.isArray(d.elections.featuredLinks)
        ? d.elections.featuredLinks.map((lnk: any) => ({
            label: String(lnk.label || ''),
            href: String(lnk.href || ''),
            badge: String(lnk.badge || ''),
          }))
        : []
    }
    Object.assign(legal, normalizeLegalConfig(d.legal))
    baselineJson.value = JSON.stringify(buildPayload())
  } catch (e: any) {
    loadError.value = e.message
  }
}

async function save() {
  saving.value = true
  try {
    await siteSettings.patchSettings(buildPayload())
    baselineJson.value = JSON.stringify(buildPayload())
    toast.success('Enregistré')
  } catch (e: any) {
    toast.error(e.message)
  } finally {
    saving.value = false
  }
}

function onBeforeUnload(e: BeforeUnloadEvent) {
  if (!dirty.value) return
  e.preventDefault()
  e.returnValue = ''
}

onBeforeRouteLeave(() => {
  if (!dirty.value) return true
  return window.confirm('Modifications non enregistrées sur lassez.fr. Quitter cette page ?')
})

onMounted(() => {
  load()
  window.addEventListener('beforeunload', onBeforeUnload)
})

onUnmounted(() => {
  window.removeEventListener('beforeunload', onBeforeUnload)
})
</script>

<style scoped>
.fadebar-enter-active,
.fadebar-leave-active {
  transition: opacity 150ms ease, transform 150ms ease;
}
.fadebar-enter-from,
.fadebar-leave-to {
  opacity: 0;
  transform: translate(-50%, 8px);
}
</style>
