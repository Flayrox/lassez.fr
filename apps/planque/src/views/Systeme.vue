<template>
  <div class="mx-auto max-w-3xl space-y-6 pb-16">
    <!-- Onglets underline plats -->
    <div class="flex items-center gap-5 border-b text-xs font-medium">
      <button
        type="button"
        class="relative pb-2.5 transition-colors cursor-pointer"
        :class="activeTab === 'general' ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
        @click="activeTab = 'general'"
      >
        Général
        <span v-if="activeTab === 'general'" class="absolute inset-x-0 bottom-0 h-[2px] bg-foreground rounded-t"></span>
      </button>
      <button
        type="button"
        class="relative pb-2.5 transition-colors cursor-pointer"
        :class="activeTab === 'keys' ? 'text-foreground' : 'text-muted-foreground hover:text-foreground'"
        @click="activeTab = 'keys'"
      >
        Clés &amp; IA
        <span v-if="activeTab === 'keys'" class="absolute inset-x-0 bottom-0 h-[2px] bg-foreground rounded-t"></span>
      </button>
    </div>

    <!-- ═══ GÉNÉRAL ═══ -->
    <div v-show="activeTab === 'general'" class="space-y-8">
      <!-- Santé du robot : 1 ligne + pastilles compactes -->
      <section class="space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
            <span class="size-2 rounded-full" :class="system.daemon && !system.error ? 'bg-emerald-500' : 'bg-warning'"></span>
            <span class="font-medium">{{ system.daemon && !system.error ? 'Robot en ligne' : 'Robot hors ligne' }}</span>
            <span class="text-muted-foreground">Uptime {{ uptime }}</span>
            <span class="text-muted-foreground">{{ cycles }} cycles</span>
            <span class="text-muted-foreground">{{ lastCycle }}</span>
          </div>
          <div class="flex items-center gap-1.5">
            <Button variant="ghost" size="sm" class="h-7 px-2 text-xs" :disabled="system.loading" @click="refresh">
              <RefreshCwIcon class="size-3 mr-1" />
              Rafraîchir
            </Button>
            <Button variant="outline" size="sm" class="h-7 px-2.5 text-xs" :disabled="system.scanning" @click="scan">
              <PlayIcon class="size-3 mr-1" />
              Scan
            </Button>
          </div>
        </div>

        <div v-if="system.bricks.length > 0" class="flex flex-wrap gap-1.5">
          <span
            v-for="b in system.bricks"
            :key="b.type"
            class="inline-flex items-center gap-1.5 rounded-full border border-border/80 bg-muted/20 px-2.5 py-0.5 text-[11px]"
            :title="b.lastError || statusLabel(b)"
          >
            <span class="size-1.5 rounded-full" :class="dotClass(b.status)"></span>
            <span>{{ b.label }}</span>
          </span>
        </div>
        <p v-if="system.error" class="text-xs text-destructive">{{ system.error }}</p>
      </section>

      <!-- Journaux -->
      <section class="space-y-1">
        <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground pb-1">Journaux</h2>
        <div class="divide-y divide-border/60 border-y border-border/60">
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Niveau de détail</span>
            <Select
              :model-value="store.systeme.niveauLogs"
              @update:model-value="(v) => { store.systeme.niveauLogs = String(v ?? 'INFO'); store.markDirty() }"
            >
              <SelectTrigger class="h-8 w-32 text-xs">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="DEBUG">DEBUG</SelectItem>
                <SelectItem value="INFO">INFO</SelectItem>
                <SelectItem value="WARN">WARN</SelectItem>
                <SelectItem value="ERROR">ERROR</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Rétention (jours)</span>
            <Input
              type="number"
              class="h-8 w-24 text-xs"
              :model-value="store.systeme.garderLogsJours"
              @update:model-value="(v) => { store.systeme.garderLogsJours = Number(v); store.markDirty() }"
            />
          </div>
          <div class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs font-medium">Miroir temps réel</span>
            <Switch
              :model-value="store.systeme.miroirLogs"
              @update:model-value="(v: boolean) => { store.systeme.miroirLogs = v; store.markDirty() }"
            />
          </div>
        </div>
      </section>

      <!-- Équipe -->
      <section class="space-y-1">
        <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground pb-1">Équipe</h2>
        <div class="divide-y divide-border/60 border-y border-border/60">
          <div v-if="auth.isAuthenticated && auth.user" class="flex items-center justify-between gap-4 py-3">
            <div class="flex items-center gap-2.5 min-w-0">
              <div class="size-7 shrink-0 overflow-hidden rounded-full bg-muted flex items-center justify-center text-xs font-semibold">
                <img v-if="auth.user.avatar" :src="auth.user.avatar" :alt="auth.user.name" class="h-full w-full object-cover" />
                <span v-else>{{ (auth.user.name || auth.user.email || 'U')[0] }}</span>
              </div>
              <div class="min-w-0">
                <p class="text-xs font-medium truncate">{{ auth.user.name }}</p>
                <p class="text-[11px] text-muted-foreground truncate">{{ auth.user.email }}</p>
              </div>
            </div>
            <div class="flex items-center gap-2 shrink-0">
              <span class="rounded bg-muted px-2 py-0.5 text-[10px] font-semibold uppercase">{{ auth.user.role || 'Membre' }}</span>
              <button type="button" class="text-xs text-muted-foreground hover:text-destructive cursor-pointer" @click="auth.logout()">
                Déconnecter
              </button>
            </div>
          </div>
          <div v-else class="flex items-center justify-between gap-4 py-3">
            <span class="text-xs text-muted-foreground">Non connecté</span>
            <Button size="sm" variant="outline" class="h-7 text-xs" @click="auth.login">Connexion qoe.fi</Button>
          </div>
        </div>
      </section>

      <details class="group">
        <summary class="cursor-pointer list-none text-xs font-medium text-muted-foreground hover:text-foreground inline-flex items-center gap-1">
          <ChevronRightIcon class="size-3.5 transition-transform group-open:rotate-90" />
          <span>Stockage &amp; fichiers</span>
        </summary>
        <ul class="mt-2 space-y-1 border-l-2 border-border pl-4 font-mono text-[11px] text-muted-foreground">
          <li>daemon/config/config.yaml</li>
          <li>daemon/config/site-settings.json</li>
          <li>daemon/config/.secrets.yaml</li>
          <li>data/pipeline.db</li>
          <li>api.qoe.fi</li>
        </ul>
      </details>
    </div>

    <!-- ═══ CLÉS & IA (accordéons compacts) ═══ -->
    <div v-show="activeTab === 'keys'" class="divide-y divide-border/60 border-y border-border/60">
      <!-- qoe.fi -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            qoe.fi
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="qoeMock ? 'text-warning' : 'text-emerald-400'">
            <span class="size-1.5 rounded-full" :class="qoeMock ? 'bg-warning' : 'bg-emerald-500'"></span>
            {{ qoeMock ? 'Mode test' : 'Branché' }}
          </span>
        </summary>
        <div class="mt-3 space-y-3 pl-5">
          <div class="grid gap-3 sm:grid-cols-2">
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">Clé API</Label>
              <Input type="password" class="h-8 text-xs" :model-value="store.secrets.qoeApiKey" @update:model-value="(v) => { store.secrets.qoeApiKey = String(v); store.markDirty() }" />
            </div>
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">ID de publication</Label>
              <Input class="h-8 text-xs" :model-value="store.secrets.qoePublicationId" @update:model-value="(v) => { store.secrets.qoePublicationId = String(v); store.markDirty() }" />
            </div>
          </div>
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">Base URL</Label>
            <Input class="h-8 font-mono text-xs" :model-value="store.secrets.qoeBaseUrl" @update:model-value="(v) => { store.secrets.qoeBaseUrl = String(v); store.markDirty() }" />
          </div>
        </div>
      </details>

      <!-- Vertex AI -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            Vertex AI (principal)
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="vertexConfigured ? 'text-emerald-400' : 'text-muted-foreground'">
            <span class="size-1.5 rounded-full" :class="vertexConfigured ? 'bg-emerald-500' : 'bg-border'"></span>
            {{ vertexConfigured ? 'Configuré' : 'Inactif' }}
          </span>
        </summary>
        <div class="mt-3 space-y-3 pl-5">
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">JSON compte de service</Label>
            <Textarea
              :rows="4"
              class="font-mono text-xs"
              :model-value="vertexShown ? store.secrets.vertexServiceAccount : (vertexConfigured ? '•••••••• (cliquer pour éditer)' : '')"
              @focus="vertexShown = true"
              @blur="vertexShown = false"
              @update:model-value="(v) => { store.secrets.vertexServiceAccount = String(v).trim(); store.markDirty() }"
              placeholder='{ "type": "service_account", ... }'
            />
          </div>
          <div class="flex flex-wrap items-end justify-between gap-3">
            <div class="space-y-1">
              <Label class="text-[11px] text-muted-foreground">Région</Label>
              <Input class="h-8 w-40 text-xs" placeholder="global" :model-value="store.secrets.vertexRegion" @update:model-value="(v) => { store.secrets.vertexRegion = String(v).trim() || 'global'; store.markDirty() }" />
            </div>
            <Button variant="outline" size="sm" class="h-8 text-xs" :disabled="vertexTesting || !vertexConfigured" @click="testVertex">
              {{ vertexTesting ? 'Test…' : 'Tester' }}
            </Button>
          </div>
          <p v-if="vertexResult" class="text-xs" :class="vertexResult.ok ? 'text-emerald-400' : 'text-destructive'">
            {{ vertexResult.ok ? `OK · ${vertexResult.latencyMs} ms · ${vertexResult.model}` : vertexResult.error }}
          </p>
        </div>
      </details>

      <!-- Gemini API -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            Gemini API (repli)
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="geminiConfigured ? 'text-warning' : 'text-muted-foreground'">
            <span class="size-1.5 rounded-full" :class="geminiConfigured ? 'bg-warning' : 'bg-border'"></span>
            {{ geminiConfigured ? 'Configuré' : 'Inactif' }}
          </span>
        </summary>
        <div class="mt-3 space-y-3 pl-5">
          <div class="flex flex-wrap items-end gap-2">
            <div class="flex-1 min-w-[200px] space-y-1">
              <Label class="text-[11px] text-muted-foreground">Clé API Gemini</Label>
              <Input type="password" class="h-8 text-xs" placeholder="AIza…" :model-value="store.secrets.geminiApiKey" @update:model-value="(v) => { store.secrets.geminiApiKey = String(v).trim(); store.markDirty() }" />
            </div>
            <Button variant="outline" size="sm" class="h-8 text-xs" :disabled="geminiTesting || !geminiConfigured" @click="testGeminiKey">
              {{ geminiTesting ? 'Test…' : 'Tester' }}
            </Button>
          </div>
          <p v-if="geminiResult" class="text-xs" :class="geminiResult.ok ? 'text-emerald-400' : 'text-destructive'">
            {{ geminiResult.ok ? `OK · ${geminiResult.latencyMs} ms · ${geminiResult.model}` : geminiResult.error }}
          </p>
        </div>
      </details>

      <!-- Google Images -->
      <details class="group py-3">
        <summary class="flex cursor-pointer list-none items-center justify-between gap-3">
          <span class="inline-flex items-center gap-1.5 text-xs font-medium">
            <ChevronRightIcon class="size-3.5 text-muted-foreground transition-transform group-open:rotate-90" />
            Google Images (optionnel)
          </span>
          <span class="inline-flex items-center gap-1.5 text-[11px]" :class="cseConfigured ? 'text-emerald-400' : 'text-muted-foreground'">
            <span class="size-1.5 rounded-full" :class="cseConfigured ? 'bg-emerald-500' : 'bg-border'"></span>
            {{ cseConfigured ? 'Actif' : 'Wikimedia' }}
          </span>
        </summary>
        <div class="mt-3 grid gap-3 sm:grid-cols-2 pl-5">
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">Clé API CSE</Label>
            <Input type="password" class="h-8 text-xs" placeholder="AIza…" :model-value="store.secrets.googleCseApiKey" @update:model-value="(v) => { store.secrets.googleCseApiKey = String(v).trim(); store.markDirty() }" />
          </div>
          <div class="space-y-1">
            <Label class="text-[11px] text-muted-foreground">ID moteur (cx)</Label>
            <Input class="h-8 text-xs" :model-value="store.secrets.googleCseId" @update:model-value="(v) => { store.secrets.googleCseId = String(v).trim(); store.markDirty() }" />
          </div>
        </div>
      </details>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ChevronRightIcon, PlayIcon, RefreshCwIcon } from '@lucide/vue'
