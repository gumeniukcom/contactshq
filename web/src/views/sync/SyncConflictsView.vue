<template>
  <div class="max-w-3xl">
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-bold text-foreground">
        Sync Conflicts
        <span
          v-if="total > 0"
          class="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-red-100 dark:bg-red-500/20 text-red-800 dark:text-red-300"
        >
          {{ total }}
        </span>
      </h1>
      <div class="flex gap-2">
        <Select v-model="statusFilter">
          <SelectTrigger class="w-[130px]" aria-label="Filter by status">
            <SelectValue placeholder="All" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All</SelectItem>
            <SelectItem value="pending">Pending</SelectItem>
            <SelectItem value="resolved">Resolved</SelectItem>
            <SelectItem value="dismissed">Dismissed</SelectItem>
          </SelectContent>
        </Select>
      </div>
    </div>

    <div v-if="loading" class="py-8 text-center text-muted-foreground">Loading...</div>
    <div v-else-if="loadError" class="py-12 text-center">
      <p class="text-sm text-red-600 dark:text-red-400 mb-3">{{ loadError }}</p>
      <AppButton @click="fetchConflicts">Retry</AppButton>
    </div>
    <div v-else-if="conflicts.length === 0" class="py-12 text-center text-muted-foreground">
      <svg
        class="mx-auto h-12 w-12 text-muted-foreground/50 mb-3"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          stroke-width="1.5"
          d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
        />
      </svg>
      <p>No conflicts found.</p>
    </div>

    <div v-else class="space-y-3">
      <div
        v-for="c in conflicts"
        :key="c.id"
        class="bg-card rounded-lg border border-border p-4 flex items-start justify-between gap-4"
      >
        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-2 mb-1">
            <span
              :class="statusClass(c.status)"
              class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium"
            >
              {{ c.status }}
            </span>
            <span class="text-xs text-muted-foreground">{{ c.provider_type }}</span>
          </div>
          <p class="text-sm text-foreground font-mono truncate">{{ c.remote_id }}</p>
          <p class="text-xs text-muted-foreground mt-1">{{ formatDateTime(c.created_at) }}</p>
          <div v-if="parsedDiffs(c).length > 0" class="mt-2 flex flex-wrap gap-1">
            <span
              v-for="d in parsedDiffs(c)"
              :key="d.field"
              class="inline-flex items-center px-1.5 py-0.5 rounded text-xs bg-amber-50 dark:bg-amber-500/20 text-amber-700 dark:text-amber-300 border border-amber-200 dark:border-amber-500/30"
            >
              {{ d.field }}
            </span>
          </div>
        </div>
        <div class="flex flex-col gap-2 shrink-0">
          <RouterLink
            v-if="c.status === 'pending'"
            :to="{ name: 'sync-conflict-detail', params: { id: c.id } }"
            class="text-xs font-medium text-brand hover:text-brand/80 whitespace-nowrap"
          >
            Resolve →
          </RouterLink>
          <button
            v-if="c.status === 'pending'"
            class="text-xs text-muted-foreground hover:text-foreground"
            @click="dismiss(c.id)"
          >
            Dismiss
          </button>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="total > limit" class="mt-6 flex justify-center gap-2">
      <AppButton size="sm" variant="secondary" :disabled="offset === 0" @click="prevPage">Previous</AppButton>
      <span class="text-sm text-muted-foreground self-center"
        >{{ page + 1 }} / {{ Math.ceil(total / limit) }}</span
      >
      <AppButton size="sm" variant="secondary" :disabled="offset + limit >= total" @click="nextPage"
        >Next</AppButton
      >
    </div>
  </div>
</template>

<script setup lang="ts">
import { parseFieldDiffs } from '@/utils/sync-conflicts'
import { ref, watch, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { listConflicts, dismissConflict } from '@/api/sync'
import { getApiError } from '@/api/client'
import { useSidebarCountsStore } from '@/stores/sidebarCounts'
import type { SyncConflict, FieldDiff } from '@/types'
import AppButton from '@/components/ui/AppButton.vue'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { formatDateTime } from '@/utils/date'

const loading = ref(false)
const conflicts = ref<SyncConflict[]>([])
const total = ref(0)
const limit = 20
const offset = ref(0)
const page = ref(0)
const statusFilter = ref('pending')

const loadError = ref('')
const sidebarCounts = useSidebarCountsStore()

async function fetchConflicts() {
  loading.value = true
  loadError.value = ''
  try {
    const { data } = await listConflicts({
      status: statusFilter.value === 'all' ? undefined : statusFilter.value,
      limit,
      offset: offset.value,
    })
    conflicts.value = data.conflicts
    total.value = data.total
  } catch (e: unknown) {
    loadError.value = getApiError(e, 'Failed to load conflicts')
  } finally {
    loading.value = false
  }
}

watch(statusFilter, () => {
  offset.value = 0
  page.value = 0
  fetchConflicts()
})

function prevPage() {
  offset.value = Math.max(0, offset.value - limit)
  page.value--
  fetchConflicts()
}

function nextPage() {
  offset.value += limit
  page.value++
  fetchConflicts()
}

async function dismiss(id: string) {
  await dismissConflict(id)
  // The dismissal stays on this path, so the sidebar badge would keep counting
  // the dismissed conflict (FR-009).
  void sidebarCounts.refresh()
  fetchConflicts()
}

function parsedDiffs(c: SyncConflict): FieldDiff[] {
  return parseFieldDiffs(c.field_diffs)
}

function statusClass(status: string) {
  if (status === 'pending') return 'bg-yellow-100 dark:bg-yellow-500/20 text-yellow-800 dark:text-yellow-300'
  if (status === 'resolved') return 'bg-green-100 dark:bg-green-500/20 text-green-800 dark:text-green-300'
  return 'bg-muted text-muted-foreground'
}

onMounted(fetchConflicts)
</script>
