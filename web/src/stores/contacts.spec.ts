import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useContactsStore } from './contacts'
import { DEFAULT_LIST_STATE } from '@/components/contacts/list-state'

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

    await store.fetchContacts({ ...DEFAULT_LIST_STATE })

    expect(store.loadError).toBe('internal server error')
    expect(store.loading).toBe(false)
  })

  it('keeps the rows it had and clears the error when a retry succeeds', async () => {
    const store = useContactsStore()
    store.contacts = [{ id: 'c1' } as never]
    listContacts.mockRejectedValueOnce({ response: { data: { error: 'boom' } } })

    await store.fetchContacts({ ...DEFAULT_LIST_STATE })
    expect(store.contacts).toHaveLength(1)

    listContacts.mockResolvedValue({ data: { contacts: [], total: 0 } })
    await store.fetchContacts({ ...DEFAULT_LIST_STATE })

    expect(store.loadError).toBe('')
    expect(store.contacts).toHaveLength(0)
  })
})

// FR-017: one watcher derives the request from the URL, and a response for a
// superseded URL state is discarded. Typing replaces the state twice in a
// second; the slower first response must not overwrite the newer one's rows.
describe('contacts store — a superseded response is discarded', () => {
  it('applies only the response belonging to the current request', async () => {
    const store = useContactsStore()
    let releaseSlow: ((value: { data: { contacts: unknown[]; total: number } }) => void) | undefined
    listContacts.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          releaseSlow = resolve
        }),
    )
    listContacts.mockResolvedValueOnce({ data: { contacts: [{ id: 'fast' }], total: 1 } })

    const slow = store.fetchContacts({ ...DEFAULT_LIST_STATE, q: 'ja' })
    await store.fetchContacts({ ...DEFAULT_LIST_STATE, q: 'jan' })

    expect(store.contacts).toEqual([{ id: 'fast' }])
    expect(store.total).toBe(1)

    // The slow first response lands late and must be ignored.
    releaseSlow?.({ data: { contacts: [{ id: 'slow' }, { id: 'stale' }], total: 2 } })
    await slow

    expect(store.contacts).toEqual([{ id: 'fast' }])
    expect(store.total).toBe(1)
  })

  it('a superseded failure does not set the error state either', async () => {
    const store = useContactsStore()
    let rejectSlow: ((reason: unknown) => void) | undefined
    listContacts.mockImplementationOnce(
      () =>
        new Promise((_resolve, reject) => {
          rejectSlow = reject
        }),
    )
    listContacts.mockResolvedValueOnce({ data: { contacts: [], total: 0 } })

    const slow = store.fetchContacts({ ...DEFAULT_LIST_STATE, q: 'a' })
    await store.fetchContacts({ ...DEFAULT_LIST_STATE, q: 'ab' })

    rejectSlow?.({ response: { data: { error: 'late failure' } } })
    await slow.catch(() => undefined)

    expect(store.loadError).toBe('')
  })
})
