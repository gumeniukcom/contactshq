export interface User {
  id: string
  email: string
  display_name: string
  role: string
  // Computed at load: an empty hash means a provisioned account with no password
  // (spec 011). The password page offers "set" rather than "change" when false.
  has_password: boolean
  created_at: string
  updated_at: string
}

export interface AppPassword {
  id: string
  user_id: string
  label: string
  last_used_at: string | null
  created_at: string
}

// ── Child record types (returned when relations are loaded) ─────────────────

export interface ContactEmail {
  id: string
  contact_id: string
  value: string
  type: string
  pref: number
  label: string
}

export interface ContactPhone {
  id: string
  contact_id: string
  value: string
  type: string
  pref: number
  label: string
}

export interface ContactAddress {
  id: string
  contact_id: string
  type: string
  pref: number
  label: string
  po_box: string
  extended: string
  street: string
  city: string
  region: string
  postal_code: string
  country: string
}

export interface ContactURL {
  id: string
  contact_id: string
  value: string
  type: string
  pref: number
}

export interface ContactIM {
  id: string
  contact_id: string
  value: string
  type: string
  pref: number
}

export interface ContactCategory {
  id: string
  contact_id: string
  value: string
}

export interface ContactDate {
  id: string
  contact_id: string
  kind: string
  value: string
  label: string
}

// ── Main Contact entity ─────────────────────────────────────────────────────

export interface Contact {
  id: string
  user_id: string
  address_book_id: string
  uid: string
  // Name
  first_name: string
  last_name: string
  middle_name: string
  name_prefix: string
  name_suffix: string
  nickname: string
  // Primary denormalised values (fast display)
  email: string
  phone: string
  // Organisation
  org: string
  department: string
  title: string
  role: string
  // Personal
  note: string
  bday: string
  anniversary: string
  gender: string
  tz: string
  geo: string
  photo_uri: string
  etag: string
  created_at: string
  updated_at: string
  // Relations — loaded on GetByID / List; absent on Search results
  emails?: ContactEmail[]
  phones?: ContactPhone[]
  addresses?: ContactAddress[]
  urls?: ContactURL[]
  ims?: ContactIM[]
  categories?: ContactCategory[]
  dates?: ContactDate[]
}

// ── Form data model (used by ContactForm.vue) ───────────────────────────────

export interface ContactFormField {
  value: string
  type: string
  /**
   * Carried through the form untouched. No input renders either, but `fields` is a full
   * replacement of the managed vCard properties: dropping them here made every save rewrite
   * PREF onto the first row, so a contact whose preferred address was its second one lost that
   * on the first edit — and pushed the loss out on the next sync.
   */
  pref?: number
  label?: string
}

export interface ContactFormAddress {
  street: string
  city: string
  region: string
  postal_code: string
  country: string
  type: string
}

export interface ContactFormData {
  uid?: string
  first_name: string
  last_name: string
  middle_name: string
  name_prefix: string
  name_suffix: string
  nickname: string
  org: string
  department: string
  title: string
  role: string
  note: string
  bday: string
  anniversary: string
  gender: string
  tz: string
  /**
   * Carried through the form without a control of its own: GEO is a managed vCard
   * property, so a payload that omits it clears the stored value. Read from the contact
   * and posted back unchanged. Do not drop it when refactoring the payload.
   */
  geo: string
  emails: ContactFormField[]
  phones: ContactFormField[]
  urls: ContactFormField[]
  ims: ContactFormField[]
  addresses: ContactFormAddress[]
  categories: string[]
}

// ── API input types ─────────────────────────────────────────────────────────

/**
 * The structured contact the server merges into the stored vCard. Properties the form
 * does not model (photos, X- extensions) are preserved server-side.
 */
export interface ContactFieldsPayload {
  first_name: string
  last_name: string
  middle_name: string
  name_prefix: string
  name_suffix: string
  nickname: string
  org: string
  department: string
  title: string
  role: string
  note: string
  gender: string
  tz: string
  /** Round-tripped, not edited — see ContactFormData.geo. */
  geo: string
  bday: string
  anniversary: string
  emails: { value: string; type: string; pref?: number; label?: string }[]
  phones: { value: string; type: string; pref?: number; label?: string }[]
  urls: { value: string; type: string; pref?: number; label?: string }[]
  ims: { value: string; type: string; pref?: number; label?: string }[]
  addresses: {
    type: string
    street: string
    city: string
    region: string
    postal_code: string
    country: string
  }[]
  categories: string[]
}

export interface CreateContactInput {
  first_name: string
  last_name: string
  email: string
  phone: string
  org: string
  title: string
  note: string
  vcard_data?: string
  fields?: ContactFieldsPayload
}

export interface TokenPair {
  access_token: string
  refresh_token: string
}

export interface LoginInput {
  email: string
  password: string
}

export interface RegisterInput {
  email: string
  password: string
  display_name: string
}

export interface SyncRun {
  id: string
  user_id: string
  pipeline_id?: string
  provider_type: string
  status: 'running' | 'completed' | 'failed'
  created_count: number
  updated_count: number
  deleted_count: number
  error_count: number
  error_message?: string
  started_at: string
  finished_at?: string
}

