import { mkdir, writeFile } from 'node:fs/promises'
import { join, resolve } from 'path'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'
import type { Plugin } from 'vite'

// The SPA is embedded into the Go binary from this directory. It must match build.outDir below.
const spaOutDir = resolve(__dirname, '../internal/web/static/spa')

/**
 * Keeps `.gitkeep` in the SPA embed directory alive across frontend builds.
 *
 * Vite empties the output directory before writing (`build.emptyOutDir: true`), which deletes
 * the tracked placeholder — `internal/web/static/spa/.gitkeep` is the only tracked thing there,
 * and the deletion is what Go's VCS stamping sees: a build after `make build-frontend` reports
 * `vcs.modified=true`, and the release binary's module version becomes `vX.Y.Z+dirty`, as every
 * release up to and including v0.5.2 did. Restoring the file in `closeBundle` — the hook vite
 * calls once everything else is written — keeps a developer's tree and the release CI tree
 * clean, and keeps `go:embed all:static/spa` compilable even in a checkout that has never held
 * build output.
 */

/** Writes the empty placeholder into `dir`, creating the directory if needed. */
export async function ensureGitkeep(dir: string): Promise<string> {
  await mkdir(dir, { recursive: true })
  const path = join(dir, '.gitkeep')
  await writeFile(path, '')
  return path
}

/** The vite plugin form: recreates the placeholder after the bundle is written. */
export function gitkeepPlugin(dir: string): Plugin {
  return {
    name: 'contacts-gitkeep',
    apply: 'build',
    async closeBundle() {
      await ensureGitkeep(dir)
    },
  }
}

export default defineConfig({
  plugins: [vue(), tailwindcss(), gitkeepPlugin(spaOutDir)],
  base: '/app/',
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
    },
  },
  build: {
    outDir: '../internal/web/static/spa',
    emptyOutDir: true,
  },
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
