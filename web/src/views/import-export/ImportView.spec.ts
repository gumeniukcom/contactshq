import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const importVCard = vi.fn()
const importCSV = vi.fn()

vi.mock('@/api/import-export', () => ({
  importVCard: (...args: unknown[]) => importVCard(...args),
  importCSV: (...args: unknown[]) => importCSV(...args),
}))

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('vue-router')
  return { ...actual, RouterLink: { template: '<a><slot /></a>' } }
})

import ImportView from './ImportView.vue'

beforeEach(() => {
  vi.clearAllMocks()
})

function mountView() {
  return mount(ImportView)
}

function setFiles(input: HTMLInputElement, file: File) {
  // jsdom has no DataTransfer, and its files setter wants a real FileList; define the
  // property instead, which bypasses the setter entirely.
  Object.defineProperty(input, 'files', {
    value: { 0: file, length: 1, item: () => file },
    configurable: true,
  })
}

async function submitWithFile(wrapper: Awaited<ReturnType<typeof mountView>>) {
  // The input lives inside FileUpload and emits the File up to the view; setting
  // jsdom's files and firing change drives the same path.
  const input = wrapper.find('input[type="file"]')
  setFiles(input.element as HTMLInputElement, new File(['x'], 'f.vcf'))
  await input.trigger('change')
  await flushPromises()
  const submit = wrapper.findAll('button').find((b) => b.text().trim() === 'Import')
  await submit!.trigger('click')
  await flushPromises()
}

// The import screen reported a partly failed import as a clean run: the type declared
// errors as a list where the server sends a count, so the count never rendered.
describe('ImportView — a partly failed import is not a clean run', () => {
  it('shows the failed count in the error style when errors > 0', async () => {
    importVCard.mockResolvedValue({ data: { imported: 8, skipped: 0, errors: 4 } })

    const wrapper = mountView()
    await submitWithFile(wrapper)

    const text = wrapper.text()
    expect(text).toContain('Imported: 8')
    expect(text).toContain('Failed: 4')
    expect(text).toContain('4 contact(s) could not be imported')
  })

  it('shows a green run only when nothing failed', async () => {
    importVCard.mockResolvedValue({ data: { imported: 8, skipped: 1, errors: 0 } })

    const wrapper = mountView()
    await submitWithFile(wrapper)

    expect(wrapper.text()).toContain('Imported: 8')
    expect(wrapper.text()).not.toContain('Failed')
  })

  it('a transport failure is the server error, not a zero-count run', async () => {
    importVCard.mockRejectedValue({
      response: { status: 413, data: { error: 'request body too large' } },
    })

    const wrapper = mountView()
    await submitWithFile(wrapper)

    expect(wrapper.text()).toContain('request body too large')
    expect(wrapper.text()).not.toContain('Imported: 0')
  })
})
