<!-- AppShell — console Linear ultra-sobre : 4 entrées sidebar (Actu+Robot unifiés). -->
<template>
  <SidebarProvider>
    <Sidebar collapsible="icon">
      <SidebarHeader class="px-2 pt-3 pb-1">
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" as-child>
              <router-link to="/">
                <div class="flex aspect-square size-7 items-center justify-center rounded-md bg-[#0B0B0D] ring-1 ring-border">
                  <svg viewBox="0 0 32 32" class="size-5" aria-hidden="true">
                    <path d="M9 5h14v11h-6.5l-4.5 9.5V16H9V5z" fill="#FF1E00" />
                    <path d="M13 8.5l8 2.2-1.2 4.3-6.8-.9V8.5z" fill="#FAF9F6" />
                    <circle cx="18.1" cy="12.2" r="1.8" fill="#0B0B0D" />
                  </svg>
                </div>
                <span class="truncate text-sm font-semibold tracking-tight">La Planque</span>
              </router-link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>

      <SidebarContent class="px-1 pt-2">
        <SidebarGroup>
          <SidebarMenu class="gap-0.5">
            <SidebarMenuItem v-for="item in mainNav" :key="item.id">
              <SidebarMenuButton
                as-child
                :is-active="activeSection?.id === item.id"
                :tooltip="item.label"
              >
                <router-link :to="item.to">
                  <component :is="item.icon" />
                  <span>{{ item.label }}</span>
                  <SidebarMenuBadge
                    v-if="item.badge && item.badge() > 0"
                    class="border border-warning/40 bg-warning/10 text-warning"
                  >{{ item.badge() }}</SidebarMenuBadge>
                </router-link>
              </SidebarMenuButton>
            </SidebarMenuItem>
          </SidebarMenu>
        </SidebarGroup>
      </SidebarContent>

      <SidebarFooter class="px-1 pb-3">
        <SidebarMenu class="gap-0.5">
          <SidebarMenuItem>
            <SidebarMenuButton
              as-child
              :is-active="activeSection?.id === 'reglages'"
              tooltip="Réglages"
            >
              <router-link to="/settings">
                <SettingsIcon />
                <span>Réglages</span>
              </router-link>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>

    <SidebarInset class="min-w-0">
      <!-- Topbar épurée -->
      <header class="bg-background/95 supports-[backdrop-filter]:bg-background/80 sticky top-0 z-40 flex h-12 shrink-0 items-center gap-2 border-b px-4 backdrop-blur">
        <SidebarTrigger class="-ml-1" />
        <Separator orientation="vertical" class="mr-1 data-[orientation=vertical]:h-4" />
        <span class="text-sm font-medium tracking-tight truncate">{{ activeSection?.label ?? 'La Planque' }}</span>

        <div class="ml-auto flex items-center gap-2">
          <button
            type="button"
            class="hidden md:inline-flex h-7 items-center gap-2 rounded-md border border-border/80 bg-muted/30 px-2.5 text-xs text-muted-foreground hover:text-foreground hover:bg-muted transition-colors cursor-pointer"
            @click="paletteOpen = true"
          >
            <SearchIcon class="size-3.5" aria-hidden="true" />
            <span>Rechercher</span>
            <kbd class="font-mono text-[10px]">⌘K</kbd>
          </button>

          <Button
            v-if="activeSection?.id === 'redaction'"
            variant="outline"
            size="sm"
            class="h-7 px-2.5 text-xs"
            @click="onPaletteAction('scan')"
            title="Lancer un scan maintenant"
          >
            <PlayIcon class="size-3 mr-1" />
            Scan
          </Button>

          <DropdownMenu v-if="auth.isAuthenticated && auth.user">
            <DropdownMenuTrigger as-child>
              <button
                class="relative flex items-center rounded-full focus:outline-none focus:ring-2 focus:ring-primary/20 cursor-pointer"
                :title="statusTooltip"
                :aria-label="'Menu utilisateur — ' + statusTooltip"
              >
                <Avatar size="sm" class="h-7 w-7 border border-border/80">
                  <AvatarImage v-if="auth.user.avatar" :src="auth.user.avatar" :alt="auth.user.name" />
                  <AvatarFallback class="bg-muted text-foreground text-[11px] font-semibold">
                    {{ (auth.user.name || auth.user.email || 'U')[0].toUpperCase() }}
                  </AvatarFallback>
                </Avatar>
                <span
                  class="absolute -bottom-0.5 -right-0.5 size-2.5 rounded-full ring-2 ring-background"
                  :class="daemonAlive ? 'bg-emerald-500' : 'bg-warning'"
                ></span>
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="w-52">
              <DropdownMenuLabel class="font-normal">
                <p class="text-xs font-medium truncate">{{ auth.user.name }}</p>
                <p class="text-[11px] text-muted-foreground truncate">{{ daemonAlive ? 'Robot en ligne' : 'Robot hors ligne' }}</p>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem as-child>
                <router-link to="/settings" class="flex items-center gap-2 cursor-pointer text-xs">
                  <SettingsIcon class="h-3.5 w-3.5" />
                  <span>Réglages</span>
                </router-link>
              </DropdownMenuItem>
              <DropdownMenuItem @click="auth.logout()" class="text-destructive focus:text-destructive flex items-center gap-2 cursor-pointer text-xs">
                <LogOutIcon class="h-3.5 w-3.5" />
                <span>Se déconnecter</span>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>

          <Button
            v-else
            variant="outline"
            size="sm"
            class="h-7 text-xs px-2.5"
            @click="auth.login"
          >
            Connexion
          </Button>
        </div>
      </header>

      <!-- Barre de sous-onglets fine (underline) uniquement si la section a plusieurs vues -->
      <nav
        v-if="activeSection && activeSection.tabs && activeSection.tabs.length > 1"
        aria-label="Sous-navigation"
        class="sticky top-12 z-30 flex h-10 items-center gap-5 border-b bg-background/95 px-5 backdrop-blur overflow-x-auto"
      >
        <router-link
          v-for="tab in activeSection.tabs"
          :key="tab.to"
          :to="tab.to"
          class="relative flex h-full items-center whitespace-nowrap text-xs font-medium transition-colors"
          :class="isTabActive(tab.to) ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
        >
          <span>{{ tab.label }}</span>
          <span
            v-if="isTabActive(tab.to)"
            class="absolute inset-x-0 bottom-0 h-[2px] bg-foreground rounded-t"
          ></span>
        </router-link>
      </nav>

      <TokenHealthBanner />

      <main class="flex-1 min-w-0 px-5 py-4 sm:px-6">
        <slot />
      </main>
    </SidebarInset>

    <CommandPalette
      :groups="paletteGroups"
      :open="paletteOpen"
      @update:open="paletteOpen = $event"
      @action="onPaletteAction"
    />

    <Teleport to="body">
      <Transition name="fadeup">
        <div
          v-if="configStore.dirty"
          class="pointer-events-auto fixed bottom-5 left-1/2 z-[60] flex -translate-x-1/2 items-center gap-3 rounded-lg border border-amber-500/40 bg-card/95 px-4 py-2 text-xs shadow-2xl backdrop-blur"
        >
          <span class="size-2 rounded-full bg-amber-400"></span>
          <span class="font-medium text-foreground">Modifications non enregistrées</span>
          <div class="flex items-center gap-1.5">
            <Button
              variant="outline"
              size="sm"
              class="h-7 px-2.5 text-xs"
              :disabled="configStore.saveState === 'saving'"
              @click="configStore.discardChanges()"
            >
              Annuler
            </Button>
            <Button
              size="sm"
              class="h-7 px-2.5 text-xs"
              :disabled="configStore.saveState === 'saving'"
              @click="configStore.save()"
            >
              {{ configStore.saveState === 'saving' ? 'Enregistrement…' : 'Enregistrer' }}
            </Button>
          </div>
        </div>
      </Transition>
    </Teleport>
  </SidebarProvider>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import {
  ClapperboardIcon, GlobeIcon, InboxIcon,
  LogOutIcon, PlayIcon, SearchIcon, SettingsIcon,
} from '@lucide/vue'
import { Sidebar, SidebarContent, SidebarFooter, SidebarGroup, SidebarHeader, SidebarInset, SidebarMenu, SidebarMenuBadge, SidebarMenuButton, SidebarMenuItem, SidebarProvider, SidebarRail, SidebarTrigger } from './components/ui/sidebar'
import { Avatar, AvatarFallback, AvatarImage } from './components/ui/avatar'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from './components/ui/dropdown-menu'
import { Button } from './components/ui/button'
import { Separator } from './components/ui/separator'
import CommandPalette from './components/CommandPalette.vue'
import TokenHealthBanner from './components/TokenHealthBanner.vue'
import { useSystemStore } from './stores/system'
import { useAuthStore } from './stores/auth'
import { useConfigStore } from './stores/config'