import { useConfigStore } from '../stores/config'
import { useSystemStore } from '../stores/system'
import { useAuthStore } from '../stores/auth'
import { api } from '../lib/api'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { Label } from '../components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../components/ui/select'
import { Switch } from '../components/ui/switch'
import { Textarea } from '../components/ui/textarea'
import { toast } from 'vue-sonner'

const store = useConfigStore()
const system = useSystemStore()
const auth = useAuthStore()
const activeTab = ref<'general' | 'keys'>('general')

onMounted(() => system.fetchHealth())

async function refresh() { await system.fetchHealth() }
async function scan() {
  try {
    await system.triggerScan()
    await system.fetchHealth()
    setTimeout(() => system.fetchHealth(), 6000)
    toast.success('Scan lancé')
  } catch {
    toast.error('Robot injoignable')
  }
}

function dotClass(status: string): string {
  switch (status) {
    case 'ok': return 'bg-emerald-500'
    case 'warning': return 'bg-warning'
    case 'danger': return 'bg-destructive'
    default: return 'bg-border'
  }
}
function statusLabel(b: { status: string; lastRun?: string; errors?: number }): string {
  switch (b.status) {
    case 'ok': return 'OK · ' + relTime(b.lastRun ?? '')
    case 'warning': return `Échec (${b.errors ?? 1})`
    case 'danger': return `Panne (${b.errors ?? 3})`
    default: return 'Jamais exécuté'
  }
}

