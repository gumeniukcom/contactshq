<template>
  <!--
    SortableHeader (spec 010 FR-020): a keyboard-sortable button carrying
    aria-sort, so a screen reader announces both that the column sorts and which
    way it currently points.
  -->
  <th
    :aria-sort="isActive ? (currentDir === 'asc' ? 'ascending' : 'descending') : 'none'"
    :class="[
      'px-4 py-3 text-left text-xs font-medium uppercase tracking-wider select-none',
      isActive ? 'text-brand' : 'text-muted-foreground',
    ]"
  >
    <button
      v-if="sortable"
      type="button"
      class="inline-flex items-center gap-1 hover:text-brand outline-none focus-visible:ring-2 focus-visible:ring-ring rounded-sm"
      @click="$emit('sort', columnKey)"
    >
      {{ label }}
      <svg class="h-3.5 w-3.5" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true">
        <path v-if="isActive && currentDir === 'asc'" d="M8 4l4 5H4l4-5z" />
        <path v-else-if="isActive && currentDir === 'desc'" d="M8 12L4 7h8l-4 5z" />
        <template v-else>
          <path d="M8 4l3 4H5l3-4z" opacity="0.3" />
          <path d="M8 12L5 8h6l-3 4z" opacity="0.3" />
        </template>
      </svg>
    </button>
    <span v-else class="inline-flex items-center gap-1">{{ label }}</span>
  </th>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    label: string
    columnKey: string
    currentSort: string
    currentDir: string
    sortable?: boolean
  }>(),
  {
    sortable: true,
  },
)

defineEmits<{ sort: [key: string] }>()

const isActive = computed(() => props.currentSort === props.columnKey)
</script>
