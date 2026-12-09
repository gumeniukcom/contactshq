import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useContactsStore } from './contacts'

const listContacts = vi.fn()

vi.mock('@/api/contacts', () => ({
  listContacts: (...args: unknown[]) => listContacts(...args),
  getContactFacets: vi.fn(),
}))

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})

// A failed list request is a state, not an empty list: rendering [] on failure is
// "the address book is empty" lying to the owner.
describe('contacts store — a failed fetch sets loadError, keeps the rows', () => {
  it('records the server error instead of an empty book', async () => {
    const store = useContactsStore()
    listContacts.mockRejectedValue({
      response: { status: 500, data: { error: 'internal server error' } },
    })

    await store.fetchContacts()

    expect(store.loadError).toBe('internal server error')
    expect(store.loading).toBe(false)
  })

  it('keeps the rows it had and clears the error when a retry succeeds', async () => {
    const store = useContactsStore()
    store.contacts = [{ id: 'c1' } as never]
    listContacts.mockRejectedValueOnce({ response: { data: { error: 'boom' } } })

    await store.fetchContacts()
    expect(store.contacts).toHaveLength(1)

    listContacts.mockResolvedValue({ data: { contacts: [], total: 0 } })
    await store.fetchContacts()

    expect(store.loadError).toBe('')
    expect(store.contacts).toHaveLength(0)
  })
})
