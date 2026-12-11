// screenshots.mjs — regenerate the README screenshots from a demo instance.
//
// The shots must never contain real contacts, so this script is pointed at a
// throwaway server with seeded demo data (see scripts/e2e-server.sh and the
// seeding below): first account on a fresh database, twelve well-known
// fictional contacts with categories, organisations and notes.
//
// Run from web/:
//   sh ../scripts/e2e-server.sh 8095 &        # or any instance with demo data
//   CHQ_SHOT_URL=http://127.0.0.1:8095 node scripts/screenshots.mjs
//
// Output: ../docs/screenshots/*.png at 1440x900, light and dark.

import { mkdir } from 'node:fs/promises'
import { chromium } from '@playwright/test'

const BASE = process.env.CHQ_SHOT_URL ?? 'http://127.0.0.1:8095'
const EMAIL = process.env.CHQ_SHOT_EMAIL ?? 'demo@contactshq.example'
const PASSWORD = process.env.CHQ_SHOT_PASSWORD ?? 'demo-password-2026'
const OUT = new URL('../../docs/screenshots/', import.meta.url).pathname

const DEMO_CONTACTS = [
  {
    first_name: 'Ada',
    last_name: 'Lovelace',
    org: 'Analytical Engine',
    title: 'Countess',
    emails: [{ value: 'ada@example.com', type: 'work' }],
    phones: [
      { value: '+44 20 7946 0011', type: 'work' },
      { value: '+44 20 7946 0012', type: 'home' },
    ],
    categories: ['Work', 'Pioneers'],
    addresses: [{ street: '12 St James Square', city: 'London', country: 'United Kingdom', type: 'home' }],
    note: 'First programmer. Collaborated with Babbage on the Analytical Engine.',
  },
  {
    first_name: 'Grace',
    last_name: 'Hopper',
    org: 'US Navy',
    title: 'Rear Admiral',
    emails: [{ value: 'grace@example.com', type: 'work' }],
    phones: [{ value: '+1 555 0102', type: 'work' }],
    categories: ['Work', 'Pioneers'],
    note: 'COBOL, the compiler, and the first debugger — a moth.',
  },
  {
    first_name: 'Alan',
    last_name: 'Turing',
    org: 'Bletchley Park',
    title: 'Cryptanalyst',
    emails: [{ value: 'alan@example.com', type: 'work' }],
    phones: [{ value: '+44 1908 555 010', type: 'work' }],
    categories: ['Work', 'Pioneers', 'Historical'],
    note: 'Enigma, Turing machines, and the question of machine thought.',
  },
  {
    first_name: 'Katherine',
    last_name: 'Johnson',
    org: 'NASA',
    title: 'Research Mathematician',
    emails: [{ value: 'katherine@example.com', type: 'work' }],
    phones: [{ value: '+1 555 0104', type: 'work' }],
    categories: ['Work'],
    note: 'Trajectory analysis for the first crewed spaceflights.',
  },
  {
    first_name: 'Margaret',
    last_name: 'Hamilton',
    org: 'MIT Instrumentation Lab',
    title: 'Software Engineer',
    emails: [{ value: 'margaret@example.com', type: 'work' }],
    categories: ['Work'],
    note: 'Apollo guidance software; coined the term software engineering.',
  },
  {
    first_name: 'Marie',
    last_name: 'Curie',
    org: 'Institut du Radium',
    emails: [{ value: 'marie@example.com', type: 'work' }],
    phones: [{ value: '+33 1 55 55 01 06', type: 'work' }],
    categories: ['Research', 'Pioneers'],
    note: 'Two Nobel Prizes, two sciences.',
  },
  {
    first_name: 'Nikola',
    last_name: 'Tesla',
    emails: [{ value: 'nikola@example.com', type: 'home' }],
    phones: [{ value: '+1 555 0107', type: 'home' }],
    categories: ['Research', 'Historical'],
    addresses: [{ city: 'New York', country: 'United States', type: 'home' }],
    note: 'AC power, radio, and a pigeon.',
  },
  {
    first_name: 'Rosalind',
    last_name: 'Franklin',
    org: 'Kings College London',
    emails: [{ value: 'rosalind@example.com', type: 'work' }],
    categories: ['Research'],
    note: 'Photo 51 and the structure of DNA.',
  },
  {
    first_name: 'Emmeline',
    last_name: 'Pankhurst',
    emails: [{ value: 'emmeline@example.com', type: 'home' }],
    categories: ['Historical'],
  },
  {
    first_name: 'Florence',
    last_name: 'Nightingale',
    org: 'Scutari Hospital',
    emails: [{ value: 'florence@example.com', type: 'work' }],
    phones: [{ value: '+44 20 7946 0957', type: 'work' }],
    categories: ['Historical'],
    note: 'The lady with the lamp; also the polar-area diagram.',
  },
  {
    first_name: 'Alexander',
    last_name: 'Fleming',
    emails: [{ value: 'alexander@example.com', type: 'work' }],
    categories: ['Research', 'Historical'],
    note: 'Penicillin, by accident.',
  },
  {
    first_name: 'Edsger',
    last_name: 'Dijkstra',
    org: 'University of Austin',
    title: 'Professor',
    emails: [{ value: 'edsger@example.com', type: 'work' }],
    phones: [{ value: '+31 20 525 0109', type: 'work' }],
    categories: ['Work'],
    note: 'Go To Statement Considered Harmful.',
  },
]

