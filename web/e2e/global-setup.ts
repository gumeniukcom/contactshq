import type { FullConfig } from '@playwright/test'
import { request } from '@playwright/test'
import { E2E_EMAIL, E2E_PASSWORD } from './helpers'

/**
 * Registers the one account the whole suite shares (the first account on a
 * fresh database becomes the administrator — no open sign-up needed) and seeds
 * the contacts the lock flows and the axe scan need:
 *
 * - two "Jane Duplicate" contacts sharing an email — the merge lock;
 * - two "Twin" contacts sharing another email — left pending, so the axe scan
 *   has a real pair for the merge route;
 * - one contact carrying a GEO property — the GEO round-trip lock, where a
 *   `fields` submit that omitted geo used to wipe it.
 */
export default async function globalSetup(_config: FullConfig): Promise<void> {
  const port = Number(process.env.CHQ_E2E_PORT ?? 8090)
  // The baseURL carries no path: URL resolution would strip it from every
  // absolute path, exactly as it did for the page baseURL.
  const ctx = await request.newContext({ baseURL: `http://127.0.0.1:${port}` })

  const registered = await ctx.post('/api/v1/auth/register', {
    data: { email: E2E_EMAIL, password: E2E_PASSWORD, display_name: 'E2E Admin' },
  })
  // A reused local server may already hold the account; only an unexpected
  // refusal is fatal.
  if (registered.status() !== 201 && registered.status() !== 409) {
    throw new Error(`register failed: ${registered.status()} ${await registered.text()}`)
  }

  const login = await ctx.post('/api/v1/auth/login', {
    data: { email: E2E_EMAIL, password: E2E_PASSWORD },
  })
  if (!login.ok()) {
    throw new Error(`login failed: ${login.status()} ${await login.text()}`)
  }
  const { access_token: token } = (await login.json()) as { access_token: string }
  const auth = { Authorization: `Bearer ${token}` }

  // The structured `fields` payload is what the web form sends and it takes
  // precedence over the flat keys, so the seeds carry everything there — a GEO
  // property needs it anyway.
  const contacts = [
    {
      fields: {
        first_name: 'Jane',
        last_name: 'Duplicate',
        emails: [{ value: 'jane.dup@example.test' }],
      },
    },
    {
      fields: {
        first_name: 'Janet',
        last_name: 'Duplicate',
        emails: [{ value: 'jane.dup@example.test' }],
      },
    },
    {
      fields: {
        first_name: 'Marc',
        last_name: 'Twin',
        emails: [{ value: 'marc.twin@example.test' }],
      },
    },
    {
      fields: {
        first_name: 'Marcus',
        last_name: 'Twin',
        emails: [{ value: 'marc.twin@example.test' }],
      },
    },
    {
      fields: {
        first_name: 'Geo',
        last_name: 'Guy',
        emails: [{ value: 'geo.guy@example.test' }],
        geo: '37.386013;-122.032352',
        note: 'carries a GEO property',
      },
    },
  ]
  for (const contact of contacts) {
    const created = await ctx.post('/api/v1/contacts', { data: contact, headers: auth })
    if (created.status() !== 201) {
      throw new Error(
        `seed failed for ${JSON.stringify(contact)}: ${created.status()} ${await created.text()}`,
      )
    }
  }

  // Thirty more contacts, unique emails, so the list is long enough to scroll
  // and to have a second page — the SC-007 flow (back from a contact restores
  // the URL's rows, page and scroll) needs both.
  for (let i = 1; i <= 30; i++) {
    const created = await ctx.post('/api/v1/contacts', {
      data: {
        fields: {
          first_name: 'Bulk',
          last_name: `Person ${i}`,
          emails: [{ value: `bulk.${i}@example.test` }],
          org: i % 2 === 0 ? 'Even Org' : 'Odd Org',
        },
      },
      headers: auth,
    })
    if (created.status() !== 201) {
      throw new Error(`seed failed for bulk.${i}: ${created.status()} ${await created.text()}`)
    }
  }

  await ctx.dispose()
}
