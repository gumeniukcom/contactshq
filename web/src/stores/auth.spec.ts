import { describe, it, expect, vi, beforeEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

const getMe = vi.fn()
const apiLogin = vi.fn()

vi.mock('@/api/users', () => ({
  getMe: (...args: unknown[]) => getMe(...args),
}))

vi.mock('@/api/auth', () => ({
  login: (...args: unknown[]) => apiLogin(...args),
}))

import { useAuthStore } from './auth'

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  vi.clearAllMocks()
})

// The silent-logout bug: any /users/me failure — a 500, a hiccup — logged the owner
// out and discarded a working session. Only the session actually being over does that.
describe('auth store — a failed /users/me is not a logout', () => {
  it('keeps the session and records the error on a 500', async () => {
    localStorage.setItem('access_token', 'tok-1')
    localStorage.setItem('refresh_token', 'ref-1')
    apiLogin.mockResolvedValue({
      data: { access_token: 'tok-1', refresh_token: 'ref-1' },
    })
    getMe.mockRejectedValue({ response: { status: 500, data: { error: 'internal server error' } } })

    const auth = useAuthStore()
    await expect(auth.fetchUser()).rejects.toMatchObject({
      response: { status: 500 },
    })

    expect(auth.meError).toBe('internal server error')
    expect(auth.isAuthenticated).toBe(true)
    expect(localStorage.getItem('access_token')).toBe('tok-1')
  })

  it('logs out only when the session is truly over (401)', async () => {
    localStorage.setItem('access_token', 'tok-1')
    getMe.mockRejectedValue({ response: { status: 401 } })

    const auth = useAuthStore()
    await auth.fetchUser()

    expect(auth.isAuthenticated).toBe(false)
    expect(localStorage.getItem('access_token')).toBeNull()
    expect(auth.meError).toBe('')
  })

  it('a login whose profile fetch fails surfaces the error to the form', async () => {
    apiLogin.mockResolvedValue({
      data: { access_token: 'tok-1', refresh_token: 'ref-1' },
    })
    getMe.mockRejectedValue({ response: { status: 503 } })

    const auth = useAuthStore()
    await expect(auth.login({ email: 'a@b.c', password: 'x' })).rejects.toMatchObject({
      response: { status: 503 },
    })

    // The tokens the login just earned are kept: the session is real, only the
    // profile read failed, and the form says what happened.
    expect(localStorage.getItem('access_token')).toBe('tok-1')
    expect(auth.meError).toBe('Failed to load your profile')
  })
})
