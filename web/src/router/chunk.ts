/**
 * FR-013's redeploy story: a mid-session deploy renames every hashed chunk, so
 * the next navigation's lazy import fails with the browser's chunk-load error.
 * The router reloads once — the fresh index.html points at the new manifest —
 * and if the load fails again, shows the general error page instead of a blank
 * screen. The decision is kept pure and in one place so a test can drive it.
 */

const CHUNK_RETRY_KEY = 'chq-chunk-retry'

const CHUNK_LOAD_PATTERNS: RegExp[] = [
  /Failed to fetch dynamically imported module/i,
  /Importing a module script failed/i,
  /error loading dynamically imported module/i,
  /Unable to preload CSS/i,
  /ChunkLoadError/i,
  /Load failed/i, // Safari's wording for a failed module fetch
]

export function isChunkLoadError(error: unknown): boolean {
  const message = error instanceof Error ? error.message : String(error)
  return CHUNK_LOAD_PATTERNS.some((pattern) => pattern.test(message))
}

/**
 * 'reload' on the first failure, 'error' on the second — and the flag is
 * consumed by the decision itself, so a successful navigation afterwards starts
 * the next deploy from a clean slate (afterEach clears it too, belt and braces).
 */
export function chunkRetryDecision(): 'reload' | 'error' {
  if (sessionStorage.getItem(CHUNK_RETRY_KEY) === '1') {
    sessionStorage.removeItem(CHUNK_RETRY_KEY)
    return 'error'
  }
  sessionStorage.setItem(CHUNK_RETRY_KEY, '1')
  return 'reload'
}

export function clearChunkRetry(): void {
  sessionStorage.removeItem(CHUNK_RETRY_KEY)
}
