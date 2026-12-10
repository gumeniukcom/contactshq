/**
 * The contact form's client-side rules (spec 010 FR-022): checked on blur,
 * shown below the field with aria-invalid and aria-describedby, and named —
 * email shape, URL shape, one value per row. Field-level errors are
 * client-side only; the server's error envelope is one string, and a rejected
 * save is the form-level alert the views render, not these.
 */

/** An email row's shape: something@domain.tld, with no spaces. */
export function emailShapeError(value: string): string {
  if (!value) return ''
  if (/\s/.test(value)) return 'An email address cannot contain spaces.'
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value)) return 'This does not look like an email address.'
  return ''
}

/** A URL row's shape: any scheme the URL parser accepts (http, https, skype:…). */
export function urlShapeError(value: string): string {
  if (!value) return ''
  try {
    const parsed = new URL(value)
    if (!parsed.protocol) return 'A URL needs a scheme, like https://.'
    return ''
  } catch {
    return 'This does not look like a URL — include the scheme, like https://.'
  }
}

/**
 * One value per row: a row that carries a type, or any row but a lone blank
 * placeholder, must have a value — otherwise it is silently dropped by the
 * payload builder, which reads as the row being saved when it was not.
 */
export function rowValueError(row: { value: string; type?: string }, isOnlyRow: boolean): string {
  if (row.value.trim() !== '') return ''
  if (isOnlyRow && !row.type) return ''
  return 'Enter a value, or remove this row.'
}
