<template>
  <!--
    Header (spec 010 FR-010, FR-011): rendered once by the application layout. The
    sidebar toggle on mobile, the theme switch (light/dark/system, persisted under
    chq-theme), the account dropdown (email + role, sign-out with no confirmation — D7),
    and the document title's source. The hamburger is only below lg, where the sidebar
    is a sheet.
  -->
  <header
    class="h-16 bg-card border-b border-border flex items-center justify-between lg:justify-end px-4 sm:px-6"
  >
    <button
      class="lg:hidden p-2 -ml-2 rounded-md text-muted-foreground hover:text-foreground hover:bg-muted"
      aria-label="Open navigation menu"
      @click="emit('toggle-sidebar')"
    >
      <HamburgerMenuIcon class="size-6" />
    </button>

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

      <!-- Account dropdown -->
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <button
            class="flex items-center gap-2 px-2 py-1 rounded-md hover:bg-muted transition-colors"
            aria-label="Account menu"
          >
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
import { CaretDownIcon, DesktopIcon, ExitIcon, HamburgerMenuIcon, MoonIcon, SunIcon } from '@radix-icons/vue'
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

const emit = defineEmits<{ 'toggle-sidebar': [] }>()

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
