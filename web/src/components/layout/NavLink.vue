<template>
  <!--
    NavLink (spec 010 FR-008): every navigation item is a link with an icon and a label;
    the current route is marked with aria-current="page" (a nav item that is a button with
    no href and no aria-current was the C1 finding). Lucide icons replace the 39
    hand-pasted SVGs.
  -->
  <RouterLink :to="to" custom v-slot="{ isActive, isExactActive, navigate }">
    <a
      :href="to"
      :class="[
        'w-full flex items-center gap-3 px-3 py-2 text-sm font-medium rounded-md transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring',
        (exact ? isExactActive : isActive)
          ? 'bg-sidebar-accent text-sidebar-accent-foreground'
          : 'text-foreground hover:bg-muted',
      ]"
      :aria-current="(exact ? isExactActive : isActive) ? 'page' : undefined"
      @click.prevent="navigate"
    >
      <component :is="iconComponent" class="size-5 shrink-0" />
      <slot />
    </a>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed, type Component } from 'vue'
import { RouterLink } from 'vue-router'
import {
  CalendarIcon,
  ClockIcon,
  CopyIcon,
  ExclamationTriangleIcon,
  DownloadIcon,
  GlobeIcon,
  HomeIcon,
  LockClosedIcon,
  MobileIcon,
  PersonIcon,
  UploadIcon,
} from '@radix-icons/vue'

const props = withDefaults(
  defineProps<{
    to: string
    icon: string
    exact?: boolean
  }>(),
  { exact: false },
)

const icons: Record<string, Component> = {
  home: HomeIcon,
  users: PersonIcon,
  upload: UploadIcon,
  download: DownloadIcon,
  pipeline: ClockIcon,
  backup: CalendarIcon,
  sync: GlobeIcon,
  key: LockClosedIcon,
  conflict: ExclamationTriangleIcon,
  duplicate: CopyIcon,
  user: PersonIcon,
  lock: LockClosedIcon,
  shield: LockClosedIcon,
  cloud: GlobeIcon,
  phone: MobileIcon,
  'key-alt': LockClosedIcon,
}

const iconComponent = computed(() => icons[props.icon] ?? HomeIcon)
</script>
