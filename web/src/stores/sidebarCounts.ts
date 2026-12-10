import { ref } from 'vue'
import { defineStore } from 'pinia'
import { countDuplicates } from '@/api/contacts'
import { countConflicts } from '@/api/sync'

/**
 * The sidebar's pending counts (spec 010 FR-009): hidden at zero, hidden on
 * failure — a stale count is a wrong number. AppSidebar refreshes them on path
 * change; whichever screen performs a merge, dismiss, resolve or detect calls
 * refresh() itself, because those actions stay on the same path.
 */
export const useSidebarCountsStore = defineStore('sidebarCounts', () => {
  const pendingDuplicates = ref(0)
  const pendingConflicts = ref(0)

  async function refresh() {
    const [duplicates, conflicts] = await Promise.allSettled([countDuplicates(), countConflicts()])
    pendingDuplicates.value = duplicates.status === 'fulfilled' ? duplicates.value.data.pending : 0
    pendingConflicts.value = conflicts.status === 'fulfilled' ? conflicts.value.data.pending : 0
  }

  return { pendingDuplicates, pendingConflicts, refresh }
})
