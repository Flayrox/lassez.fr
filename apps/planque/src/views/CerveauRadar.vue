<template>
  <div class="space-y-6 text-xs">
    <!-- En-tête actions -->
    <div class="flex flex-wrap items-center justify-between gap-3 border-b border-border/70 pb-3">
      <div>
        <p class="font-medium text-foreground">Cerveau & Radar (@{{ overview?.personaHandle || 'xnaowb' }})</p>
        <p class="text-[11px] text-muted-foreground">
          {{ overview?.personaCount ?? 0 }} repère(s) en mémoire (tweets, RT, likes, validations et rejets du studio)
        </p>
      </div>
      <div class="flex items-center gap-2">
        <Button size="sm" variant="outline" class="h-7 text-xs" :disabled="loading" @click="fetchOverview">
          Actualiser
        </Button>
        <Button size="sm" class="h-7 text-xs" :disabled="runningBrain" @click="runBrainNow">
          {{ runningBrain ? 'Réflexion…' : 'Lancer une réflexion' }}
        </Button>
      </div>
    </div>

    <!-- Profil éditorial synthétisé -->
    <section v-if="overview?.personaProfile" class="space-y-1.5 rounded-md border border-border/70 bg-muted/20 p-3">
      <p class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Profil éditorial appris</p>
      <p class="leading-relaxed text-foreground">{{ overview.personaProfile.content }}</p>
    </section>

    <!-- Cahier de corrections apprises (règles de la rédaction) -->
    <section class="space-y-2">
      <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
        Cahier de corrections ({{ corrections.length }}) — règles apprises par le bot
      </h3>
      <div class="space-y-2 rounded-md border border-border/70 p-3">
        <Input v-model="newCorrectionLabel" class="h-8 text-xs" placeholder="Titre court (ex. Chiffres officiels truqués)" />
        <Textarea v-model="newCorrectionReason" rows="2" class="text-xs" placeholder="Règle à appliquer par la rédaction…" />
        <Button size="sm" variant="outline" class="h-7 text-xs" :disabled="savingCorrection || !newCorrectionReason.trim()" @click="addCorrection">
          {{ savingCorrection ? 'Enregistrement…' : 'Ajouter une règle' }}
        </Button>
      </div>
      <div v-if="corrections.length" class="divide-y divide-border/60 rounded-md border border-border/70">
        <div v-for="c in corrections" :key="c.id" class="space-y-2 p-3">
          <template v-if="editingCorrectionId === c.id">
            <Input v-model="editCorrectionLabel" class="h-8 text-xs" placeholder="Titre / libellé" aria-label="Titre de la correction" />
            <Textarea v-model="editCorrectionReason" rows="3" class="text-xs" aria-label="Règle de la correction" />
            <div class="flex items-center gap-1.5">
              <Button size="sm" class="h-7 text-xs" :disabled="savingCorrection || !editCorrectionReason.trim()" @click="saveCorrection(c.id)">
                Enregistrer
              </Button>
              <Button size="sm" variant="outline" class="h-7 text-xs" @click="cancelEditCorrection">Annuler</Button>
            </div>
          </template>
          <template v-else>
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <p class="truncate font-medium text-foreground">{{ c.before_headline || 'Règle sans titre' }}</p>
                <p class="text-[10px] text-muted-foreground">
                  {{ formatCorrectionDate(c.created_at) }}<template v-if="c.signal_id"> · signal #{{ c.signal_id }}</template>
                </p>
              </div>
              <div class="flex shrink-0 items-center gap-2 text-[11px]">
                <button type="button" class="cursor-pointer text-muted-foreground hover:text-foreground" @click="startEditCorrection(c)">Modifier</button>
                <button type="button" class="cursor-pointer text-muted-foreground hover:text-destructive" @click="deleteCorrection(c.id)">Supprimer</button>
              </div>
            </div>
            <p class="whitespace-pre-line text-[11px] leading-relaxed text-foreground/85">{{ c.reason }}</p>
          </template>
        </div>
      </div>
      <p v-else class="text-[11px] text-muted-foreground">Aucune correction enregistrée.</p>
    </section>

    <!-- Flux radar temps réel (rss.app...) -->
    <section class="space-y-2">
      <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
        Flux radar temps réel (rss.app, @xnaowb, @AlertesInfos, @Impact...)
      </h3>
      <div class="flex gap-2">
        <Input
          v-model="newFeedUrl"
          class="h-8 text-xs"
          placeholder="https://rss.app/feeds/xxxx.xml"
          @keydown.enter.prevent="addRadarFeed"
        />
        <Button size="sm" variant="outline" class="h-8 text-xs" @click="addRadarFeed">Ajouter</Button>
      </div>
      <div v-if="radarFeeds.length" class="divide-y divide-border/60 rounded-md border border-border/70">
        <div v-for="(u, i) in radarFeeds" :key="u" class="flex items-center justify-between gap-2 px-3 py-2">
          <span class="truncate text-[11px] text-foreground">{{ u }}</span>
          <button
            type="button"
            class="text-[11px] text-muted-foreground hover:text-destructive cursor-pointer"
            @click="removeRadarFeed(i)"
          >
            Retirer
          </button>
        </div>
      </div>
      <p v-else class="text-[11px] text-muted-foreground">
        Aucun flux branché. Colle ici un lien RSS (ex. rss.app) pour que le démon aspire tes posts et comptes clés toutes les 15 min.
      </p>
    </section>

    <!-- Import direct tweets / archive X -->
    <section class="space-y-2">
      <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
        Importer des repères (tweets, réponses, RT, likes ou archive X)
      </h3>
      <div class="flex flex-wrap items-center gap-2">
        <select v-model="importKind" class="h-7 rounded-md border border-input bg-background px-2 text-xs">
          <option value="tweet">Tweet / post</option>
          <option value="rt">Retweet</option>
          <option value="reply">Réponse</option>
          <option value="like">Like</option>
          <option value="positive">Sujet validé (boost)</option>
          <option value="negative">Sujet à écarter (malus)</option>
        </select>
        <label class="inline-flex h-7 cursor-pointer items-center rounded-md border border-input bg-background px-2.5 text-[11px] hover:bg-muted">
          <span>Importer tweets.js / like.js</span>
          <input type="file" accept=".js,.json,.txt" class="hidden" @change="onArchiveFile" />
        </label>
      </div>
      <Textarea
        v-model="importText"
        rows="4"
        class="text-xs"
        placeholder="Colle 1 tweet, analyse ou exemple par ligne (sans limite de format)."
      />
      <Button size="sm" variant="outline" class="h-7 text-xs" :disabled="importing || !importText.trim()" @click="submitTextImport">
        {{ importing ? 'Import…' : 'Indexer dans la boussole' }}
      </Button>
    </section>

    <!-- Réflexions du Cerveau de Desk -->
    <section class="space-y-2">
      <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
        Notes & réflexions du Desk ({{ overview?.notes?.length ?? 0 }})
      </h3>
      <div v-if="overview?.notes?.length" class="space-y-2">
        <div v-for="n in overview.notes" :key="n.id" class="rounded-md border border-border/70 p-3">
          <p class="font-medium text-foreground">{{ n.title }}</p>
          <p class="mt-1 text-[11px] leading-relaxed text-muted-foreground">{{ n.content }}</p>
        </div>
      </div>
      <p v-else class="text-[11px] text-muted-foreground">Aucune réflexion enregistrée pour l'instant.</p>
    </section>

    <!-- Carte politique des comptes connus -->
    <section class="space-y-2">
      <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
        Comptes & acteurs connus ({{ overview?.actors?.length ?? 0 }})
      </h3>
      <div class="grid gap-2 sm:grid-cols-3">
        <Input v-model="newActorHandle" class="h-7 text-xs" placeholder="@handle" />
        <Input v-model="newActorRole" class="h-7 text-xs" placeholder="rôle (militant, député…)" />
        <Input v-model="newActorCamp" class="h-7 text-xs" placeholder="camp (gauche_sociale…)" @keydown.enter.prevent="addActor" />
      </div>
      <Button size="sm" variant="outline" class="h-7 text-xs" :disabled="!newActorHandle.trim()" @click="addActor">
        Ajouter / mettre à jour
      </Button>
      <div v-if="overview?.actors?.length" class="flex flex-wrap gap-1.5 pt-1">
        <span
          v-for="a in overview.actors"
          :key="a.id"
          class="inline-flex items-center gap-1 rounded-md border border-border/70 bg-muted/20 px-2 py-1 text-[10px]"
          :title="a.notes || a.display_name"
        >
          <span class="font-medium text-foreground">@{{ a.handle }}</span>
          <span class="text-muted-foreground">· {{ a.role }} · {{ a.camp }}</span>
        </span>
      </div>
    </section>

    <!-- Tâches de veille auto-programmées -->
    <section class="space-y-2">
      <h3 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
        Tâches de veille actives ({{ overview?.watchTasks?.length ?? 0 }})
      </h3>
      <div class="grid gap-2 sm:grid-cols-2">
        <Input v-model="newTaskTitle" class="h-7 text-xs" placeholder="Titre court (ex. Réaction Beauvau)" />
        <Input v-model="newTaskQuery" class="h-7 text-xs" placeholder="Requête Bing News" @keydown.enter.prevent="addWatchTask" />
      </div>
      <Button size="sm" variant="outline" class="h-7 text-xs" :disabled="!newTaskTitle.trim() || !newTaskQuery.trim()" @click="addWatchTask">
        Ajouter une tâche de veille
      </Button>
      <div v-if="overview?.watchTasks?.length" class="divide-y divide-border/60 rounded-md border border-border/70">
        <div v-for="t in overview.watchTasks" :key="t.id" class="space-y-1 p-3">
          <div class="flex items-start justify-between gap-2">
            <div>
              <p class="font-medium text-foreground">{{ t.title }}</p>
              <p class="text-[10px] text-muted-foreground">Requête : {{ t.search_query }} · {{ t.status }}</p>
            </div>
            <button
              type="button"
              class="text-[11px] text-muted-foreground hover:text-destructive cursor-pointer"
              @click="deleteTask(t.id)"
            >
              Supprimer
            </button>
          </div>
          <p v-if="t.last_findings" class="text-[11px] leading-relaxed text-foreground/85">{{ t.last_findings }}</p>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { toast } from 'vue-sonner'
