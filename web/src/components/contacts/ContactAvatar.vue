<template>
  <div v-if="resolvedSrc" :class="sizeClass" class="rounded-full overflow-hidden flex-shrink-0">
    <img :src="resolvedSrc" :alt="initials" class="w-full h-full object-cover" />
  </div>
  <div
    v-else
    :class="[sizeClass, textClass]"
    :style="{ backgroundColor: bgColor }"
    class="rounded-full flex items-center justify-center flex-shrink-0 font-medium text-white"
  >
    {{ initials }}
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// Takes the individual fields, not a Contact object: passing :contact="contact" type-checks
// as nothing and silently renders "?" for every card.
const props = withDefaults(
  defineProps<{
    firstName?: string
    lastName?: string
    photoUri?: string
    size?: 'sm' | 'md' | 'lg' | 'xl'
  }>(),
  {
    firstName: '',
    lastName: '',
    size: 'md',
  },
)

const resolvedSrc = computed(() => {
  const uri = props.photoUri
  if (!uri) return ''
  // Already a proper URL or data URI
  if (uri.startsWith('http://') || uri.startsWith('https://') || uri.startsWith('data:')) return uri
  // Raw base64 — detect JPEG/PNG magic and add data URI prefix
  if (uri.startsWith('/9j/')) return `data:image/jpeg;base64,${uri}`
  if (uri.startsWith('iVBOR')) return `data:image/png;base64,${uri}`
  // Unknown format — skip to avoid broken requests
  return ''
})

// White initials on every colour: each value is the 600/700 shade that keeps
// white text at 4.5:1 or better (the 500 shades axed below — amber, orange,
// green, sky — measured 2:1 to 3.5:1). Spec 010 FR-027.
const palette = [
  '#4f46e5',
  '#7c3aed',
  '#db2777',
  '#be123c',
  '#dc2626',
  '#c2410c',
  '#b45309',
  '#15803d',
  '#0f766e',
  '#0369a1',
]

const initials = computed(() => {
  const f = props.firstName?.trim()?.[0] ?? ''
  const l = props.lastName?.trim()?.[0] ?? ''
  return (f + l).toUpperCase() || '?'
})

const bgColor = computed(() => {
  const name = (props.firstName + props.lastName).toLowerCase()
  let hash = 0
  for (let i = 0; i < name.length; i++) {
    hash = name.charCodeAt(i) + ((hash << 5) - hash)
  }
  return palette[Math.abs(hash) % palette.length]
})

const sizeClass = computed(
  () =>
    ({
      sm: 'h-8 w-8',
      md: 'h-10 w-10',
      lg: 'h-12 w-12',
      xl: 'h-24 w-24',
    })[props.size],
)

const textClass = computed(
  () =>
    ({
      sm: 'text-xs',
      md: 'text-sm',
      lg: 'text-base',
      xl: 'text-2xl',
    })[props.size],
)
</script>
