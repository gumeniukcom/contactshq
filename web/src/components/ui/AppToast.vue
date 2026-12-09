<template>
  <!--
    AppToast adapter (spec 010 FR-004) on sonner. The composable keeps its API (41 call
    sites); success toasts dismiss after 4 s, error toasts persist until dismissed, both
    announced politely — which is FR-014 and spec 008 FR-080's split, restated.
  -->
  <Sonner
    :theme="resolved"
    :expand="true"
    position="top-right"
    :close-button="true"
    :duration="4000"
    class="toaster group"
  />
</template>

<script setup lang="ts">
import { Toaster as Sonner } from '@/components/ui/sonner'
import { useTheme } from '@/composables/useTheme'

const { resolved } = useTheme()
</script>
