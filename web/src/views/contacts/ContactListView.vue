<template>
  <div>
    <!-- Header -->
    <div class="flex items-center justify-between mb-6">
      <div class="flex items-center gap-3">
        <h1 class="text-2xl font-bold text-foreground">Contacts</h1>
        <span
          v-if="store.total > 0"
          class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-muted text-foreground"
        >
          {{ store.total.toLocaleString() }}
        </span>
      </div>
      <div class="flex items-center gap-3">
        <ViewToggle :model-value="state.view" @update:model-value="update({ view: $event })" />
        <AppButton variant="danger" @click="showDeleteAll = true">Delete All</AppButton>
        <RouterLink to="/contacts/new">
          <AppButton>Add Contact</AppButton>
        </RouterLink>
      </div>
    </div>

    <!-- Search + Filters -->
    <div class="space-y-3 mb-4">
      <SearchBar v-model="search" placeholder="Search contacts..." />
      <FilterBar
        v-if="store.facets"
        :categories="store.facets.categories"
        :orgs="store.facets.orgs"
        :selected-categories="state.categories"
        :selected-org="state.org"
        :has-email="state.hasEmail"
        :has-phone="state.hasPhone"
        @update:categories="(value) => update({ categories: value, page: 1 })"
        @update:org="(value) => update({ org: value, page: 1 })"
        @update:has-email="(value) => update({ hasEmail: value, page: 1 })"
        @update:has-phone="(value) => update({ hasPhone: value, page: 1 })"
        @clear="clearFilters"
      />
    </div>

    <!-- FR-021: loading, empty, filtered-empty and error are four states, and a
         failed request is never an empty address book. -->
    <div v-if="store.loadError" class="text-center py-16">
      <h3 class="text-sm font-medium text-foreground mb-2">Couldn't load contacts</h3>
      <p class="text-sm text-muted-foreground mb-4">{{ store.loadError }}</p>
      <AppButton @click="refetch">Retry</AppButton>
    </div>

    <!-- Empty and filtered-empty are shared by both views. -->
    <div v-else-if="!store.loading && store.contacts.length === 0" class="text-center py-16">
      <svg
        class="mx-auto h-12 w-12 text-muted-foreground"
        fill="none"
        viewBox="0 0 24 24"
        stroke="currentColor"
        stroke-width="1"
      >
        <path
          stroke-linecap="round"
          stroke-linejoin="round"
          d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z"
        />
      </svg>
      <h3 class="mt-2 text-sm font-medium text-foreground">No contacts</h3>
      <p class="mt-1 text-sm text-muted-foreground">
        <template v-if="hasActiveFilters">
          No contacts match your filters.
          <button class="text-brand hover:text-brand/80" @click="clearFilters">Clear filters</button>
        </template>
        <template v-else>Get started by adding your first contact.</template>
      </p>
      <div v-if="!hasActiveFilters" class="mt-4">
        <RouterLink to="/contacts/new">
          <AppButton>Add Contact</AppButton>
        </RouterLink>
      </div>
    </div>

    <!-- Table view -->
    <AppCard v-else-if="state.view === 'table'">
      <ContactTable
        :contacts="store.contacts"
        :loading="showSkeleton"
        :sort-by="state.sort"
        :sort-dir="state.dir"
        :selected-ids="selectedIds"
        :show-checkboxes="true"
        @vcard="downloadVCard"
        @delete="confirmDelete"
        @qr="confirmQR"
        @sort="handleSort"
        @toggle-select="toggleSelect"
        @select-all="toggleSelectAll"
      />
      <AppPagination
        :page="state.page"
        :per-page="state.limit"
        :total="store.total"
        show-per-page
        @update:page="update({ page: $event })"
        @update:per-page="(value) => update({ limit: value as PageSize, page: 1 })"
      />
    </AppCard>

    <!-- Card view -->
    <template v-else>
      <div v-if="showSkeleton" class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
        <div
          v-for="i in 6"
          :key="'skel-' + i"
          class="bg-card border border-border rounded-lg p-4 animate-pulse"
        >
          <div class="flex items-start gap-3">
            <div class="h-12 w-12 bg-muted rounded-full" />
            <div class="flex-1 space-y-2">
              <div class="h-4 w-32 bg-muted rounded" />
              <div class="h-3 w-24 bg-muted rounded" />
              <div class="h-3 w-40 bg-muted rounded" />
            </div>
          </div>
        </div>
      </div>

      <!-- Cards grid -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
        <ContactCard
          v-for="contact in store.contacts"
          :key="contact.id"
          :contact="contact"
          :selected="selectedIds.has(contact.id)"
          :show-checkbox="true"
          @vcard="downloadVCard"
          @delete="confirmDelete"
          @qr="confirmQR"
          @toggle-select="toggleSelect"
        />
      </div>

      <AppPagination
        class="mt-4"
        :page="state.page"
        :per-page="state.limit"
        :total="store.total"
        show-per-page
        @update:page="update({ page: $event })"
        @update:per-page="(value) => update({ limit: value as PageSize, page: 1 })"
      />
    </template>

    <!-- Bulk action bar -->
    <BulkActionBar
      :selected-count="selectedIds.size"
      :page-count="store.contacts.length"
      @select-all="selectAllVisible"
      @export="handleBulkExport"
      @delete="showBulkDelete = true"
      @close="selectedIds.clear()"
    />

    <!-- Delete single contact -->
    <ConfirmDialog
      :show="!!deleteTarget"
      title="Delete Contact"
      message="Are you sure you want to delete this contact? This action cannot be undone."
      confirm-text="Delete"
      :loading="deleting"
      @confirm="handleDelete"
      @cancel="deleteTarget = null"
    />

    <!-- Delete all contacts -->
    <ConfirmDialog
      :show="showDeleteAll"
      title="Delete All Contacts"
      message="This will permanently delete every contact in your address book. This action cannot be undone."
      confirm-text="Delete All"
      require-text="delete"
      :loading="deletingAll"
      @confirm="handleDeleteAll"
      @cancel="showDeleteAll = false"
    />

    <!-- Bulk delete -->
    <ConfirmDialog
      :show="showBulkDelete"
      :title="`Delete ${selectedIds.size} contacts`"
      message="Are you sure you want to delete the selected contacts? This action cannot be undone."
      confirm-text="Delete"
      :loading="bulkDeleting"
      @confirm="handleBulkDelete"
      @cancel="showBulkDelete = false"
    />

    <!-- QR code for a row's actions menu -->
    <AppModal :show="!!qrTarget" label="Contact QR code" @close="qrTarget = null">
      <h3 class="text-lg font-medium text-foreground mb-4">{{ qrTargetName }}</h3>
      <img v-if="qrUrl" :src="qrUrl" :alt="`QR code for ${qrTargetName}`" class="mx-auto" />
      <p v-else class="text-center text-sm text-muted-foreground py-8">Loading QR code…</p>
    </AppModal>
  </div>
