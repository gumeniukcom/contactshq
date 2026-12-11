# Data Model: OpenID Connect Sign-In (Phase 1)

Two tables. One is durable (the identity link); one is transient (the flow). Both follow
the repo's conventions: TEXT primary keys, `bun.BaseModel`, `ON DELETE CASCADE` for
user-owned data, timestamps on every row. Migration numbers are placeholders — assigned
at merge time.

## `oidc_identities` — the durable link

One row = "this local account is this person at this issuer". The pair (issuer, subject)
is globally unique: one provider identity can be linked to at most one account, ever,
for the instance's lifetime.

| Column | Type | Constraints | Meaning |
|---|---|---|---|
| `id` | TEXT | PRIMARY KEY | UUID, minted at link time |
| `user_id` | TEXT | NOT NULL, REFERENCES users(id) ON DELETE CASCADE | the owning local account |
| `issuer` | TEXT | NOT NULL | the **exact configured issuer URL** the ID token's `iss` was verified against |
| `subject` | TEXT | NOT NULL | the issuer's stable identifier for the person (`sub`) |
| `created_at` | TIMESTAMPTZ | NOT NULL | link time |

**Indexes and constraints**:

- `UNIQUE (issuer, subject)` — the match key and the anti-takeover rule in one
  constraint: a conflicting link insert fails at the database, whatever the service code
  forgot to check. The service turns the constraint violation into the
  `already_linked` error code.
- `INDEX (user_id)` — the settings page lists an account's identities.

**Lifecycle**: created by a link callback or by provisioning; deleted by unlink or by
user deletion (cascade). Nothing ever updates `user_id` — a link is created or refused,
never re-pointed (spec FR-021; this table has no UPDATE path at all).

**Domain entity** (`internal/domain/oidc.go`):

```go
type OIDCIdentity struct {
    bun.BaseModel `bun:"table:oidc_identities,alias:oi"`
    ID        string    `bun:",pk,type:text"`
    UserID    string    `bun:",notnull"    json:"user_id"`
    Issuer    string    `bun:",notnull"    json:"issuer"`
    Subject   string    `bun:",notnull"    json:"subject"`
    CreatedAt time.Time `bun:",notnull"   json:"created_at"`
}
```

Serialised fully (no secrets exist in this entity — `issuer` and `subject` are the
identity's public coordinates; the API response adds the provider display name from
config, not from the row).

## `oidc_flow_states` — the transient negotiation

One row = one sign-in or link attempt in flight. Its id **is** the OAuth `state` token.
The row lives through two phases:

- **Phase 1 — waiting for the provider** (both purposes): carries the PKCE verifier, the
  nonce, the resolved redirect URI and the browser-binding hash; expires after 10
  minutes.
- **Phase 2 — the exchange window** (login only): the callback has resolved the user; the
  row is rewritten in place — `exchange_code` set (hash of the one-time code),
  `user_id` set to the resolved user, `code_verifier`/`nonce` blanked, `expires_at`
  moved to +120 seconds. The link purpose has no phase 2: the row is deleted at the
  callback.

| Column | Type | Constraints | Meaning |
|---|---|---|---|
| `id` | TEXT | PRIMARY KEY | the state token: ≥122-bit random, base64url — phase 1 only |
| `purpose` | TEXT | NOT NULL | `login` \| `link` |
| `issuer` | TEXT | NOT NULL | the issuer this flow was started with |
| `redirect_uri` | TEXT | NOT NULL | the resolved callback URL, replayed verbatim at exchange (D5) |
| `code_verifier` | TEXT | NOT NULL, default '' | PKCE S256 verifier; blanked in phase 2 |
| `nonce` | TEXT | NOT NULL, default '' | the nonce our constant-time check compares against; blanked in phase 2 |
| `browser_binding` | TEXT | NOT NULL, default '' | SHA-256 hex of the flow cookie value |
| `user_id` | TEXT | NULL | link purpose: the initiator; login phase 2: the resolved user |
| `exchange_code` | TEXT | NULL, UNIQUE | SHA-256 hex of the one-time code; UNIQUE allows many NULLs on both drivers |
| `expires_at` | TIMESTAMPTZ | NOT NULL | 10 min from start; 120 s from the phase-2 rewrite |
| `created_at` | TIMESTAMPTZ | NOT NULL | |

