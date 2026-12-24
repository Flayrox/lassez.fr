<template>
  <!-- Scan modal -->
  <Dialog :open="scanOpen" @update:open="emit('update:scanOpen', $event)">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>Lancer un scan maintenant</DialogTitle>
        <DialogDescription>Le robot va parcourir tes sources RSS et ramener les nouveaux articles. Ça prend quelques secondes.</DialogDescription>
      </DialogHeader>
      <DialogFooter class="flex sm:justify-end">
        <Button variant="outline" @click="emit('update:scanOpen', false)">Annuler</Button>
        <Button :disabled="scanning" @click="emit('scan')">
          <Spinner v-if="scanning" class="mr-1 size-3" />
          <PlayIcon v-else data-icon="inline-start" />
          Lancer
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- Dialog léger : Programmer un signal à une date/heure précise -->
  <Dialog :open="scheduleOpen" @update:open="emit('update:scheduleOpen', $event)">
    <DialogContent class="sm:max-w-xs">
      <DialogHeader>
        <DialogTitle class="text-sm">{{ scheduleIsReschedule ? 'Reprogrammer' : 'Programmer la publication' }}</DialogTitle>
        <DialogDescription class="truncate text-xs">
          {{ scheduleTargetTitle }}
        </DialogDescription>
      </DialogHeader>
      <div class="space-y-3 text-xs">
        <div class="grid grid-cols-3 gap-1.5">
          <Button variant="outline" size="xs" class="h-7 text-[11px]" @click="emit('schedulePreset', '1h')">Dans 1 h</Button>
          <Button variant="outline" size="xs" class="h-7 text-[11px]" @click="emit('schedulePreset', 'tonight')">Ce soir 18h</Button>
          <Button variant="outline" size="xs" class="h-7 text-[11px]" @click="emit('schedulePreset', 'tomorrow')">Dem. 08h30</Button>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Date</p>
            <Input :model-value="scheduleDate" type="date" class="h-8 text-xs" @update:model-value="emit('update:scheduleDate', String($event))" />
          </div>
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Heure</p>
            <Input :model-value="scheduleTime" type="time" class="h-8 text-xs" @update:model-value="emit('update:scheduleTime', String($event))" />
          </div>
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" size="sm" @click="emit('update:scheduleOpen', false)">Annuler</Button>
        <Button size="sm" :disabled="scheduleSaving || !scheduleDate || !scheduleTime" @click="emit('confirmSchedule')">
          <Spinner v-if="scheduleSaving" class="mr-1 size-3" />
          Programmer
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- Dialog manuel : Citer & analyser -->
  <Dialog :open="quoteOpen" @update:open="emit('update:quoteOpen', $event)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle class="text-sm">Citer & analyser</DialogTitle>
        <DialogDescription class="text-xs leading-relaxed">
          {{ quoteTargetTitle }}
        </DialogDescription>
      </DialogHeader>
      <div class="space-y-3 text-xs">
        <div class="space-y-1.5">
          <p class="font-medium text-muted-foreground">Angle voulu (optionnel)</p>
          <Input
            :model-value="quoteAngle"
            placeholder="Ex : angle Michaël Zemmour, garantie sans capital, syndrome Doliprane"
            class="h-8 text-xs"
            @update:model-value="emit('update:quoteAngle', String($event))"
          />
        </div>
        <div class="flex items-center gap-2">
          <Button
            size="sm"
            variant="outline"
            class="h-7 gap-1.5 px-2.5 text-xs"
            :disabled="quoteGenerating || quoteSaving"
            @click="emit('generateQuote')"
          >
            <Spinner v-if="quoteGenerating" class="size-3" />
            {{ quoteGenerated ? 'Regénérer l’analyse' : 'Générer l’analyse' }}
          </Button>
        </div>
        <div v-if="quoteGenerated" class="space-y-2.5 border-t border-border/60 pt-3">
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Titre</p>
            <Input :model-value="quoteHeadline" class="h-8 text-xs" @update:model-value="emit('update:quoteHeadline', String($event))" />
          </div>
          <div class="space-y-1">
            <p class="font-medium text-muted-foreground">Analyse (modifiable avant publication)</p>
            <Textarea :model-value="quoteBody" rows="5" class="text-xs leading-relaxed" @update:model-value="emit('update:quoteBody', String($event))" />
          </div>
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" size="sm" @click="emit('update:quoteOpen', false)">Annuler</Button>
        <Button
          size="sm"
          :disabled="!quoteGenerated || quoteSaving || quoteGenerating || !quoteHeadline.trim() || !quoteBody.trim()"
          @click="emit('publishQuote')"
        >
          <Spinner v-if="quoteSaving" class="mr-1 size-3" />
          Publier l'analyse
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- Dialog : Corriger un signal -->
  <Dialog :open="correctOpen" @update:open="emit('update:correctOpen', $event)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle class="text-sm">Corriger & apprendre au bot</DialogTitle>
        <DialogDescription class="text-xs leading-relaxed">
          La correction met à jour le texte et s'enregistre dans la mémoire vectorielle du bot.
        </DialogDescription>
      </DialogHeader>
      <div class="space-y-3 text-xs">
        <div class="space-y-1">
          <p class="font-medium text-muted-foreground">Titre corrigé</p>
          <Input :model-value="correctHeadline" class="h-8 text-xs" @update:model-value="emit('update:correctHeadline', String($event))" />
        </div>
        <div class="space-y-1">
          <p class="font-medium text-muted-foreground">Texte corrigé</p>
          <Textarea :model-value="correctBody" rows="5" class="text-xs leading-relaxed" @update:model-value="emit('update:correctBody', String($event))" />
        </div>
        <div class="space-y-1">
          <p class="font-medium text-muted-foreground">Pourquoi ? (optionnel)</p>
          <Input
            :model-value="correctReason"
            placeholder="Ex : ne jamais reprendre un titre qui diabolise LFI"
            class="h-8 text-xs"
            @update:model-value="emit('update:correctReason', String($event))"
          />
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" size="sm" @click="emit('update:correctOpen', false)">Annuler</Button>
        <Button
          size="sm"
          :disabled="correctSaving || (!correctHeadline.trim() && !correctBody.trim())"
          @click="emit('saveCorrection')"
        >
          <Spinner v-if="correctSaving" class="mr-1 size-3" />
          Enregistrer la correction
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { PlayIcon } from '@lucide/vue'
import { Button } from '../ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '../ui/dialog'
import { Input } from '../ui/input'
import { Spinner } from '../ui/spinner'
import { Textarea } from '../ui/textarea'

