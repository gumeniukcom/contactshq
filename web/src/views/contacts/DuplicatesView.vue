<template>
  <div class="max-w-3xl space-y-6">
    <!-- Dedup Schedule Settings -->
    <AppCard>
      <h2 class="text-lg font-semibold text-foreground mb-4">Automatic Detection</h2>
      <div class="space-y-4">
        <label class="flex items-center gap-3 cursor-pointer">
          <Checkbox id="dedup-enabled" v-model:checked="dedupSettings.enabled" />
          <span class="text-sm font-medium text-foreground">Enable scheduled duplicate detection</span>
        </label>

        <ScheduleInput
          v-if="dedupSettings.enabled"
          v-model="dedupSettings.schedule"
          :presets="DEDUP_PRESETS"
          label="Schedule"
        />
      </div>

      <div class="mt-5 flex items-center gap-3">
        <AppButton
          :loading="savingDedupSettings"
          :disabled="!!dedupSettingsError"
          @click="handleSaveDedupSettings"
        >
          Save Settings
        </AppButton>
        <span v-if="dedupSettingsSaved" class="text-sm text-green-600 dark:text-green-400"
          >Settings saved</span
        >
        <span v-if="dedupSettingsError" class="text-sm text-red-600 dark:text-red-400">{{
          dedupSettingsError
        }}</span>
      </div>
    </AppCard>

    <div class="flex items-center justify-between">
      <h1 class="text-2xl font-bold text-foreground">
        Potential Duplicates
        <span
          v-if="total > 0"
          class="ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-orange-100 dark:bg-orange-500/20 text-orange-800 dark:text-orange-300"
        >
          {{ total }}
        </span>
      </h1>
      <div class="flex gap-2">
        <Select v-model="statusFilter">
          <SelectTrigger class="w-[130px]" aria-label="Filter by status">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="pending">Pending</SelectItem>
            <SelectItem value="dismissed">Dismissed</SelectItem>
            <SelectItem value="all">All</SelectItem>
          </SelectContent>
        </Select>
        <AppButton size="sm" variant="secondary" :loading="detecting" @click="runDetect">
          Scan now
        </AppButton>
      </div>
    </div>

    <p
      v-if="detectMsg"
      class="mb-4 text-sm text-green-700 dark:text-green-300 bg-green-50 dark:bg-green-500/20 border border-green-200 dark:border-green-500/30 rounded px-3 py-2"
    >
      {{ detectMsg }}
    </p>

    <div v-if="loading" class="py-8 text-center text-muted-foreground">Loading…</div>
    <div v-else-if="loadError" class="py-12 text-center">
      <p class="text-sm text-red-600 dark:text-red-400 mb-3">{{ loadError }}</p>
      <AppButton @click="fetchDuplicates">Retry</AppButton>
    </div>
    <div v-else-if="duplicates.length === 0" class="py-12 text-center text-muted-foreground">
      <svg
        class="mx-auto h-12 w-12 text-muted-foreground/60 mb-3"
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
      <p>No duplicate pairs found.</p>
    </div>

    <div v-else class="space-y-4">
      <div
        v-for="dup in duplicates"
        :key="dup.id"
        class="bg-card rounded-lg border border-border overflow-hidden"
      >
        <!-- Header row -->
        <div class="px-4 py-3 bg-muted/50 border-b border-border flex items-center justify-between">
          <div class="flex items-center gap-3">
            <span
              class="inline-flex items-center px-2 py-0.5 rounded text-xs font-semibold bg-orange-100 dark:bg-orange-500/20 text-orange-700 dark:text-orange-300"
            >
              {{ confidenceLabel(dup.score) }}
            </span>
            <span class="text-xs text-muted-foreground">{{
              reasonLabels(dup.match_reasons).join(', ')
            }}</span>
          </div>
          <div class="flex gap-3">
            <button
              v-if="dup.status === 'pending'"
              class="text-xs text-muted-foreground hover:text-foreground"
              @click="dismiss(dup.id)"
            >
              Dismiss
            </button>
          </div>
        </div>

        <!-- Contact pair comparison -->
        <div v-if="dup.contact_a && dup.contact_b" class="grid grid-cols-2 divide-x divide-border">
          <!-- Contact A -->
          <div class="p-4">
            <p class="text-xs font-semibold text-muted-foreground uppercase mb-2">Contact A</p>
            <DuplicateSummary :contact="dup.contact_a" />
          </div>
          <!-- Contact B -->
          <div class="p-4">
            <p class="text-xs font-semibold text-muted-foreground uppercase mb-2">Contact B</p>
            <DuplicateSummary :contact="dup.contact_b" />
          </div>
        </div>

        <!-- Merge controls (only for pending) -->
        <div
          v-if="dup.status === 'pending' && dup.contact_a && dup.contact_b"
          class="px-4 py-3 border-t border-border bg-muted/50 flex gap-3"
        >
          <!--
            A quick merge acts without showing what it discards, so it is offered only when
            the server has confirmed the other side holds nothing extra. Otherwise the only
            way through is the screen that lists what would be lost.
          -->
          <AppButton
            v-if="canKeepA(dup)"
            size="sm"
            :loading="mergingId === dup.id + '_a'"
            @click="askMerge(dup, 'a')"
          >
            Keep A
          </AppButton>
          <AppButton
            v-if="canKeepB(dup)"
            size="sm"
            variant="secondary"
            :loading="mergingId === dup.id + '_b'"
            @click="askMerge(dup, 'b')"
          >
            Keep B
          </AppButton>
          <span v-if="!canKeepA(dup) && !canKeepB(dup)" class="text-xs text-muted-foreground self-center">
            Each record has something the other does not — review the differences.
          </span>
          <RouterLink
            :to="{ name: 'contact-merge', params: { dupId: dup.id } }"
            class="inline-flex items-center px-3 py-1.5 text-xs font-medium rounded-md border border-input bg-card text-foreground hover:bg-muted/50"
          >
            Advanced merge
          </RouterLink>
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

    <ConfirmDialog
      :show="!!mergeTarget"
      title="Merge Contacts"
      :message="mergeMessage"
      confirm-text="Merge"
      :loading="!!mergingId"
      @confirm="quickMerge"
      @cancel="mergeTarget = null"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import {
  listDuplicates,
  dismissDuplicate,
  detectDuplicates,
  mergeContacts,
  getDedupSettings,
  saveDedupSettings,
} from '@/api/contacts'
import type { PotentialDuplicate, DedupSettings, DuplicateStatusFilter } from '@/types'
import { canKeepA, canKeepB, confidenceLabel, reasonLabels } from '@/utils/duplicates'
import { Checkbox } from '@/components/ui/checkbox'
import AppButton from '@/components/ui/AppButton.vue'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import DuplicateSummary from '@/components/contacts/DuplicateSummary.vue'
import AppCard from '@/components/ui/AppCard.vue'
import ScheduleInput from '@/components/ui/ScheduleInput.vue'
import { DEDUP_PRESETS } from '@/utils/cron'
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue'
import { useToast } from '@/composables/useToast'
import { getApiError } from '@/api/client'
import { useSidebarCountsStore } from '@/stores/sidebarCounts'

