<template>
  <div>
    <PageHeader title="Dashboard">
      <template #actions>
        <AppButton variant="secondary" size="sm" :loading="anyLoading" @click="loadAll"> Refresh </AppButton>
      </template>
    </PageHeader>

    <!-- Four cards in a row at 1280, two at 1024, one below. Every figure comes
         from an existing endpoint, and a card whose data is unavailable is
         dropped rather than mocked (spec 010's dashboard rules). -->
    <div class="grid grid-cols-1 lg:grid-cols-2 xl:grid-cols-4 gap-4 mb-8">
      <AppCard v-if="contacts.status !== 'failed'">
        <div v-if="contacts.status === 'loading'" class="space-y-2 animate-pulse">
          <div class="h-4 w-24 bg-muted rounded" />
          <div class="h-8 w-16 bg-muted rounded" />
        </div>
        <template v-else>
          <p class="text-sm text-muted-foreground">Contacts</p>
          <p class="text-2xl font-bold text-foreground">
            {{ contacts.data.toLocaleString() }}
          </p>
        </template>
      </AppCard>

      <AppCard v-if="duplicates.status !== 'failed'">
        <div v-if="duplicates.status === 'loading'" class="space-y-2 animate-pulse">
          <div class="h-4 w-24 bg-muted rounded" />
          <div class="h-8 w-16 bg-muted rounded" />
        </div>
        <template v-else>
          <p class="text-sm text-muted-foreground">Duplicates</p>
          <p class="text-2xl font-bold text-foreground">{{ duplicates.data }}</p>
          <RouterLink
            v-if="duplicates.data > 0"
            to="/contacts/duplicates"
            class="text-sm text-brand hover:underline"
          >
            review →
          </RouterLink>
        </template>
      </AppCard>

      <AppCard v-if="backup.status !== 'failed'">
        <div v-if="backup.status === 'loading'" class="space-y-2 animate-pulse">
          <div class="h-4 w-24 bg-muted rounded" />
          <div class="h-8 w-28 bg-muted rounded" />
        </div>
        <template v-else>
          <p class="text-sm text-muted-foreground">Last backup</p>
          <p class="text-2xl font-bold text-foreground">{{ backup.data.when }}</p>
          <p class="text-sm text-muted-foreground">{{ backup.data.size }} · {{ backup.data.state }}</p>
        </template>
      </AppCard>

      <AppCard v-if="sync.status !== 'failed'">
        <div v-if="sync.status === 'loading'" class="space-y-2 animate-pulse">
          <div class="h-4 w-24 bg-muted rounded" />
          <div class="h-8 w-20 bg-muted rounded" />
        </div>
        <template v-else>
          <p class="text-sm text-muted-foreground">Sync</p>
          <p class="text-2xl font-bold text-foreground">
            {{ sync.data.pipelines }}
            {{ sync.data.pipelines === 1 ? 'pipeline' : 'pipelines' }}
          </p>
          <p v-if="sync.data.attention > 0" class="text-sm text-warning">
            {{ sync.data.attention }} need{{ sync.data.attention === 1 ? 's' : '' }} attention
          </p>
        </template>
      </AppCard>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)] gap-6">
      <!-- Recently updated: five contacts by updated_at, links. -->
      <AppCard v-if="recent.status !== 'failed'">
        <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
          Recently updated
        </h2>
        <div v-if="recent.status === 'loading'" class="space-y-3 animate-pulse">
          <div v-for="i in 5" :key="i" class="flex items-center gap-3">
            <div class="h-8 w-8 bg-muted rounded-full" />
            <div class="h-4 w-40 bg-muted rounded" />
            <div class="ml-auto h-3 w-20 bg-muted rounded" />
          </div>
        </div>
        <ul v-else class="divide-y divide-border">
          <li v-for="contact in recent.data" :key="contact.id">
            <RouterLink
              :to="{ name: 'contact-detail', params: { id: contact.id } }"
              class="flex items-center gap-3 py-2.5 hover:bg-muted/50 -mx-2 px-2 rounded-md"
            >
              <ContactAvatar
                :first-name="contact.first_name"
                :last-name="contact.last_name"
                :photo-uri="contact.photo_uri"
                size="sm"
              />
              <span class="text-sm font-medium text-foreground truncate">
                {{ displayName(contact) }}
              </span>
              <span class="ml-auto text-xs text-muted-foreground whitespace-nowrap">
                {{ formatAgo(contact.updated_at) }}
              </span>
            </RouterLink>
          </li>
        </ul>
      </AppCard>

      <!-- Needs attention: failing pipelines, stale backups, pending conflicts —
           each a link. Empty is good news, rendered as such. -->
      <AppCard v-if="attention.status !== 'failed'">
        <h2 class="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-3">
          Needs attention
        </h2>
        <div v-if="attention.status === 'loading'" class="space-y-3 animate-pulse">
          <div v-for="i in 3" :key="i" class="h-4 w-full bg-muted rounded" />
        </div>
        <ul v-else-if="attention.data.length > 0" class="space-y-2">
          <li v-for="item in attention.data" :key="item.label">
            <RouterLink
              :to="item.to"
              class="flex items-center justify-between gap-2 text-sm py-2 hover:bg-muted/50 -mx-2 px-2 rounded-md"
            >
              <span class="text-foreground">{{ item.label }}</span>
              <span class="text-warning whitespace-nowrap">{{ item.value }}</span>
            </RouterLink>
          </li>
        </ul>
        <p v-else class="text-sm text-muted-foreground">Nothing needs your attention.</p>
      </AppCard>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