const route = useRoute()
const paletteOpen = ref(false)
const system = useSystemStore()
const auth = useAuthStore()
const configStore = useConfigStore()

function onKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's' && configStore.dirty) {
    e.preventDefault()
    configStore.save()
  }
}

function onBeforeUnload(e: BeforeUnloadEvent) {
  if (!configStore.dirty) return
  e.preventDefault()
  e.returnValue = ''
}

onMounted(() => {
  document.documentElement.setAttribute('data-theme', 'dark')
  system.fetchHealth()
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('beforeunload', onBeforeUnload)
})

let heartbeat: ReturnType<typeof setInterval> | null = null
onMounted(() => { heartbeat = setInterval(() => system.fetchHealth(), 30_000) })
onUnmounted(() => {
  if (heartbeat) clearInterval(heartbeat)
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('beforeunload', onBeforeUnload)
})

interface SubTab { to: string; label: string }
interface NavSection {
  id: string
  label: string
  to: string
  icon: Component
  paths: string[]
  tabs?: SubTab[]
  badge?: () => number
}

const mainNav: NavSection[] = [
  {
    id: 'redaction',
    label: 'Rédaction',
    to: '/',
    icon: InboxIcon,
    paths: ['/', '/signaux', '/dossiers', '/agenda', '/sources', '/diffusion'],
    badge: () => system.counts.PENDING ?? 0,
  },
  {
    id: 'site',
    label: 'Site public',
    to: '/site',
    icon: GlobeIcon,
    paths: ['/site'],
  },
  {
    id: 'slides',
    label: 'Slides',
    to: '/slide',
    icon: ClapperboardIcon,
    paths: ['/slide'],
  },
]

