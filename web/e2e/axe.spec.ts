import { test, expect, type Page } from '@playwright/test'
import AxeBuilder from '@axe-core/playwright'
import { api } from './helpers'

// SC-004: an axe scan in a real browser reports no serious or critical
// violation on the 25 authenticated routes in both themes. One test, so a
// failure names every violating route at once instead of stopping at the first.

interface Ids {
  contact: string
  duplicate: string
  pipeline: string
  conflict: string
}

async function collectIds(page: Page): Promise<Ids> {
  const a = await api(page)

  const contacts = (await (await a.get('/api/v1/contacts', { params: { q: 'Geo' } })).json()).contacts
  const duplicates = await (await a.get('/api/v1/contacts/duplicates')).json()
  // The conflicts API filters by status; an empty value means every status —
  // "all" is not a value the repository knows.
  const conflicts = (await (await a.get('/api/v1/sync/conflicts')).json()).conflicts
  const pipelines = (await (await a.get('/api/v1/pipelines')).json()).pipelines

  await a.dispose()

  const pending = (duplicates.duplicates ?? []).find((d: { status: string }) => d.status === 'pending')
  return {
    contact: contacts[0]?.id,
    duplicate: pending?.id ?? (duplicates.duplicates ?? [])[0]?.id,
    pipeline: (pipelines ?? []).find((p: { name: string }) => p.name.includes('e2e'))?.id,
    conflict: (conflicts ?? [])[0]?.id,
  }
}

async function routePaths(page: Page): Promise<string[]> {
  const ids = await collectIds(page)
  return [
    '/',
    '/contacts',
    '/contacts/new',
    '/contacts/duplicates',
    `/contacts/duplicates/${ids.duplicate}/merge`,
    `/contacts/${ids.contact}`,
    `/contacts/${ids.contact}/edit`,
    '/import',
    '/export',
    '/pipelines',
    '/pipelines/new',
    `/pipelines/${ids.pipeline}`,
    `/pipelines/${ids.pipeline}/edit`,
    '/backup',
    '/credentials',
    '/sync',
    '/sync/conflicts',
    `/sync/conflicts/${ids.conflict}`,
    '/settings/profile',
    '/settings/password',
    '/settings/app-passwords',
    '/settings/setup',
    '/settings/google',
    '/admin/users',
    '/admin/users/new',
  ]
}

test('axe — no serious or critical violation on any authenticated route, either theme', async ({
  page,
  baseURL,
}) => {
  test.setTimeout(240_000)
  await page.goto('/app/')
  const paths = await routePaths(page)
  expect(paths.length).toBe(25)
  for (const id of ['contact', 'duplicate', 'pipeline', 'conflict'] as const) {
    expect(paths.join(' '), `missing ${id} id — the flow before this must have run`).not.toContain(
      'undefined',
    )
  }

  const failures: string[] = []

  // localStorage persists across same-origin navigations, so setting the theme
  // once per round is enough — the pre-paint script reads it on every load.
  for (const theme of ['light', 'dark'] as const) {
    await page.evaluate((t) => {
      localStorage.setItem('chq-theme', t)
    }, theme)

    for (const path of paths) {
      await page.goto(`/app${path}`, { waitUntil: 'networkidle' })
      // Wait for the route's own data (lists fetch after mount); the shell is
      // already auditable, and a spinner is not a violation.
      await page.waitForTimeout(300)

      const results = await new AxeBuilder({ page })
        .options({ runOnly: { type: 'tag', values: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'] } })
        .analyze()

      const serious = results.violations.filter((violation) =>
        ['serious', 'critical'].includes(violation.impact ?? ''),
      )
      if (serious.length > 0) {
        failures.push(
          `${theme} ${baseURL}${path}: ${serious
            .map((v) => `${v.id} (${v.impact}) — ${v.nodes.map((n) => n.target).join(', ')}`)
            .join('; ')}`,
        )
      }
    }
  }

  expect(failures, `axe violations:\n${failures.join('\n')}`).toEqual([])
})
