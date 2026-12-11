import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { h, nextTick } from 'vue'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'

const countDuplicates = vi.fn()
const countConflicts = vi.fn()

vi.mock('@/api/contacts', () => ({
  countDuplicates: (...args: unknown[]) => countDuplicates(...args),
}))

vi.mock('@/api/sync', () => ({
  countConflicts: (...args: unknown[]) => countConflicts(...args),
}))

import AppSidebar from './AppSidebar.vue'
import { SidebarProvider } from '@/components/ui/sidebar'

/**
 * The shell tests spec 010 names as witnesses for FR-008 and FR-009: the sidebar
 * by role with the active item announced, the closed sheet unreachable, and the
 * counts' refresh discipline. The mobile sheet renders through Reka's portal, so
 * the assertions query the document (AppModal.locked.spec.ts does the same).
 */

const Dummy = () => h('div')

// Every destination plus the param routes the prefix rules need to prove.
const ROUTES = [
  { path: '/', component: Dummy },
  { path: '/contacts', component: Dummy },
  { path: '/contacts/:id', component: Dummy },
  { path: '/contacts/duplicates', component: Dummy },
  { path: '/contacts/duplicates/:id/merge', component: Dummy },
  { path: '/import', component: Dummy },
  { path: '/export', component: Dummy },
  { path: '/sync', component: Dummy },
  { path: '/sync/conflicts', component: Dummy },
  { path: '/sync/conflicts/:id', component: Dummy },
  { path: '/pipelines', component: Dummy },
  { path: '/pipelines/:id', component: Dummy },
  { path: '/credentials', component: Dummy },
  { path: '/backup', component: Dummy },
  { path: '/settings/profile', component: Dummy },
  { path: '/settings/password', component: Dummy },
  { path: '/settings/app-passwords', component: Dummy },
  { path: '/settings/setup', component: Dummy },
  { path: '/settings/google', component: Dummy },
  { path: '/settings/sso', component: Dummy },
  { path: '/admin/users', component: Dummy },
]

