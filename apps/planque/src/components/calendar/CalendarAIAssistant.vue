<template>
  <div class="flex h-full min-h-0 flex-col bg-background">
    <!-- Barre de session plate -->
    <div class="flex items-center justify-between gap-2 border-b px-4 py-2.5">
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="xs" class="h-7 gap-1.5 px-2 text-xs text-muted-foreground hover:text-foreground">
            <HistoryIcon data-icon class="size-3.5" />
            <span class="max-w-[180px] truncate">{{ currentSessionTitle }}</span>
            <ChevronDownIcon class="size-3 opacity-60" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" class="w-60 text-xs">
          <DropdownMenuLabel class="text-[10px] text-muted-foreground">Historique des discussions</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <div v-if="sessions.length === 0" class="p-2 text-center text-[10px] text-muted-foreground">
            Aucune discussion enregistrée
          </div>
          <DropdownMenuItem
            v-for="s in sessions"
            :key="s.id"
            class="flex items-center justify-between gap-2 cursor-pointer"
            :class="s.id === sessionId ? 'bg-emerald-500/15 font-semibold text-emerald-400' : ''"
            @click="switchSession(s.id)"
          >
            <span class="truncate flex-1 text-[11px]">{{ s.title }}</span>
            <button
              type="button"
              class="text-muted-foreground hover:text-destructive p-0.5 rounded"
              @click.stop="deleteSession(s.id)"
              title="Supprimer la discussion"
            >
              <TrashIcon class="size-3" />
            </button>
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <Button
        variant="ghost"
        size="xs"
        class="h-7 gap-1 px-2 text-xs text-muted-foreground hover:text-foreground"
        @click="createNewSession"
      >
        <PlusIcon class="size-3.5" />
        <span>Nouvelle</span>
      </Button>
    </div>

    <!-- Zone de messages toujours visible -->
    <div class="flex-1 overflow-y-auto px-4 py-4 space-y-3">
      <div v-if="messages.length === 0" class="flex h-full flex-col justify-center gap-4 py-6">
        <div class="space-y-1.5 text-center">
          <SparklesIcon class="size-5 mx-auto text-muted-foreground/60" />
          <p class="text-xs text-muted-foreground">
            Demandez de modifier un créneau ou de créer un pipeline.
          </p>
        </div>

        <div class="space-y-1.5">
          <button
            v-for="sug in suggestions"
            :key="sug"
            type="button"
            class="block w-full rounded-md border border-border/70 px-3 py-2 text-left text-xs text-muted-foreground hover:bg-muted/50 hover:text-foreground transition-colors cursor-pointer"
            @click="promptInput = sug; submitPrompt()"
          >
            {{ sug }}
          </button>
        </div>
      </div>

      <template v-else>
        <div
          v-for="(msg, i) in messages"
          :key="i"
          class="flex flex-col gap-1"
          :class="msg.role === 'user' ? 'items-end' : 'items-start'"
        >
          <div
            class="max-w-[85%] rounded-lg px-3 py-2 text-xs leading-relaxed"
            :class="msg.role === 'user' ? 'bg-foreground text-background' : 'bg-muted/60 text-foreground'"
          >
            <p class="whitespace-pre-line">{{ msg.content }}</p>
            <p v-if="msg.action" class="mt-1.5 border-t border-border/40 pt-1 font-mono text-[10px] text-muted-foreground">
              ✓ {{ msg.action }}
            </p>
          </div>
          <span class="px-1 font-mono text-[10px] text-muted-foreground">
            {{ msg.role === 'user' ? 'Vous' : 'Pilote IA' }}
          </span>
        </div>
      </template>
    </div>

    <!-- Barre de saisie épinglée en bas -->
    <div class="border-t p-3 space-y-2">
      <div v-if="messages.length > 0" class="flex gap-1.5 overflow-x-auto pb-0.5">
        <button
          v-for="sug in suggestions"
          :key="sug"
          type="button"
          class="shrink-0 rounded-md border border-border/60 px-2 py-1 text-[10px] text-muted-foreground hover:bg-muted/50 hover:text-foreground transition-colors cursor-pointer"
          @click="promptInput = sug; submitPrompt()"
        >
          {{ sug }}
        </button>
      </div>

      <form @submit.prevent="submitPrompt" class="flex items-center gap-2">
        <div class="relative flex-1">
          <Input
            v-model="promptInput"
            placeholder="Ex : Programme Principal toutes les heures de 8h à 22h..."
            class="h-8 pr-7 text-xs"
            :disabled="loading"
          />
          <button
            v-if="promptInput"
            type="button"
            class="absolute right-2 top-2 text-muted-foreground hover:text-foreground cursor-pointer"
            @click="promptInput = ''"
          >
            <XIcon class="size-3.5" />
          </button>
        </div>

        <Button size="sm" type="submit" class="h-8 px-3 gap-1.5 text-xs" :disabled="loading || !promptInput.trim()">
          <Spinner v-if="loading" class="size-3.5" />
          <SendIcon v-else data-icon class="size-3.5" />
          <span>Envoyer</span>
        </Button>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import {
  ChevronDownIcon,
  HistoryIcon,
  PlusIcon,
  SendIcon,
  SparklesIcon,
  TrashIcon,
  XIcon,
} from '@lucide/vue'
import { toast } from 'vue-sonner'
import { Button } from '../ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '../ui/dropdown-menu'
import { Input } from '../ui/input'
import { Spinner } from '../ui/spinner'
import { useConfigStore } from '../../stores/config'
import { usePipelinesStore } from '../../stores/pipelines'
import { api } from '../../lib/api'

