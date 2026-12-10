import type { APIRequestContext, Page } from '@playwright/test'
import { request } from '@playwright/test'

// The suite's shared login (spec 010's Enforced By: "one shared login — the
// expensive bucket is five calls a minute"). Seeded by global-setup; the sign-in
// lock re-uses the same account through the UI.
export const E2E_EMAIL = 'e2e@example.test'
export const E2E_PASSWORD = 'correct-horse-battery-9'
export const MOCK_CARDDAV_URL = `http://127.0.0.1:${process.env.CHQ_E2E_MOCK_PORT ?? 8091}/ab/`

/** An API request context carrying the page session's bearer token. */
export async function api(page: Page): Promise<APIRequestContext> {
  const token = await page.evaluate(() => localStorage.getItem('access_token'))
  return request.newContext({
    // Origin only: a path in the baseURL would be stripped by URL resolution.
    baseURL: new URL(page.url()).origin,
    extraHTTPHeaders: { Authorization: `Bearer ${token}` },
  })
}

/** Poll an endpoint until it returns data matching the predicate, or fail. */
export async function waitFor<T>(
  fn: () => Promise<T>,
  check: (value: T) => boolean,
  { timeoutMs = 15_000, label = 'condition' } = {},
): Promise<T> {
  const deadline = Date.now() + timeoutMs
  let last: T
  while (Date.now() < deadline) {
    last = await fn()
    if (check(last)) return last
    await new Promise((resolve) => setTimeout(resolve, 250))
  }
  throw new Error(`timed out waiting for ${label}; last value: ${JSON.stringify(last)}`)
}
