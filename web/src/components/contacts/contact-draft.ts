import type { ContactFormData } from '@/types'

/**
 * The sessionStorage draft (spec 010 FR-023): an edit form's unsaved changes,
 * keyed by contact id, surviving a session expiry — a full navigation fires the
 * tab-close guard, both tokens are gone by then, and this is the only state
 * that outlives it. Offered when the owner comes back to the form.
 */

const PREFIX = 'chq-contact-draft:'

export interface ContactDraft {
  form: ContactFormData
  savedAt: number
}

export function saveContactDraft(key: string, form: ContactFormData): void {
  try {
    sessionStorage.setItem(PREFIX + key, JSON.stringify({ form, savedAt: Date.now() }))
  } catch {
    // A full quota or a privacy mode that blocks writes: the draft is a
    // courtesy, never a promise — the leave guard still asked.
  }
}

export function loadContactDraft(key: string): ContactDraft | null {
  try {
    const raw = sessionStorage.getItem(PREFIX + key)
    if (!raw) return null
    const parsed = JSON.parse(raw) as ContactDraft
    if (!parsed || typeof parsed.savedAt !== 'number' || !parsed.form) return null
    return parsed
  } catch {
    return null
  }
}

export function clearContactDraft(key: string): void {
  try {
    sessionStorage.removeItem(PREFIX + key)
  } catch {
    // see saveContactDraft
  }
}