import { Button } from '../components/ui/button'
import { Input } from '../components/ui/input'
import { Textarea } from '../components/ui/textarea'
import { api } from '../lib/api'

interface BrainOverview {
  personaHandle: string
  personaCount: number
  personaProfile: { content: string } | null
  radarFeeds: string[]
  notes: { id: number; title: string; content: string; created_at: string }[]
  watchTasks: { id: number; title: string; search_query: string; status: string; last_findings: string }[]
  actors: { id: number; handle: string; display_name: string; role: string; camp: string; notes: string }[]
}

interface EditorialCorrection {
  id: number
  signal_id: number
  before_headline: string
  after_headline: string
  before_body?: string
  after_body?: string
  reason: string
  created_at: string
}

const overview = ref<BrainOverview | null>(null)
const corrections = ref<EditorialCorrection[]>([])
const newCorrectionLabel = ref('')
const newCorrectionReason = ref('')
const editingCorrectionId = ref<number | null>(null)
const editCorrectionLabel = ref('')
const editCorrectionReason = ref('')
const savingCorrection = ref(false)
const radarFeeds = ref<string[]>([])
const newFeedUrl = ref('')
const importKind = ref('tweet')
const importText = ref('')
const newTaskTitle = ref('')
const newTaskQuery = ref('')
const newActorHandle = ref('')
const newActorRole = ref('')
const newActorCamp = ref('')
const loading = ref(false)
const runningBrain = ref(false)
const importing = ref(false)

