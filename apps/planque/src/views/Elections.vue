<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between gap-3">
      <div>
        <h1 class="text-base font-semibold tracking-tight">Élections</h1>
        <p class="mt-0.5 text-xs text-muted-foreground">Résultats électoraux par scrutin (un fichier SQLite dédié)</p>
      </div>
      <Button variant="outline" size="sm" :disabled="loading" @click="refresh">
        <RefreshCwIcon class="size-3.5" :class="loading ? 'animate-spin' : ''" />
        Rafraîchir
      </Button>
    </div>

    <div v-if="error" class="rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-xs text-destructive">
      Daemon injoignable : impossible de lire le registre ({{ error }}).
    </div>

    <Card class="rounded-md border border-border bg-background shadow-none">
      <CardHeader class="border-b py-3">
        <div>
          <CardTitle class="text-sm font-semibold">Scrutins</CardTitle>
          <CardDescription class="text-xs">Chaque scrutin correspond à data/elections/{slug}.db et une entrée dans registry.json. « Affiché » le rend visible sur le site, « Cible » définit la page d’accueil des élections.</CardDescription>
        </div>
      </CardHeader>
      <CardContent class="pt-3">
        <div v-if="loading" class="py-6 text-xs text-muted-foreground">Chargement…</div>
        <Table v-else>
          <TableHeader>
            <TableRow class="hover:bg-transparent">
              <TableHead class="text-[11px]">Scrutin</TableHead>
              <TableHead class="text-[11px]">Communes</TableHead>
              <TableHead class="text-[11px]">Départements</TableHead>
              <TableHead class="text-[11px]">Fichier</TableHead>
              <TableHead class="text-[11px]">Affiché</TableHead>
              <TableHead class="text-[11px]">Sitemap</TableHead>
              <TableHead class="text-[11px]">Cible</TableHead>
              <TableHead class="text-right text-[11px]">Action</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="e in elections" :key="e.slug">
              <TableCell>
                <p class="text-xs font-medium">{{ e.label || e.slug }}</p>
                <p class="font-mono text-[10px] text-muted-foreground">/elections/{{ e.slug }}</p>
                <p v-if="!e.fileExists" class="text-[10px] text-warning">base absente (page éditoriale seule)</p>
              </TableCell>
              <TableCell class="font-mono text-xs text-muted-foreground">{{ e.communes > 0 ? e.communes.toLocaleString('fr-FR') : 'n/d' }}</TableCell>
              <TableCell class="font-mono text-xs text-muted-foreground">{{ e.departments > 0 ? e.departments : 'n/d' }}</TableCell>
              <TableCell class="font-mono text-xs text-muted-foreground">{{ e.fileExists ? (e.fileSizeKb / 1024).toFixed(1) + ' Mo' : 'n/d' }}</TableCell>
              <TableCell>
                <Switch :model-value="e.displayed" :disabled="busy" @update:model-value="(v: boolean) => setDisplay(e, v)" />
              </TableCell>
              <TableCell>
                <Switch :model-value="e.inSitemap" :disabled="busy" @update:model-value="(v: boolean) => setSitemap(e, v)" />
              </TableCell>
              <TableCell>
                <Badge v-if="e.isTarget" class="rounded-md border border-emerald-500/40 bg-emerald-500/10 text-[10px] text-emerald-400">Cible</Badge>
                <Button v-else variant="outline" size="sm" :disabled="busy" @click="setTarget(e)">Définir</Button>
              </TableCell>
              <TableCell class="text-right">
                <Button variant="destructive" size="sm" :disabled="busy" @click="remove(e)">Supprimer</Button>
              </TableCell>
            </TableRow>
            <TableRow v-if="!elections.length">
              <TableCell colspan="8" class="py-8 text-center text-xs text-muted-foreground">Aucun scrutin pour l’instant. Crée le premier ci-dessous (ex. municipales-2026 ou presidentielle-2027).</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </CardContent>
    </Card>

    <Card class="rounded-md border border-border bg-background shadow-none">
      <CardHeader class="border-b py-3">
        <div>
          <CardTitle class="text-sm font-semibold">Ajouter un scrutin</CardTitle>
          <CardDescription class="text-xs">Crée le fichier {slug}.db (schéma élection vide) et l’affiche sur le site. Les résultats officiels seront synchronisés depuis data.gouv.fr.</CardDescription>
        </div>
      </CardHeader>
      <CardContent class="flex flex-wrap items-end gap-3 pt-4">
        <div class="min-w-[240px] flex-1 space-y-1.5">
          <Label class="text-[11px] text-muted-foreground">Identifiant (slug)</Label>
          <Input
            class="h-8 font-mono text-xs"
            placeholder="presidentielles-2027"
            :model-value="newSlug"
            @update:model-value="newSlug = String($event).toLowerCase().replace(/[^a-z0-9-]/g, '')"
          />
          <p class="text-[11px] text-muted-foreground">Lettres, chiffres et tirets : devient l’URL /elections/{slug}.</p>
        </div>
        <Button :disabled="!canCreate || busy" @click="create">
          <PlusIcon class="size-3.5" />
          Créer le scrutin
        </Button>
      </CardContent>
      <p v-if="createMsg" class="px-6 pb-4 text-xs" :class="createMsg.ok ? 'text-emerald-400' : 'text-destructive'">
        {{ createMsg.text }}
      </p>
    </Card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { PlusIcon, RefreshCwIcon } from '@lucide/vue'