</template>

<script lang="ts">
// SC-007's scroll memory is module state, not instance state: <script setup>
// re-runs on every mount, which is exactly when this pair must not reset.
// The list is not kept alive between routes, so the remount after going back
// reads what the leave guard wrote here.
let savedScroll = 0
let restoreOnMount = false
</script>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, RouterLink, useRoute, useRouter } from 'vue-router'
import { useContactsStore } from '@/stores/contacts'
import type { Contact } from '@/types'
import AppButton from '@/components/ui/AppButton.vue'
import AppCard from '@/components/ui/AppCard.vue'
import AppModal from '@/components/ui/AppModal.vue'
import AppPagination from '@/components/ui/AppPagination.vue'
import SearchBar from '@/components/ui/SearchBar.vue'
import ViewToggle from '@/components/ui/ViewToggle.vue'
import ContactTable from '@/components/contacts/ContactTable.vue'
import ContactCard from '@/components/contacts/ContactCard.vue'
import FilterBar from '@/components/contacts/FilterBar.vue'
import BulkActionBar from '@/components/contacts/BulkActionBar.vue'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import {
  listQueryFromState,
  parseListQuery,
  type ListState,
  type PageSize,
  type SortColumn,
} from '@/components/contacts/list-state'
import { bulkDeleteContacts, exportVCardByIds, getQRCode, getVCard } from '@/api/contacts'
import { useToast } from '@/composables/useToast'
import { getApiError } from '@/api/client'

