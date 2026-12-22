<!-- Diffusion — vue plate Linear : canaux actifs, clés/webhooks en Dialog et
     comportement d'envoi. Le routage par format vit uniquement dans Robot → Formats. -->
<template>
  <div :class="props.embedded ? 'space-y-6' : 'mx-auto max-w-3xl space-y-8'">
    <!-- Canaux -->
    <section class="space-y-2">
      <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Canaux de diffusion</h2>
      <div class="divide-y divide-border/70 border-y border-border/70">
        <div
          v-for="p in platforms"
          :key="p.key"
          class="flex items-center justify-between gap-4 py-3"
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <p class="text-xs font-semibold text-foreground">{{ p.label }}</p>
              <span
                class="text-[10px]"
                :class="partageBag[p.key] ? 'text-emerald-400' : 'text-muted-foreground'"
              >
                {{ modeLabel(p) }}
              </span>
            </div>
            <p class="text-[11px] text-muted-foreground">{{ p.desc }}</p>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <Button variant="ghost" size="sm" class="h-7 px-2 text-xs text-muted-foreground hover:text-foreground" @click="openSettings(p.key)">
              <SettingsIcon class="mr-1 size-3.5" />
              Configurer
            </Button>
            <Switch
              :model-value="Boolean(partageBag[p.key])"
              @update:model-value="(v: boolean) => { partageBag[p.key] = v; store.markDirty() }"
            />
          </div>
        </div>
      </div>
    </section>

    <!-- Comportement -->
    <section class="space-y-2">
      <h2 class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Comportement</h2>
      <div class="divide-y divide-border/70 border-y border-border/70 text-xs">
        <div class="flex items-center justify-between gap-4 py-3">
          <div>
            <p class="font-medium text-foreground">Auto-validation des brouillons</p>
            <p class="text-[11px] text-muted-foreground">Passe automatiquement les brouillons rédigés en file de publication sans relecture manuelle</p>
          </div>
          <Switch
            :model-value="store.partage.autoApprove"
            @update:model-value="(v: boolean) => { store.partage.autoApprove = v; store.markDirty() }"
          />
        </div>

        <div class="flex items-center justify-between gap-4 py-3">
          <div>
            <p class="font-medium text-foreground">Publication automatique de la file</p>
            <p class="text-[11px] text-muted-foreground">Envoie automatiquement les sujets validés sur les canaux actifs</p>
          </div>
          <Switch
            :model-value="store.partage.auto"
            @update:model-value="(v: boolean) => { store.partage.auto = v; store.markDirty() }"
          />
        </div>

        <div class="flex flex-wrap items-center justify-between gap-4 py-3">
          <div>
            <p class="font-medium text-foreground">Espacement entre deux envois</p>
            <p class="text-[11px] text-muted-foreground">Délai aléatoire anti-spam en mode progressif</p>
          </div>
          <div class="flex items-center gap-2">
            <Input
              type="number"
              min="0"
              class="h-7 w-16 text-right text-xs"
              :model-value="store.partage.delaiMini"
              @update:model-value="(v) => { store.partage.delaiMini = Number(v); store.markDirty() }"
            />
            <span class="text-muted-foreground">→</span>
            <Input
              type="number"
              min="0"
              class="h-7 w-16 text-right text-xs"
              :model-value="store.partage.delaiMaxi"
              @update:model-value="(v) => { store.partage.delaiMaxi = Number(v); store.markDirty() }"
            />
            <span class="text-muted-foreground">min</span>
          </div>
        </div>
      </div>
    </section>

    <p class="text-[11px] text-muted-foreground">
      Le choix des canaux pour chaque format se règle dans <span class="text-foreground font-medium">Robot → Formats</span>.
    </p>

    <!-- Dialog : réglages d'une plateforme -->
    <Dialog v-model:open="settingsOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle class="text-sm">{{ settingsFor ? labelOf(settingsFor) : '' }}</DialogTitle>
        </DialogHeader>
        <div v-if="settingsFor" class="space-y-4 text-xs">
          <div class="space-y-1.5">
            <p class="font-medium text-muted-foreground">Rythme d'envoi</p>
            <ButtonGroup class="h-8">
              <Button
                type="button"
                variant="outline"
                class="h-8 rounded-l-lg px-3 text-[11px] font-medium"
                :class="modeOf(settingsFor) === 'DIRECT' ? 'bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground' : ''"
                @click="setMode(modeKeyOf(settingsFor), 'DIRECT')"
              >Tout de suite</Button>
              <Button
                type="button"
                variant="outline"
                class="h-8 px-3 text-[11px] font-medium"
                :class="modeOf(settingsFor) === 'SCHEDULED' ? 'bg-primary text-primary-foreground hover:bg-primary/90 hover:text-primary-foreground' : ''"
                @click="setMode(modeKeyOf(settingsFor), 'SCHEDULED')"
              >Progressif</Button>
            </ButtonGroup>
            <p class="text-[11px] text-muted-foreground">« Tout de suite » publie à la validation · « Progressif » espace les envois.</p>
          </div>

          <div v-for="f in fieldsFor(settingsFor)" :key="f.key" class="space-y-1.5">
            <p class="font-medium text-foreground">{{ f.label }}</p>
            <Input
              class="h-8 text-xs"
              :type="f.type ?? 'text'"
              :model-value="String(sec[f.key]?.value ?? '')"
              :placeholder="f.placeholder"
              @update:model-value="(v) => setField(f.key, String(v))"
            />
          </div>

          <div v-if="settingsFor === 'discord'" class="flex items-center justify-between gap-3 border-t pt-3">
            <div>
              <p class="font-medium text-foreground">Mode test Discord</p>
              <p class="text-[11px] text-muted-foreground">N'envoie pas réellement dans le salon</p>
            </div>
            <Switch
              :model-value="store.partage.discordTestMode"
              @update:model-value="(v: boolean) => { store.partage.discordTestMode = v; store.markDirty() }"
            />
          </div>

          <p class="text-[10px] text-muted-foreground">Les clés restent dans daemon/config/.secrets.yaml.</p>
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" @click="settingsOpen = false">Fermer</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { SettingsIcon } from '@lucide/vue'
import { Button } from '../components/ui/button'
import { ButtonGroup } from '../components/ui/button-group'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '../components/ui/dialog'
import { Input } from '../components/ui/input'
import { Switch } from '../components/ui/switch'
import { useConfigStore } from '../stores/config'

