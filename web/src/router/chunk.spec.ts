import { describe, it, expect, beforeEach } from 'vitest'
import { chunkRetryDecision, clearChunkRetry, isChunkLoadError } from './chunk'

beforeEach(() => {
  sessionStorage.clear()
})

describe('isChunkLoadError', () => {
  it('recognises the wording browsers use for a failed lazy import', () => {
    expect(isChunkLoadError(new Error('Failed to fetch dynamically imported module: /app/assets/x.js'))).toBe(
      true,
    )
    expect(isChunkLoadError(new Error('Importing a module script failed.'))).toBe(true)
    expect(isChunkLoadError(new Error('Unable to preload CSS'))).toBe(true)
    expect(isChunkLoadError(new Error('Load failed'))).toBe(true)
    expect(isChunkLoadError('ChunkLoadError: Loading chunk 3 failed')).toBe(true)
  })

  it('does not mistake an ordinary failure for a redeploy', () => {
    expect(isChunkLoadError(new Error('internal server error'))).toBe(false)
    expect(isChunkLoadError({ response: { status: 500 } })).toBe(false)
    expect(isChunkLoadError(undefined)).toBe(false)
  })
})

describe('chunkRetryDecision — FR-013 reloads once, then shows the page', () => {
  it('reloads on the first failure and gives up on the second', () => {
    expect(chunkRetryDecision()).toBe('reload')
    expect(chunkRetryDecision()).toBe('error')
    // the second decision consumed the flag: a later deploy starts clean
    expect(chunkRetryDecision()).toBe('reload')
  })

  it('a completed navigation clears the flag', () => {
    expect(chunkRetryDecision()).toBe('reload')
    clearChunkRetry()
    expect(chunkRetryDecision()).toBe('reload')
  })
})
