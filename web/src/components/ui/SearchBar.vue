<template>
  <!--
    SearchBar adapter (spec 010 FR-004) on the Input primitive, keeping the 300ms debounce
    (FR-017's fire-once-after-quiet is this, restated) and the clear button.
  -->
  <div class="relative">
    <Input
      :model-value="modelValue"
      type="text"
      :placeholder="placeholder"
      class="pl-10 pr-9"
      :aria-label="placeholder"
      @update:model-value="(v) => onInput(String(v))"
    />
    <svg
      class="absolute left-3 top-1/2 -translate-y-1/2 size-4 text-muted-foreground pointer-events-none"
      fill="none"
      viewBox="0 0 24 24"
      stroke="currentColor"
    >
      <path
        stroke-linecap="round"
        stroke-linejoin="round"
        stroke-width="2"
        d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
      />
    </svg>
    <button
      v-if="modelValue"
      class="absolute right-2 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
      aria-label="Clear search"
      @click="$emit('update:modelValue', '')"
    >
      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
      </svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount } from 'vue'
import { Input } from '@/components/ui/input'

defineProps<{
  modelValue: string
  placeholder?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

let timer: ReturnType<typeof setTimeout>

function onInput(value: string) {
  clearTimeout(timer)
  timer = setTimeout(() => emit('update:modelValue', value), 300)
}

onBeforeUnmount(() => clearTimeout(timer))
</script>