export interface Pipeline {
  id: string
  user_id: string
  name: string
  enabled: boolean
  schedule: string
  steps: PipelineStep[]
  created_at: string
  updated_at: string
}

// A step always pairs one external provider (source) with the internal address book
// (dest). Direction says which way contacts move between them.
export type SyncDirection = 'import' | 'export' | 'two_way'

export interface PipelineStep {
  source_type: string
  dest_type: string
  conflict_mode: 'source_wins' | 'dest_wins' | 'skip' | 'auto' | 'manual'
  direction: SyncDirection
  source_config?: string
  dest_config?: string
}

/** A merge is not a status a pair can hold: deleting the loser cascades the pair row away. */
export type DuplicateStatus = 'pending' | 'dismissed'

/** What the list filter may ask for. 'all' is the explicit "every status". */
export type DuplicateStatusFilter = DuplicateStatus | 'all'

/**
 * Why the detector paired two contacts.
 *
 * Older rows hold a bare string[] (`["email_match"]`); rows written from task 4.5 onwards
 * carry the matched value too, because "Same email: a@b.c" cannot be reconstructed on the
 * client once a contact has more than one address. Readers must accept both.
 */
export interface MatchReason {
  code: string
  value?: string
}

export interface PotentialDuplicate {
  id: string
  user_id: string
  contact_a_id: string
  contact_b_id: string
  score: number
  /** JSON-encoded MatchReason[] or, on older rows, string[]. Parse with utils/duplicates. */
  match_reasons: string
  status: DuplicateStatus
  created_at: string
  contact_a?: Contact
  contact_b?: Contact
  /** Everything B holds is already on A, so keeping A loses nothing. From the list query. */
  b_subset_of_a?: boolean
  a_subset_of_b?: boolean
}

/**
 * One value offered as a merge choice. Ids are content hashes minted by the server; the
 * client selects by id and never computes one.
 */
export interface ValueCandidate {
  id: string
  property: string
  value: string
  params?: Record<string, string>
  /** 'both' when the identical value appears on each card. */
  side: 'winner' | 'loser' | 'both'
}

/** vCard property name → ids of the values to keep. */
export type MergeSelection = Record<string, string[]>

export interface MergeInput {
  winner_id: string
  loser_id: string
  /** Whole-property form, used by the quick "keep this one" buttons. */
  resolution?: Record<string, string>
  /** Per-value form, used by the merge screen. Takes precedence when present. */
  selection?: MergeSelection
  dup_id?: string
}

export interface FieldDiff {
  field: string
  base: string
  local: string
  remote: string
}

export interface SyncConflict {
  id: string
  user_id: string
  provider_type: string
  remote_id: string
  local_contact_id: string
  base_vcard: string
  local_vcard: string
  remote_vcard: string
  field_diffs: string // JSON-encoded FieldDiff[]
  status: 'pending' | 'resolved' | 'dismissed'
  resolution: string
  resolved_vcard: string
  created_at: string
  resolved_at?: string
}

export interface CreatePipelineInput {
  name: string
  enabled: boolean
  schedule: string
  steps: PipelineStep[]
}

export interface BackupInfo {
  id: string
  filename: string
  size: number
  created_at: string
}

/** One recorded attempt to create a backup. */
export interface BackupRun {
  id: string
  user_id: string
  trigger: 'manual' | 'scheduled' | 'catchup'
  status: 'running' | 'completed' | 'failed' | 'interrupted'
  filename?: string
  size_bytes: number
  contact_count: number
  compressed: boolean
  error_message?: string
  started_at: string
  finished_at?: string
}

export interface BackupStatus {
  last_success: BackupRun | null
  last_run: BackupRun | null
  next_run: string | null
}

export interface BackupSettings {
  schedule: string
  retention: number
  enabled: boolean
  compress: boolean
}

export interface RestoreResult {
  imported: number
  skipped: number
  errors: number
}

export interface ImportResult {
  imported: number
  skipped: number
  // The server sends a count, not a list: every rejected card increments it, and the
  // import screen used to declare an array here — the error count was dead code and a
  // partly failed import rendered as a clean run.
  errors: number
}

export interface SyncProvider {
  id: string
  provider_type: string
  name: string
  endpoint: string
  connected: boolean
  last_sync_at?: string
  last_error: string
  created_at: string
}

// Credential is a stored connection profile (same table as SyncProvider, cleaner name).
export interface Credential {
  id: string
  provider_type: string
  name: string
  endpoint: string
  username: string
  skip_tls_verify: boolean
  connected: boolean
  last_sync_at?: string
  last_error: string
  created_at: string
  updated_at: string
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  per_page: number
}

export interface ChangePasswordInput {
  old_password: string
  new_password: string
}

export interface UpdateProfileInput {
  display_name: string
  email: string
}

export interface UpdateRoleInput {
  role: string
}

export interface DedupSettings {
  schedule: string
  enabled: boolean
}
