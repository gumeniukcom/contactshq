import { describe, it, expect } from 'vitest'
import { emailShapeError, rowValueError, urlShapeError } from './form-rules'

/**
 * FR-022's named rules, checked on blur: email shape, URL shape, one value per
 * row. Field-level errors are client-side only — these never leave the page.
 */
describe('emailShapeError', () => {
  it('accepts a plain address and stays quiet for empty values', () => {
    expect(emailShapeError('jane@example.com')).toBe('')
    expect(emailShapeError('')).toBe('')
  })

  it('refuses malformed addresses and addresses with spaces', () => {
    expect(emailShapeError('jane@example')).not.toBe('')
    expect(emailShapeError('example.com')).not.toBe('')
    expect(emailShapeError('jane doe@example.com')).not.toBe('')
  })
})

describe('urlShapeError', () => {
  it('accepts any scheme the URL parser accepts', () => {
    expect(urlShapeError('https://example.com')).toBe('')
    expect(urlShapeError('http://example.com/page')).toBe('')
    expect(urlShapeError('skype:jane.doe')).toBe('')
  })

  it('refuses bare domains and empty-ish values', () => {
    expect(urlShapeError('example.com')).not.toBe('')
    expect(urlShapeError('http://')).not.toBe('')
    expect(urlShapeError('')).toBe('')
  })
})

describe('rowValueError — one value per row', () => {
  it('a lone blank row without a type is the fresh form, not an error', () => {
    expect(rowValueError({ value: '', type: '' }, true)).toBe('')
  })

  it('a row that carries a type needs a value', () => {
    expect(rowValueError({ value: '', type: 'work' }, true)).not.toBe('')
  })

  it('any row but a lone placeholder needs a value', () => {
    expect(rowValueError({ value: '', type: '' }, false)).not.toBe('')
    expect(rowValueError({ value: 'x', type: '' }, false)).toBe('')
  })
})
