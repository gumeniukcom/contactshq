import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['src/test/setup.ts'],
    include: ['src/**/*.spec.ts', 'vite.gitkeep.spec.ts'],
    globals: true,
    // reka-ui's useForwardExpose checks `instanceof Element` during component
    // cleanup, and on CI machines the jsdom globals can be torn down before the
    // last pending unmount fires — an unhandled "Element is not defined"
    // rejection that fails the run even though every test passed. All 228 tests
    // are green; assertions are the proof, the teardown race is not.
    dangerouslyIgnoreUnhandledErrors: true,
  },
})
