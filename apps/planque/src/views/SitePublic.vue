<template>
  <div class="space-y-6 pb-20">
    <!-- En-tête compact -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 class="text-lg font-semibold">Site public</h1>
        <p class="text-muted-foreground mt-0.5 text-xs">
          Pilote en direct <span class="font-mono text-foreground">lassez.fr</span> : header, Une, disponibilité, Soutenir, réseaux et Élections
        </p>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <Badge :class="modeBadgeClass">{{ modeLabel }}</Badge>
        <Button variant="outline" size="sm" as-child>
          <a :href="publicSiteUrl" target="_blank" rel="noopener noreferrer">
            <ExternalLinkIcon data-icon="inline-start" />
            Ouvrir le site
          </a>
        </Button>
        <Button size="sm" :disabled="saving || !dirty" @click="save">
          {{ saving ? 'Enregistrement…' : 'Enregistrer' }}
        </Button>
      </div>
    </div>

    <div v-if="loadError" class="border-destructive/40 bg-destructive/10 text-destructive rounded-lg border px-4 py-3 text-xs">
      Impossible de lire <code class="font-mono">/api/site/settings</code> ({{ loadError }}).
    </div>

    <Tabs v-model="activeTab" class="space-y-4">
      <TabsList class="flex h-auto w-full justify-start overflow-x-auto">
        <TabsTrigger value="header">Header &amp; Une</TabsTrigger>
        <TabsTrigger value="availability">Disponibilité &amp; Bandeau</TabsTrigger>
        <TabsTrigger value="support">Page Soutenir</TabsTrigger>
        <TabsTrigger value="socials">Réseaux &amp; Élections</TabsTrigger>
      </TabsList>

      <!-- 1. HEADER & UNE -->
      <TabsContent value="header" class="space-y-4">
        <Card>
          <CardHeader class="border-b flex flex-row items-center justify-between gap-3">
            <div>
              <CardTitle>Liens du header</CardTitle>
              <CardDescription>
                Réorganise l’ordre, masque des rubriques ou mets un lien en avant. Si la liste est vide, le site affiche automatiquement les catégories de qoe.fi.
              </CardDescription>
            </div>
            <div class="flex flex-wrap items-center gap-2 shrink-0">
              <Button type="button" variant="outline" size="sm" class="h-7 text-xs" @click="importDefaultNav">
                Importer les rubriques
              </Button>
              <Button type="button" variant="outline" size="sm" class="h-7 text-xs" @click="resetNavAuto">
                Auto
              </Button>
              <Button type="button" size="sm" class="h-7 text-xs" @click="addNavItem">
                + Ajouter
              </Button>
            </div>
          </CardHeader>
          <CardContent class="pt-4 space-y-2.5">
            <div v-if="headerNav.length === 0" class="rounded-lg border border-dashed px-4 py-8 text-center text-xs text-muted-foreground">
              Mode automatique actif : le header suit les catégories publiées sur qoe.fi (+ Podcasts).
              Clique sur <strong>Importer les rubriques</strong> pour personnaliser l’ordre et mettre un lien à la Une.
            </div>

            <div
              v-for="(item, idx) in headerNav"
              :key="item.id + '-' + idx"
              class="grid gap-2 lg:grid-cols-[auto_auto_150px_1fr_auto_110px_auto] items-center rounded-lg border bg-muted/20 px-3 py-2"
            >
              <div class="flex items-center gap-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  :disabled="idx === 0"
                  title="Monter"
                  @click="moveNav(idx, -1)"
                >
                  <ArrowUpIcon class="size-3.5" />
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  :disabled="idx === headerNav.length - 1"
                  title="Descendre"
                  @click="moveNav(idx, 1)"
                >
                  <ArrowDownIcon class="size-3.5" />
                </Button>
              </div>
              <Switch v-model="item.enabled" title="Actif dans le header" />
              <Input v-model="item.label" class="h-7 text-xs" placeholder="Libellé" />
              <Input v-model="item.href" class="h-7 text-xs font-mono" placeholder="/politique" />
              <label class="inline-flex items-center gap-1.5 text-[11px] font-medium whitespace-nowrap cursor-pointer">
                <Switch v-model="item.highlighted" />
                <span>À la une</span>
              </label>
              <Input v-model="item.badge" class="h-7 text-xs" placeholder="Badge (ex: 2026)" />
              <Button
                type="button"
                variant="ghost"
                size="sm"
                class="h-7 px-2 text-xs text-destructive hover:text-destructive"
                @click="removeNavItem(idx)"
              >
                <Trash2Icon class="size-3.5" />
              </Button>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="border-b">
            <CardTitle>Priorité de la Une</CardTitle>
            <CardDescription>
              Ordre d’affichage du carrousel d’accueil : d’abord les articles épinglés, puis la catégorie mise à la Une, puis le flux chronologique.
            </CardDescription>
          </CardHeader>
          <CardContent class="pt-4 grid gap-4 md:grid-cols-2">
            <div class="space-y-1.5">
              <Label class="text-xs">Catégorie mise à la Une (slug)</Label>
              <Input v-model="form.featuredCategorySlug" class="h-8 text-xs font-mono" placeholder="Ex: politique, ecologie, elections" />
              <p class="text-muted-foreground text-[11px]">
                Laisse vide pour garder l’ordre chronologique normal.
              </p>
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs">Articles épinglés à la Une (0 à 3 slugs)</Label>
              <Input v-model="featuredSlugsText" class="h-8 text-xs font-mono" placeholder="slug-1, slug-2, slug-3" />
              <p class="text-muted-foreground text-[11px]">
                Passent toujours en premier dans le carrousel, dans l’ordre exact indiqué.
              </p>
            </div>
          </CardContent>
        </Card>
      </TabsContent>

      <!-- 2. DISPONIBILITÉ & BANDEAU -->
      <TabsContent value="availability" class="space-y-4">
        <Card>
          <CardHeader class="border-b">
            <CardTitle>Disponibilité globale &amp; coupures ciblées</CardTitle>
            <CardDescription>Active une maintenance propre (HTTP 503 + Retry-After) sur tout le site ou sur un service précis</CardDescription>
          </CardHeader>
          <CardContent class="space-y-4 pt-4">
            <div class="grid gap-4 md:grid-cols-2">
              <div class="space-y-1.5">
                <Label class="text-xs">Mode global du site</Label>
                <Select v-model="form.mode">
                  <SelectTrigger class="h-8 text-xs">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="normal">Normal (site ouvert)</SelectItem>
                    <SelectItem value="degrade">Mode allégé · Prévention</SelectItem>
                    <SelectItem value="maintenance">Maintenance programmée (HTTP 503)</SelectItem>
                    <SelectItem value="incident">Incident technique (HTTP 503)</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div class="space-y-1.5">
                <Label class="text-xs">Fenêtre de reprise affichée</Label>
                <Input v-model="form.windowLabel" class="h-8 text-xs" placeholder="Ex: Reprise estimée à 02h30" />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label class="text-xs">Message maintenance / incident</Label>
              <Textarea v-model="form.message" :rows="2" class="text-xs" />
            </div>

            <div class="space-y-2 border-t pt-3">
              <p class="text-xs font-medium">Services temporairement coupés (HTTP 503 ciblé)</p>
              <div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
                <label
                  v-for="svc in SERVICE_OPTIONS"
                  :key="svc.key"
                  class="bg-muted/30 flex items-center justify-between rounded-lg border px-3 py-2 text-xs cursor-pointer"
                >
                  <span>{{ svc.label }}</span>
                  <Switch
                    :model-value="form.disabledServices.includes(svc.key)"
                    @update:model-value="(v: boolean) => toggleService(svc.key, v)"
                  />
                </label>
              </div>
            </div>

            <div class="space-y-1.5 border-t pt-3">
              <Label class="text-xs">Rubriques coupées (slugs séparés par virgule)</Label>
              <Input v-model="disabledCategoriesText" class="h-8 text-xs font-mono" placeholder="Ex: politique, societe" />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="border-b flex flex-row items-center justify-between gap-3">
            <div>
              <CardTitle>Bandeau de prévention</CardTitle>
              <CardDescription>Affiché discrètement au-dessus du header sur lassez.fr</CardDescription>
            </div>
            <Switch v-model="form.bannerEnabled" />
          </CardHeader>
          <CardContent v-if="form.bannerEnabled" class="space-y-3 pt-4">
            <div class="grid gap-3 md:grid-cols-3">
              <div class="md:col-span-2 space-y-1.5">
                <Label class="text-xs">Texte du bandeau</Label>
                <Input v-model="form.bannerText" class="h-8 text-xs" placeholder="Maintenance prévue cette nuit à 2h..." />
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">Niveau</Label>
                <Select v-model="form.bannerLevel">
                  <SelectTrigger class="h-8 text-xs">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="info">Info (papier mat)</SelectItem>
                    <SelectItem value="alerte">Alerte (rouge)</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div class="grid gap-3 md:grid-cols-2">
              <div class="space-y-1.5">
                <Label class="text-xs">Début (ISO optionnel)</Label>
                <Input v-model="form.bannerStartsAt" class="h-8 text-xs font-mono" placeholder="2026-12-20T01:00:00Z" />
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">Fin (ISO optionnel)</Label>
                <Input v-model="form.bannerEndsAt" class="h-8 text-xs font-mono" placeholder="2026-12-20T04:00:00Z" />
              </div>
            </div>
          </CardContent>
        </Card>
      </TabsContent>

      <!-- 3. PAGE SOUTENIR -->
      <TabsContent value="support" class="space-y-4">
        <Card>
          <CardHeader class="border-b">
            <CardTitle>Page /soutenir (modulable)</CardTitle>
            <CardDescription>Choisis le mode actif et active ou masque chaque bloc en un clic</CardDescription>
          </CardHeader>
          <CardContent class="space-y-4 pt-4">
            <div class="grid gap-3 md:grid-cols-3">
              <div class="space-y-1.5">
                <Label class="text-xs">Mode de la page</Label>
                <Select v-model="support.mode">
                  <SelectTrigger class="h-8 text-xs">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="communaute">Communauté &amp; réseaux</SelectItem>
                    <SelectItem value="qoe_tiers">Abonnements Stripe qoe.fi</SelectItem>
                    <SelectItem value="campagne">Campagne externe</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">Surtitre</Label>
                <Input v-model="support.eyebrow" class="h-8 text-xs" placeholder="Rejoindre L’Assez" />
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">Titre principal</Label>
                <Input v-model="support.headline" class="h-8 text-xs" placeholder="Un journal indépendant, ça se porte ensemble." />
              </div>
            </div>

            <div class="space-y-1.5">
              <Label class="text-xs">Introduction</Label>
              <Textarea v-model="support.intro" :rows="3" class="text-xs" />
            </div>

            <div v-if="support.mode === 'campagne'" class="grid gap-3 md:grid-cols-3 bg-muted/20 rounded-lg border p-3">
              <div class="space-y-1.5">
                <Label class="text-xs">Texte du bouton</Label>
                <Input v-model="support.campaignCtaLabel" class="h-8 text-xs" placeholder="Participer à la campagne" />
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">URL de la campagne</Label>
                <Input v-model="support.campaignUrl" class="h-8 text-xs font-mono" placeholder="https://helloasso.com/..." />
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">Note courte</Label>
                <Input v-model="support.campaignNote" class="h-8 text-xs" placeholder="Sans frais, reçu immédiat" />
              </div>
            </div>

            <div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-5 border-t pt-3">
              <label
                v-for="blk in SUPPORT_BLOCK_OPTIONS"
                :key="blk.key"
                class="bg-muted/30 flex items-center justify-between gap-2 rounded-lg border px-3 py-2 text-xs cursor-pointer"
              >
                <span>{{ blk.label }}</span>
                <Switch v-model="support[blk.key]" />
              </label>
            </div>
          </CardContent>
        </Card>
      </TabsContent>

      <!-- 4. RÉSEAUX & ÉLECTIONS -->
      <TabsContent value="socials" class="space-y-4">
        <Card>
          <CardHeader class="border-b flex flex-row items-center justify-between gap-3">
            <div>
              <CardTitle>Réseaux sociaux du média</CardTitle>
              <CardDescription>
                Partagés entre /soutenir, le footer et Organization.sameAs. Un réseau s’affiche uniquement s’il est activé avec une URL https://.
              </CardDescription>
            </div>
            <Button type="button" variant="outline" size="sm" class="h-7 text-xs shrink-0" @click="addSocial">
              + Ajouter un réseau
            </Button>
          </CardHeader>
          <CardContent class="space-y-2 pt-4">
            <div
              v-for="(social, idx) in socials"
              :key="social.id + '-' + idx"
              class="grid gap-2 md:grid-cols-[auto_130px_140px_1fr_auto] items-center rounded-lg border bg-muted/20 px-3 py-2"
            >
              <Switch v-model="social.enabled" />
              <Input
                v-model="social.label"
                class="h-7 text-xs"
                placeholder="Nom"
                :disabled="!isCustomSocial(social.id)"
              />
              <Input v-model="social.handle" class="h-7 text-xs" placeholder="@lassez.fr" />
              <Input v-model="social.url" class="h-7 text-xs font-mono" placeholder="https://..." />
              <Button
                v-if="isCustomSocial(social.id)"
                type="button"
                variant="ghost"
                size="sm"
                class="h-7 px-2 text-xs text-destructive hover:text-destructive"
                @click="removeSocial(idx)"
              >
                <Trash2Icon class="size-3.5" />
              </Button>
              <span v-else class="w-[34px]" aria-hidden="true"></span>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader class="border-b flex flex-row items-center justify-between gap-3">
            <div>
              <CardTitle>Dossier Élections (/elections)</CardTitle>
              <CardDescription>
                Regroupe automatiquement les articles liés aux scrutins (catégorie, mots-clés ou slugs épinglés) et met en avant Municipales 2026.
              </CardDescription>
            </div>
            <Switch v-model="elections.enabled" />
          </CardHeader>
          <CardContent class="space-y-4 pt-4">
            <div class="grid gap-3 md:grid-cols-2">
              <div class="space-y-1.5">
                <Label class="text-xs">Titre du dossier</Label>
                <Input v-model="elections.title" class="h-8 text-xs" placeholder="Élections & Municipales" />
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">Sous-titre</Label>
                <Input v-model="elections.subtitle" class="h-8 text-xs" placeholder="Suivi des campagnes, résultats locaux…" />
              </div>
            </div>

            <div class="grid gap-3 md:grid-cols-2">
              <div class="space-y-1.5">
                <Label class="text-xs">Mots-clés de rattachement auto (CSV)</Label>
                <Input v-model="electionsKeywordsText" class="h-8 text-xs" placeholder="municipales, élection, scrutin, maire" />
                <p class="text-muted-foreground text-[11px]">
                  En attendant des tags natifs sur qoe.fi, les articles contenant ces mots apparaissent sur /elections.
                </p>
              </div>
              <div class="space-y-1.5">
                <Label class="text-xs">Articles épinglés dans /elections (slugs CSV)</Label>
                <Input v-model="electionsPinnedText" class="h-8 text-xs font-mono" placeholder="slug-election-1, slug-election-2" />
              </div>
            </div>

            <div class="space-y-2 border-t pt-3">
              <div class="flex items-center justify-between">
                <p class="text-xs font-medium">Liens spéciaux (ex: Municipales 2026)</p>
                <Button type="button" variant="outline" size="sm" class="h-7 text-xs" @click="addElectionLink">
                  + Ajouter un lien
                </Button>
              </div>
              <div
                v-for="(lnk, idx) in elections.featuredLinks"
                :key="idx"
                class="grid gap-2 md:grid-cols-[180px_1fr_110px_auto] items-center rounded-lg border bg-muted/20 px-3 py-2"
              >
                <Input v-model="lnk.label" class="h-7 text-xs" placeholder="Municipales 2026" />
                <Input v-model="lnk.href" class="h-7 text-xs font-mono" placeholder="/elections/municipales-2026" />
                <Input v-model="lnk.badge" class="h-7 text-xs" placeholder="Badge" />
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  class="h-7 px-2 text-xs text-destructive hover:text-destructive"
                  @click="removeElectionLink(idx)"
                >
                  <Trash2Icon class="size-3.5" />
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      </TabsContent>
    </Tabs>

    <!-- Barre flottante sticky quand modifié -->
    <Transition name="fadebar">
      <div
        v-if="dirty"
        class="fixed bottom-5 left-1/2 z-50 flex -translate-x-1/2 items-center gap-3 rounded-lg border border-border bg-card/95 px-4 py-2.5 shadow-2xl backdrop-blur"
      >
        <span class="text-xs font-medium">Modifications non enregistrées</span>
        <Button variant="outline" size="sm" :disabled="saving" @click="load">Annuler</Button>
        <Button size="sm" :disabled="saving" @click="save">
          {{ saving ? 'Enregistrement…' : 'Enregistrer' }}
        </Button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ArrowDownIcon, ArrowUpIcon, ExternalLinkIcon, Trash2Icon } from '@lucide/vue'
