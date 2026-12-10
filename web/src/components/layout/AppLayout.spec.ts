import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h } from 'vue'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createRouter, createMemoryHistory, RouterView, type Router } from 'vue-router'

// Header's useTheme composable touches window.matchMedia at module scope, so the
// stub has to exist before the first import pulls that module in.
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

import AppLayout from './AppLayout.vue'
import PageSpinner from '@/components/ui/PageSpinner.vue'

/**
 * FR-012: the document title names the screen and focus lands on main when the
 * path changes. An immediate watch callback that ran into a temporal-dead-zone
 * error used to leave the title "ContactsHQ" for every fresh page load; CI could
 * not see it because nothing asserted the title. Focus on the very first render
 * is not part of the rule (no navigation happened, main is not mounted yet
 * when the immediate callback runs) — the first PATH change moves it.
 */

const Child = PageSpinner

// A stateful root: a functional one leaves vue-test-utils without the instance
// its unmount bookkeeping looks for.
const Root = defineComponent({
  setup() {
    return () => h(RouterView)
  },
})

let router: Router
let wrapper: VueWrapper | null = null

function makeRouter(): Router {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      {
        path: '/',
        component: AppLayout,
        children: [
          { path: '', component: Child },
          { path: 'contacts', component: Child },
        ],
      },
      { path: '/login', component: Child },
    ],
  })
}

beforeEach(() => {
  document.title = 'ContactsHQ'
  document.body.innerHTML = ''
  localStorage.setItem('access_token', 'fake-token')
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
})

async function mountAt(path: string): Promise<VueWrapper> {
  router = makeRouter()
  router.push(path)
  await router.isReady()
  wrapper = mount(Root, {
    global: { plugins: [createPinia(), router] },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

describe('AppLayout — FR-012, title and focus', () => {
  it('names the document on the first render', async () => {
    await mountAt('/contacts')

    expect(document.title).toBe('Contacts — ContactsHQ')
  })

  it('re-names the document and focuses main on a path change', async () => {
    await mountAt('/contacts')

    await router.push('/')
    await flushPromises()

    expect(document.title).toBe('Dashboard — ContactsHQ')
    expect(document.activeElement?.id).toBe('main-content')
  })

  it('moves no focus on a query-only change', async () => {
    await mountAt('/contacts')
    ;(document.activeElement as HTMLElement | null)?.blur()
    await router.push('/contacts?sort=name')
    await flushPromises()

    expect(document.title).toBe('Contacts — ContactsHQ')
    expect(document.activeElement).toBe(document.body)
  })
})
