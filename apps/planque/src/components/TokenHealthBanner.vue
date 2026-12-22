<template>
  <div v-if="alerts.length > 0" class="border-b px-4 py-2 text-xs sm:px-6" :class="bannerClass">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex min-w-0 items-center gap-2">
        <AlertTriangleIcon class="size-4 shrink-0" />
        <p class="truncate font-medium">
          {{ primaryAlert.label }} : {{ primaryAlert.message }}
          <span v-if="alerts.length > 1" class="opacity-80"> (+{{ alerts.length - 1 }} autre{{ alerts.length > 2 ? 's' : '' }})</span>
        </p>
      </div>
      <div class="flex items-center gap-2">
        <Button
          v-for="a in alerts"
          :key="a.key"
          variant="outline"
          size="sm"
          class="h-6 border-current/30 bg-background/60 px-2 text-[11px] hover:bg-background"
          @click="openModal(a)"
        >
          <KeyRoundIcon class="mr-1 size-3" />
          Mettre à jour {{ formatKeyLabel(a.key) }}
        </Button>
      </div>
    </div>
  </div>

  <Dialog v-model:open="dialogOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>Mettre à jour {{ selected?.label }}</DialogTitle>
        <DialogDescription>
          Colle le nouveau token ci-dessous. Il est écrit directement côté serveur (mode 0600), jamais affiché en clair ni journalisé.
        </DialogDescription>
      </DialogHeader>
      <div class="space-y-2 py-2">
        <input
          v-model="tokenValue"
          type="password"
          autocomplete="off"
          :placeholder="selected?.key === 'TWITTER_AUTH_TOKEN' ? 'auth_token X...' : 'Nouveau token...'"
          class="flex h-9 w-full rounded-md border border-input bg-transparent px-3 py-1 text-xs shadow-xs outline-none focus-visible:border-ring focus-visible:ring-1 focus-visible:ring-ring"
        />
        <p v-if="saveError" class="text-xs text-destructive">{{ saveError }}</p>
        <p v-if="saveSuccess" class="text-xs text-emerald-500">{{ saveSuccess }}</p>
      </div>
      <DialogFooter class="flex sm:justify-end gap-2">
        <Button variant="ghost" size="sm" @click="dialogOpen = false">Fermer</Button>
        <Button size="sm" :disabled="saving || tokenValue.trim().length < 12" @click="submitUpdate">
          {{ saving ? 'Mise à jour…' : 'Enregistrer et tester' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { AlertTriangleIcon, KeyRoundIcon } from '@lucide/vue'
import { api } from '../lib/api'
import { Button } from './ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from './ui/dialog'

interface TokenHealthItem {
  key: string
  label: string
  status: 'ok' | 'warning' | 'error'
  message: string
  last_checked_at: string
  can_update_in_ui: boolean
}

const items = ref<TokenHealthItem[]>([])
const dialogOpen = ref(false)
const selected = ref<TokenHealthItem | null>(null)
const tokenValue = ref('')
const saving = ref(false)
const saveError = ref('')
const saveSuccess = ref('')
let pollTimer: ReturnType<typeof setInterval> | null = null

const alerts = computed(() => items.value.filter(i => i.status === 'error' || i.status === 'warning'))
const primaryAlert = computed(() => {
  const err = alerts.value.find(i => i.status === 'error')
  return err ?? alerts.value[0]
})
const hasError = computed(() => alerts.value.some(i => i.status === 'error'))
const bannerClass = computed(() =>
  hasError.value
    ? 'border-destructive/40 bg-destructive/15 text-destructive'
    : 'border-amber-500/40 bg-amber-500/15 text-amber-300',
)

async function fetchHealth() {
  try {
    const res = await api('/api/tokens/health')
    if (!res.ok) return
    const payload = await res.json()
    items.value = Array.isArray(payload?.data) ? payload.data : []
  } catch {
    // Ignore silently when daemon is temporarily unreachable.
  }
}

function formatKeyLabel(key: string): string {
  if (key === 'TWITTER_AUTH_TOKEN') return 'X'
  if (key === 'DISCORD_BOT_TOKEN') return 'Discord'
  if (key === 'GEMINI_PAID_API_KEY') return 'Gemini Payante'
  const m = /^GEMINI_API_KEY_(\d+)$/.exec(key)
  if (m) return `Gemini #${m[1]}`
  return key
}

function openModal(item: TokenHealthItem) {
  selected.value = item
  tokenValue.value = ''
  saveError.value = ''
  saveSuccess.value = ''
  dialogOpen.value = true
}

async function submitUpdate() {
  if (!selected.value || tokenValue.value.trim().length < 12) return
  saving.value = true
  saveError.value = ''
  saveSuccess.value = ''
  try {
    const res = await api('/api/tokens/update', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ key: selected.value.key, value: tokenValue.value.trim() }),
    })
    const body = await res.json().catch(() => ({}))
    if (!res.ok) {
      throw new Error(body?.error || `HTTP ${res.status}`)
    }
    tokenValue.value = ''
    saveSuccess.value = body?.token?.message || 'Token mis à jour.'
    await fetchHealth()
  } catch (e: any) {
    saveError.value = e?.message || String(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  fetchHealth()
  pollTimer = setInterval(fetchHealth, 5 * 60_000)
})
onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>
