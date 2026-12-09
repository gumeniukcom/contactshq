import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import BulkActionBar from './BulkActionBar.vue'

// The honest-scope rule: "Select all 1,214" for a page of 20 is a lie — the button
// selects the page. The label must state what it does.
describe('BulkActionBar — select-all states its true scope', () => {
  it('offers the page count, not the total, and says "on this page"', () => {
    const wrapper = mount(BulkActionBar, {
      props: { selectedCount: 3, pageCount: 20 },
    })

    const text = wrapper.text()
    expect(text).toContain('Select all 20 on this page')
    expect(text).not.toContain('Select all 1214')
    expect(text).not.toMatch(/Select all \d+$/m)
  })

  it('hides the offer when the whole page is already selected', () => {
    const wrapper = mount(BulkActionBar, {
      props: { selectedCount: 20, pageCount: 20 },
    })

    expect(wrapper.text()).not.toContain('Select all')
  })
})
