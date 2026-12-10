import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

// AppLayout is on the route tree and its Header pulls useTheme, which touches
// window.matchMedia at module scope — jsdom ships none.
vi.hoisted(() => {
  const mql = () => ({
    matches: false,
    media: '',
    onchange: null,
    addListener: vi.fn(),
    removeListener: vi.fn(),
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
    dispatchEvent: vi.fn(),
  })
  vi.stubGlobal('matchMedia', vi.fn(mql))
})

const getMe = vi.fn()

vi.mock('@/api/users', () => ({
  getMe: (...args: unknown[]) => getMe(...args),
}))

vi.mock('@/composables/useToast', () => ({
  useToast: () => ({ success: vi.fn(), error: vi.fn(), info: vi.fn() }),
}))

import router from './index'

/**
 * FR-013: a non-administrator entering an admin route gets the 403 screen in
 * the shell — the old guard silently redirected to the dashboard, which read
 * as a broken link (amends spec 008 FR-075). The 404 catch-all renders inside
 * the layout: its matched record is a child of '/'.
 */

function fakeJwt(role: string): string {
  const enc = (obj: object) =>
    btoa(JSON.stringify(obj)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
  return `${enc({ alg: 'none', typ: 'JWT' })}.${enc({ sub: 'u1', role, exp: 4102444800 })}.sig`
}

beforeEach(() => {
  vi.clearAllMocks()
  getMe.mockResolvedValue({ data: { id: 'u1', email: 'u@example.com', role: 'user' } })
  setActivePinia(createPinia())
  localStorage.clear()
})

describe('the admin guard — FR-013', () => {
  it('shows the 403 screen to a non-administrator, inside the layout', async () => {
    localStorage.setItem('access_token', fakeJwt('user'))

    await router.push('/admin/users')

    expect(router.currentRoute.value.name).toBe('forbidden')
    expect(router.currentRoute.value.matched[0]?.path).toBe('/')
  })

  it('lets an administrator through', async () => {
    getMe.mockResolvedValue({ data: { id: 'u1', email: 'u@example.com', role: 'admin' } })
    localStorage.setItem('access_token', fakeJwt('admin'))

    await router.push('/admin/users')

    expect(router.currentRoute.value.name).toBe('admin-users')
  })
})

describe('the catch-all — FR-013', () => {
  it('renders the 404 screen inside the layout', async () => {
    localStorage.setItem('access_token', fakeJwt('admin'))
    getMe.mockResolvedValue({ data: { id: 'u1', email: 'u@example.com', role: 'admin' } })

    await router.push('/no/such/screen')

    expect(router.currentRoute.value.name).toBe('not-found')
    expect(router.currentRoute.value.matched[0]?.path).toBe('/')
  })
})
