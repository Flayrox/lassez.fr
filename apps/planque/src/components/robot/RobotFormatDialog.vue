<template>
  <Dialog :open="!!format" @update:open="(v: boolean) => { if (!v) emit('close') }">
    <DialogContent class="sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle class="text-sm">{{ format ? cleanFormatName(format.nom) : '' }}</DialogTitle>
        <DialogDescription class="text-xs">Décris quand utiliser ce format, son style et ses canaux de sortie.</DialogDescription>
      </DialogHeader>
      <div v-if="format" class="flex max-h-[70vh] flex-col gap-4 overflow-y-auto pr-1 text-xs">
        <div class="grid gap-3 sm:grid-cols-[1fr_auto]">
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Nom</p>
            <Input
              class="h-8 text-xs"
              :model-value="format.nom"
              @update:model-value="(v) => { if (format) { format.nom = String(v); emit('dirty') } }"
            />
          </div>
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Couleur</p>
            <input
              type="color"
              :value="format.couleur"
              class="h-8 w-12 cursor-pointer rounded border border-border bg-transparent p-0.5"
              @input="(e) => { if (format) { format.couleur = (e.target as HTMLInputElement).value; emit('dirty') } }"
            />
          </div>
        </div>

        <div class="space-y-1">
          <p class="font-medium text-muted-foreground">Quand l'utiliser</p>
          <Input
            class="h-8 text-xs"
            placeholder="Ex : info courte et factuelle, événement immédiat…"
            :model-value="format.description"
            @update:model-value="(v) => { if (format) { format.description = String(v); emit('dirty') } }"
          />
        </div>

        <div class="space-y-1">
          <p class="font-medium text-muted-foreground">Consigne de style</p>
          <Textarea
            :rows="5"
            class="text-xs leading-relaxed"
            placeholder="Ex : 2 lignes max, brut, factuel, angle critique…"
            :model-value="format.consigne"
            @update:model-value="(v) => { if (format) { format.consigne = String(v); emit('dirty') } }"
          />
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between">
            <p class="font-medium text-muted-foreground">Exemples</p>
            <Button variant="outline" size="xs" class="h-6 text-[11px]" @click="emit('addExample', format)">+ Exemple</Button>
          </div>
          <div v-for="(ex, i) in format.exemples" :key="i" class="relative">
            <Textarea
              :rows="2"
              class="pr-8 text-xs"
              :placeholder="`Exemple #${i + 1}`"
              :model-value="ex"
              @update:model-value="(v) => { if (format) { format.exemples[i] = String(v); emit('dirty') } }"
            />
            <Button
              variant="ghost"
              size="icon-xs"
              class="absolute top-1.5 right-1.5 size-6 text-muted-foreground"
              title="Retirer"
              @click="emit('removeExample', format, i)"
            >
              <XIcon class="size-3" />
            </Button>
          </div>
          <p v-if="!format.exemples.length" class="text-[11px] text-muted-foreground italic">Aucun exemple pour l'instant.</p>
        </div>

        <div class="flex flex-wrap items-center gap-x-4 gap-y-2 border-t pt-3">
          <span class="font-medium text-muted-foreground">Canaux de sortie</span>
          <label v-for="p in platforms" :key="p.key" class="flex cursor-pointer items-center gap-1.5">
            <Switch
              :model-value="matrixOf(format.id, p.key)"
              @update:model-value="(v: boolean) => { if (format) emit('setMatrix', format.id, p.key, v) }"
            />
            <span>{{ p.label }}</span>
          </label>
        </div>

        <details class="border-t pt-3">
          <summary class="cursor-pointer list-none text-xs text-muted-foreground hover:text-foreground select-none">
            Technique (modèle spécifique &amp; schéma JSON)
          </summary>
          <div class="mt-3 space-y-3">
            <div class="flex items-center justify-between gap-4">
              <span class="font-medium text-muted-foreground">Modèle spécifique (optionnel)</span>
              <div class="w-56">
                <ModelSelect
                  :model-value="modelOf(format.id)"
                  @update:model-value="(v) => { if (format) emit('setModel', format.id, v) }"
                />
              </div>
            </div>
            <div class="space-y-1">
              <div class="flex items-center justify-between">
                <p class="font-medium text-muted-foreground">Schéma JSON de sortie</p>
                <span v-if="!isValidJson(format.schema)" class="text-[10px] text-warning">JSON invalide</span>
                <span v-else class="text-[10px] text-emerald-400">JSON valide</span>
              </div>
              <Textarea
                :rows="5"
                class="font-mono text-[10px]"
                :model-value="format.schema"
                @update:model-value="(v) => { if (format) { format.schema = String(v); emit('dirty') } }"
              />
            </div>
          </div>
        </details>
      </div>
      <DialogFooter>
        <span class="mr-auto text-[11px] text-muted-foreground">Pense à cliquer sur Enregistrer pour appliquer</span>
        <Button size="sm" @click="emit('close')">Fermer</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { XIcon } from '@lucide/vue'
import { Button } from '../ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '../ui/dialog'
import { Input } from '../ui/input'
import { Switch } from '../ui/switch'
import { Textarea } from '../ui/textarea'
import ModelSelect from '../ModelSelect.vue'
import type { FormatItem } from '../../stores/config'

defineProps<{
  format: FormatItem | null
  platforms: readonly { key: string; label: string; shortLabel: string }[]
  cleanFormatName: (raw: string) => string
  matrixOf: (formatId: string, key: string) => boolean
  modelOf: (formatId: string) => string
  isValidJson: (s: string) => boolean
}>()

const emit = defineEmits<{
  close: []
  dirty: []
  addExample: [f: FormatItem]
  removeExample: [f: FormatItem, idx: number]
  setMatrix: [formatId: string, key: string, v: boolean]
  setModel: [formatId: string, v: string]
}>()
</script>
