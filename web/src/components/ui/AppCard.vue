<template>
  <!-- AppCard adapter (spec 010 FR-004): the primitive's Card with the optional title
       header every screen already uses. -->
  <Card :class="cardClass">
    <CardHeader v-if="title" class="pb-2">
      <CardTitle class="text-lg font-medium">{{ title }}</CardTitle>
    </CardHeader>
    <CardContent :class="title ? '' : 'p-4'">
      <slot />
    </CardContent>
  </Card>
</template>

<script setup lang="ts">
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'

defineProps<{
  title?: string
  cardClass?: string
}>()
</script>