const toast = useToast()
const route = useRoute()
const router = useRouter()
const store = useContactsStore()

const deleteTarget = ref<Contact | null>(null)
const deleting = ref(false)
const showDeleteAll = ref(false)
const deletingAll = ref(false)
const showBulkDelete = ref(false)
const bulkDeleting = ref(false)
const selectedIds = reactive(new Set<string>())
const qrTarget = ref<Contact | null>(null)
const qrUrl = ref('')

// The search box keeps its own quiet copy: SearchBar debounces its emits, and
// only the settled value moves into the URL (FR-017).
const search = ref('')
let suppressSearchEcho = false

// FR-016: the URL is the state. One computed parses it, one watcher derives the
// request from it, and every mutation is a router.replace — only opening a row
// pushes.
const state = computed<ListState>(() => parseListQuery(route.query))

function update(patch: Partial<ListState>) {
  const next = { ...state.value, ...patch }
  router.replace({ query: listQueryFromState(next) })
}

function clearFilters() {
  update({
    categories: [],
    org: '',
    hasEmail: false,
    hasPhone: false,
    page: 1,
  })
}

function handleSort(key: string) {
  if (state.value.sort === key) {
    update({ dir: state.value.dir === 'asc' ? 'desc' : 'asc' })
  } else {
    update({ sort: key as SortColumn, dir: 'asc' })
  }
}

// FR-017: one watcher derives the request from the URL. Invalid values are
// normalised and the URL rewritten (FR-016) — the rewrite re-enters this
// watcher with the normalised state, which is the run that fetches.
watch(
  state,
  async (s) => {
    // Row selection is cleared on navigation and is not restored (FR-016).
    selectedIds.clear()

    const canonical = listQueryFromState(s)
    const current = canonicalQuery(route.query)
    if (canonicalQuery(canonical) !== current) {
      await router.replace({ query: canonical })
      return
    }

    await store.fetchContacts(s)
    restoreScroll()
  },
  { immediate: true },
)

onMounted(() => {
  search.value = state.value.q
  store.fetchFacets()
})

// The search box writes the URL (SearchBar has already debounced); the URL
// watcher then issues the request. The echo suppression keeps programmatic
// search updates from typing over the box.
watch(search, (value) => {
  if (suppressSearchEcho) {
    suppressSearchEcho = false
    return
  }
  if (value !== state.value.q) update({ q: value, page: 1 })
})

watch(
  () => state.value.q,
  (value) => {
    if (value !== search.value) {
      suppressSearchEcho = true
      search.value = value
    }
  },
)

// FR-021: skeletons appear after 300ms — a fast load should not flash them.
const showSkeleton = ref(false)
let skeletonTimer: ReturnType<typeof setTimeout> | undefined
watch(
  () => store.loading,
  (loading) => {
    clearTimeout(skeletonTimer)
    if (loading) {
      skeletonTimer = setTimeout(() => {
        if (store.loading) showSkeleton.value = true
      }, 300)
    } else {
      showSkeleton.value = false
    }
  },
)

const hasActiveFilters = computed(
  () =>
    state.value.categories.length > 0 || !!state.value.org || state.value.hasEmail || state.value.hasPhone,
)

function refetch() {
  void store.fetchContacts(state.value)
}

// ── SC-007: back from a contact restores rows, page, sort and filters from the
// URL (already in hand), refetched, and then the main container's scroll offset,
// clamped if the list shrank. No view is kept alive between routes.
onBeforeRouteLeave((to) => {
  const main = document.getElementById('main-content')
  if (main) savedScroll = main.scrollTop
  restoreOnMount = to.name === 'contact-detail' || to.name === 'contact-edit'
})

