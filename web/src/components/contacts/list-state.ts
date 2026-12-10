import type { LocationQuery, LocationQueryRaw } from 'vue-router'

/**
 * The contacts list's state, serialized and parsed by this one pair (spec 010
 * FR-015/FR-016). The URL is the state: mutations go through `router.replace`
 * (only opening a row pushes), one watcher derives the request from the query,
 * and everything invalid is normalised here rather than at the server.
 */

export const PAGE_SIZES = [20, 50, 100] as const
export type PageSize = (typeof PAGE_SIZES)[number]

// The server's sort whitelist. Phone and Tags carry no sort control because the
// server cannot sort by them.
export const SORTABLE_COLUMNS = ['name', 'email', 'org', 'created_at', 'updated_at'] as const
export type SortColumn = (typeof SORTABLE_COLUMNS)[number]

export type ListView = 'table' | 'cards'

export interface ListState {
  q: string
  page: number
  limit: PageSize
  sort: SortColumn
  dir: 'asc' | 'desc'
  categories: string[]
  org: string
  hasEmail: boolean
  hasPhone: boolean
  view: ListView
}

export const DEFAULT_LIST_STATE: ListState = {
  q: '',
  page: 1,
  limit: 20,
  sort: 'name',
  dir: 'asc',
  categories: [],
  org: '',
  hasEmail: false,
  hasPhone: false,
  view: 'table',
}

function one(query: LocationQuery, key: string): string {
  const value = query[key]
  return (Array.isArray(value) ? value[0] : value) ?? ''
}

/**
 * Parses and normalises. A `limit` outside the page sizes becomes the default —
 * the server replaces an oversized limit with its own default rather than
 * truncating, so the kit clamps before sending. An unknown sort, page or view
 * falls back the same way, and the caller rewrites the URL with the normalised
 * form.
 */
export function parseListQuery(query: LocationQuery): ListState {
  const rawLimit = Number(one(query, 'limit'))
  const limit = (PAGE_SIZES as readonly number[]).includes(rawLimit)
    ? (rawLimit as PageSize)
    : DEFAULT_LIST_STATE.limit

  const rawPage = Number(one(query, 'page'))
  const page = Number.isInteger(rawPage) && rawPage >= 1 ? rawPage : 1

  const rawSort = one(query, 'sort')
  const [rawColumn, rawDir] = rawSort.split(':')
  const validColumn = (SORTABLE_COLUMNS as readonly string[]).includes(rawColumn)
  // An unknown column invalidates the whole sort param, direction included.
  const sort = validColumn ? (rawColumn as SortColumn) : DEFAULT_LIST_STATE.sort
  const dir = validColumn && rawDir === 'desc' ? 'desc' : 'asc'

  const rawView = one(query, 'view')
  const view: ListView = rawView === 'cards' ? 'cards' : 'table'

  const rawCategories = query['category']
  const categories = (Array.isArray(rawCategories) ? rawCategories : [rawCategories]).filter(
    (c): c is string => typeof c === 'string' && c.length > 0,
  )

  const hasEmail = one(query, 'has_email') === '1'
  const hasPhone = one(query, 'has_phone') === '1'

  return {
    q: one(query, 'q'),
    page,
    limit,
    sort,
    dir,
    categories,
    org: one(query, 'org'),
    hasEmail,
    hasPhone,
    view,
  }
}

/**
 * Serialises, omitting every default so the URL stays readable: `/contacts`
 * alone is the first page of twenty, name-ascending, in a table.
 */
export function listQueryFromState(state: ListState): LocationQueryRaw {
  const query: LocationQueryRaw = {}
  if (state.q) query['q'] = state.q
  if (state.page !== 1) query['page'] = String(state.page)
  if (state.limit !== DEFAULT_LIST_STATE.limit) query['limit'] = String(state.limit)
  if (state.sort !== DEFAULT_LIST_STATE.sort || state.dir !== DEFAULT_LIST_STATE.dir) {
    query['sort'] = `${state.sort}:${state.dir}`
  }
  if (state.categories.length > 0) query['category'] = state.categories
  if (state.org) query['org'] = state.org
  if (state.hasEmail) query['has_email'] = '1'
  if (state.hasPhone) query['has_phone'] = '1'
  if (state.view !== DEFAULT_LIST_STATE.view) query['view'] = state.view
  return query
}

/** The request parameters the endpoint wants, from the normalised state. */
export function listParamsFromState(state: ListState): {
  limit: number
  offset: number
  q?: string
  sort_by: string
  sort_dir: string
  category?: string
  org?: string
  has_email?: string
  has_phone?: string
} {
  return {
    limit: state.limit,
    offset: (state.page - 1) * state.limit,
    q: state.q || undefined,
    sort_by: state.sort,
    sort_dir: state.dir,
    // Comma-joined, because that is what the server splits.
    category: state.categories.length > 0 ? state.categories.join(',') : undefined,
    org: state.org || undefined,
    has_email: state.hasEmail ? 'true' : undefined,
    has_phone: state.hasPhone ? 'true' : undefined,
  }
}
