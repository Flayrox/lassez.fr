<!-- AppShell — console multi-produits façon GCP, refaite avec shadcn-vue.
     SidebarProvider + Sidebar collapsible="icon" :
     - haut : produits (Signaux, Élections, Slide, Paramètres)
     - bas : pages du produit actif (badge = compteur en attente)
     Topbar : trigger, fil d'ariane, recherche ⌘K, Scan, PipelinePicker, statuts, avatar. -->
<template>
  <SidebarProvider>
    <Sidebar collapsible="icon">
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" as-child>
              <router-link to="/">
                <div class="flex aspect-square size-8 items-center justify-center rounded-lg bg-[#0B0B0D] ring-1 ring-border">
                  <svg viewBox="0 0 32 32" class="size-6" aria-hidden="true">
                    <path d="M9 5h14v11h-6.5l-4.5 9.5V16H9V5z" fill="#FF1E00" />
                    <path d="M13 8.5l8 2.2-1.2 4.3-6.8-.9V8.5z" fill="#FAF9F6" />
                    <circle cx="18.1" cy="12.2" r="1.8" fill="#0B0B0D" />
                  </svg>
                </div>
                <div class="grid flex-1 text-left text-sm leading-tight">
                  <span class="truncate font-semibold">La Planque</span>
                  <span class="truncate text-xs">{{ activeProduct.label }}</span>
                </div>
              </router-link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent>
        <!-- Produits -->
        <SidebarGroup>
          <SidebarGroupLabel>Produits</SidebarGroupLabel>
          <SidebarMenu>
            <SidebarMenuItem v-for="p in products" :key="p.id">
              <SidebarMenuButton
                as-child
                :is-active="activeProduct.id === p.id"
                :tooltip="p.label"
                @click="goProduct(p)"
              >
                <button type="button">
                  <component :is="p.icon" />
                  <span>{{ p.label }}</span>
                </button>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>

        <SidebarSeparator />

        <!-- Pages du produit actif -->
        <SidebarGroup>
          <SidebarGroupLabel>{{ activeProduct.label }}</SidebarGroupLabel>
          <SidebarMenu>
            <SidebarMenuItem v-for="pg in activeProduct.pages" :key="pg.to">
              <SidebarMenuButton
                as-child
                :is-active="route.path === pg.to"
                :tooltip="pg.label"
              >
                <router-link :to="pg.to">
                  <component :is="pg.icon" />
                  <span>{{ pg.label }}</span>
                  <SidebarMenuBadge
                    v-if="pg.badge && pg.badge() > 0"
                    class="border border-warning/40 bg-warning/10 text-warning"
                  >{{ pg.badge() }}</SidebarMenuBadge>
                </router-link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" as-child :tooltip="'Toi'">
              <button type="button" class="cursor-pointer">
                <Avatar size="sm" class="bg-gradient-to-br from-accent/60 to-info/60">
                  <AvatarFallback class="bg-transparent text-white font-medium">E</AvatarFallback>
                </Avatar>
                <div class="grid flex-1 text-left text-sm leading-tight">
                  <span class="truncate font-medium">Toi</span>
                  <span class="truncate text-xs">{{ daemonAlive ? 'daemon actif' : 'mode local' }}</span>
                </div>
              </button>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>

    <SidebarInset>
      <!-- Topbar -->
      <header class="bg-background/95 supports-[backdrop-filter]:bg-background/60 sticky top-0 z-40 flex h-14 shrink-0 items-center gap-2 border-b px-3 backdrop-blur">
        <SidebarTrigger class="-ml-1" />
        <Separator orientation="vertical" class="mr-1 data-[orientation=vertical]:h-4" />

        <div class="flex items-center gap-2 select-none">
          <div class="flex h-5 w-5 items-center justify-center rounded bg-[#0B0B0D] ring-1 ring-border">
            <svg viewBox="0 0 32 32" class="size-3.5" aria-hidden="true">
              <path d="M9 5h14v11h-6.5l-4.5 9.5V16H9V5z" fill="#FF1E00" />
              <path d="M13 8.5l8 2.2-1.2 4.3-6.8-.9V8.5z" fill="#FAF9F6" />
              <circle cx="18.1" cy="12.2" r="1.8" fill="#0B0B0D" />
            </svg>
          </div>
          <span class="text-sm font-semibold tracking-tight">La Planque</span>
          <template v-if="pageLabel">
            <span class="text-muted-foreground mx-0.5 text-xs">/</span>
            <span class="text-muted-foreground text-xs">{{ pageLabel }}</span>
          </template>
        </div>

        <Button
          variant="outline"
          size="sm"
          class="mx-auto hidden w-full max-w-80 justify-between gap-2 text-muted-foreground md:flex"
          @click="paletteOpen = true"
        >
          <span class="flex items-center gap-2">
            <SearchIcon />
            <span class="text-xs">Rechercher…</span>
          </span>
          <kbd class="bg-muted text-muted-foreground pointer-events-none inline-flex h-4 items-center gap-0.5 rounded border px-1 font-mono text-[10px] font-medium">⌘K</kbd>
        </Button>

        <div class="ml-auto flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            @click="onPaletteAction('scan')"
            :title="`Lancer un scan sur « ${cfg.activePipeline?.name ?? '—'} »`"
          >
            <PlayIcon data-icon="inline-start" />
            Scan
          </Button>
          <PipelinePicker />
          <Badge variant="outline" :class="saveStatus.cls" :title="saveStatus.title" class="hidden h-6 font-mono text-[10px] sm:inline-flex">
            {{ saveStatus.label }}
          </Badge>
          <Badge
            variant="outline"
            :class="qoeMock ? 'border-warning/40 text-warning' : 'border-accent/40 text-accent'"
            class="hidden h-6 font-mono text-[10px] lg:inline-flex"
          >{{ qoeMock ? 'QOE MOCK' : 'QOE LIVE' }}</Badge>
          <Badge
            variant="outline"
            :class="daemonAlive ? 'border-accent/40 text-accent' : 'text-muted-foreground'"
            class="hidden h-6 font-mono text-[10px] sm:inline-flex"
            :title="daemonTitle"
          >{{ daemonLabel }}</Badge>

          <!-- Profil OAuth qoe.fi -->
          <DropdownMenu v-if="auth.isAuthenticated && auth.user">
            <DropdownMenuTrigger as-child>
              <button class="relative flex items-center gap-2 rounded-full focus:outline-none focus:ring-2 focus:ring-primary/20 cursor-pointer">
                <Avatar size="sm" class="h-7 w-7 border border-border/80">
                  <AvatarImage v-if="auth.user.avatar" :src="auth.user.avatar" :alt="auth.user.name" />
                  <AvatarFallback class="bg-gradient-to-br from-emerald-500/80 to-sky-500/80 text-white text-xs font-semibold">
                    {{ (auth.user.name || auth.user.email || 'U')[0].toUpperCase() }}
                  </AvatarFallback>
                </Avatar>
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-56">
              <DropdownMenuLabel class="font-normal">
                <div class="flex flex-col space-y-1">
                  <p class="text-xs font-semibold leading-none truncate">{{ auth.user.name }}</p>
                  <p class="text-[10px] text-muted-foreground truncate">{{ auth.user.email }}</p>
                  <div class="pt-1">
                    <span class="inline-flex items-center rounded-md bg-primary/10 px-1.5 py-0.5 text-[9px] font-semibold text-primary uppercase">
                      {{ auth.user.role || 'Membre' }}
                    </span>
                  </div>
                </div>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem as-child>
                <router-link to="/settings" class="flex items-center gap-2 cursor-pointer text-xs">
                  <SettingsIcon class="h-3.5 w-3.5" />
                  <span>Paramètres & Équipe</span>
                </router-link>
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem @click="auth.logout()" class="text-destructive focus:text-destructive flex items-center gap-2 cursor-pointer text-xs">
                <LogOutIcon class="h-3.5 w-3.5" />
                <span>Se déconnecter</span>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>

          <!-- Bouton Connexion si non authentifié -->
          <Button
            v-else
            variant="outline"
            size="sm"
            class="h-7 gap-1.5 border-primary/30 bg-primary/10 text-primary hover:bg-primary/20 text-xs font-semibold px-2.5"
            @click="auth.login"
            title="Se connecter avec votre compte qoe.fi"
          >
            <ShieldCheckIcon class="h-3.5 w-3.5" />
            <span>Connexion qoe.fi</span>
          </Button>
        </div>
      </header>

      <div class="flex-1 p-6 lg:p-8">
        <slot />
      </div>
    </SidebarInset>

    <CommandPalette
      :groups="paletteGroups"
      :open="paletteOpen"
      @update:open="paletteOpen = $event"
      @action="onPaletteAction"
    />
  </SidebarProvider>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  RadioTowerIcon, VoteIcon, ClapperboardIcon, SettingsIcon, GlobeIcon, FolderKanbanIcon,
  CalendarDaysIcon, WavesIcon, RssIcon, WorkflowIcon, PenLineIcon, SendIcon, CpuIcon,
  PlayIcon, SearchIcon, LogOutIcon, ShieldCheckIcon,
} from '@lucide/vue'
import { Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarGroupLabel, SidebarHeader, SidebarInset, SidebarMenu, SidebarMenuBadge, SidebarMenuButton, SidebarMenuItem, SidebarProvider, SidebarRail, SidebarSeparator, SidebarTrigger } from './components/ui/sidebar'
import { Avatar, AvatarFallback, AvatarImage } from './components/ui/avatar'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from './components/ui/dropdown-menu'
import { Badge } from './components/ui/badge'
import { Button } from './components/ui/button'
import { Separator } from './components/ui/separator'
import CommandPalette from './components/CommandPalette.vue'
import PipelinePicker from './components/PipelinePicker.vue'
import { useConfigStore } from './stores/config'
import { useSystemStore } from './stores/system'
import { useAuthStore } from './stores/auth'