interface ChatSessionItem {
  id: string
  title: string
  pipeline_id: string
  updated_at: string
}

interface ChatMsg {
  role: 'user' | 'model'
  content: string
  action?: string
}

const cfg = useConfigStore()
const pipes = usePipelinesStore()

const promptInput = ref('')
const loading = ref(false)
const sessionId = ref(localStorage.getItem('studio_ai_session_id') || `sess_${Date.now()}`)
const sessions = ref<ChatSessionItem[]>([])
const messages = ref<ChatMsg[]>([])

const currentSessionTitle = computed(() => {
  const current = sessions.value.find(s => s.id === sessionId.value)
  return current ? current.title : 'Discussion en cours'
})

const suggestions = [
  'Programme Principal toutes les heures de 8h à 22h du lundi au vendredi',
  'Crée un pipeline Palestine & Anti-impérialisme programmé de 10h à 15h',
  'Publie une alerte sur Twitter et Discord à 18h',
  'Transfère les articles FLASH vers le pipeline Flash',
]

async function loadSessions() {
  try {
    const res = await api(`/api/assistant/sessions?pipeline_id=${cfg.activePipelineId || 'principal'}`)
    if (res.ok) {
      const data = await res.json()
      if (Array.isArray(data?.data)) {
        sessions.value = data.data
      }
    }
  } catch {}
}

async function loadHistory(sid: string) {
  try {
    const res = await api(`/api/assistant/history?session_id=${sid}`)
    if (res.ok) {
      const data = await res.json()
      if (Array.isArray(data?.data)) {
        messages.value = data.data.map((m: any) => ({
          role: m.role,
          content: m.content,
          action: m.action,
        }))
      }
    }
  } catch {}
}

function createNewSession() {
  const newId = `sess_${Date.now()}`
  sessionId.value = newId
  localStorage.setItem('studio_ai_session_id', newId)
  messages.value = []
  toast.info('Nouvelle discussion démarrée')
}

async function switchSession(id: string) {
  sessionId.value = id
  localStorage.setItem('studio_ai_session_id', id)
  await loadHistory(id)
}

async function deleteSession(id: string) {
  try {
    const res = await api(`/api/assistant/sessions?session_id=${id}`, { method: 'DELETE' })
    if (res.ok) {
      sessions.value = sessions.value.filter(s => s.id !== id)
      if (sessionId.value === id) {
        createNewSession()
      }
      toast.success('Discussion supprimée')
    }
  } catch {
    toast.error('Erreur lors de la suppression')
  }
}

async function submitPrompt() {
  const text = promptInput.value.trim()
  if (!text || loading.value) return

  loading.value = true
  promptInput.value = ''
  messages.value.push({ role: 'user', content: text })

  try {
    const res = await api('/api/assistant/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        session_id: sessionId.value,
        message: text,
        active_pipeline_id: cfg.activePipelineId || 'principal',
      }),
    })

    if (!res.ok) {
      const err = await res.json()
      throw new Error(err.error || `Erreur serveur HTTP ${res.status}`)
    }

    const data = await res.json()
    messages.value.push({
      role: 'model',
      content: data.reply,
      action: data.actions_done?.join(', '),
    })

    await loadSessions()

    if (data.updated_state) {
      toast.success('Actions exécutées avec succès sur les pipelines')
      await Promise.all([pipes.refresh(true), cfg.loadFromDaemon()])
    }
  } catch (err: any) {
    toast.error(err.message || 'Erreur de communication avec l\'assistant IA')
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  await Promise.all([loadSessions(), loadHistory(sessionId.value)])
})
</script>
