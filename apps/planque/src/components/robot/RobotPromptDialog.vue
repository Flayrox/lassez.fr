<template>
  <Dialog :open="!!block" @update:open="(v: boolean) => { if (!v) emit('close') }">
    <DialogContent class="sm:max-w-3xl">
      <DialogHeader>
        <DialogTitle class="text-sm">{{ block?.label }}</DialogTitle>
        <DialogDescription class="text-xs">{{ block?.help }}</DialogDescription>
      </DialogHeader>
      <div v-if="block" class="space-y-2">
        <Textarea
          v-model="draft"
          class="h-[55vh] text-xs leading-relaxed"
          @keydown="onKeydown"
        />
        <div class="flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
          <template v-if="block.resetTo && draft !== block.resetTo">
            <Button
              v-if="!confirmReset"
              variant="ghost"
              size="xs"
              class="h-6 text-[11px] text-muted-foreground hover:text-destructive"
              @click="confirmReset = true"
            >
              Remettre par défaut
            </Button>
            <div v-else class="flex items-center gap-1.5 rounded border border-destructive/30 bg-destructive/10 px-2 py-0.5">
              <span class="text-destructive">Remplacer ce texte ?</span>
              <Button
                variant="destructive"
                size="xs"
                class="h-5 px-2 text-[10px]"
                @click="applyReset"
              >
                Confirmer
              </Button>
              <Button
                variant="ghost"
                size="xs"
                class="h-5 px-1.5 text-[10px]"
                @click="confirmReset = false"
              >
                Non
              </Button>
            </div>
          </template>
          <Button
            v-if="undoStack.length > 0"
            variant="outline"
            size="xs"
            class="h-6 text-[11px]"
            @click="undoReset"
          >
            Annuler la réinitialisation (⌘Z)
          </Button>
          <span class="ml-auto font-mono">{{ draft.length }} caractères</span>
        </div>
      </div>
      <DialogFooter class="gap-2">
        <span class="mr-auto text-[11px] text-muted-foreground">
          {{ hasChanges ? 'Modifié (non appliqué)' : 'Aucune modification' }}
        </span>
        <Button variant="outline" size="sm" @click="emit('close')">Annuler</Button>
        <Button size="sm" :disabled="!hasChanges" @click="applyDraft">Appliquer</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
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

const props = defineProps<{ block: PromptBlock | null }>()
const emit = defineEmits<{ close: [] }>()

const draft = ref('')
const initialValue = ref('')
const undoStack = ref<string[]>([])
const confirmReset = ref(false)

watch(
  () => props.block,
  (b) => {
    confirmReset.value = false
    undoStack.value = []
    if (b) {
      const val = b.get()
      draft.value = val
      initialValue.value = val
    } else {
      draft.value = ''
      initialValue.value = ''
    }
  },
  { immediate: true },
)

const hasChanges = computed(() => draft.value !== initialValue.value)

function applyReset() {
  if (!props.block) return
  undoStack.value.push(draft.value)
  draft.value = props.block.resetTo
  confirmReset.value = false
}

function undoReset() {
  const prev = undoStack.value.pop()
  if (prev !== undefined) draft.value = prev
}

function onKeydown(e: KeyboardEvent) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'z' && !e.shiftKey && undoStack.value.length > 0) {
    if (draft.value === props.block?.resetTo) {
      e.preventDefault()
      undoReset()
    }
  }
}

function applyDraft() {
  if (!props.block) return
  props.block.set(draft.value)
  emit('close')
}
</script>
