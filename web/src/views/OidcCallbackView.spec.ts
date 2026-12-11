import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'

const exchangeOidcCode = vi.fn()
const routeQuery = vi.fn<() => Record<string, string | string[] | undefined>>()
const push = vi.fn()
const replace = vi.fn()

vi.mock('@/api/client', () => ({
  default: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
  getApiError: vi.fn((e: unknown, fallback: string) => {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error
    return msg || fallback
  }),
}))

vi.mock('@/api/oidc', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/oidc')>()
  return {
    ...actual,
    exchangeOidcCode: (...args: unknown[]) => exchangeOidcCode(...args),
  }
})

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('vue-router')
  return {
    ...actual,
    useRoute: () => ({ query: routeQuery() }),
    useRouter: () => ({ push, replace, back: vi.fn() }),
    RouterLink: { template: '<a><slot /></a>' },
  }
})

// The auth store's exchange is exercised through its own spec; here it is stubbed at
// the store boundary so the view's behaviour is the subject.
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    user: null,
    exchangeOidcCode: (code: string) => exchangeOidcCode(code),
  }),
}))

import OidcCallbackView from './OidcCallbackView.vue'

beforeEach(() => {
  vi.clearAllMocks()
  routeQuery.mockReturnValue({})
})

// The callback page's contract (spec 011, FR-029): exchange the code, strip it from
// the URL (a reload must not resend a dead code), and on any error show the specific
// message with a way back to sign-in.
describe('OidcCallbackView — the exchange page', () => {
  it('exchanges the code and lands on the dashboard', async () => {
    routeQuery.mockReturnValue({ code: 'one-time-code' })
    exchangeOidcCode.mockResolvedValue(undefined)

    mount(OidcCallbackView, { global: { plugins: [createPinia()] } })
    await flushPromises()

    expect(exchangeOidcCode).toHaveBeenCalledWith('one-time-code')
    expect(replace).toHaveBeenCalledWith({ query: {} })
    expect(push).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('strips the query before the exchange, so a reload cannot resend the code', async () => {
    routeQuery.mockReturnValue({ code: 'dead-code-on-reload' })
    exchangeOidcCode.mockResolvedValue(undefined)

    mount(OidcCallbackView, { global: { plugins: [createPinia()] } })
    await flushPromises()

    // The replace happens synchronously in onMounted, ahead of any await.
    const replaceCall = vi.mocked(replace).mock.calls[0]
    expect(replaceCall).toEqual([{ query: {} }])
  })

  it('shows the mapped message for an error code, without exchanging', async () => {
    routeQuery.mockReturnValue({ error: 'not_linked' })

    const wrapper = mount(OidcCallbackView, { global: { plugins: [createPinia()] } })
    await flushPromises()

    expect(exchangeOidcCode).not.toHaveBeenCalled()
    const alert = wrapper.find('p[role="alert"]')
    expect(alert.exists()).toBe(true)
    expect(alert.text()).toContain('No account is linked')
    expect(wrapper.text()).toContain('Back to sign in')
  })

  it('shows the server message when the exchange is refused', async () => {
    routeQuery.mockReturnValue({ code: 'stale-code' })
    exchangeOidcCode.mockRejectedValue({
      response: { status: 401, data: { error: 'invalid or expired sign-in code' } },
    })

    const wrapper = mount(OidcCallbackView, { global: { plugins: [createPinia()] } })
    await flushPromises()

    expect(wrapper.find('p[role="alert"]').text()).toContain(
      'invalid or expired sign-in code',
    )
    expect(push).not.toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('no code and no error: the generic message', async () => {
    const wrapper = mount(OidcCallbackView, { global: { plugins: [createPinia()] } })
    await flushPromises()

    expect(exchangeOidcCode).not.toHaveBeenCalled()
    expect(wrapper.find('p[role="alert"]').text()).toContain('Something went wrong')
  })
})