import { Badge } from '../components/ui/badge'
import { Button } from '../components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '../components/ui/card'
import { Input } from '../components/ui/input'
import { Label } from '../components/ui/label'
import { Switch } from '../components/ui/switch'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '../components/ui/table'
import { api } from '../lib/api'
import { toast } from 'vue-sonner'

interface Election {
  slug: string
  label?: string
  displayed: boolean
  inSitemap: boolean
  isTarget: boolean
  fileExists: boolean
  fileSizeKb: number
  communes: number
  departments: number
}

const loading = ref(false)
const busy = ref(false)
const error = ref<string | null>(null)
const elections = ref<Election[]>([])
const newSlug = ref('')
const createMsg = ref<{ ok: boolean; text: string } | null>(null)

const canCreate = computed(() => /^[a-z0-9-]{3,40}$/.test(newSlug.value.trim()))

onMounted(refresh)

async function refresh() {
  loading.value = true
  error.value = null
  try {
    const res = await api('/api/elections')
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const y = await res.json()
    elections.value = y?.elections ?? []
  } catch (e: any) {
    error.value = e?.message || String(e)
    elections.value = []
  } finally {
    loading.value = false
  }
}

async function mutate(method: string, body?: object) {
  busy.value = true
  error.value = null
  try {
    const res = await api('/api/elections', {
      method,
      headers: body ? { 'Content-Type': 'application/json' } : undefined,
      body: body ? JSON.stringify(body) : undefined,
    })
    const y = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(y?.error || `HTTP ${res.status}`)
    await refresh()
    return y
  } catch (e: any) {
    error.value = e?.message || String(e)
    return null
  } finally {
    busy.value = false
  }
}

async function create() {
  if (!canCreate.value) return
  createMsg.value = null
  const y = await mutate('POST', { slug: newSlug.value.trim(), display: true })
  if (y) {
    newSlug.value = ''
    createMsg.value = { ok: true, text: `Scrutin « ${y.slug} » créé et affiché.` }
    toast.success(`Scrutin « ${y.slug} » créé et affiché`)
  } else {
    createMsg.value = { ok: false, text: error.value ?? 'échec inconnu' }
    toast.error(error.value ?? 'Création impossible')
  }
}

async function setDisplay(e: Election, v: boolean) {
  const y = await mutate('PATCH', { slug: e.slug, display: v })
  if (y) {
    e.displayed = v
    toast.success(`Scrutin « ${e.slug} » ${v ? 'affiché' : 'masqué'}`)
  } else {
    toast.error(error.value ?? 'Modification impossible')
  }
}

async function setSitemap(e: Election, v: boolean) {
  const y = await mutate('PATCH', { slug: e.slug, inSitemap: v })
  if (y) {
    e.inSitemap = v
    toast.success(`Sitemap « ${e.slug} » ${v ? 'activé' : 'retiré'}`)
  } else {
    toast.error(error.value ?? 'Modification impossible')
  }
}

async function setTarget(e: Election) {
  const y = await mutate('PATCH', { slug: e.slug, target: true })
  if (y) toast.success(`« ${e.slug} » est maintenant la cible`)
  else toast.error(error.value ?? 'Modification impossible')
}

async function remove(e: Election) {
  if (!confirm(`Supprimer le scrutin « ${e.slug} » ?\nLe fichier ${e.slug}.db sera effacé (les données officielles sont re-synchronisables).`)) return
  const res = await api(`/api/elections?slug=${encodeURIComponent(e.slug)}`, { method: 'DELETE' })
  const y = await res.json().catch(() => ({}))
  if (!res.ok) {
    error.value = y?.error || `HTTP ${res.status}`
    toast.error(error.value ?? 'Erreur inconnue')
    return
  }
  await refresh()
  toast.success(`Scrutin « ${e.slug} » supprimé`)
}
</script>
