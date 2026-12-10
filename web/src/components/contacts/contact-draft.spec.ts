import { describe, it, expect, beforeEach } from 'vitest'
import { clearContactDraft, loadContactDraft, saveContactDraft } from './contact-draft'
import { emptyForm } from '@/utils/contact-form'

/**
 * FR-023's sessionStorage draft: keyed by contact id, written when the leave
 * guard asks or the tab closes, offered when the owner comes back. The only
 * state that survives a session expiry — a full navigation whose guard runs
 * with both tokens already gone.
 */
beforeEach(() => {
  sessionStorage.clear()
})

describe('the contact draft', () => {
  it('round-trips the form data and the moment it was saved', () => {
    const form = { ...emptyForm(), first_name: 'Jane', note: 'typed but unsaved' }
    saveContactDraft('c1', form)

    const draft = loadContactDraft('c1')
    expect(draft).not.toBeNull()
    expect(draft?.form.first_name).toBe('Jane')
    expect(draft?.form.note).toBe('typed but unsaved')
    expect(draft?.savedAt).toBeLessThanOrEqual(Date.now())
  })

  it('keys drafts per contact: loading another id finds nothing', () => {
    saveContactDraft('c1', { ...emptyForm(), first_name: 'Jane' })
    expect(loadContactDraft('c2')).toBeNull()
  })

  it('clearing removes exactly that draft', () => {
    saveContactDraft('c1', emptyForm())
    saveContactDraft('c2', emptyForm())
    clearContactDraft('c1')
    expect(loadContactDraft('c1')).toBeNull()
    expect(loadContactDraft('c2')).not.toBeNull()
  })

  it('a corrupt payload reads as no draft, not as a crash', () => {
    sessionStorage.setItem('chq-contact-draft:c1', '{not json')
    expect(loadContactDraft('c1')).toBeNull()
    sessionStorage.setItem('chq-contact-draft:c2', JSON.stringify({ form: null }))
    expect(loadContactDraft('c2')).toBeNull()
  })
})