defineProps<{
  scanOpen: boolean
  scanning: boolean
  scheduleOpen: boolean
  scheduleIsReschedule: boolean
  scheduleTargetTitle: string
  scheduleDate: string
  scheduleTime: string
  scheduleSaving: boolean
  quoteOpen: boolean
  quoteTargetTitle: string
  quoteAngle: string
  quoteHeadline: string
  quoteBody: string
  quoteGenerated: boolean
  quoteGenerating: boolean
  quoteSaving: boolean
  correctOpen: boolean
  correctHeadline: string
  correctBody: string
  correctReason: string
  correctSaving: boolean
}>()

const emit = defineEmits<{
  'update:scanOpen': [v: boolean]
  scan: []
  'update:scheduleOpen': [v: boolean]
  schedulePreset: [preset: '1h' | 'tonight' | 'tomorrow']
  'update:scheduleDate': [v: string]
  'update:scheduleTime': [v: string]
  confirmSchedule: []
  'update:quoteOpen': [v: boolean]
  'update:quoteAngle': [v: string]
  'update:quoteHeadline': [v: string]
  'update:quoteBody': [v: string]
  generateQuote: []
  publishQuote: []
  'update:correctOpen': [v: boolean]
  'update:correctHeadline': [v: string]
  'update:correctBody': [v: string]
  'update:correctReason': [v: string]
  saveCorrection: []
}>()
</script>
