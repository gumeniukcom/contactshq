<template>
  <!--
    ConfirmDialog adapter (spec 010 FR-004) on the AlertDialog primitive. The typed-word
    gate stays (FR-004, spec 008 FR-084): the confirm button stays disabled until the
    exact word is typed. Initial focus is Cancel (FR-023b): a destructive dialog must
    not open armed.

    Fully controlled: `show` is the only thing that opens or closes this dialog, and
    the only events that leave it are a person's explicit ones — the Cancel button,
    the action button, and Escape. The root's update:open is deliberately not wired:
    Reka emits it a frame AFTER a dialog closes (the Presence exit), which lands on
    whatever dialog opened next and answered it — the route-leave guard's question
    was being cancelled by the ghost of the previous one. Outside clicks are refused
    for the same reason: the click that opens a guard dialog arrives outside it.
  -->
  <AlertDialog :open="show">
    <AlertDialogContent
      @escape-key-down.prevent="!loading && $emit('cancel')"
      @interact-outside.prevent
      @pointerdown-outside.prevent
    >
      <AlertDialogHeader>
        <AlertDialogTitle>{{ title }}</AlertDialogTitle>
        <AlertDialogDescription>{{ message }}</AlertDialogDescription>
      </AlertDialogHeader>

      <div v-if="requireText" class="mb-2">
        <label class="block text-sm font-medium text-foreground mb-1" for="confirm-typed">
          Type <span class="font-mono font-bold text-foreground">{{ requireText }}</span> to confirm
        </label>
        <Input
          id="confirm-typed"
          v-model="typed"
          type="text"
          autocomplete="off"
          :placeholder="requireText"
          class="border-destructive/40 focus-visible:ring-destructive/30"
        />
      </div>

      <AlertDialogFooter>
        <AlertDialogCancel :disabled="loading" @click="$emit('cancel')">Cancel</AlertDialogCancel>
        <AlertDialogAction
          :class="
            confirmVariant === 'danger' ? 'bg-destructive text-white hover:bg-destructive/90' : undefined
          "
          :disabled="!!requireText && typed !== requireText"
          @click="$emit('confirm')"
        >
          <svg v-if="loading" class="animate-spin size-4" fill="none" viewBox="0 0 24 24">
            <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
            <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
          </svg>
          {{ confirmText }}
        </AlertDialogAction>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Input } from '@/components/ui/input'

const props = withDefaults(
  defineProps<{
    show: boolean
    title?: string
    message?: string
    confirmText?: string
    confirmVariant?: 'primary' | 'danger'
    loading?: boolean
    requireText?: string
  }>(),
  {
    title: 'Are you sure?',
    message: 'This action cannot be undone.',
    confirmText: 'Confirm',
    confirmVariant: 'danger',
    loading: false,
    requireText: '',
  },
)

defineEmits<{
  confirm: []
  cancel: []
}>()

const typed = ref('')

// Reset typed input whenever the dialog is opened
watch(
  () => props.show,
  (val) => {
    if (val) typed.value = ''
  },
)
</script>