const route = useRoute()
const router = useRouter()
const paletteOpen = ref(false)
const cfg = useConfigStore()
const system = useSystemStore()
const auth = useAuthStore()

// Le thème vit sur <html>.
onMounted(() => {
  document.documentElement.setAttribute('data-theme', 'dark')
  system.fetchHealth()
})

// Auto-refresh léger (30s) pour la topbar + badges.
let heartbeat: ReturnType<typeof setInterval> | null = null
onMounted(() => { heartbeat = setInterval(() => system.fetchHealth(), 30_000) })
onUnmounted(() => { if (heartbeat) clearInterval(heartbeat) })

// ── Produits (sidebar) + leurs pages ──
interface Page { to: string; label: string; icon: Component; badge?: () => number }
interface Product { id: string; label: string; icon: Component; hint?: string; pages: Page[] }

const products: Product[] = [
  {
    id: 'signaux',
    label: 'Signaux',
    icon: RadioTowerIcon,
    pages: [
      { to: '/', label: 'Dépêches & Direct', icon: WavesIcon, badge: () => system.counts.PENDING ?? 0 },
      { to: '/dossiers', label: 'Dossiers', icon: FolderKanbanIcon },
      { to: '/agenda', label: 'Agenda & Tâches', icon: CalendarDaysIcon },
      { to: '/sources', label: 'Sources', icon: RssIcon },
      { to: '/diffusion', label: 'Diffusion', icon: SendIcon },
    ],
  },
  { id: 'site', label: 'Site public', icon: GlobeIcon, pages: [{ to: '/site', label: 'Site public', icon: GlobeIcon }] },
  { id: 'elections', label: 'Élections', icon: VoteIcon, pages: [{ to: '/elections', label: 'Élections', icon: VoteIcon }] },
  { id: 'slide', label: 'Slide', icon: ClapperboardIcon, hint: 'bientôt', pages: [{ to: '/slide', label: 'Slide', icon: ClapperboardIcon }] },
  { id: 'settings', label: 'Paramètres', icon: SettingsIcon, pages: [{ to: '/settings', label: 'Système', icon: CpuIcon }] },
]

