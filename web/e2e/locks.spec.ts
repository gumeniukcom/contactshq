import { test, expect } from '@playwright/test'
import { api, waitFor, MOCK_CARDDAV_URL } from './helpers'

// The five lock flows (spec 010 SC-002): sign-in (auth.spec.ts), merge, conflict
// resolution, replace-restore, and the GEO round-trip. They are recorded from the
// code and must pass unchanged after every release — each one guards an FR-026
// fix or a fields-replacement trap that unit tests cannot see end to end.

test.describe.configure({ mode: 'serial' })

test('GEO round-trip — editing a contact must not wipe the GEO it carries', async ({ page }) => {
  await page.goto('/app/')
  const a = await api(page)

  const found = await waitFor(
    async () => (await (await a.get('/api/v1/contacts', { params: { q: 'Geo' } })).json()).contacts,
    (contacts) => contacts.length >= 1,
    { label: 'the seeded GEO contact' },
  )
  const contact = found[0]
  const geoBefore: string = contact.geo

  await page.goto(`/app/contacts/${contact.id}/edit`)
  await page.getByLabel('First Name').fill('George')
  await page.getByRole('button', { name: 'Update' }).click()

  await expect(page).toHaveURL(new RegExp(`/contacts/${contact.id}$`))
  const after = await (await a.get(`/api/v1/contacts/${contact.id}`)).json()
  // `fields` is a full replacement: a form that omitted geo used to clear it.
  expect(after.geo).toBe(geoBefore)
  expect(after.first_name).toBe('George')
  await a.dispose()
})

test('merge — the typed decisions survive the merge', async ({ page }) => {
  await page.goto('/app/')
  const a = await api(page)

  await page.goto('/app/contacts/duplicates')
  await page.getByRole('button', { name: 'Scan now' }).click()
  await expect(page.getByText(/new duplicate pair/)).toBeVisible()

  // The Jane pair is the merge target; the Twin pair stays pending for the axe scan.
  // The pair's card is the one that holds Janet (the Twin pair never shows that name).
  const janeRow = page.locator('.bg-card').filter({ hasText: 'Janet Duplicate' })
  await janeRow.getByText('Advanced merge').click()

  await expect(page.getByRole('heading', { name: 'Merge contacts' })).toBeVisible()
  // Keep the Janet column as the winner.
  await page.getByText('Janet Duplicate').first().click()
  await page.getByRole('button', { name: 'Merge contacts' }).click()
  await page.getByRole('button', { name: 'Merge', exact: true }).click()

  await expect(page).toHaveURL(/\/contacts\/duplicates$/)
  const remaining = await waitFor(
    async () => (await (await a.get('/api/v1/contacts', { params: { q: 'jane.dup' } })).json()).contacts,
    (contacts) => contacts.length === 1,
    { label: 'the pair merged into one contact' },
  )
  expect(remaining[0].first_name).toBe('Janet')
  await a.dispose()
})

test('the edit form guards unsaved changes and keeps a draft (FR-022, FR-023)', async ({ page }) => {
  await page.goto('/app/')
  const a = await api(page)

  const found = await waitFor(
    async () => (await (await a.get('/api/v1/contacts', { params: { q: 'Geo' } })).json()).contacts,
    (contacts) => contacts.length >= 1,
    { label: 'the seeded GEO contact' },
  )
  const contact = found[0]

  await page.goto(`/app/contacts/${contact.id}/edit`)
  const emailInput = page.getByPlaceholder('name@example.com')
  const originalEmail = await emailInput.inputValue()

  // FR-022: a malformed email row says so on blur, below the field.
  await emailInput.fill('not-an-email')
  await emailInput.blur()
  await expect(page.getByText('This does not look like an email address.')).toBeVisible()

  // The submit is refused: no navigation, no request.
  await page.getByRole('button', { name: 'Update' }).click()
  await expect(page).toHaveURL(new RegExp(`/contacts/${contact.id}/edit$`))

  await emailInput.fill(originalEmail)

  // FR-023: unsaved changes ask before route leave.
  await page.getByLabel('Note').fill('unsaved guard test')
  await page.getByRole('link', { name: 'List' }).click()
  const dialog = page.getByRole('alertdialog')
  await expect(dialog).toBeVisible()
  await page.getByRole('button', { name: 'Cancel' }).click()
  await expect(page).toHaveURL(new RegExp(`/contacts/${contact.id}/edit$`))

  // Leaving writes the draft and lets the navigation through.
  await page.getByRole('link', { name: 'List' }).click()
  await page.getByRole('button', { name: 'Leave' }).click()
  await expect(page).toHaveURL(/\/contacts$/)

  // The draft is offered on return, not applied.
  await page.goto(`/app/contacts/${contact.id}/edit`)
  await expect(page.getByText(/unsaved draft/i)).toBeVisible()
  await page.getByRole('button', { name: 'Restore draft' }).click()
  await expect(page.getByLabel('Note')).toHaveValue('unsaved guard test')

  // Saving the restored draft is a real save — the GEO property survives it.
  await page.getByRole('button', { name: 'Update' }).click()
  await expect(page).toHaveURL(new RegExp(`/contacts/${contact.id}$`))
  const after = await (await a.get(`/api/v1/contacts/${contact.id}`)).json()
  expect(after.geo).toBeTruthy()
  await a.dispose()
})

