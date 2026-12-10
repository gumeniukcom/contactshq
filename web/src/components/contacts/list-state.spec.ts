import { describe, it, expect } from 'vitest'
import type { LocationQuery } from 'vue-router'
import {
  DEFAULT_LIST_STATE,
  PAGE_SIZES,
  listParamsFromState,
  listQueryFromState,
  parseListQuery,
  type ListState,
} from './list-state'

/**
 * The table kit's contract (spec 010 FR-015/FR-016): the URL is the list's
 * state, one pair serializes and parses it, and everything invalid is
 * normalised before a request is sent.
 */

describe('parseListQuery — invalid values are normalised', () => {
  it('an empty query is the first page of twenty, name-ascending, table', () => {
    expect(parseListQuery({})).toEqual(DEFAULT_LIST_STATE)
  })

  it('clamps the limit to the page sizes: the server would replace, not truncate', () => {
    expect(parseListQuery({ limit: '100' }).limit).toBe(100)
    expect(parseListQuery({ limit: '500' }).limit).toBe(20)
    expect(parseListQuery({ limit: '7' }).limit).toBe(20)
    expect(parseListQuery({ limit: 'twelve' }).limit).toBe(20)
  })

  it("accepts only the server's sort whitelist and both directions", () => {
    expect(parseListQuery({ sort: 'email:desc' })).toMatchObject({ sort: 'email', dir: 'desc' })
    expect(parseListQuery({ sort: 'created_at:desc' })).toMatchObject({
      sort: 'created_at',
      dir: 'desc',
    })
    // Phone and Tags carry no sort control because the server cannot sort them.
    expect(parseListQuery({ sort: 'phone:desc' }).sort).toBe('name')
    expect(parseListQuery({ sort: 'tags:asc' }).sort).toBe('name')
    expect(parseListQuery({ sort: 'email:up' }).dir).toBe('asc')
  })

  it('a non-integer or sub-one page becomes 1', () => {
    expect(parseListQuery({ page: '3' }).page).toBe(3)
    expect(parseListQuery({ page: '0' }).page).toBe(1)
    expect(parseListQuery({ page: '-2' }).page).toBe(1)
    expect(parseListQuery({ page: 'two' }).page).toBe(1)
  })

  it('collects repeated category params and drops empties', () => {
    expect(parseListQuery({ category: ['work', 'friends'] }).categories).toEqual(['work', 'friends'])
    expect(parseListQuery({ category: '' }).categories).toEqual([])
    expect(parseListQuery({ category: ['work', ''] }).categories).toEqual(['work'])
  })

  it('has_email/has_phone are flag params, view is table or cards', () => {
    expect(parseListQuery({ has_email: '1', view: 'cards' })).toMatchObject({
      hasEmail: true,
      view: 'cards',
    })
    expect(parseListQuery({ has_email: 'true' }).hasEmail).toBe(false)
    expect(parseListQuery({ view: 'grid' }).view).toBe('table')
  })
})

describe('listQueryFromState — defaults are omitted', () => {
  it('the default state serialises to an empty query', () => {
    expect(listQueryFromState(DEFAULT_LIST_STATE)).toEqual({})
  })

  it('sort serialises as <column>:<dir> and only when it differs from the default', () => {
    expect(listQueryFromState({ ...DEFAULT_LIST_STATE, sort: 'name', dir: 'desc' })).toEqual({
      sort: 'name:desc',
    })
    expect(listQueryFromState({ ...DEFAULT_LIST_STATE, sort: 'updated_at' })).toEqual({
      sort: 'updated_at:asc',
    })
  })

  it('categories serialise as repeated params', () => {
    const query = listQueryFromState({ ...DEFAULT_LIST_STATE, categories: ['a', 'b'] })
    expect(query).toEqual({ category: ['a', 'b'] })
  })
})

describe('the URL round-trip', () => {
  it('every state survives parse → serialise → parse unchanged', () => {
    const states: ListState[] = [
      DEFAULT_LIST_STATE,
      { ...DEFAULT_LIST_STATE, q: 'jane', page: 4 },
      { ...DEFAULT_LIST_STATE, limit: 100, sort: 'updated_at', dir: 'desc' },
      { ...DEFAULT_LIST_STATE, categories: ['work', 'friends'], org: 'Acme', hasPhone: true },
      { ...DEFAULT_LIST_STATE, view: 'cards', page: 12, q: 'doe' },
    ]
    for (const state of states) {
      expect(parseListQuery(listQueryFromState(state) as LocationQuery)).toEqual(state)
    }
  })

  it('an invalid URL is normalised and the normalised form re-serialises stably', () => {
    const parsed = parseListQuery({ limit: '500', sort: 'phone:desc', page: 'x', view: 'grid' })
    expect(parsed).toEqual(DEFAULT_LIST_STATE)
    expect(listQueryFromState(parsed)).toEqual({})
  })
})

describe('listParamsFromState — the request the endpoint wants', () => {
  it('offset derives from page and limit, and the category filter is comma-joined', () => {
    expect(
      listParamsFromState({ ...DEFAULT_LIST_STATE, page: 3, limit: 50, categories: ['a', 'b'] }),
    ).toEqual({
      limit: 50,
      offset: 100,
      sort_by: 'name',
      sort_dir: 'asc',
      category: 'a,b',
    })
  })

  it('empty optional filters are simply absent', () => {
    const params = listParamsFromState(DEFAULT_LIST_STATE)
    expect(params.category).toBeUndefined()
    expect(params.org).toBeUndefined()
    expect(params.has_email).toBeUndefined()
    expect(params.has_phone).toBeUndefined()
    expect(params.q).toBeUndefined()
  })

  it('the limit sent is always one of the page sizes', () => {
    for (const limit of PAGE_SIZES) {
      expect(listParamsFromState({ ...DEFAULT_LIST_STATE, limit }).limit).toBe(limit)
    }
  })
})