async function fetchOverview() {
  loading.value = true
  try {
    const res = await api('/api/brain/overview')
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json() as BrainOverview
    overview.value = data
    radarFeeds.value = Array.isArray(data.radarFeeds) ? [...data.radarFeeds] : []
  } catch (e: any) {
    toast.error(`Chargement cerveau impossible : ${e?.message || e}`)
  } finally {
    loading.value = false
  }
}

async function saveRadarFeeds(next: string[]) {
  const cfgRes = await api('/api/config')
  if (!cfgRes.ok) throw new Error(`HTTP ${cfgRes.status}`)
  const etag = cfgRes.headers.get('ETag')
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (etag) headers['If-Match'] = etag
  const patchRes = await api('/api/config', {
    method: 'PATCH',
    headers,
    body: JSON.stringify({ radar: { feeds: next } }),
  })
  if (!patchRes.ok) throw new Error(`HTTP ${patchRes.status}`)
  radarFeeds.value = next
}

async function addRadarFeed() {
  const u = newFeedUrl.value.trim()
  if (!u.startsWith('http')) {
    toast.error('URL RSS invalide (http:// ou https:// requis)')
    return
  }
  if (radarFeeds.value.includes(u)) return
  try {
    await saveRadarFeeds([...radarFeeds.value, u])
    newFeedUrl.value = ''
    toast.success('Flux radar enregistré')
  } catch (e: any) {
    toast.error(`Erreur sauvegarde : ${e?.message || e}`)
  }
}

async function removeRadarFeed(idx: number) {
  const next = radarFeeds.value.filter((_, i) => i !== idx)
  try {
    await saveRadarFeeds(next)
    toast.success('Flux radar retiré')
  } catch (e: any) {
    toast.error(`Erreur sauvegarde : ${e?.message || e}`)
  }
}

async function submitTextImport() {
  importing.value = true
  try {
    const res = await api('/api/persona/import', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ author: overview.value?.personaHandle || 'xnaowb', kind: importKind.value, text: importText.value }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    importText.value = ''
    toast.success(`${data?.result?.inserted ?? 0} repère(s) indexé(s)`)
    await fetchOverview()
  } catch (e: any) {
    toast.error(`Import échoué : ${e?.message || e}`)
  } finally {
    importing.value = false
  }
}

