<template>
  <!-- AppBadge adapter (spec 010 FR-004, FR-003's status map): the old colour names map
       to the new status tokens, so a run state, a backup health and a conflict status all
       come from the token table, not from a per-screen palette pick. -->
  <Badge :variant="variant" :class="badgeClass">
    <slot />
  </Badge>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Badge } from '@/components/ui/badge'

const props = withDefaults(
  defineProps<{
    color?: 'purple' | 'blue' | 'green' | 'red' | 'gray'
  }>(),
  { color: 'gray' },
)

const variant = computed(() =>
  props.color === 'gray' ? 'secondary' : props.color === 'red' ? 'destructive' : 'default',
)

const badgeClass = computed(() => {
  const map = {
    purple: 'bg-brand/10 text-brand border border-brand/20',
    blue: 'bg-info/10 text-info border border-info/20',
    green: 'bg-success/10 text-success border border-success/20',
    red: '',
    gray: '',
  }
  return map[props.color]
})
</script>
