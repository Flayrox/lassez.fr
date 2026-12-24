<template>
  <Dialog :open="open" @update:open="(v: boolean) => emit('update:open', v)">
    <DialogContent class="sm:max-w-sm">
      <DialogHeader>
        <DialogTitle class="text-sm">{{ editing ? 'Modifier le modèle' : 'Ajouter un modèle' }}</DialogTitle>
        <DialogDescription class="text-xs">Nom affiché et identifiant API utilisé par le robot.</DialogDescription>
      </DialogHeader>
      <div class="space-y-3 text-xs">
        <div class="space-y-1">
          <p class="font-medium text-muted-foreground">Nom affiché</p>
          <Input
            :model-value="label"
            placeholder="Gemini Flash…"
            class="h-8 text-xs"
            @update:model-value="(v) => emit('update:label', String(v))"
          />
        </div>
        <div class="space-y-1">
          <p class="font-medium text-muted-foreground">ID API</p>
          <Input
            :model-value="value"
            placeholder="gemini-3.8-flash…"
            class="h-8 font-mono text-xs"
            @update:model-value="(v) => emit('update:value', String(v))"
          />
        </div>
        <p v-if="error" class="text-xs text-destructive">{{ error }}</p>
      </div>
      <DialogFooter>
        <Button variant="outline" size="sm" @click="emit('update:open', false)">Annuler</Button>
        <Button size="sm" :disabled="!label.trim() || !value.trim()" @click="emit('save')">Enregistrer</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Button } from '../ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '../ui/dialog'
import { Input } from '../ui/input'

defineProps<{
  open: boolean
  editing: boolean
  label: string
  value: string
  error: string
}>()

const emit = defineEmits<{
  'update:open': [v: boolean]
  'update:label': [v: string]
  'update:value': [v: string]
  save: []
}>()
</script>
