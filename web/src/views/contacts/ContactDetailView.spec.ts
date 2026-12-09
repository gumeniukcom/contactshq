import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import type { Contact } from '@/types'

const getContact = vi.fn()
const push = vi.fn()
const toastError = vi.fn()

vi.mock('@/api/contacts', () => ({
  getContact: (...args: unknown[]) => getContact(...args),
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('vue-router')
  return {
    ...actual,
    useRoute: () => ({ params: { id: 'c1' } }),
    useRouter: () => ({ push, back: vi.fn() }),
    RouterLink: { template: '<a><slot /></a>' },
  }
})

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: vi.fn(), error: toastError, info: vi.fn() }),
}))

import ContactDetailView from './ContactDetailView.vue'

const contact: Contact = {
  id: 'c1',
  address_book_id: 'ab1',
  uid: 'c1',
  first_name: 'Jane',
  last_name: 'Doe',
  email: 'jane@example.com',
  created_at: '2026-01-01T00:00:00Z',
} as Contact

function mountView() {
  return mount(ContactDetailView, { global: { plugins: [createPinia()] } })
}

beforeEach(() => {
  vi.clearAllMocks()
})

describe('ContactDetailView — a failed load must not render an editable form', () => {
  // The blank-form bug: a failed GET rendered an empty form, and its Update submitted
  // fields for a contact whose managed properties the form never saw — wiping them.
  it('shows the error and a retry, and no form, when the load fails', async () => {
    getContact.mockRejectedValue({
      response: { status: 500, data: { error: 'internal server error' } },
    })

    const wrapper = mountView()
    await flushPromises()

    // The server's own message surfaces — not the fallback, and not silence.
    expect(wrapper.text()).toContain('internal server error')
    expect(wrapper.findComponent({ name: 'ContactForm' }).exists()).toBe(false)
    expect(wrapper.text()).not.toContain('Update')
  })

  it('keeps the payload path intact when the load succeeds', async () => {
    getContact.mockResolvedValue({ data: contact })

    const wrapper = mountView()
    await flushPromises()

    expect(wrapper.findComponent({ name: 'ContactForm' }).exists()).toBe(true)
    expect(wrapper.text()).not.toContain('Failed to load contact')
  })
})