const props = withDefaults(defineProps<{ embedded?: boolean }>(), { embedded: false })

const store = useConfigStore()
const partageBag = store.partage as unknown as Record<string, any>

const SEC_KEYS = [
  'discordWebhookUrl', 'xApiKey', 'xApiSecret', 'xAccessToken', 'xAccessSecret',
  'blueskyIdentifier', 'blueskyAppPassword', 'mastodonInstanceUrl', 'mastodonAccessToken',
  'qoeApiKey', 'qoePublicationId',
] as const
const sec: Record<string, ReturnType<typeof computed<string>>> = {}
for (const k of SEC_KEYS) {
  sec[k] = computed<string>({
    get: () => String((store.secrets as any)[k] ?? ''),
    set: (v: string) => { (store.secrets as any)[k] = v; store.markDirty() },
  })
}
function setField(key: string, v: string) { sec[key]!.value = v }

const platforms = [
  { key: 'qoe', label: 'Site (qoe.fi)', modeKey: 'qoeMode', desc: 'Publication des articles sur lassez.fr' },
  { key: 'discord', label: 'Discord', modeKey: 'discordMode', desc: 'Salon d’alerte de la rédaction' },
  { key: 'x', label: 'X / Twitter', modeKey: 'xMode', desc: 'Posts courts (280 caractères)' },
  { key: 'bluesky', label: 'Bluesky', modeKey: 'blueskyMode', desc: 'Posts courts (300 caractères)' },
  { key: 'mastodon', label: 'Mastodon', modeKey: 'mastodonMode', desc: 'Posts (500 caractères)' },
]

const settingsOpen = ref(false)
const settingsFor = ref<string | null>(null)
function openSettings(key: string) { settingsFor.value = key; settingsOpen.value = true }
function labelOf(key: string) { return platforms.find(p => p.key === key)?.label ?? key }
function modeKeyOf(key: string) { return platforms.find(p => p.key === key)?.modeKey ?? key + 'Mode' }
function modeOf(key: string) { return partageBag[modeKeyOf(key)] }
function modeLabel(p: { key: string; modeKey: string }) {
  if (!partageBag[p.key]) return 'Désactivée'
  return partageBag[p.modeKey] === 'DIRECT' ? 'Tout de suite' : 'Progressif'
}
function setMode(modeKey: string, mode: 'DIRECT' | 'SCHEDULED') {
  partageBag[modeKey] = mode
  store.markDirty()
}

interface SecretField { label: string; key: string; type?: string; placeholder?: string }
const platformFields: Record<string, SecretField[]> = {
  qoe: [
    { label: 'Clé API qoe.fi', key: 'qoeApiKey', type: 'password', placeholder: 'Clé commençant par sk_…' },
    { label: 'ID de publication', key: 'qoePublicationId', placeholder: 'ID de la publication côté qoe.fi' },
  ],
  discord: [
    { label: 'URL du webhook', key: 'discordWebhookUrl', type: 'password', placeholder: 'https://discord.com/api/webhooks/…' },
  ],
  x: [
    { label: 'API Key', key: 'xApiKey', type: 'password' },
    { label: 'API Secret', key: 'xApiSecret', type: 'password' },
    { label: 'Access Token', key: 'xAccessToken', type: 'password' },
    { label: 'Access Secret', key: 'xAccessSecret', type: 'password' },
  ],
  bluesky: [
    { label: 'Identifiant', key: 'blueskyIdentifier', placeholder: 'exemple.bsky.social' },
    { label: 'App Password', key: 'blueskyAppPassword', type: 'password' },
  ],
  mastodon: [
    { label: 'Instance', key: 'mastodonInstanceUrl', placeholder: 'https://mastodon.social' },
    { label: 'Access Token', key: 'mastodonAccessToken', type: 'password' },
  ],
}
function fieldsFor(key: string) { return platformFields[key] ?? [] }
</script>
