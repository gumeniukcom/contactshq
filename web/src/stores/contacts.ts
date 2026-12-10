import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as api from '@/api/contacts'
import { getApiError } from '@/api/client'
import type { ContactFacets } from '@/api/contacts'
import type { Contact, CreateContactInput } from '@/types'
import { listParamsFromState, type ListState } from '@/components/contacts/list-state'

export const useContactsStore = defineStore('contacts', () => {
  const contacts = ref<Contact[]>([])
  const total = ref(0)
  const loading = ref(false)
  // A failed list request is a state, not an empty list: rendering [] on failure is
  // exactly "the address book is empty" lying to the owner. Cleared when a fetch
  // starts, set when one fails, read by the list before any empty state.
  const loadError = ref('')
  const facets = ref<ContactFacets | null>(null)

  // FR-017: the response that lands must belong to the request that is current.
  // Typing in search replaces the URL state twice in a second; without this
  // counter, the slower first response would overwrite the newer one's rows.
  let requestSeq = 0

  /**
   * Fetches the page the URL describes (FR-015/FR-016/FR-017): the state is
   * parsed and normalised by the kit, one watcher derives it from the query, and
   * a response for a superseded state is discarded.
   */
  async function fetchContacts(state: ListState) {
    const seq = ++requestSeq
    loading.value = true
    loadError.value = ''
    try {
      const { data } = await api.listContacts(listParamsFromState(state))
      if (seq !== requestSeq) return
      contacts.value = data.contacts
      total.value = data.total
    } catch (err: unknown) {
      if (seq !== requestSeq) return
      // Keep the rows we have (stale beats empty), but say what failed: the list
      // renders this instead of its empty state.
      loadError.value = getApiError(err, 'Failed to load contacts')
    } finally {
      if (seq === requestSeq) loading.value = false
    }
  }

  async function fetchFacets() {
    const { data } = await api.getContactFacets()
    facets.value = data
  }

  async function createContact(input: Partial<CreateContactInput>) {
    const { data } = await api.createContact(input as CreateContactInput)
    return data
  }

  async function updateContact(id: string, input: Partial<CreateContactInput>) {
    const { data } = await api.updateContact(id, input)
    return data
  }

  async function deleteContact(id: string) {
    await api.deleteContact(id)
  }

  async function deleteAllContacts() {
    await api.deleteAllContacts()
    contacts.value = []
    total.value = 0
  }

  return {
    contacts,
    total,
    loading,
    loadError,
    facets,
    fetchContacts,
    fetchFacets,
    createContact,
    updateContact,
    deleteContact,
    deleteAllContacts,
  }
})