test('conflict resolution — a remote change against a local edit queues, then resolves', async ({ page }) => {
  await page.goto('/app/')
  const a = await api(page)

  // A pipeline in manual mode: the sync job itself uses source_wins and would
  // overwrite silently instead of recording a conflict.
  const connected = await a.post('/api/v1/sync/carddav/connect', {
    data: { url: MOCK_CARDDAV_URL, username: 'mock', password: 'mock' },
  })
  expect(connected.ok()).toBeTruthy()
  const { id: credentialId } = (await connected.json()) as { id: string }

  const created = await a.post('/api/v1/pipelines', {
    data: {
      name: 'e2e conflict pipeline',
      enabled: true,
      schedule: '',
      steps: [
        {
          source_type: 'carddav',
          dest_type: 'internal',
          direction: 'import',
          conflict_mode: 'manual',
          source_config: JSON.stringify({ credential_id: credentialId }),
        },
      ],
    },
  })
  expect(created.ok()).toBeTruthy()

  // First run imports Conflict Carl.
  await page.goto('/app/pipelines')
  await page.getByRole('button', { name: 'Trigger' }).first().click()
  const imported = await waitFor(
    async () => (await (await a.get('/api/v1/contacts', { params: { q: 'Carl' } })).json()).contacts,
    (contacts) => contacts.length >= 1,
    { label: 'Conflict Carl imported' },
  )
  const carl = imported[0]

  // The local side changes (through the form, which is the half the round-trip
  // tests never see), then the remote side changes too.
  await page.goto(`/app/contacts/${carl.id}/edit`)
  await page.getByLabel('Company').fill('Local Edited Org')
  await page.getByRole('button', { name: 'Update' }).click()
  await expect(page).toHaveURL(new RegExp(`/contacts/${carl.id}$`))

  const mockOrigin = MOCK_CARDDAV_URL.replace(/\/ab\/$/, '')
  const swapped = await a.post(`${mockOrigin}/_control`, {
    data: {
      uid: 'conflict-carl',
      etag: '"v2"',
      vcard: [
        'BEGIN:VCARD',
        'VERSION:4.0',
        'UID:conflict-carl',
        'FN:Conflict Carl',
        'N:Carl;Conflict;;;',
        'EMAIL:carl@mock.test',
        'ORG:Mock Original',
        'NOTE:Remote note v2',
        'END:VCARD',
        '',
      ].join('\r\n'),
    },
  })
  expect(swapped.status()).toBe(204)

  // Second run: both sides changed — a conflict is queued, not silently resolved.
  await page.goto('/app/pipelines')
  await page.getByRole('button', { name: 'Trigger' }).first().click()

  await page.goto('/app/sync/conflicts')
  // The row names the remote id (the vCard UID), not the display name.
  await expect(page.getByText('conflict-carl')).toBeVisible()
  await page.getByRole('link', { name: 'Resolve →' }).first().click()

  // The remote changed NOTE while the local edit changed the org — the form
  // round-trips the note it did not touch, so no field-level diff is recorded
  // and the quick-resolve buttons render. Keep the local edit.
  await expect(page.getByText(/No field-level conflicts detected/i)).toBeVisible()
  await page.getByRole('button', { name: /Keep local/ }).click()

  await expect(page).toHaveURL(/\/sync\/conflicts$/)
  const conflicts = await waitFor(
    async () => await (await a.get('/api/v1/sync/conflicts', { params: { status: 'pending' } })).json(),
    (body) => (body.conflicts ?? []).length === 0,
    { label: 'the conflict resolved' },
  )
  expect(conflicts.total ?? 0).toBe(0)

  const after = await (await a.get(`/api/v1/contacts/${carl.id}`)).json()
  expect(after.org).toBe('Local Edited Org')
  await a.dispose()
})