async function onArchiveFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  importing.value = true
  try {
    const raw = await file.text()
    const res = await api('/api/persona/import', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ author: overview.value?.personaHandle || 'xnaowb', kind: importKind.value, xArchiveRaw: raw }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    toast.success(`${data?.result?.inserted ?? 0} élément(s) importé(s) depuis ${file.name}`)
    await fetchOverview()
  } catch (e: any) {
    toast.error(`Import archive échoué : ${e?.message || e}`)
  } finally {
    importing.value = false
    input.value = ''
  }
}

async function runBrainNow() {
  runningBrain.value = true
  try {
    const res = await api('/api/brain/run', { method: 'POST' })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json()
    const nObs = data?.report?.observations?.length ?? 0
    const nTasks = data?.report?.new_watch_tasks?.length ?? 0
    toast.success(`Réflexion terminée : ${nObs} note(s), ${nTasks} tâche(s)`)
    await fetchOverview()
  } catch (e: any) {
    toast.error(`Réflexion échouée : ${e?.message || e}`)
  } finally {
    runningBrain.value = false
  }
}

async function addWatchTask() {
  try {
    const res = await api('/api/brain/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ title: newTaskTitle.value.trim(), search_query: newTaskQuery.value.trim(), ttl_hours: 72 }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    newTaskTitle.value = ''
    newTaskQuery.value = ''
    toast.success('Tâche de veille ajoutée')
    await fetchOverview()
  } catch (e: any) {
    toast.error(`Erreur ajout : ${e?.message || e}`)
  }
}

async function deleteTask(id: number) {
  try {
    const res = await api(`/api/brain/tasks?id=${id}`, { method: 'DELETE' })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    await fetchOverview()
  } catch (e: any) {
    toast.error(`Suppression impossible : ${e?.message || e}`)
  }
}

async function addActor() {
  try {
    const res = await api('/api/brain/actors', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        handle: newActorHandle.value.trim(),
        role: newActorRole.value.trim() || 'observateur',
        camp: newActorCamp.value.trim() || 'independant',
      }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    newActorHandle.value = ''
    newActorRole.value = ''
    newActorCamp.value = ''
    toast.success('Acteur enregistré dans la carte du desk')
    await fetchOverview()
  } catch (e: any) {
    toast.error(`Erreur ajout acteur : ${e?.message || e}`)
  }
}

async function fetchCorrections() {
  try {
    const res = await api('/api/brain/corrections?limit=100')
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    const data = await res.json() as { items?: EditorialCorrection[] }
    corrections.value = Array.isArray(data.items) ? data.items : []
  } catch (e: any) {
    toast.error(`Chargement des corrections impossible : ${e?.message || e}`)
  }
}

function formatCorrectionDate(raw: string): string {
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw.slice(0, 10)
  return d.toLocaleDateString('fr-FR')
}

async function addCorrection() {
  const reason = newCorrectionReason.value.trim()
  if (!reason) return
  savingCorrection.value = true
  try {
    const res = await api('/api/brain/corrections', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        before_headline: newCorrectionLabel.value.trim(),
        reason,
      }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    newCorrectionLabel.value = ''
    newCorrectionReason.value = ''
    toast.success('Règle ajoutée au cahier de corrections')
    await fetchCorrections()
  } catch (e: any) {
    toast.error(`Ajout impossible : ${e?.message || e}`)
  } finally {
    savingCorrection.value = false
  }
}

function startEditCorrection(c: EditorialCorrection) {
  editingCorrectionId.value = c.id
  editCorrectionLabel.value = c.before_headline || ''
  editCorrectionReason.value = c.reason || ''
}

function cancelEditCorrection() {
  editingCorrectionId.value = null
  editCorrectionLabel.value = ''
  editCorrectionReason.value = ''
}

async function saveCorrection(id: number) {
  const reason = editCorrectionReason.value.trim()
  if (!reason) return
  savingCorrection.value = true
  try {
    const res = await api('/api/brain/corrections', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id,
        before_headline: editCorrectionLabel.value.trim(),
        reason,
      }),
    })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    cancelEditCorrection()
    toast.success('Correction mise à jour')
    await fetchCorrections()
  } catch (e: any) {
    toast.error(`Modification impossible : ${e?.message || e}`)
  } finally {
    savingCorrection.value = false
  }
}

async function deleteCorrection(id: number) {
  if (typeof window !== 'undefined' && !window.confirm('Supprimer cette correction du cahier ?')) return
  try {
    const res = await api(`/api/brain/corrections?id=${id}`, { method: 'DELETE' })
    if (!res.ok) throw new Error(`HTTP ${res.status}`)
    if (editingCorrectionId.value === id) cancelEditCorrection()
    toast.success('Correction supprimée')
    await fetchCorrections()
  } catch (e: any) {
    toast.error(`Suppression impossible : ${e?.message || e}`)
  }
}

onMounted(() => {
  fetchOverview()
  fetchCorrections()
})
</script>