import { toast } from 'vue-sonner'
import { api } from '../lib/api'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../components/ui/card'
import { Input } from '../components/ui/input'
import { Label } from '../components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Switch } from '../components/ui/switch'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '../components/ui/tabs'
import { Textarea } from '../components/ui/textarea'

interface SocialLink {
  id: string
  label: string
  handle: string
  url: string
  enabled: boolean
  description?: string
}

interface HeaderNavItem {
  id: string
  label: string
  href: string
  enabled: boolean
  highlighted: boolean
  badge?: string
}

interface ElectionsLink {
  label: string
  href: string
  badge?: string
}

const DEFAULT_SOCIAL_IDS = new Set([
  'qoefi',
  'instagram',
  'bluesky',
  'x',
  'tiktok',
  'youtube',
  'discord',
])

const SUPPORT_BLOCK_OPTIONS = [
  { key: 'showSocials', label: 'Réseaux sociaux' },
  { key: 'showNewsletter', label: 'Newsletter qoe.fi' },
  { key: 'showShareBlock', label: 'Bloc partage' },
  { key: 'showBudget', label: 'Jauge budget' },
  { key: 'showFaq', label: 'FAQ' },
] as const

const SERVICE_OPTIONS = [
  { key: 'search', label: 'Recherche' },
  { key: 'soutenir', label: 'Soutenir' },
  { key: 'podcasts', label: 'Podcasts' },
  { key: 'comprendre', label: 'Comprendre' },
]

