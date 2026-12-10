import { test, expect } from '@playwright/test'
import { api, waitFor } from './helpers'

// The replace-restore lock runs after the axe scan on purpose: a replace
// restore deletes every contact and re-imports them with new ids, which orphans
// the duplicate pair rows the axe scan's merge route needs — and it spends two
// of the five calls in the shared expensive-endpoint bucket, leaving the scan
// itself enough room to breathe.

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
