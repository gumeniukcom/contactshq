<template>
  <div
    v-if="selectedCount > 0"
    class="fixed bottom-4 left-1/2 -translate-x-1/2 z-50 bg-primary text-primary-foreground dark:bg-zinc-800/90 dark:backdrop-blur-lg dark:text-foreground rounded-xl shadow-2xl px-6 py-3 flex items-center gap-4"
  >
    <span class="text-sm font-medium"> {{ selectedCount }} selected </span>
    <button
      v-if="selectedCount < pageCount"
      class="text-sm text-brand hover:text-brand/80"
      @click="$emit('selectAll')"
    >
      Select all {{ pageCount }} on this page
    </button>

    <div class="h-5 w-px bg-muted-foreground/30" />

    <button
      class="inline-flex items-center gap-1.5 text-sm hover:text-brand transition-colors disabled:pointer-events-none disabled:opacity-50"
      :disabled="exportDisabled"
      :title="
        exportDisabled
          ? 'Exporting more than 80 contacts at once overflows the request line. Export fewer, or use the full export.'
          : undefined
      "
      @click="$emit('export')"
    >
      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4"
        />
      </svg>
      Export
    </button>

    <button
      class="inline-flex items-center gap-1.5 text-sm text-red-400 hover:text-red-300 transition-colors"
      @click="$emit('delete')"
    >
      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16"
        />
      </svg>
      Delete
    </button>

    <button
      class="ml-2 text-muted-foreground hover:text-primary-foreground dark:hover:text-foreground"
      @click="$emit('close')"
    >
      <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
        <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
      </svg>
    </button>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  selectedCount: number
  /** Rows on the current page — what select-all actually selects. The label says this
   *  scope; offering "Select all 1,214" for a page of 20 is a lie the bulk bar tells. */
  pageCount: number
}>()

// FR-018: the export endpoint takes ids in the query string, and a selection of
// a hundred overflows the server's 4 KiB request line (431) — the ids plus the
// Authorization header no longer fit. Until the endpoint takes ids in a body,
// the Export action is disabled above the count that fits, with the reason.
const MAX_EXPORT_SELECTION = 80
const exportDisabled = computed(() => props.selectedCount > MAX_EXPORT_SELECTION)

defineEmits<{
  selectAll: []
  export: []
  delete: []
  close: []
}>()
</script>
