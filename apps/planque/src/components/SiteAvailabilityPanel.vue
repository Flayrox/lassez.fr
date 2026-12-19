<template>
  <Card>
    <CardHeader class="border-b flex flex-row items-center justify-between gap-3">
      <div>
        <CardTitle>Site public & Disponibilité</CardTitle>
        <CardDescription>Pilote en direct lassez.fr (Astro 7) : mode maintenance, coupures granulaires, bandeau et Une épinglée</CardDescription>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <Badge :class="modeBadgeClass">{{ modeLabel }}</Badge>
        <Button size="sm" :disabled="saving" @click="save">
          {{ saving ? 'Enregistrement…' : 'Enregistrer' }}
        </Button>
      </div>
    </CardHeader>

    <CardContent class="space-y-4 pt-4">
      <div v-if="loadError" class="text-destructive text-xs">
        Impossible de lire /api/site/settings ({{ loadError }}).
      </div>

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

      <!-- Coupures granulaires par service -->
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

      <div class="grid gap-4 md:grid-cols-2 border-t pt-3">
        <div class="space-y-1.5">
          <Label class="text-xs">Rubriques coupées (slugs séparés par virgule)</Label>
          <Input v-model="disabledCategoriesText" class="h-8 text-xs" placeholder="Ex: politique, societe" />
        </div>
        <div class="space-y-1.5">
          <Label class="text-xs">Une épinglée (0 à 3 slugs d’articles)</Label>
          <Input v-model="featuredSlugsText" class="h-8 text-xs" placeholder="slug-1, slug-2, slug-3" />
        </div>
      </div>

      <!-- Bandeau de prévention -->
      <div class="space-y-3 border-t pt-3">
        <div class="flex items-center justify-between gap-2">
          <div>
            <p class="text-xs font-medium">Bandeau de prévention</p>
            <p class="text-muted-foreground text-[11px]">Affiché discrètement au-dessus du header sur lassez.fr</p>
          </div>
          <Switch v-model="form.bannerEnabled" />
        </div>

        <template v-if="form.bannerEnabled">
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
              <Input v-model="form.bannerStartsAt" class="h-8 text-xs" placeholder="2026-12-20T01:00:00Z" />
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs">Fin (ISO optionnel)</Label>
              <Input v-model="form.bannerEndsAt" class="h-8 text-xs" placeholder="2026-12-20T04:00:00Z" />
            </div>
          </div>
        </template>
      </div>

      <!-- Page Soutenir (modulable) -->
      <div class="space-y-3 border-t pt-4">
        <div>
          <p class="text-xs font-medium">Page Soutenir (modulable)</p>
          <p class="text-muted-foreground text-[11px]">Pilote le mode et les blocs affichés sur /soutenir</p>
        </div>

        <div class="grid gap-3 md:grid-cols-3">
          <div class="space-y-1.5">
            <Label class="text-xs">Mode de la page</Label>
            <Select v-model="support.mode">
              <SelectTrigger class="h-8 text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="communaute">Communauté & réseaux</SelectItem>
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
          <Textarea v-model="support.intro" :rows="2" class="text-xs" />
        </div>

        <div v-if="support.mode === 'campagne'" class="grid gap-3 md:grid-cols-3 bg-muted/20 rounded-lg border p-3">
          <div class="space-y-1.5">
            <Label class="text-xs">Texte du bouton</Label>
            <Input v-model="support.campaignCtaLabel" class="h-8 text-xs" placeholder="Participer à la campagne" />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs">URL de la campagne</Label>
            <Input v-model="support.campaignUrl" class="h-8 text-xs" placeholder="https://helloasso.com/..." />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs">Note courte</Label>
            <Input v-model="support.campaignNote" class="h-8 text-xs" placeholder="Sans frais, reçu immédiat" />
          </div>
        </div>

        <div class="grid gap-2 sm:grid-cols-2 lg:grid-cols-5">
          <label
            v-for="blk in SUPPORT_BLOCK_OPTIONS"
            :key="blk.key"
            class="bg-muted/30 flex items-center justify-between gap-2 rounded-lg border px-3 py-2 text-xs cursor-pointer"
          >
            <span>{{ blk.label }}</span>
            <Switch v-model="support[blk.key]" />
          </label>
        </div>
      </div>

      <!-- Réseaux sociaux du média -->
      <div class="space-y-3 border-t pt-4">
        <div class="flex items-center justify-between gap-2">
          <div>
            <p class="text-xs font-medium">Réseaux sociaux du média</p>
            <p class="text-muted-foreground text-[11px]">
              Partagés entre /soutenir, le footer et Organization.sameAs. Un réseau s’affiche uniquement s’il est activé et possède une URL https://.
            </p>
          </div>
          <Button type="button" variant="outline" size="sm" class="h-7 text-xs shrink-0" @click="addSocial">
            + Ajouter un réseau
          </Button>
        </div>

        <div class="space-y-2">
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
              Suppr.
            </Button>
            <span v-else class="w-[54px]" aria-hidden="true"></span>
          </div>
        </div>
      </div>
    </CardContent>
  </Card>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { toast } from 'vue-sonner'
import { api } from '../lib/api'
import { Badge } from './ui/badge'
import { Button } from './ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from './ui/card'
import { Input } from './ui/input'
import { Label } from './ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from './ui/select'
import { Switch } from './ui/switch'
import { Textarea } from './ui/textarea'

interface SocialLink {
  id: string
  label: string
  handle: string
  url: string
  enabled: boolean
  description?: string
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

const saving = ref(false)
const loadError = ref<string | null>(null)
const disabledCategoriesText = ref('')
const featuredSlugsText = ref('')
const socials = ref<SocialLink[]>([])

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

const form = reactive({
  mode: 'normal' as 'normal' | 'degrade' | 'maintenance' | 'incident',
  message: '',
  windowLabel: '',
  disabledServices: [] as string[],
  bannerEnabled: false,
  bannerText: '',
  bannerLevel: 'info' as 'info' | 'alerte',
  bannerStartsAt: '',
  bannerEndsAt: '',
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
  } catch (e: any) {
    loadError.value = e.message
  }
}

async function save() {
  saving.value = true
  try {
    const payload: Record<string, unknown> = {
      mode: form.mode,
      message: form.message,
      windowLabel: form.windowLabel,
      disabledServices: form.disabledServices,
      disabledCategories: splitCsv(disabledCategoriesText.value),
      featuredSlugs: splitCsv(featuredSlugsText.value).slice(0, 3),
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
    const res = await api('/api/site/settings', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })
    const data = await res.json()
    if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
    toast.success('Réglages du site enregistrés')
  } catch (e: any) {
    toast.error(`Échec de la sauvegarde : ${e.message}`)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
