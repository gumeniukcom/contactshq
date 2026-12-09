import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import AppModal from './AppModal.vue'

// The restore bug: a backdrop click, the X button or Escape closed the dialog while the
// request was still running, dropping the result on the floor. A locked modal refuses
// all three. The dialog renders through Reka's portal, so the assertions query the
// document; the overlay is [data-slot="dialog-overlay"].
function overlay(): HTMLElement | null {
  return document.body.querySelector('[data-slot="dialog-overlay"]')
}

function closeButton(): HTMLButtonElement | null {
  return document.body.querySelector('button[data-slot="dialog-close"]')
}

describe('AppModal — locked refuses every way of closing', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('does not close on backdrop click while locked', async () => {
    const wrapper = mount(AppModal, {
      props: { show: true, label: 'Restore', locked: true },
      attachTo: document.body,
    })
    await flushPromises()

    overlay()?.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()

    expect(wrapper.emitted('close')).toBeUndefined()
    wrapper.unmount()
  })

  it('closes on an outside interaction when not locked', async () => {
    const wrapper = mount(AppModal, {
      props: { show: true, label: 'QR' },
      attachTo: document.body,
    })
    await flushPromises()

    // Reka fires interact-outside from a real pointerdown on the overlay.
    overlay()?.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true }))
    await flushPromises()

    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })

  it('does not close on Escape while locked', async () => {
    const wrapper = mount(AppModal, {
      props: { show: true, label: 'Restore', locked: true },
      attachTo: document.body,
    })
    await flushPromises()

    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await flushPromises()

    expect(wrapper.emitted('close')).toBeUndefined()
    wrapper.unmount()
  })

  it('hides the X button while locked', async () => {
    mount(AppModal, {
      props: { show: true, label: 'Restore', locked: true },
      attachTo: document.body,
    })
    await flushPromises()

    // showCloseButton=false removes the slot, not just disables it.
    expect(document.body.querySelector('button[aria-label="Close"]')).toBeNull()
    expect(closeButton()).toBeNull()
  })
})