async function seed() {
  const register = await fetch(`${BASE}/api/v1/auth/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email: EMAIL, password: PASSWORD, display_name: 'Demo User' }),
  })
  const login = await fetch(`${BASE}/api/v1/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email: EMAIL, password: PASSWORD }),
  })
  if (!login.ok) throw new Error(`login failed: ${login.status} ${await login.text()}`)
  const { access_token: token } = await login.json()
  if (register.ok) {
    // A fresh instance: seed the demo contacts (idempotent otherwise).
    for (const fields of DEMO_CONTACTS) {
      const res = await fetch(`${BASE}/api/v1/contacts`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
        body: JSON.stringify({ fields }),
      })
      if (!res.ok) throw new Error(`seed failed: ${res.status} ${await res.text()}`)
    }
  }
  return token
}

const token = await seed()
await mkdir(OUT, { recursive: true })

const browser = await chromium.launch()
const context = await browser.newContext({
  viewport: { width: 1440, height: 900 },
  colorScheme: 'light',
})
await context.addInitScript((t) => localStorage.setItem('chq-theme', t), 'light')
const page = await context.newPage()
await page.route('**/api/v1/**', (route) =>
  route.continue({ headers: { ...route.request().headers(), Authorization: `Bearer ${token}` } }),
)

const settle = (ms = 700) => page.waitForLoadState('networkidle').then(() => page.waitForTimeout(ms))

// Sign-in.
await page.goto(`${BASE}/app/login`)
await settle()
await page.screenshot({ path: `${OUT}sign-in-light.png` })

// In.
await page.getByLabel('Email').fill(EMAIL)
await page.getByLabel('Password', { exact: true }).fill(PASSWORD)
await page.getByRole('button', { name: 'Sign In' }).click()
await page.waitForURL(`${BASE}/app/`)
await settle(1200)
await page.screenshot({ path: `${OUT}dashboard-light.png` })

// Contacts.
await page.goto(`${BASE}/app/contacts`)
await page.getByText('Lovelace').first().waitFor()
await settle()
await page.screenshot({ path: `${OUT}contacts-light.png` })

// One contact.
await page.getByText('Ada Lovelace').first().click()
await page.getByText('Analytical Engine').first().waitFor()
await settle()
await page.screenshot({ path: `${OUT}contact-detail-light.png` })

// Dark theme.
await context.addInitScript((t) => localStorage.setItem('chq-theme', t), 'dark')
await page.evaluate(() => localStorage.setItem('chq-theme', 'dark'))
await page.goto(`${BASE}/app/contacts`)
await page.getByText('Lovelace').first().waitFor()
await settle()
await page.screenshot({ path: `${OUT}contacts-dark.png` })

await page.evaluate(() => localStorage.setItem('chq-theme', 'dark'))
await page.goto(`${BASE}/app/`)
await settle(1200)
await page.screenshot({ path: `${OUT}dashboard-dark.png` })

await browser.close()
console.log(`screenshots written to ${OUT}`)