const toast = useToast()
const sidebarCounts = useSidebarCountsStore()

// Inline ContactSummary component to avoid extra file

const loading = ref(false)
const detecting = ref(false)
const detectMsg = ref('')
const duplicates = ref<PotentialDuplicate[]>([])
const total = ref(0)
const limit = 20
const offset = ref(0)
const page = ref(0)
const statusFilter = ref<DuplicateStatusFilter>('pending')
const mergingId = ref('')

const loadError = ref('')

async function fetchDuplicates() {
  loading.value = true
  loadError.value = ''
  try {
    const { data } = await listDuplicates({
      // 'all' is the explicit "every status": an empty string used to be replaced by the
      // server's default of 'pending', so the filter could never actually be cleared.
      status: statusFilter.value,
      limit,
      offset: offset.value,
    })
    duplicates.value = data.duplicates
    total.value = data.total
  } catch (e: unknown) {
    loadError.value = getApiError(e, 'Failed to load duplicates')
  } finally {
    loading.value = false
  }
}

watch(statusFilter, () => {
  offset.value = 0
  page.value = 0
  fetchDuplicates()
})

function prevPage() {
  offset.value = Math.max(0, offset.value - limit)
  page.value--
  fetchDuplicates()
}
function nextPage() {
  offset.value += limit
  page.value++
  fetchDuplicates()
}

