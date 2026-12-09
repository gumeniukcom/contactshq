<template>
  <!--
    The App* adapter layer (spec 010 FR-004): the same names, props and slots the screens
    already use, rendered by the shadcn-vue primitives underneath. AppButton keeps the
    'danger' variant spelling the screens use, mapped to the primitive's 'destructive',
    and its own loading spinner — 37 call sites pick up the new look with zero edits.
  -->
  <Button
    :type="type"
    :variant="variant === 'primary' ? 'default' : variant === 'danger' ? 'destructive' : variant"
    :size="size === 'lg' ? 'lg' : size === 'sm' ? 'sm' : 'default'"
    :disabled="disabled || loading"
    :class="loading ? 'cursor-wait' : ''"
  >
    <svg v-if="loading" class="animate-spin size-4" fill="none" viewBox="0 0 24 24">
      <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
      <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
    </svg>
    <slot />
  </Button>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button'

withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'danger' | 'ghost' | 'outline'
    size?: 'sm' | 'md' | 'lg'
    type?: 'button' | 'submit' | 'reset'
    disabled?: boolean
    loading?: boolean
  }>(),
  {
    variant: 'primary',
    size: 'md',
    type: 'button',
    disabled: false,
    loading: false,
  },
)
</script>
