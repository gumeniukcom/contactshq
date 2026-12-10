<template>
  <!--
    AppSidebar (spec 010 FR-008, FR-009): the sixteen destinations on the
    registry's sidebar — persistent at 768px and above, collapsible to a 56px
    icon rail (the state persists in the sidebar_state cookie), a sheet below
    768px that is unmounted while closed, so nothing inside it is tabbable.
    Every item is a link with an icon and a label; the current route's item
    carries aria-current="page" (longest prefix wins, so Contacts yields to
    Duplicates and Sync Providers to Conflicts). The counts refresh on path
    change and after a merge, dismiss, resolve or detect — never on a
    query-only change (FR-009).
  -->
  <Sidebar collapsible="icon">
    <SidebarHeader>
      <RouterLink to="/" custom v-slot="{ navigate }">
        <a
          href="/"
          class="flex h-14 items-center gap-2 rounded-md px-2 outline-none focus-visible:ring-2 focus-visible:ring-sidebar-ring group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:px-0"
          @click="navigate"
        >
          <svg class="size-7 shrink-0 text-brand" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path
              stroke-linecap="round"
              stroke-linejoin="round"
              stroke-width="2"
              d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z"
            />
          </svg>
          <span class="text-lg font-bold text-foreground group-data-[collapsible=icon]:hidden">
            ContactsHQ
          </span>
        </a>
      </RouterLink>
    </SidebarHeader>

    <SidebarContent>
      <nav aria-label="Main">
        <SidebarGroup v-for="group in groups" :key="group.label ?? 'standalone'">
          <SidebarGroupLabel v-if="group.label">{{ group.label }}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem v-for="dest in group.items" :key="dest.to">
                <RouterLink :to="dest.to" custom v-slot="{ navigate }">
                  <SidebarMenuButton
                    as="a"
                    :href="dest.to"
                    :is-active="active?.to === dest.to"
                    :tooltip="dest.label"
                    :aria-current="active?.to === dest.to ? 'page' : undefined"
                    @click="navigate"
                  >
                    <component :is="dest.icon" />
                    <span>{{ dest.label }}</span>
                  </SidebarMenuButton>
                </RouterLink>
                <SidebarMenuBadge v-if="badgeCount(dest) > 0">{{ badgeCount(dest) }}</SidebarMenuBadge>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </nav>
    </SidebarContent>

    <SidebarRail />
  </Sidebar>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuBadge,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
  useSidebar,
} from '@/components/ui/sidebar'
import { useAuthStore } from '@/stores/auth'
import { useSidebarCountsStore } from '@/stores/sidebarCounts'
import { NAV_DESTINATIONS, activeDestinationFor, type NavDestination } from './nav'

const route = useRoute()
const auth = useAuthStore()
const counts = useSidebarCountsStore()
const { setOpenMobile } = useSidebar()

// FR-008 scenario 4: an owner who is not an administrator sees no admin entry.
const visible = computed(() => NAV_DESTINATIONS.filter((dest) => !dest.adminOnly || auth.isAdmin))
const active = computed(() => activeDestinationFor(route.path))

// Groups are runs of consecutive destinations sharing a group label; a null
// label renders a standalone item between the labelled groups.
const groups = computed(() => {
  const out: Array<{ label: string | null; items: NavDestination[] }> = []
  for (const dest of visible.value) {
    const last = out[out.length - 1]
    if (last && last.label === dest.group) last.items.push(dest)
    else out.push({ label: dest.group, items: [dest] })
  }
  return out
})

function badgeCount(dest: NavDestination): number {
  if (dest.badge === 'duplicates') return counts.pendingDuplicates
  if (dest.badge === 'conflicts') return counts.pendingConflicts
  return 0
}

// The path (not the fullPath) is the trigger on purpose: a query-only change —
// typing in search, paging, sorting — closes no sheet and refreshes no counts
// (FR-009). Merges, resolves and back-navigation all change the path.
watch(
  () => route.path,
  () => {
    setOpenMobile(false)
    void counts.refresh()
  },
  { immediate: true },
)
</script>
