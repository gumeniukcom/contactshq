import { describe, it, expect, beforeEach, afterEach } from 'vitest'
import { mount } from '@vue/test-utils'
import AppModal from './AppModal.vue'

// The restore bug: a backdrop click, the X button or Escape closed the dialog while the
// request was still running, dropping the result on the floor. A locked modal refuses
// all three. The dialog teleports to body, so the assertions query the document.
function backdrop(): HTMLElement {
  return document.body.querySelector('[aria-hidden="true"]') as HTMLElement
}

function closeButton(): HTMLButtonElement {
  return document.querySelector('button[aria-label="Close dialog"]') as HTMLButtonElement
}

describe('AppModal — locked refuses every way of closing', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('does not close on backdrop click or the X button while locked', async () => {
    const wrapper = mount(AppModal, {
      props: { show: true, label: 'Restore', locked: true },
      attachTo: document.body,
    })

    backdrop().dispatchEvent(new MouseEvent('click', { bubbles: true }))
    closeButton().click()
    await new Promise((r) => setTimeout(r, 0))

    expect(wrapper.emitted('close')).toBeUndefined()
    expect(closeButton().disabled).toBe(true)
    wrapper.unmount()
  })

  it('closes on backdrop click when not locked', async () => {
    const wrapper = mount(AppModal, {
      props: { show: true, label: 'QR' },
      attachTo: document.body,
    })

    backdrop().dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await new Promise((r) => setTimeout(r, 0))

    expect(wrapper.emitted('close')).toHaveLength(1)
    wrapper.unmount()
  })

  it('does not close on Escape while locked', async () => {
    const wrapper = mount(AppModal, {
      props: { show: true, label: 'Restore', locked: true },
      attachTo: document.body,
    })

    document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await new Promise((r) => setTimeout(r, 0))

    expect(wrapper.emitted('close')).toBeUndefined()
    wrapper.unmount()
  })
})
