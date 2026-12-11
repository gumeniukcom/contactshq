import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

const getMe = vi.fn()
const apiLogin = vi.fn()
const apiExchange = vi.fn()

vi.mock('@/api/users', () => ({
  getMe: (...args: unknown[]) => getMe(...args),
}))

vi.mock('@/api/auth', () => ({
  login: (...args: unknown[]) => apiLogin(...args),
}))

vi.mock('@/api/oidc', () => ({
  exchangeOidcCode: (...args: unknown[]) => apiExchange(...args),
}))

import { useAuthStore } from './auth'

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  vi.clearAllMocks()
})

// The OIDC exchange's contract (spec 011, FR-029): the pair it stores goes through the
// same path password login uses, so the session that comes out is indistinguishable.
describe('auth store — the OIDC code exchange', () => {
  it('stores the pair and fetches the profile, like password login', async () => {
    apiExchange.mockResolvedValue({
      data: { access_token: 'oidc-acc', refresh_token: 'oidc-ref' },
    })
    getMe.mockResolvedValue({
      data: {
        id: 'u1',
        email: 'ada@example.com',
        display_name: 'Ada',
        role: 'user',
        has_password: true,
        created_at: '',
        updated_at: '',
      },
    })

    const auth = useAuthStore()
    await auth.exchangeOidcCode('one-time-code')

    expect(apiExchange).toHaveBeenCalledWith('one-time-code')
    expect(auth.isAuthenticated).toBe(true)
    expect(localStorage.getItem('access_token')).toBe('oidc-acc')
    expect(localStorage.getItem('refresh_token')).toBe('oidc-ref')
    expect(auth.user?.email).toBe('ada@example.com')
  })

  it('propagates the exchange failure — the callback page shows it', async () => {
    apiExchange.mockRejectedValue({
      response: { status: 401, data: { error: 'invalid or expired sign-in code' } },
    })

    const auth = useAuthStore()
    await expect(auth.exchangeOidcCode('dead-code')).rejects.toMatchObject({
      response: { status: 401 },
    })

    expect(auth.isAuthenticated).toBe(false)
    expect(localStorage.getItem('access_token')).toBeNull()
  })
})