The phase transition is the conditional write of D4 (login):
`UPDATE … SET exchange_code=?, user_id=?, code_verifier='', nonce='', expires_at=now()+120s
WHERE id=? AND exchange_code IS NULL` — the `WHERE … IS NULL` clause is what makes the
state single-use; rows-affected 0 means replay.

**Purge**: every start deletes `WHERE expires_at < now()`; the callback and the
exchange delete their row outright when done. No cron, no background job — the table's
steady state is bounded by the rate limits (at 10 starts/min/IP the expired backlog
before the next purge is minutes of rows).

**Repository interface** (added to `internal/repository/interfaces.go`, 008's file):

```go
type OIDCIdentityRepository interface {
    Create(ctx context.Context, identity *domain.OIDCIdentity) error
    GetByIssuerSubject(ctx context.Context, issuer, subject string) (*domain.OIDCIdentity, error)
    ListByUser(ctx context.Context, userID string) ([]domain.OIDCIdentity, error)
    Delete(ctx context.Context, id, userID string) error // own-row check in the WHERE
}

type OIDCFlowStateRepository interface {
    Create(ctx context.Context, state *domain.OIDCFlowState) error
    Get(ctx context.Context, id string) (*domain.OIDCFlowState, error) // SELECT by state id
    GetByExchangeCode(ctx context.Context, codeHash string) (*domain.OIDCFlowState, error)
    TransitionToExchange(ctx context.Context, id, codeHash string, userID string, expiresAt time.Time) (bool, error)
    DeleteCAS(ctx context.Context, id, codeVerifier string) (bool, error) // link-flow gate
    DeleteByExchangeCode(ctx context.Context, codeHash string) (bool, error)
    PurgeExpired(ctx context.Context, now time.Time) error
}
```

Every `bool` return is rows-affected converted to won/lost — the conditional-write
contract of D4; the service never inspects rows directly.

**Entity** (`internal/domain/oidc.go`): mirrors the table; `PasswordHash`-style JSON
hiding is unnecessary — the flow entity is never serialised to a client at all.

## Validation rules (from the spec's FRs, enforced at the boundaries)

- Issuer: config-time URL validation (scheme/host, no userinfo/query/fragment); at
  runtime the discovery document's `issuer` must equal the configured one exactly
  (go-oidc's `IssuerMismatchError` → the flow fails closed).
- `sub` must be non-empty on a verified ID token, else `token_invalid`.
- Provisioning email: trim + lower at the boundary (D7); required; `email_verified`
  present-and-false refused; uniqueness via `GetByEmail`.
- State, verifier, nonce, exchange code, cookie value: all ≥122-bit random from
  `crypto/rand`, base64url/hex — never derived from each other or from the user.
- The one-time code is stored hashed (SHA-256); the cookie value is stored hashed
  (SHA-256); comparisons are constant-time (`crypto/subtle`).

## State transitions (one diagram, no magic)

```text
        start (login)                    start (link, JWT)
             │                                  │
             ▼                                  ▼
   [phase 1: waiting, 10 min]         [phase 1: waiting, 10 min, user_id set]
        │ callback                        │ callback
        │ exchange+verify OK              │ exchange+verify OK
        │ CAS: WHERE exchange_code        │ CAS-DELETE: WHERE code_verifier=?
        │ IS NULL → win/lose              │ → win/lose
        ▼                                  │
   [phase 2: exchange window,            ▼
    120 s, user_id resolved,            (row gone; identity row
    exchange_code hash set)              created or refused)
        │ POST /token + cookie
        │ DELETE WHERE exchange_code=?
        │ → win/lose
        ▼
   (row gone; pair minted
    through the login mint point)
```

Any failure at any arrow leaves no phase 2, no identity, no session — and the row either
deleted (used) or expiring (abandoned), never reusable.