// Anciens chemins (redirects actifs dans le router) → produit.
const legacyToProduct: Record<string, string> = {
  '/emploi-du-temps': 'signaux',
  '/signaux': 'signaux',
  '/agenda': 'signaux',
  '/atelier': 'signaux', '/filtres': 'signaux',
  '/ia': 'signaux', '/formats': 'signaux', '/partage': 'signaux',
  '/planning': 'signaux', '/schedule': 'signaux', '/hub': 'signaux',
  '/systeme': 'settings', '/users': 'settings',
}

const activeProduct = computed<Product>(() => {
  const path = route.path
  for (const p of products) if (p.pages.some(pg => pg.to === path)) return p
  if (legacyToProduct[path]) return products.find(p => p.id === legacyToProduct[path]) ?? products[0]
  return products[0]
})

const pageLabel = computed(() => {
  if (route.path === '/') return ''
  const pg = activeProduct.value.pages.find(x => x.to === route.path)
  return pg?.label ?? activeProduct.value.label
})

const paletteGroups = computed(() => [
  ...products.map(p => ({
    title: p.label,
    items: p.pages.map(pg => ({ to: pg.to, label: pg.label, icon: pg.icon })),
  })),
  { title: '⚡ Actions', items: [{ action: 'scan', label: 'Lancer un scan', icon: PlayIcon }] },
])