const settingsSection: NavSection = {
  id: 'reglages',
  label: 'Réglages',
  to: '/settings',
  icon: SettingsIcon,
  paths: ['/settings', '/elections'],
  tabs: [
    { to: '/settings', label: 'Système' },
    { to: '/elections', label: 'Bases Élections' },
  ],
}

const allSections = [...mainNav, settingsSection]

const activeSection = computed<NavSection | undefined>(() => {
  return allSections.find((s) => s.paths.includes(route.path)) ?? mainNav[0]
})

function isTabActive(to: string) {
  if (to === '/') return route.path === '/' || route.path === '/signaux'
  return route.path === to
}

const paletteGroups = computed(() => [
  {
    title: 'Navigation',
    items: [
      { to: '/', label: 'Rédaction · Signaux', icon: InboxIcon },
      { to: '/dossiers', label: 'Rédaction · Sujets suivis', icon: InboxIcon },
      { to: '/sources', label: 'Rédaction · Sources', icon: InboxIcon },
      { to: '/diffusion', label: 'Rédaction · Diffusion', icon: InboxIcon },
      { to: '/site', label: 'Site public', icon: GlobeIcon },
      { to: '/slide', label: 'Slides', icon: ClapperboardIcon },
      { to: '/settings', label: 'Réglages · Système', icon: SettingsIcon },
      { to: '/elections', label: 'Réglages · Élections', icon: SettingsIcon },
    ],
  },
  { title: 'Actions', items: [{ action: 'scan', label: 'Lancer un scan', icon: PlayIcon }] },
])

async function onPaletteAction(id: string) {
  if (id === 'scan' || id === 'trigger-scan') await system.triggerScan()
}

const daemonAlive = computed(() => !!system.daemon && !system.error)
const qoeMock = computed(() => system.daemon?.qoeMock ?? true)
const statusTooltip = computed(() => {
  if (!daemonAlive.value) return 'Robot hors ligne'
  return `Robot en ligne · ${qoeMock.value ? 'qoe.fi test' : 'qoe.fi actif'}`
})
</script>
