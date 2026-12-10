import { defineConfig } from '@playwright/test'

// The lock flows (spec 010's Enforced By): one worker, no retries — a flaky lock
// must fail, not pass on a second attempt — one shared login (the auth endpoints
// are rate-limited five calls a minute), against the built binary and the mock
// CardDAV provider. The baseURL is the origin: the SPA lives under /app, and URL
// resolution would otherwise strip that prefix from every absolute path.
const port = Number(process.env.CHQ_E2E_PORT ?? 8090)
const mockPort = Number(process.env.CHQ_E2E_MOCK_PORT ?? 8091)
const baseURL = `http://127.0.0.1:${port}`

export default defineConfig({
  testDir: './e2e',
  globalSetup: './e2e/global-setup.ts',
  timeout: 30_000,
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: process.env.CI ? [['github'], ['list']] : 'list',
  use: { baseURL },
  webServer: [
    {
      command: `sh ../scripts/e2e-server.sh ${port}`,
      url: `http://127.0.0.1:${port}/health`,
      reuseExistingServer: !process.env.CI,
      timeout: 60_000,
    },
    {
      command: `node e2e/mock-carddav.mjs`,
      url: `http://127.0.0.1:${mockPort}/ab/`,
      reuseExistingServer: !process.env.CI,
      timeout: 15_000,
    },
  ],
  projects: [
    {
      // The sign-in lock is also the suite's authentication: it logs in once and
      // saves the session every later project reuses.
      name: 'setup',
      testMatch: /auth\.spec\.ts/,
    },
    {
      name: 'locks',
      testMatch: /locks\.spec\.ts/,
      dependencies: ['setup'],
      use: { storageState: 'e2e/.auth/user.json' },
    },
    {
      // Before the restore flow: a replace restore orphans the duplicate pair
      // rows the merge route here needs, and spends two calls of the shared
      // expensive-endpoint bucket this scan does not use.
      name: 'axe',
      testMatch: /axe\.spec\.ts/,
      dependencies: ['setup', 'locks'],
      use: { storageState: 'e2e/.auth/user.json' },
    },
    {
      name: 'restore',
      testMatch: /restore\.spec\.ts/,
      dependencies: ['setup', 'locks', 'axe'],
      use: { storageState: 'e2e/.auth/user.json' },
    },
  ],
})