function fakeJwt(role: string): string {
  const enc = (obj: object) =>
    btoa(JSON.stringify(obj)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
  return `${enc({ alg: 'none', typ: 'JWT' })}.${enc({ sub: 'u1', role, exp: 4102444800 })}.sig`
}

let router: Router
let wrapper: VueWrapper | null = null
let mobile = false

beforeEach(() => {
  document.body.innerHTML = ''
  document.cookie = 'sidebar_state=; Max-Age=0'
  // jsdom ships no matchMedia; the sidebar's provider needs one, and the tests
  // need to control which side of the 768px breakpoint the viewport is on.
  vi.stubGlobal(
    'matchMedia',
    vi.fn((query: string) => ({
      matches: mobile && query.includes('767'),
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    })),
  )
  countDuplicates.mockReset()
  countConflicts.mockReset()
  countDuplicates.mockResolvedValue({ data: { pending: 0 } })
  countConflicts.mockResolvedValue({ data: { pending: 0 } })
  mobile = false
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
  document.cookie = 'sidebar_state=; Max-Age=0'
})

async function mountShell(path = '/contacts', role = 'admin'): Promise<VueWrapper> {
  localStorage.setItem('access_token', fakeJwt(role))
  router = createRouter({ history: createMemoryHistory(), routes: ROUTES })
  router.push(path)
  await router.isReady()
  wrapper = mount(() => h(SidebarProvider, () => h(AppSidebar)), {
    global: { plugins: [createPinia(), router] },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

function navLinks(): HTMLAnchorElement[] {
  return [...document.body.querySelectorAll('nav a[href]')] as HTMLAnchorElement[]
}

function currentLink(): HTMLAnchorElement | null {
  return document.body.querySelector('nav a[aria-current="page"]')
}

function toggleShortcut(): void {
  window.dispatchEvent(new KeyboardEvent('keydown', { key: 'b', ctrlKey: true }))
}

describe('AppSidebar — FR-008, the navigation', () => {
  it('renders a nav landmark whose items are links with an icon and a label', async () => {
    await mountShell('/contacts')

    const links = navLinks()
    expect(links).toHaveLength(17)
    for (const link of links) {
      expect(link.querySelector('svg')).not.toBeNull()
      expect((link.textContent ?? '').trim()).not.toBe('')
    }
  })

  it('announces exactly one current item, and the longest prefix owns the route', async () => {
    await mountShell('/contacts/duplicates/d1/merge')

    expect(currentLink()?.getAttribute('href')).toBe('/contacts/duplicates')
    // Contacts is a matching prefix but must yield to Duplicates.
    expect(navLinks().filter((l) => l.getAttribute('aria-current'))).toHaveLength(1)
  })

  it('announces the Contacts entry on a contact screen', async () => {
    await mountShell('/contacts/42')

    expect(currentLink()?.getAttribute('href')).toBe('/contacts')
  })

  it('shows no admin entry to an owner who is not an administrator', async () => {
    await mountShell('/contacts', 'user')

    expect(navLinks()).toHaveLength(16)
    expect(navLinks().some((l) => l.getAttribute('href') === '/admin/users')).toBe(false)
  })
})

describe('AppSidebar — FR-008, the mobile sheet', () => {
  it('is unmounted while closed, so nothing inside it is tabbable', async () => {
    mobile = true
    await mountShell('/contacts')

    expect(document.body.querySelector('[data-mobile="true"]')).toBeNull()
    expect(navLinks()).toHaveLength(0)
  })

  it('opens as a dialog and closes on navigation', async () => {
    mobile = true
    await mountShell('/contacts')

    toggleShortcut()
    await flushPromises()

    const sheet = document.body.querySelector('[data-mobile="true"]')
    expect(sheet).not.toBeNull()
    expect(sheet?.getAttribute('role')).toBe('dialog')
    expect(sheet?.querySelectorAll('a[href="/export"]').length).toBe(1)

    await router.push('/export')
    await flushPromises()

    expect(document.body.querySelector('[data-mobile="true"]')).toBeNull()
  })
})

describe('AppSidebar — FR-008, the desktop collapse', () => {
  it('collapses to the icon rail and writes the state to the cookie', async () => {
    await mountShell('/contacts')
    expect(document.body.querySelector('[data-slot="sidebar"]')?.getAttribute('data-state')).toBe('expanded')

    toggleShortcut()
    await nextTick()

    expect(document.body.querySelector('[data-slot="sidebar"]')?.getAttribute('data-state')).toBe('collapsed')
    expect(document.cookie).toContain('sidebar_state=false')
  })

  it('stays collapsed across a reload — the cookie is read before the first render', async () => {
    // The provider computes defaultOpen from the cookie at module load (that is
    // "before first paint" in a real page), so the reload has to re-import the
    // module tree rather than remount it.
    document.cookie = 'sidebar_state=false; path=/'
    vi.resetModules()
    const { SidebarProvider: FreshProvider } = await import('@/components/ui/sidebar')
    const { default: FreshSidebar } = await import('./AppSidebar.vue')

    const freshRouter = createRouter({ history: createMemoryHistory(), routes: ROUTES })
    freshRouter.push('/contacts')
    await freshRouter.isReady()
    wrapper = mount(() => h(FreshProvider, () => h(FreshSidebar)), {
      global: { plugins: [createPinia(), freshRouter] },
      attachTo: document.body,
    })
    await flushPromises()

    expect(document.body.querySelector('[data-slot="sidebar"]')?.getAttribute('data-state')).toBe('collapsed')
  })
})

describe('AppSidebar — FR-009, the pending counts', () => {
  it('shows a badge above zero and hides the count whose fetch failed', async () => {
    countDuplicates.mockResolvedValue({ data: { pending: 2 } })
    countConflicts.mockRejectedValue(new Error('boom'))
    await mountShell('/contacts')

    const badges = document.body.querySelectorAll('[data-sidebar="menu-badge"]')
    expect(badges).toHaveLength(1)
    expect(badges[0].textContent?.trim()).toBe('2')
  })

  it('refreshes on path change and never on a query-only change', async () => {
    countDuplicates.mockResolvedValue({ data: { pending: 1 } })
    countConflicts.mockResolvedValue({ data: { pending: 1 } })
    await mountShell('/contacts')
    expect(countDuplicates).toHaveBeenCalledTimes(1)

    await router.push('/contacts?sort=name')
    await flushPromises()
    expect(countDuplicates).toHaveBeenCalledTimes(1)

    await router.push('/export')
    await flushPromises()
    expect(countDuplicates).toHaveBeenCalledTimes(2)
  })

  it('hides the badge when the count falls to zero', async () => {
    countDuplicates.mockResolvedValue({ data: { pending: 0 } })
    countConflicts.mockResolvedValue({ data: { pending: 0 } })
    await mountShell('/contacts')

    expect(document.body.querySelector('[data-sidebar="menu-badge"]')).toBeNull()
  })
})
