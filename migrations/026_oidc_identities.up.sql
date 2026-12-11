-- The durable link between one local account and one person at one OIDC provider
-- (spec 011). The unique (issuer, subject) pair is the match key AND the anti-takeover
-- rule: a conflicting link insert fails here, whatever the service code forgot to check.
-- There is no UPDATE path on this table by design — a link is created or refused.
CREATE TABLE IF NOT EXISTS oidc_identities (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    issuer TEXT NOT NULL,
    subject TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_oidc_identities_pair ON oidc_identities(issuer, subject);
CREATE INDEX IF NOT EXISTS idx_oidc_identities_user ON oidc_identities(user_id);
