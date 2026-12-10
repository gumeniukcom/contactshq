import { test, expect } from '@playwright/test'
import { E2E_EMAIL, E2E_PASSWORD } from './helpers'

// The sign-in lock (SC-002): after the FR-026 auth fixes, a rejected password
// says so instead of failing silently, and a accepted one lands on the
// dashboard. This spec is also the suite's single login — the storage state it
// saves is what every later project reuses (the auth endpoints are rate-limited
// five calls a minute).
test('sign-in — a wrong password is answered, a right one lands on the dashboard', async ({ page }) => {
  await page.goto('/app/')

  await expect(page).toHaveURL(/\/login$/)
  await expect(page.getByRole('heading', { name: 'ContactsHQ' })).toBeVisible()

  await page.getByLabel('Email').fill(E2E_EMAIL)
  await page.getByLabel('Password', { exact: true }).fill('not-the-password')
  await page.getByRole('button', { name: 'Sign In' }).click()

  // The server's own message surfaces — not a generic shrug.
  await expect(page.getByText(/invalid credentials/i)).toBeVisible()
  await expect(page).toHaveURL(/\/login$/)

  await page.getByLabel('Password', { exact: true }).fill(E2E_PASSWORD)
  await page.getByRole('button', { name: 'Sign In' }).click()

  await expect(page.getByRole('heading', { name: /welcome back, e2e admin/i })).toBeVisible()
  await expect(page).toHaveURL(/\/$/)

  await page.context().storageState({ path: 'e2e/.auth/user.json' })
})