function goProduct(p: Product) {
  if (route.path === p.pages[0].to) return
  router.push(p.pages[0].to)
}

// ── Palette de commandes : le scan est réel (pipeline actif) ──
async function onPaletteAction(id: string) {
  if (id === 'scan' || id === 'trigger-scan') await system.triggerScan()
}

// ── Statuts réels du daemon ──
const daemonAlive = computed(() => !!system.daemon && !system.error)
const qoeMock = computed(() => system.daemon?.qoeMock ?? true)
const daemonLabel = computed(() => (daemonAlive.value ? '⚙ daemon' : '⚙ local'))
const daemonTitle = computed(() =>
  daemonAlive.value ? 'Daemon actif — config.yaml synchronisé' : 'Daemon injoignable — config locale (localStorage)'
)

// ── Indicateur de sauvegarde : tout est gardé automatiquement ──
const saveStatus = computed(() => {
  if (cfg.saveState === 'saving') return { label: 'Enregistrement…', cls: 'border-warning/40 text-warning bg-warning/10', title: 'Écriture en cours…' }
  if (cfg.dirty) return { label: 'Modifications en attente…', cls: 'border-warning/40 text-warning bg-warning/10', title: 'Sauvegarde dans quelques instants' }
  if (cfg.saveState === 'error') {
    if (!daemonAlive.value) return { label: '⚠ Daemon arrêté — en attente', cls: 'border-warning/40 text-warning bg-warning/10', title: 'Sauvegarde locale OK — config.yaml sera synchronisée automatiquement au redémarrage du daemon' }
    return { label: '⚠ Échec enregistrement', cls: 'border-destructive/40 text-destructive bg-destructive/10', title: "Impossible d'écrire la config — clique pour réessayer" }
  }
  if (cfg.lastSavedAt) {
    const hhmm = cfg.lastSavedAt.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })
    return { label: `✓ Enregistré ${hhmm}`, cls: 'border-accent/40 text-accent bg-accent/10', title: 'Tout est gardé (localStorage + config.yaml)' }
  }
  return { label: 'Autosave actif', cls: 'text-muted-foreground', title: 'Chaque modification est enregistrée automatiquement' }
})
</script>
