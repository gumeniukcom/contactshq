<template>
  <!--
    AppLayout (spec 010 FR-007, FR-010, FR-012): the shell — the registry sidebar,
    one header, and main as the scroll container, content capped at 1280px with
    24px padding at 768px and above (16px below). A skip link is the first
    tabbable element and lands on main; focus moves to main and the document
    title names the screen on every PATH change. A query-only change — typing in
    search, paging, sorting — moves no focus and resets no scroll.
  -->
  <SidebarProvider class="h-svh bg-background">
    <a
      href="#main-content"
      class="sr-only focus:not-sr-only focus:fixed focus:top-2 focus:left-2 focus:z-[200] focus:rounded-md focus:bg-primary focus:text-primary-foreground focus:px-3 focus:py-2 focus:text-sm"
    >
      Skip to main content
    </a>
    <AppSidebar />
    <div class="relative flex min-w-0 flex-1 flex-col overflow-hidden">
      <Header />
      <SidebarInset id="main-content" tabindex="-1" class="flex-1 overflow-y-auto p-4 md:p-6">
        <div class="mx-auto w-full max-w-7xl">
          <RouterView v-slot="{ Component }">
            <Suspense>
              <component :is="Component" />
              <template #fallback>
                <PageSpinner />
              </template>
            </Suspense>
          </RouterView>
        </div>
      </SidebarInset>
    </div>
  </SidebarProvider>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import { SidebarInset, SidebarProvider } from '@/components/ui/sidebar'
import AppSidebar from './AppSidebar.vue'
import Header from './Header.vue'
import PageSpinner from '@/components/ui/PageSpinner.vue'

const route = useRoute()

// The titles table must exist before the watch below: an immediate callback
// runs synchronously during setup, and a const below the watch is still in its
// temporal dead zone then — the reference error left the title "ContactsHQ" and
// focus on <body> on every fresh page load (caught in a live browser check).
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
  [/^\/403$/, 'Access Denied'],
  [/^\/error$/, 'Error'],
]

function titleFor(path: string): string {
  const match = titles.find(([re]) => re.test(path))
  return match ? `${match[1]} — ContactsHQ` : 'ContactsHQ'
}

// Focus moves to main and the title names the screen when the PATH changes; a
// query-only change (typing in search, paging, sorting) moves no focus and resets
// no scroll. FR-012, the critic's focus-stealing finding.
watch(
  () => route.path,
  (path) => {
    document.title = titleFor(path)
    const main = document.getElementById('main-content')
    main?.focus({ preventScroll: true })
  },
  { immediate: true },
)
</script>