function restoreScroll() {
  if (!restoreOnMount) return
  restoreOnMount = false
  const main = document.getElementById('main-content')
  if (!main) return
  requestAnimationFrame(() => {
    main.scrollTop = Math.min(savedScroll, main.scrollHeight - main.clientHeight)
  })
}

// ── Selection ──
function toggleSelect(id: string) {
  if (selectedIds.has(id)) selectedIds.delete(id)
  else selectedIds.add(id)
}

function toggleSelectAll() {
  const allSelected = store.contacts.every((c) => selectedIds.has(c.id))
  if (allSelected) store.contacts.forEach((c) => selectedIds.delete(c.id))
  else store.contacts.forEach((c) => selectedIds.add(c.id))
}

function selectAllVisible() {
  store.contacts.forEach((c) => selectedIds.add(c.id))
}

// ── Delete handlers ──
function confirmDelete(contact: Contact) {
  deleteTarget.value = contact
}

async function handleDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await store.deleteContact(deleteTarget.value.id)
    selectedIds.delete(deleteTarget.value.id)
    deleteTarget.value = null
    await store.fetchContacts(state.value)
    store.fetchFacets()
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to delete contact'))
  } finally {
    deleting.value = false
  }
}

async function handleDeleteAll() {
  deletingAll.value = true
  try {
    await store.deleteAllContacts()
    selectedIds.clear()
    showDeleteAll.value = false
    store.fetchFacets()
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to delete all contacts'))
  } finally {
    deletingAll.value = false
  }
}

// One request, one answer. Looping over DELETE meant a mid-loop failure left an unknown
// subset deleted and said nothing about it.
async function handleBulkDelete() {
  bulkDeleting.value = true
  try {
    const ids = [...selectedIds]
    const { data } = await bulkDeleteContacts(ids)

    if (data.deleted < data.requested) {
      toast.info(`Deleted ${data.deleted} of ${data.requested} contacts; the rest no longer existed`)
    } else {
      toast.success(`Deleted ${data.deleted} contact${data.deleted === 1 ? '' : 's'}`)
    }

    selectedIds.clear()
    showBulkDelete.value = false
    await store.fetchContacts(state.value)
    store.fetchFacets()
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to delete contacts'))
  } finally {
    bulkDeleting.value = false
  }
}

// The old loop fetched one vCard per contact and silently skipped the ones that failed,
// so the downloaded file could be missing contacts its own filename counted.
async function handleBulkExport() {
  const ids = [...selectedIds]
  try {
    const { data } = await exportVCardByIds(ids)
    const url = URL.createObjectURL(new Blob([data], { type: 'text/vcard' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `contacts-${ids.length}.vcf`
    a.click()
    URL.revokeObjectURL(url)
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to export contacts'))
  }
}

// ── QR from a row's actions menu ──
function confirmQR(contact: Contact) {
  qrTarget.value = contact
}

async function downloadVCard(contact: Contact) {
  try {
    const { data } = await getVCard(contact.id)
    const url = URL.createObjectURL(new Blob([data], { type: 'text/vcard' }))
    const a = document.createElement('a')
    a.href = url
    a.download = `${contact.first_name || 'contact'}.vcf`
    a.click()
    URL.revokeObjectURL(url)
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to download vCard'))
  }
}

const qrTargetName = computed(() => {
  const c = qrTarget.value
  if (!c) return ''
  return `${c.first_name ?? ''} ${c.last_name ?? ''}`.trim() || c.email || 'Contact'
})

watch(qrTarget, async (target) => {
  if (qrUrl.value) {
    URL.revokeObjectURL(qrUrl.value)
    qrUrl.value = ''
  }
  if (!target) return
  try {
    const { data } = await getQRCode(target.id)
    qrUrl.value = URL.createObjectURL(new Blob([data], { type: 'image/png' }))
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to load QR code'))
  }
})

/** A query object rendered into a comparable string, keys sorted. */
function canonicalQuery(query: Record<string, unknown>): string {
  const keys = Object.keys(query).sort()
  return keys
    .map((key) => {
      const value = query[key]
      return `${key}=${Array.isArray(value) ? [...value].sort().join('|') : String(value)}`
    })
    .join('&')
}
</script>
