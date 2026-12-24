<template>
  <Dialog :open="!!block" @update:open="(v: boolean) => { if (!v) emit('close') }">
    <DialogContent class="sm:max-w-3xl">
      <DialogHeader>
        <DialogTitle class="text-sm">{{ block?.label }}</DialogTitle>
        <DialogDescription class="text-xs">{{ block?.help }}</DialogDescription>
      </DialogHeader>
      <div v-if="block" class="space-y-2">
        <Textarea
          :model-value="block.get()"
          class="h-[55vh] text-xs leading-relaxed"
          @update:model-value="(v) => block?.set(String(v))"
        />
        <div class="flex items-center justify-between text-[11px] text-muted-foreground">
          <Button
            v-if="block.resetTo"
            variant="ghost"
            size="xs"
            class="h-6 text-[11px] text-muted-foreground hover:text-destructive"
            @click="block.set(block.resetTo)"
          >
            Remettre par défaut
          </Button>
          <span class="ml-auto font-mono">{{ block.get().length }} caractères</span>
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" size="sm" @click="emit('close')">Fermer</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Button } from '../ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '../ui/dialog'
import { Textarea } from '../ui/textarea'

export interface PromptBlock {
  key: string
  label: string
  help: string
  resetTo: string
  get: () => string
  set: (v: string) => void
}

defineProps<{ block: PromptBlock | null }>()
const emit = defineEmits<{ close: [] }>()
</script>
