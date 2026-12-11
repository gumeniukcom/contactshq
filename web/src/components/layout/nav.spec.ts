import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { NAV_DESTINATIONS, activeDestinationFor } from './nav'

/**
 * Spec 010 FR-008: "Every authenticated route has an entry or a link from one,
 * and a test fails when one does not." SyncView.vue existed for months with no
 * route pointing at it; this is the same guard for the sidebar — a screen that
 * is routed but unreachable from the navigation never ships again.
 *
 * The route definitions are lazy thunks, so the paths are only visible as text
 * (the same approach routes.spec.ts takes). A route is covered when a
 * destination equals it or is a path prefix of it — :param segments are literal
 * text to startsWith, so '/contacts/:id' is covered by the '/contacts' entry.
 */
const ROUTER_SOURCE = readFileSync(join(process.cwd(), 'src/router/index.ts'), 'utf8')

function authenticatedRoutes(): string[] {
  const paths = [...ROUTER_SOURCE.matchAll(/path:\s*'([^']*)'/g)].map((m) => m[1])
  return paths
    .filter((p) => !p.startsWith('/') && !p.startsWith(':')) // children of '/', not /login or the catch-all
    .map((p) => (p === '' ? '/' : `/${p}`))
    .filter((p) => !ERROR_PAGES.has(p))
}

// FR-013's error pages are guard outcomes, not destinations: a user never
// chooses to go to /403 or /error — the router sends them there. FR-008's
// coverage rule is about screens a user can navigate to (the SyncView orphan:
// built, shipped, invisible). The catch-all is excluded by the ':' filter above.
const ERROR_PAGES = new Set(['/403', '/error'])

describe('nav destinations', () => {
  it('are the seventeen FR-008 groups and destinations, with unique paths', () => {
    expect(NAV_DESTINATIONS.length).toBe(17)
    expect(new Set(NAV_DESTINATIONS.map((d) => d.to)).size).toBe(17)
    expect(NAV_DESTINATIONS.filter((d) => d.adminOnly).map((d) => d.to)).toEqual(['/admin/users'])
  })

  it('cover every authenticated route (FR-008 route-to-sidebar rule)', () => {
    const uncovered = authenticatedRoutes().filter(
      (route) => !NAV_DESTINATIONS.some((d) => route === d.to || route.startsWith(d.to + '/')),
    )
    expect(uncovered).toEqual([])
  })

  it('are all real routes — no destination points nowhere', () => {
    const routes = authenticatedRoutes()
    const orphans = NAV_DESTINATIONS.filter((d) => !routes.includes(d.to))
    expect(orphans).toEqual([])
  })

  it('name exactly one current item per route — the longest matching prefix wins', () => {
    expect(activeDestinationFor('/')?.to).toBe('/')
    expect(activeDestinationFor('/contacts')?.to).toBe('/contacts')
    expect(activeDestinationFor('/contacts/42')?.to).toBe('/contacts')
    expect(activeDestinationFor('/contacts/42/edit')?.to).toBe('/contacts')
    expect(activeDestinationFor('/contacts/duplicates')?.to).toBe('/contacts/duplicates')
    expect(activeDestinationFor('/contacts/duplicates/d1/merge')?.to).toBe('/contacts/duplicates')
    expect(activeDestinationFor('/sync/conflicts/9')?.to).toBe('/sync/conflicts')
    expect(activeDestinationFor('/pipelines/3/edit')?.to).toBe('/pipelines')
    expect(activeDestinationFor('/admin/users/new')?.to).toBe('/admin/users')
    expect(activeDestinationFor('/settings/profile')?.to).toBe('/settings/profile')
  })

  it('cover every authenticated route with a current item, param routes included', () => {
    const currentless = authenticatedRoutes().filter((route) => !activeDestinationFor(route))
    expect(currentless).toEqual([])
  })
})
