import { describe, it, expect, vi, beforeEach } from 'vitest'

const startOidcLogin = vi.fn()
const exchangeOidcCode = vi.fn()

vi.mock('@/api/client', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
    put: vi.fn(),
    delete: vi.fn(),
  },
  getApiError: vi.fn((e: unknown, fallback: string) => {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error
    return msg || fallback
  }),
}))

vi.mock('@/api/oidc', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/oidc')>()
  return {
    ...actual,
    startOidcLogin: (...args: unknown[]) => startOidcLogin(...args),
    exchangeOidcCode: (...args: unknown[]) => exchangeOidcCode(...args),
  }
})

import { OIDC_ERROR_MESSAGES, oidcErrorMessage } from '@/api/oidc'

beforeEach(() => {
  vi.clearAllMocks()
})

// The closed error-code set (spec 011, FR-026): every code the server can send maps to
// a message, and an unknown code falls back rather than rendering a raw string.
describe('oidc error codes', () => {
  it('maps every code in the closed set to a message', () => {
    for (const code of Object.keys(OIDC_ERROR_MESSAGES)) {
      if (code === 'signin_failed') continue // the fallback's own key
      expect(oidcErrorMessage(code)).not.toBe(OIDC_ERROR_MESSAGES.signin_failed)
    }
  })

  it('an unknown code falls back to the generic message — never a raw code', () => {
    expect(oidcErrorMessage('something_new')).toBe(OIDC_ERROR_MESSAGES.signin_failed)
  })

  it('a missing code is the generic message', () => {
    expect(oidcErrorMessage(null)).toBe(OIDC_ERROR_MESSAGES.signin_failed)
  })

  it('the not_linked remedy names both paths', () => {
    expect(OIDC_ERROR_MESSAGES.not_linked).toContain('password')
    expect(OIDC_ERROR_MESSAGES.not_linked).toContain('Settings')
  })
})