const geminiConfigured = computed(() => !!store.secrets.geminiApiKey)
const geminiTesting = ref(false)
const geminiResult = ref<{ ok: boolean; error?: string; latencyMs?: number; model?: string; reply?: string } | null>(null)
async function testGeminiKey() {
  geminiTesting.value = true
  geminiResult.value = null
  try {
    const res = await api('/api/gemini/test', { method: 'POST' })
    geminiResult.value = await res.json()
  } catch (e: any) {
    geminiResult.value = { ok: false, error: e?.message || String(e) }
  } finally {
    geminiTesting.value = false
  }
  if (geminiResult.value?.ok) toast.success(`OK · ${geminiResult.value.latencyMs} ms`)
  else toast.error(geminiResult.value?.error ?? 'Échec')
}

const vertexConfigured = computed(() => !!store.secrets.vertexServiceAccount)
const vertexShown = ref(false)
const cseConfigured = computed(() => !!store.secrets.googleCseApiKey && !!store.secrets.googleCseId)
const vertexTesting = ref(false)
const vertexResult = ref<{ ok: boolean; error?: string; latencyMs?: number; model?: string; project?: string; region?: string; reply?: string } | null>(null)
async function testVertex() {
  vertexTesting.value = true
  vertexResult.value = null
  try {
    const res = await api('/api/vertex/test', { method: 'POST' })
    vertexResult.value = await res.json()
  } catch (e: any) {
    vertexResult.value = { ok: false, error: e?.message || String(e) }
  } finally {
    vertexTesting.value = false
  }
  if (vertexResult.value?.ok) toast.success(`OK · ${vertexResult.value.latencyMs} ms`)
  else toast.error(vertexResult.value?.error ?? 'Échec')
}

const qoeMock = computed(() => system.daemon?.qoeMock ?? true)
const uptime = computed(() => (system.daemon ? humanize(system.daemon.uptimeSeconds) : '—'))
const cycles = computed(() => (system.daemon ? String(system.daemon.cycleCount ?? 0) : '—'))
const lastCycle = computed(() => (system.daemon?.lastCycleAt ? relTime(system.daemon.lastCycleAt) : 'jamais'))

function humanize(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return '?'
  if (seconds < 60) return `${Math.floor(seconds)} s`
  const m = Math.floor(seconds / 60)
  if (m < 60) return `${m} min`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} h ${m % 60} min`
  return `${Math.floor(h / 24)} j ${h % 24} h`
}
function relTime(iso: string): string {
  if (!iso) return 'jamais'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime()) || d.getFullYear() < 1970) return 'jamais'
  const s = Math.max(0, Math.floor((Date.now() - d.getTime()) / 1000))
  if (s < 60) return 'à l’instant'
  if (s < 3600) return `il y a ${Math.floor(s / 60)} min`
  if (s < 86_400) return `il y a ${Math.floor(s / 3600)} h`
  return `il y a ${Math.floor(s / 86_400)} j`
}
</script>
