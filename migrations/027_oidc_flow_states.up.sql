-- One sign-in or link negotiation in flight (spec 011). The id IS the OAuth state
-- token. Two phases share the row: "waiting" (code_verifier/nonce/redirect_uri/binding
-- set; user_id is the link initiator or NULL) and, for logins only, the 120-second
-- exchange window (exchange_code set to the one-time code's hash, user_id the resolved
-- user, verifier/nonce blanked). Consumption is always a conditional write gated on
-- rows-affected, never a read followed by a write.
--
-- exchange_code is NULL for every waiting row; the UNIQUE constraint therefore holds
-- only among live codes, which is also why no partial index is needed — both SQLite and
-- PostgreSQL allow multiple NULLs in a UNIQUE column.
CREATE TABLE IF NOT EXISTS oidc_flow_states (
    id TEXT PRIMARY KEY,
    purpose TEXT NOT NULL,
    issuer TEXT NOT NULL,
    redirect_uri TEXT NOT NULL DEFAULT '',
    code_verifier TEXT NOT NULL DEFAULT '',
    nonce TEXT NOT NULL DEFAULT '',
    browser_binding TEXT NOT NULL DEFAULT '',
    user_id TEXT,
    exchange_code TEXT UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_oidc_flow_states_expiry ON oidc_flow_states(expires_at);
