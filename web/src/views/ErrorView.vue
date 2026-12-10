<template>
  <!--
    ErrorView (spec 010 FR-013): the general page. Reached when a lazy chunk
    fails to load twice after a redeploy (the reload-once rule in
    router/chunk.ts), in place of a blank screen.
  -->
  <div class="flex flex-col items-center justify-center py-20 text-center">
    <p class="text-6xl font-bold text-muted-foreground">Error</p>
    <h1 class="mt-4 text-xl font-semibold text-foreground">Something went wrong</h1>
    <p class="mt-2 max-w-md text-sm text-muted-foreground">
      The screen could not be loaded — most often because the application was updated while this tab was open.
      Reloading brings the new version.
    </p>
    <AppButton variant="outline" class="mt-6" @click="reload">Reload</AppButton>
  </div>
</template>

<script setup lang="ts">
import AppButton from '@/components/ui/AppButton.vue'

function reload(): void {
  window.location.reload()
}
</script>