import { RouterLink } from 'vue-router'
import { countDuplicates, getContactFacets, listContacts } from '@/api/contacts'
import { countConflicts, listSyncHistory } from '@/api/sync'
import { listPipelines } from '@/api/pipelines'
import { getBackupStatus } from '@/api/backup'
import AppCard from '@/components/ui/AppCard.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import AppButton from '@/components/ui/AppButton.vue'
import ContactAvatar from '@/components/contacts/ContactAvatar.vue'
import { formatAgo, formatSize } from '@/utils/format'
import { backupHealth } from '@/utils/backup-health'
import type { Contact } from '@/types'

interface Card<T> {
  status: 'loading' | 'ok' | 'failed'
  data: T
}

function card<T>(data: T): Card<T> {
  return reactive({ status: 'loading', data }) as Card<T>
}

const contacts = card(0)
const duplicates = card(0)
const backup = card({ when: '', size: '', state: '' })
const sync = card({ pipelines: 0, attention: 0 })
const recent = card([] as Contact[])
const attention = card([] as Array<{ label: string; value: string; to: string }>)

const anyLoading = computed(() =>
  [contacts, duplicates, backup, sync, recent, attention].some((c) => c.status === 'loading'),
)

onMounted(loadAll)

async function loadAll() {
  for (const c of [contacts, duplicates, backup, sync, recent, attention]) {
    c.status = 'loading'
  }
  void loadContacts()
  void loadDuplicates()
  void loadBackup()
  void loadSync()
  void loadRecent()
  void loadAttention()
}

async function loadContacts() {
  try {
    const { data } = await getContactFacets()
    contacts.data = data.total
    contacts.status = 'ok'
  } catch {
    contacts.status = 'failed'
  }
}

async function loadDuplicates() {
  try {
    const { data } = await countDuplicates()
    duplicates.data = data.pending
    duplicates.status = 'ok'
  } catch {
    duplicates.status = 'failed'
  }
}

async function loadBackup() {
  try {
    const { data } = await getBackupStatus()
    const last = data.last_run
    if (!last) {
      backup.data = { when: 'never', size: '—', state: 'no backups yet' }
    } else {
      backup.data = {
        when: formatAgo(last.started_at),
        size: formatSize(last.size_bytes),
        state: backupHealth(null, data.last_success, data.last_run).status,
      }
    }
    backup.status = 'ok'
  } catch {
    backup.status = 'failed'
  }
}

async function loadSync() {
  try {
    const [{ data: pipelineData }, { data: history }] = await Promise.all([
      listPipelines(),
      listSyncHistory(),
    ])
    const failed = (history.syncs ?? []).filter((run) => run.status === 'failed').length
    sync.data = { pipelines: (pipelineData.pipelines ?? []).length, attention: failed }
    sync.status = 'ok'
  } catch {
    sync.status = 'failed'
  }
}

async function loadRecent() {
  try {
    const { data } = await listContacts({ limit: 5, sort_by: 'updated_at', sort_dir: 'desc' })
    recent.data = data.contacts
    recent.status = 'ok'
  } catch {
    recent.status = 'failed'
  }
}

async function loadAttention() {
  try {
    const [duplicates, conflicts, backupStatus, history] = await Promise.all([
      countDuplicates(),
      countConflicts(),
      getBackupStatus(),
      listSyncHistory(),
    ])
    const items: Array<{ label: string; value: string; to: string }> = []
    const pendingDuplicates = duplicates.data.pending
    if (pendingDuplicates > 0) {
      items.push({
        label: 'Duplicate pairs to review',
        value: String(pendingDuplicates),
        to: '/contacts/duplicates',
      })
    }
    const pendingConflicts = conflicts.data.pending
    if (pendingConflicts > 0) {
      items.push({
        label: 'Sync conflicts to resolve',
        value: String(pendingConflicts),
        to: '/sync/conflicts',
      })
    }
    const health = backupHealth(null, backupStatus.data.last_success, backupStatus.data.last_run)
    if (health.alarming) {
      items.push({ label: 'Backups need attention', value: health.status, to: '/backup' })
    }
    const failedRuns = (history.data.syncs ?? []).filter((run) => run.status === 'failed').length
    if (failedRuns > 0) {
      items.push({ label: 'Failed sync runs', value: String(failedRuns), to: '/sync' })
    }
    attention.data = items
    attention.status = 'ok'
  } catch {
    attention.status = 'failed'
  }
}

function displayName(c: Contact): string {
  const name = `${c.first_name ?? ''} ${c.last_name ?? ''}`.trim()
  return name || c.email || 'Unnamed'
}
</script>
