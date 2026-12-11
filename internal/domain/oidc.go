package domain

import (
	"time"

	"github.com/uptrace/bun"
)

// OIDCIdentity is the durable link between one local account and one person at one
// OpenID Connect provider: the pair (issuer, subject) from the verified ID token. One
// pair links at most one account — the database unique constraint is the anti-takeover
// rule, and there is no UPDATE path at all: a link is created or refused, never
// re-pointed (spec 011, FR-021).
type OIDCIdentity struct {
	bun.BaseModel `bun:"table:oidc_identities,alias:oi"`

	ID        string    `bun:",pk,type:text"                               json:"id"`
	UserID    string    `bun:",notnull"                                    json:"user_id"`
	Issuer    string    `bun:",notnull"                                    json:"issuer"`
	Subject   string    `bun:",notnull"                                    json:"subject"`
	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
}

// OIDCFlowState is one sign-in or link negotiation in flight (spec 011). Its ID is the
// OAuth state token sent to the provider. The row lives through two phases:
//
//   - waiting (both purposes): code_verifier, nonce, redirect_uri and the browser-binding
//     hash are set; user_id holds the link initiator for a link flow, NULL for a login;
//   - exchange window (login only): the callback has resolved the user — exchange_code
//     holds the hash of the one-time code, user_id the resolved user, verifier and nonce
//     are blanked, expiry moves to +120 s. A link flow never reaches this phase: its row
//     is deleted at the callback.
//
// Every consumption is a conditional write whose rows-affected count is the gate —
// single-use is a property of the UPDATE/DELETE, not of intent.
type OIDCFlowState struct {
	bun.BaseModel `bun:"table:oidc_flow_states,alias:ofs"`

	ID        string    `bun:",pk,type:text"                               json:"id"`
	Purpose   string    `bun:",notnull"                                    json:"purpose"` // "login" | "link"
	Issuer    string    `bun:",notnull"                                    json:"issuer"`
	Redirect  string    `bun:"redirect_uri,notnull,default:''"             json:"redirect_uri"`
	Verifier  string    `bun:"code_verifier,notnull,default:''"            json:"-"`
	Nonce     string    `bun:",notnull,default:''"                        json:"-"`
	Binding   string    `bun:"browser_binding,notnull,default:''"          json:"-"`
	UserID    string    `bun:",nullzero"                                   json:"-"`
	ExCode    string    `bun:"exchange_code,nullzero"                      json:"-"`
	ExpiresAt time.Time `bun:",notnull"                                    json:"expires_at"`
	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
}

// Flow purposes.
const (
	OIDCPurposeLogin = "login"
	OIDCPurposeLink  = "link"
)
