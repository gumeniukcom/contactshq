<template>
  <!--
    Header (spec 010 FR-010, FR-011): rendered once by the application layout. The
    sidebar toggle (SidebarTrigger — collapses the sidebar at 768px and above,
    opens the sheet below), the theme switch (light/dark/system, persisted under
    chq-theme), and the account dropdown (email + role, sign-out with no
    confirmation — D7). The header is 48px below 768px and 56px at and above it.
  -->
  <header
    class="h-12 md:h-14 shrink-0 bg-card border-b border-border flex items-center justify-between px-4 md:px-6"
  >
    <SidebarTrigger />

    <div class="flex items-center gap-2">
      <!-- Theme switch: cycles light → dark → system -->
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <button
            class="p-2 rounded-md text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
            :title="`Theme: ${theme}`"
            aria-label="Change theme"
          >
            <SunIcon v-if="resolved === 'light'" class="size-4" />
            <MoonIcon v-else class="size-4" />
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem @click="setTheme('light')"> <SunIcon class="size-4" /> Light </DropdownMenuItem>
          <DropdownMenuItem @click="setTheme('dark')"> <MoonIcon class="size-4" /> Dark </DropdownMenuItem>
          <DropdownMenuItem @click="setTheme('system')">
            <DesktopIcon class="size-4" /> System
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <!-- Account dropdown. No aria-label: the visible email and initials name
        the button, and an aria-label that differs from the visible text is the
        label-content-name-mismatch axe flags. -->
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <button class="flex items-center gap-2 px-2 py-1 rounded-md hover:bg-muted transition-colors">
            <span
              class="size-8 rounded-full bg-brand/10 text-brand flex items-center justify-center text-sm font-semibold"
            >
              {{ initials }}
            </span>
            <span class="hidden sm:inline text-sm text-foreground max-w-[140px] truncate">
              {{ auth.user?.display_name || auth.user?.email }}
            </span>
            <CaretDownIcon class="hidden sm:block size-3 text-muted-foreground" />
          </button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-56">
          <DropdownMenuLabel>
            <p class="text-sm font-medium truncate">{{ auth.user?.display_name || auth.user?.email }}</p>
            <p class="text-xs text-muted-foreground">{{ auth.user?.role }}</p>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem variant="destructive" @click="handleLogout">
            <ExitIcon class="size-4" /> Sign out
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { CaretDownIcon, DesktopIcon, ExitIcon, MoonIcon, SunIcon } from '@radix-icons/vue'
import { SidebarTrigger } from '@/components/ui/sidebar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'

const router = useRouter()
const auth = useAuthStore()
const { theme, resolved, setTheme } = useTheme()

const initials = computed(() => {
  const name = auth.user?.display_name || auth.user?.email || ''
  const parts = name.trim().split(/\s+/)
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase()
  return name.slice(0, 2).toUpperCase() || '?'
})

function handleLogout() {
  // D7: no confirmation — the cost of a mistake is one sign-in.
  auth.logout()
  router.push({ name: 'login' })
}
</script>