const activeTab = ref('header')
const saving = ref(false)
const loadError = ref<string | null>(null)
const disabledCategoriesText = ref('')
const featuredSlugsText = ref('')
const electionsKeywordsText = ref('')
const electionsPinnedText = ref('')
const socials = ref<SocialLink[]>([])
const headerNav = ref<HeaderNavItem[]>([])
const baselineJson = ref('')

const publicSiteUrl = computed(() => {
  if (typeof window !== 'undefined' && window.location.hostname.endsWith('.test')) {
    return 'https://lassez.test'
  }
  return 'https://lassez.fr'
})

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

function buildPayload() {
  const payload: Record<string, unknown> = {
    mode: form.mode,
    message: form.message,
    windowLabel: form.windowLabel,
    disabledServices: [...form.disabledServices],
    disabledCategories: splitCsv(disabledCategoriesText.value),
    featuredSlugs: splitCsv(featuredSlugsText.value).slice(0, 3),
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
      pinnedSlugs: splitCsv(electionsPinnedText.value),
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
      showSocials: Boolean(support.showSocials),
      showNewsletter: Boolean(support.showNewsletter),
      showShareBlock: Boolean(support.showShareBlock),
      showBudget: Boolean(support.showBudget),
      showFaq: Boolean(support.showFaq),
      campaignCtaLabel: support.campaignCtaLabel.trim(),
      campaignUrl: support.campaignUrl.trim(),
      campaignNote: support.campaignNote.trim(),
    },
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

const dirty = computed(() => {
  if (!baselineJson.value) return false
  return JSON.stringify(buildPayload()) !== baselineJson.value
})

const modeLabel = computed(() => {
  switch (form.mode) {
    case 'maintenance':
      return 'maintenance 503'
    case 'incident':
      return 'incident 503'
    case 'degrade':
      return 'mode allégé'
    default:
      return 'en ligne'
  }
})

const modeBadgeClass = computed(() => {
  switch (form.mode) {
    case 'incident':
      return 'border-destructive/40 bg-destructive/10 text-destructive'
    case 'maintenance':
    case 'degrade':
      return 'border-warning/40 bg-warning/10 text-warning'
    default:
      return 'border-emerald-500/40 bg-emerald-500/10 text-emerald-400'
  }
})

function toggleService(key: string, enabled: boolean) {
  const set = new Set(form.disabledServices)
  if (enabled) set.add(key)
  else set.delete(key)
  form.disabledServices = Array.from(set)
}

function splitCsv(raw: string): string[] {
  return raw
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
}

function isCustomSocial(id: string) {
  return !DEFAULT_SOCIAL_IDS.has(id)
}

function addSocial() {
  socials.value.push({
    id: `custom-${Date.now()}`,
    label: '',
    handle: '',
    url: '',
    enabled: true,
    description: '',
  })
}

function removeSocial(index: number) {
  socials.value.splice(index, 1)
}

function importDefaultNav() {
  headerNav.value = [
    { id: 'home', label: 'À la une', href: '/', enabled: true, highlighted: false, badge: '' },
    { id: 'politique', label: 'Politique', href: '/politique', enabled: true, highlighted: false, badge: '' },
    { id: 'societe', label: 'Société', href: '/societe', enabled: true, highlighted: false, badge: '' },
    { id: 'ecologie', label: 'Écologie', href: '/ecologie', enabled: true, highlighted: false, badge: '' },
    { id: 'economie', label: 'Économie', href: '/economie', enabled: true, highlighted: false, badge: '' },
    { id: 'elections', label: 'Élections', href: '/elections', enabled: true, highlighted: true, badge: '2026' },
    { id: 'podcasts', label: 'Podcasts', href: '/podcasts', enabled: true, highlighted: false, badge: '' },
  ]
}

function resetNavAuto() {
  headerNav.value = []
}

function addNavItem() {
  headerNav.value.push({
    id: `nav-${Date.now()}`,
    label: '',
    href: '/',
    enabled: true,
    highlighted: false,
    badge: '',
  })
}

function removeNavItem(idx: number) {
  headerNav.value.splice(idx, 1)
}

function moveNav(idx: number, delta: number) {
  const next = idx + delta
  if (next < 0 || next >= headerNav.value.length) return
  const arr = [...headerNav.value]
  const [moved] = arr.splice(idx, 1)
  arr.splice(next, 0, moved)
  headerNav.value = arr
}

function addElectionLink() {
  elections.featuredLinks.push({ label: '', href: '/elections/', badge: '' })
}

function removeElectionLink(idx: number) {
  elections.featuredLinks.splice(idx, 1)
}

async function load() {
  loadError.value = null
  try {
    const res = await api('/api/site/settings')
    const data = await res.json()
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
    form.mode = data.mode || 'normal'
    form.message = data.message || ''
    form.windowLabel = data.windowLabel || ''
    form.disabledServices = Array.isArray(data.disabledServices) ? data.disabledServices : []
    disabledCategoriesText.value = Array.isArray(data.disabledCategories) ? data.disabledCategories.join(', ') : ''
    featuredSlugsText.value = Array.isArray(data.featuredSlugs) ? data.featuredSlugs.join(', ') : ''
    form.featuredCategorySlug = String(data.featuredCategorySlug || '')
    headerNav.value = Array.isArray(data.headerNav)
      ? data.headerNav.map((item: any) => ({
          id: String(item.id || ''),
          label: String(item.label || ''),
          href: String(item.href || ''),
          enabled: item.enabled !== false,
          highlighted: Boolean(item.highlighted),
          badge: String(item.badge || ''),
        }))
      : []
    if (data.banner) {
      form.bannerEnabled = Boolean(data.banner.enabled)
      form.bannerText = data.banner.text || ''
      form.bannerLevel = data.banner.level === 'alerte' ? 'alerte' : 'info'
      form.bannerStartsAt = data.banner.startsAt || ''
      form.bannerEndsAt = data.banner.endsAt || ''
    } else {
      form.bannerEnabled = false
      form.bannerText = ''
    }
    if (Array.isArray(data.socials)) {
      socials.value = data.socials.map((s: any) => ({
        id: String(s.id || ''),
        label: String(s.label || ''),
        handle: String(s.handle || ''),
        url: String(s.url || ''),
        enabled: Boolean(s.enabled),
        description: String(s.description || ''),
      }))
    }
    if (data.support && typeof data.support === 'object') {
      const m = data.support.mode
      support.mode = m === 'qoe_tiers' || m === 'campagne' ? m : 'communaute'
      support.eyebrow = String(data.support.eyebrow || '')
      support.headline = String(data.support.headline || '')
      support.intro = String(data.support.intro || '')
      support.showSocials = data.support.showSocials !== false
      support.showNewsletter = data.support.showNewsletter !== false
      support.showShareBlock = data.support.showShareBlock !== false
      support.showBudget = Boolean(data.support.showBudget)
      support.showFaq = data.support.showFaq !== false
      support.campaignCtaLabel = String(data.support.campaignCtaLabel || '')
      support.campaignUrl = String(data.support.campaignUrl || '')
      support.campaignNote = String(data.support.campaignNote || '')
    }
    if (data.elections && typeof data.elections === 'object') {
      elections.enabled = data.elections.enabled !== false
      elections.title = String(data.elections.title || '')
      elections.subtitle = String(data.elections.subtitle || '')
      electionsKeywordsText.value = Array.isArray(data.elections.keywords)
        ? data.elections.keywords.join(', ')
        : ''
      electionsPinnedText.value = Array.isArray(data.elections.pinnedSlugs)
        ? data.elections.pinnedSlugs.join(', ')
        : ''
      elections.featuredLinks = Array.isArray(data.elections.featuredLinks)
        ? data.elections.featuredLinks.map((lnk: any) => ({
            label: String(lnk.label || ''),
            href: String(lnk.href || ''),
            badge: String(lnk.badge || ''),
          }))
        : []
    }
    baselineJson.value = JSON.stringify(buildPayload())
  } catch (e: any) {
    loadError.value = e.message
  }
}

async function save() {
  saving.value = true
  try {
    const payload = buildPayload()
    const res = await api('/api/site/settings', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
    const data = await res.json()
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
    baselineJson.value = JSON.stringify(buildPayload())
    toast.success('Réglages du site public enregistrés')
  } catch (e: any) {
    toast.error(`Échec de la sauvegarde : ${e.message}`)
  } finally {
    saving.value = false
  }
}

onMounted(load)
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
