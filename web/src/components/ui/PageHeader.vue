<template>
  <!--
    PageHeader (spec 010 FR-010): every screen's title row comes from here — title,
    description, actions slot — replacing the 25 hand-rolled h1 rows. The layout is
    flex justify-between on wide viewports and stacks below sm.
  -->
  <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-2 sm:gap-4 mb-6">
    <div class="min-w-0">
      <h1 class="text-2xl font-bold text-foreground">
        <slot>{{ title }}</slot>
      </h1>
      <p v-if="description" class="mt-1 text-sm text-muted-foreground">{{ description }}</p>
    </div>
    <div v-if="$slots.actions" class="flex items-center gap-3 shrink-0">
      <slot name="actions" />
    </div>
  </div>
</template>

<script setup lang="ts">
withDefaults(defineProps<{ title?: string; description?: string }>(), {
  title: '',
  description: '',
})
</script>
