# Quickstart: OpenID Connect Sign-In validation (Phase 1)

How to prove the feature works end-to-end, two ways: against a real Pocket-ID (the
operator path) and against the test stub (the developer path). Neither needs real
contacts data. The routes, payloads and error codes are specified in
[contracts/api.md](../contracts/api.md); the tables and lifecycle in
[data-model.md](../data-model.md).

## Path A — against a real Pocket-ID

**Prerequisites**: Docker; the ContactsHQ binary or `make run`; 10 minutes.

1. **Start Pocket-ID** (compose or plain):

   ```bash
   docker run -d --name pocket-id -p 3000:8080 docker.io/pocket-id/pocket-id:latest
   ```

   Create the admin account as its UI instructs, then add a user (or reuse the admin) and
   a passkey for them.

2. **Create the client** in Pocket-ID: Administration → Clients → Add client.
   - Name: `ContactsHQ`
   - Type: **Confidential** (ContactsHQ keeps a secret server-side)
   - Callback URL: `http://localhost:8080/api/v1/auth/oidc/callback` (adjust host/port)
   - Access: allow the group your user belongs to
   - Copy the **Client ID**, the **one-time Client secret**, and the **Discovery URL**.

3. **Arm ContactsHQ** (config.yaml or env):

   ```bash
   export CHQ_AUTH_JWT_SECRET=0123456789abcdef0123456789abcdef   # 32+ chars
   export CHQ_OIDC_ISSUER=http://localhost:3000
   export CHQ_OIDC_CLIENT_ID=<from Pocket-ID>
   export CHQ_OIDC_CLIENT_SECRET=<from Pocket-ID>
   export CHQ_OIDC_ALLOW_PROVISIONING=true
   ./contactshq
   ```

   (A LAN `http://` issuer needs `CHQ_OIDC_ALLOW_INSECURE_ENDPOINT=true`; a self-signed
   `https://` issuer needs `CHQ_OIDC_SKIP_TLS_VERIFY=true`.)

   Expect the startup log: `oidc sign-in enabled (issuer=…, provisioning=true)`.

4. **Bootstrap locally** (the empty-instance rule, FR-017): register the first account
   through the UI — the very first account must be local. This account is the admin.

5. **Link SSO** (Story 3): sign in with the local account → Settings → Single sign-on →
   Connect → passkey at Pocket-ID → back at `/app/settings/sso?linked=true`. The page
   now lists the identity.

6. **Sign in with SSO** (Story 1): sign out, press "Sign in with Pocket ID", passkey,
   land in contacts. Check DevTools: no token ever appears in a URL; localStorage holds
   the pair only after the exchange POST.

7. **Provision someone** (Story 2): in Pocket-ID, let a second user into the client's
   group; have them press the SSO button from a private window. Expect: a new account
   (role `user`, no password), their "Contacts" address book exists, and a password
   login attempt answers 401.

8. **Watch the guards fire** (the part worth doing on purpose):
   - disable `CHQ_OIDC_ALLOW_PROVISIONING`, restart, have a third Pocket-ID user try →
     the `not_linked` page with both remedies;
   - sign in, wait 2+ minutes on the callback page before it exchanges → `code_invalid`;
   - copy the callback URL and open it in another browser → the exchange fails
     (`cookie_missing`-class refusal — the browser-binding working);
   - as a passwordless user, try to unlink the single identity → 409 with the
     set-a-password guidance; set the password in Settings (no current-password field),
     unlink again → 204.

## Path B — against the test stub (developer, no Docker)

The stub provider (`oidc_provider_stub_test.go`, described in
[research.md](../research.md) D6) is the same protocol surface with controllable claims.

```bash
# from the repo root
go test ./internal/service/    -run OIDC   -v   # flow, verification, provisioning, linking
go test ./internal/handler/    -run OIDC   -v   # routes over the real router, cookies included
go test ./internal/repository/ -run TestPostgres    # migrations on PostgreSQL (CI-only locally)
go test ./internal/speckit/                        # the spec gate
```

The handler suite walks the exact browser-less round trip: POST start (collect cookie) →
the stub's authorize → GET our callback with its redirect → POST the exchange re-presenting
the cookie → assert the login-shaped pair → assert the pair works on a protected route.
Negative cases drive the same loop with the stub configured to issue a foreign nonce, a
wrong audience, an expired token, or no email claim.

Frontend:

```bash
cd web && npm run test   # api/oidc.spec.ts, callback view, LoginView button rendering
```

Manual browser walk of stage 2 uses Path A's steps 5–8 (Pocket-ID or any other provider
at hand — the flow is provider-agnostic by design).

## Exit condition (both paths)

Stories 1–5 of spec 011 walkable; SC-001 through SC-006 hold: one round-trip sign-in,
three-value setup, zero regression on password paths, no admin via OIDC, every failure
named on a page, every replay inert.
