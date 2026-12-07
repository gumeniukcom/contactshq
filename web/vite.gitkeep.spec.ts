// @vitest-environment node
import { mkdtemp, readFile, rm, stat, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { ensureGitkeep, gitkeepPlugin } from './vite.config'

// The scenario this file exists for: vite's emptyOutDir deletes the tracked placeholder, and
// everything downstream — a clean git tree, an honest vcs.modified flag, a release binary whose
// module version is not vX.Y.Z+dirty — depends on it being put back.
describe('ensureGitkeep', () => {
  it('recreates the placeholder after the output directory was emptied', async () => {
    const dir = await mkdtemp(join(tmpdir(), 'gitkeep-'))
    try {
      await writeFile(join(dir, '.gitkeep'), '')
      await rm(join(dir, '.gitkeep')) // what emptyOutDir does to it

      await ensureGitkeep(dir)

      await expect(stat(join(dir, '.gitkeep'))).resolves.toBeTruthy()
      await expect(readFile(join(dir, '.gitkeep'), 'utf8')).resolves.toBe('')
    } finally {
      await rm(dir, { recursive: true, force: true })
    }
  })

  it('creates the directory when it does not exist yet', async () => {
    const dir = join(await mkdtemp(join(tmpdir(), 'gitkeep-')), 'nested', 'spa')
    try {
      await ensureGitkeep(dir)
      await expect(stat(join(dir, '.gitkeep'))).resolves.toBeTruthy()
    } finally {
      await rm(dir, { recursive: true, force: true })
    }
  })
})

describe('gitkeepPlugin', () => {
  it('restores the placeholder from closeBundle, which vite calls last', async () => {
    const dir = await mkdtemp(join(tmpdir(), 'gitkeep-'))
    try {
      const plugin = gitkeepPlugin(dir)
      expect(plugin.name).toBe('contacts-gitkeep')
      expect(plugin.apply).toBe('build')

      // closeBundle is the hook that runs after vite has written the bundle; the empty-out
      // before it has already deleted the placeholder by this point.
      const closeBundle = plugin.closeBundle as () => Promise<void>
      expect(typeof closeBundle).toBe('function')
      await closeBundle()

      await expect(stat(join(dir, '.gitkeep'))).resolves.toBeTruthy()
    } finally {
      await rm(dir, { recursive: true, force: true })
    }
  })
})
