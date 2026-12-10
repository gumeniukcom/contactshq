import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'

const createContact = vi.fn()
const push = vi.fn()
const toastError = vi.fn()

vi.mock('@/api/contacts', () => ({
  createContact: (...args: unknown[]) => createContact(...args),
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('vue-router')
  return {
    ...actual,
    useRoute: () => ({ params: {} }),
    useRouter: () => ({ push, back: vi.fn() }),
    RouterLink: { template: '<a><slot /></a>' },
  }
})

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: vi.fn(), error: toastError, info: vi.fn() }),
}))

import ContactCreateView from './ContactCreateView.vue'

function mountView() {
  return mount(ContactCreateView, { global: { plugins: [createPinia()] } })
}

beforeEach(() => {
  vi.clearAllMocks()
})

describe('ContactCreateView — a refused create must say so', () => {
  // The silent-failure bug: the catch was absent, so a rejected create navigated
  // nowhere, said nothing, and the owner lost what they had typed on the next attempt.
  it('shows the error and keeps the form when the create is rejected', async () => {
    createContact.mockRejectedValue({
      response: { status: 400, data: { error: 'invalid request body' } },
    })

    const wrapper = mountView()
    await flushPromises()

    const form = wrapper.findComponent({ name: 'ContactForm' })
    expect(form.exists()).toBe(true)
    await form.vm.$emit('submit')
    await flushPromises()

    expect(createContact).toHaveBeenCalledTimes(1)
    // FR-022: one alert at the top of the form — the toast channel is not used.
    expect(toastError).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('invalid request body')
    expect(form.props('serverError')).toBe('invalid request body')
    expect(push).not.toHaveBeenCalled()
  })

  it('navigates to the list on success', async () => {
    createContact.mockResolvedValue({ data: {} })

    const wrapper = mountView()
    await flushPromises()

    const form = wrapper.findComponent({ name: 'ContactForm' })
    await form.vm.$emit('submit')
    await flushPromises()

    expect(push).toHaveBeenCalledWith({ name: 'contacts' })
    expect(toastError).not.toHaveBeenCalled()
  })
})