async function dismiss(id: string) {
  try {
    await dismissDuplicate(id)
    // The dismissal stays on this path, so the sidebar badge would keep counting
    // the dismissed pair (FR-009).
    void sidebarCounts.refresh()
    fetchDuplicates()
  } catch (e: unknown) {
    // The row stayed, the button stopped, nothing was said — and on a slow link it
    // read as if the dismissal had worked.
    toast.error(getApiError(e, 'Failed to dismiss duplicate'))
  }
}

async function runDetect() {
  detecting.value = true
  detectMsg.value = ''
  try {
    const { data } = await detectDuplicates()
    detectMsg.value = `Found ${data.found} new duplicate pair(s) out of ${data.checked} contacts checked.`
    // Detection is what mints pending pairs — the badge must show them at once.
    void sidebarCounts.refresh()
    fetchDuplicates()
  } catch (e: unknown) {
    toast.error(getApiError(e, 'Failed to scan for duplicates'))
  } finally {
    detecting.value = false
  }
}

// Quick merge: pick one contact as winner, other as loser, no field-level choices
// Merging deletes one of the two contacts, so it gets the same confirmation as any
// other destructive action. It used to happen on a single click.
const mergeTarget = ref<{ dup: PotentialDuplicate; keep: 'a' | 'b' } | null>(null)

function askMerge(dup: PotentialDuplicate, keep: 'a' | 'b') {
  mergeTarget.value = { dup, keep }
}

function contactName(c: { first_name?: string; last_name?: string } | undefined): string {
  if (!c) return 'this contact'
  return [c.first_name, c.last_name].filter(Boolean).join(' ') || 'this contact'
}

const mergeMessage = computed(() => {
  const t = mergeTarget.value
  if (!t) return ''
  const winner = t.keep === 'a' ? t.dup.contact_a : t.dup.contact_b
  const loser = t.keep === 'a' ? t.dup.contact_b : t.dup.contact_a
  return `Merge "${contactName(loser)}" into "${contactName(winner)}"? The other record will be deleted.`
})

async function quickMerge() {
  const t = mergeTarget.value
  if (!t) return
  const { dup, keep } = t
  const winnerId = keep === 'a' ? dup.contact_a_id : dup.contact_b_id
  const loserId = keep === 'a' ? dup.contact_b_id : dup.contact_a_id
  mergingId.value = dup.id + '_' + keep
  try {
    await mergeContacts({ winner_id: winnerId, loser_id: loserId, resolution: {}, dup_id: dup.id })
    toast.success('Contacts merged')
    mergeTarget.value = null
    fetchDuplicates()
  } catch (err: unknown) {
    toast.error(getApiError(err, 'Failed to merge contacts'))
  } finally {
    mergingId.value = ''
  }
}

// ── Dedup Schedule Settings ────────────────────────────────────────────────
const dedupSettings = ref<DedupSettings>({ schedule: '0 2 * * *', enabled: false })
const savingDedupSettings = ref(false)
const dedupSettingsSaved = ref(false)

const dedupSettingsError = ref('')

async function loadDedupSettings() {
  dedupSettingsError.value = ''
  try {
    const { data } = await getDedupSettings()
    dedupSettings.value = { schedule: data.schedule, enabled: data.enabled }
  } catch (e: unknown) {
    // Defaults-as-values is the data-loss half: Save would overwrite the stored
    // schedule with the default the form never really loaded.
    dedupSettingsError.value = getApiError(e, 'Failed to load scan settings')
  }
}

async function handleSaveDedupSettings() {
  savingDedupSettings.value = true
  dedupSettingsSaved.value = false
  dedupSettingsError.value = ''
  try {
    await saveDedupSettings(dedupSettings.value)
    dedupSettingsSaved.value = true
    setTimeout(() => {
      dedupSettingsSaved.value = false
    }, 3000)
  } catch (e: unknown) {
    dedupSettingsError.value = getApiError(e, 'Failed to save scan settings')
    toast.error(dedupSettingsError.value)
  } finally {
    savingDedupSettings.value = false
  }
}

onMounted(() => {
  fetchDuplicates()
  loadDedupSettings()
})
</script>
