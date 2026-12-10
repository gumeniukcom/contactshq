<template>
  <!--
    AppLayout (spec 010 FR-012, FR-007, FR-009): the shell — sidebar, header, and main as
    the scroll container. A skip link is the first tabbable element and lands on main;
    focus moves to main and the document title names the screen on every PATH change
    (query-only changes move nothing — typing in search must not steal focus).
  -->
  <div class="flex h-screen bg-background transition-colors duration-200">
    <a
      href="#main-content"
      class="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-[200] focus:rounded-md focus:bg-primary focus:text-primary-foreground focus:px-3 focus:py-2 focus:text-sm"
    >
      Skip to main content
    </a>
    <Sidebar :open="sidebarOpen" @close="sidebarOpen = false" />
    <div class="flex-1 flex flex-col overflow-hidden min-w-0">
      <Header @toggle-sidebar="sidebarOpen = !sidebarOpen" />
      <main id="main-content" class="flex-1 overflow-y-auto p-4 sm:p-6" tabindex="-1">
        <RouterView v-slot="{ Component }">
          <Suspense>
            <component :is="Component" />
            <template #fallback>
              <PageSpinner />
            </template>
          </Suspense>
        </RouterView>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import Sidebar from './Sidebar.vue'
import Header from './Header.vue'
import PageSpinner from '@/components/ui/PageSpinner.vue'

const sidebarOpen = ref(false)
const route = useRoute()

// Focus moves to main and the title names the screen when the PATH changes; a
// query-only change (typing in search, paging, sorting) moves no focus and resets no
// scroll. FR-012, the critic's focus-stealing finding.
watch(
  () => route.path,
  (path) => {
    document.title = titleFor(path)
    sidebarOpen.value = false
    const main = document.getElementById('main-content')
    main?.focus({ preventScroll: true })
  },
  { immediate: true },
)

const titles: Array<[RegExp, string]> = [
  [/^\/$/, 'Dashboard'],
  [/^\/contacts\/duplicates/, 'Duplicates'],
  [/^\/contacts\/new/, 'New Contact'],
  [/^\/contacts\/[^/]+\/edit/, 'Edit Contact'],
  [/^\/contacts\/[^/]+/, 'Contact'],
  [/^\/contacts/, 'Contacts'],
  [/^\/import/, 'Import'],
  [/^\/export/, 'Export'],
  [/^\/pipelines/, 'Pipelines'],
  [/^\/backup/, 'Backup'],
  [/^\/credentials/, 'Credentials'],
  [/^\/sync\/conflicts/, 'Sync Conflicts'],
  [/^\/sync/, 'Sync Providers'],
  [/^\/settings\/profile/, 'Profile'],
  [/^\/settings\/password/, 'Password'],
  [/^\/settings\/app-passwords/, 'App Passwords'],
  [/^\/settings\/setup/, 'Connect Devices'],
  [/^\/settings\/google/, 'Google'],
  [/^\/admin/, 'Admin'],
]

function titleFor(path: string): string {
  const match = titles.find(([re]) => re.test(path))
  return match ? `${match[1]} — ContactsHQ` : 'ContactsHQ'
}
</script>
