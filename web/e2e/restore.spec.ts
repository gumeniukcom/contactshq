import { test, expect } from '@playwright/test'
import { api, waitFor } from './helpers'

// The replace-restore lock runs after the axe scan on purpose: a replace
// restore deletes every contact and re-imports them with new ids, which orphans
// the duplicate pair rows the axe scan's merge route needs — and it spends two
// of the five calls in the shared expensive-endpoint bucket, leaving the scan
// itself enough room to breathe.

test('SC-007 — back from a contact restores the list from the URL, refetched, and the scroll', async ({
  page,
}) => {
  await page.goto('/app/')
  const a = await api(page)

  // A filtered first page — twenty rows is tall enough to scroll.
  await page.goto('/app/contacts?q=Bulk')
  await page
    .getByRole('link', { name: /Bulk Person/ })
    .first()
    .waitFor()
  const rowsBefore = await page.getByRole('link', { name: /Bulk Person/ }).count()
  expect(rowsBefore).toBeGreaterThan(0)
  await page.evaluate(() => {
    const main = document.getElementById('main-content')
    if (main) main.scrollTop = 250
  })

  await page
    .getByRole('link', { name: /Bulk Person/ })
    .first()
    .click()
  await expect(page).toHaveURL(/\/contacts\/[a-z0-9-]+$/i)

  await page.goBack()
  await expect(page).toHaveURL(/\/contacts\?q=Bulk$/)

  // The rows are back, refetched from the URL's state — not an empty list.
  await page
    .getByRole('link', { name: /Bulk Person/ })
    .first()
    .waitFor()
  const rowsAfter = await page.getByRole('link', { name: /Bulk Person/ }).count()
  expect(rowsAfter).toBe(rowsBefore)

  // And the scroll offset came back with them, after the fetch resolved — it
  // lands in a requestAnimationFrame after the rows render, so poll for it.
  await expect
    .poll(() => page.evaluate(() => document.getElementById('main-content')?.scrollTop ?? 0))
    .toBeGreaterThan(200)
  await a.dispose()
})

test('replace-restore — a locked dialog cannot be dismissed mid-restore', async ({ page }) => {
  await page.goto('/app/')
  const a = await api(page)

  await page.goto('/app/backup')
  await page.getByRole('button', { name: 'Create Backup Now' }).click()
  const backups = await waitFor(
    async () => await (await a.get('/api/v1/backup/list')).json(),
    (body) => (body.backups ?? []).length >= 1,
    { label: 'the backup to appear' },
  )
  expect(backups.backups.length).toBeGreaterThanOrEqual(1)

  // Wipe the address book first — that is what makes the restore a real one.
  await page.goto('/app/contacts')
  await page.getByRole('button', { name: 'Delete All' }).click()
  await page.getByLabel(/type.*delete/i).fill('delete')
  await page.getByRole('button', { name: 'Delete All', exact: true }).click()

  const emptied = await waitFor(
    async () => (await (await a.get('/api/v1/contacts', { params: { limit: '1' } })).json()).total,
    (total) => total === 0,
    { label: 'the address book emptied' },
  )
  expect(emptied).toBe(0)

  await page.goto('/app/backup')
  await page.getByRole('button', { name: 'Restore' }).first().click()
  await page.getByText(/Delete ALL current contacts/i).click()
  await page.getByLabel(/type.*replace/i).fill('replace')
  await page.getByRole('button', { name: 'Restore', exact: true }).click()

  // The lock itself: Escape must not close a dialog mid-restore (the restore
  // bug: the result was dropped on the floor while the request kept running).
  const dialog = page.getByRole('dialog', { name: 'Restore from Backup' })
  await page.keyboard.press('Escape')
  await expect(dialog).toBeVisible()

  await expect(page.getByText(/Done: \d+ imported/)).toBeVisible({ timeout: 60_000 })

  const restored = await waitFor(
    async () => (await (await a.get('/api/v1/contacts', { params: { q: 'Geo' } })).json()).contacts,
    (contacts) => contacts.length === 1,
    { label: 'the contacts restored' },
  )
  expect(restored[0].geo).toBeTruthy()
  await a.dispose()
})
