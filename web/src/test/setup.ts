/**
 * Node exposes its own (disabled) `localStorage` global, which shadows the one jsdom
 * installs on `window`. Tests that exercise token storage need a working implementation,
 * so install a minimal in-memory Storage when the real one is unusable.
 */
function installLocalStorage() {
  const store = new Map<string, string>()
  const storage: Storage = {
    get length() {
      return store.size
    },
    clear: () => store.clear(),
    getItem: (key) => (store.has(key) ? store.get(key)! : null),
    key: (index) => Array.from(store.keys())[index] ?? null,
    removeItem: (key) => void store.delete(key),
    setItem: (key, value) => void store.set(key, String(value)),
  }

  Object.defineProperty(globalThis, 'localStorage', { value: storage, writable: true, configurable: true })
  // A spec that declares `@vitest-environment node` (see web/vite.gitkeep.spec.ts) has no
  // `window` to install onto; the globalThis property is enough for it.
  if (typeof window !== 'undefined') {
    Object.defineProperty(window, 'localStorage', { value: storage, writable: true, configurable: true })
  }
}

if (typeof globalThis.localStorage?.getItem !== 'function') {
  installLocalStorage()
}

// reka-ui's useForwardExpose checks `instanceof Element` during component cleanup.
// In CI, the jsdom globals can be torn down before the last pending component
// unmount fires, producing an unhandled "Element is not defined" rejection that
// fails the run even though every test passed. Pin the constructor so the check
// never dereferences a global that teardown already took away.
if (typeof window !== 'undefined' && window.Element) {
  Object.defineProperty(globalThis, 'Element', {
    value: window.Element,
    configurable: false,
    writable: false,
    enumerable: false,
  })
}
