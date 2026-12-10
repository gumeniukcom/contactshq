<template>
  <!--
    ForbiddenView (spec 010 FR-013): what a non-administrator sees on entering an
    admin route. The old guard silently redirected to the dashboard, which read
    as "the link is broken", not "you lack the role".
  -->
  <div class="flex flex-col items-center justify-center py-20 text-center">
    <p class="text-6xl font-bold text-muted-foreground">403</p>
    <h1 class="mt-4 text-xl font-semibold text-foreground">Administrator access required</h1>
    <p class="mt-2 max-w-md text-sm text-muted-foreground">
      This screen manages the whole instance, so it is reserved for administrators. Ask one to grant the role,
      or go back to your contacts.
    </p>
    <AppButton as-child class="mt-6">
      <RouterLink to="/">Back to Dashboard</RouterLink>
    </AppButton>
  </div>
</template>

<script setup lang="ts">
import { RouterLink } from 'vue-router'
import AppButton from '@/components/ui/AppButton.vue'
</script>
