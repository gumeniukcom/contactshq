<template>
  <!--
    AppModal adapter (spec 010 FR-004) on the Dialog primitive. The `locked` prop is
    ContactsHQ's own (FR-023c / spec 005 FR-062): while a restore or import runs, the
    dialog refuses Escape, the close button and the outside click, because closing
    mid-flight drops the result on the floor.
  -->
  <Dialog :open="show" @update:open="onOpenChange">
    <DialogContent
      :aria-label="label"
      :show-close-button="!locked"
      :class="
        cn(
          'max-w-lg w-full mx-4 p-6 max-h-[90vh] overflow-y-auto',
          locked && 'pointer-events-none [&>button]:pointer-events-auto',
        )
      "
      @escape-key-down.prevent="!locked && $emit('close')"
      @interact-outside.prevent="!locked && $emit('close')"
    >
      <slot />
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { Dialog, DialogContent } from '@/components/ui/dialog'
import { cn } from '@/lib/utils'

const props = withDefaults(defineProps<{ show: boolean; label?: string; locked?: boolean }>(), {
  label: 'Dialog',
  locked: false,
})
const emit = defineEmits<{ close: [] }>()

function onOpenChange(open: boolean) {
  if (!open && !props.locked) emit('close')
}
</script>
