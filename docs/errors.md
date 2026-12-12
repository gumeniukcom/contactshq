# Error reference

Every error the API returns is a JSON body of one shape:

```json
{ "error": "human-readable message" }
```

The message is either a `*fiber.Error`'s own text (deliberate, caller-safe) or the fixed
string `"internal server error"` — an unexpected error is logged server-side with its
request id, and its internal text never reaches the caller. The one exception is the
CardDAV mount under `/dav/`, which does not pass through the JSON error handler and echoes
WebDAV-style status responses instead.

## HTTP statuses

| Status | Meaning | What to do |
|---|---|---|
| `400` | Invalid request body or parameters — malformed JSON, a missing field, a password shorter than 8 characters, an unknown enumeration value. | Fix the request; the message names the field. |
| `401` | No token, an expired or malformed token, wrong credentials at login, a revoked or wrong app password, or a one-time OIDC code that is invalid, expired, already used, or from another browser. | Sign in again (`POST /auth/login` or the OIDC flow). A refresh token that has expired needs a full sign-in. |
| `403` | Authenticated but not allowed: public sign-up is closed (`auth.allow_registration`), a non-admin calling `/admin/*`, provisioning refused on an empty instance, or the last-admin guard. | Use an account with the required role, or ask an administrator to create the account. |
| `404` | The resource does not exist, or it exists in another user's address book — the API does not reveal which. | Re-list the collection; the id may be stale after a sync or a delete. |
| `409` | State conflict: demoting or deleting the last administrator, unlinking the only remaining sign-in method, or linking an SSO identity that is already linked to another account. | Read the message — each conflict names its precondition; some are resolved by another administrator, some by setting a password before unlinking. |
| `412` | A conditional write lost the race: the `If-Match`/ETag you presented no longer matches the stored contact. | Re-read the contact, re-apply your edit, retry. Two concurrent writers never silently overwrite each other. |
| `413` | A body or resource above the configured limit — `server.max_body_bytes` (uploads), `server.max_import_bytes`, or `carddav.max_resource_bytes` on a `/dav` PUT. These are policy refusals; only `server.max_body_bytes` also bounds memory. | Split the upload or raise the limit in [configuration.md](configuration.md#body-limits-what-actually-bounds-memory). |
| `415` | An import or request whose Content-Type is not what the endpoint consumes (e.g. a vCard import that is not `text/vcard`). | Send the documented media type. |
| `429` | Rate limit exceeded — see the buckets in [authentication.md](authentication.md#rate-limits). | Wait out the one-minute window and retry; the body says `"too many attempts, try again later"`. |
| `500` | An unexpected server-side error. The body is the fixed `"internal server error"`; the detail is in the server log under the request id. | Check the log ([administration.md](administration.md#finding-a-request-in-the-log)); report a bug with the request id. |
| `503` | The server is not ready to serve this request: `/health` when the database is unreachable, or an OIDC start when the identity provider is unreachable. | For `/health`, the server is down — check the database. For OIDC, retry shortly; password login is unaffected. |

## Single sign-on error codes

The OIDC callback never puts internal error text in a redirect. Failure lands on
`/app/auth/callback?error=<code>` with exactly one code from this closed set:

| Code | Meaning |
|---|---|
| `state_invalid` | The state parameter did not match a live flow — a stale or forged callback. |
| `cookie_missing` | The browser did not present the flow cookie that binds it to the flow. |
| `consent_refused` | The user (or provider policy) denied the authorization request. |
| `idp_unavailable` | The identity provider could not be reached during the exchange. |
| `token_invalid` | The provider's token or ID-token failed verification — wrong audience, bad signature, foreign nonce, expired. |
| `email_missing` | Provisioning was requested but the ID-token carries no email. |
| `email_unverified` | The provider did not confirm the email address. |
| `email_taken` | The email is already used by an account that is not linked to this identity. |
| `bootstrap_refused` | A first sign-in on an instance with zero users — the first account is always local, so only local registration can mint the administrator. |
| `not_linked` | Provisioning is off and no local account is linked to this (issuer, subject). |
| `already_linked` | The identity is already linked to the signed-in account. |
| `code_invalid` | The one-time exchange code is wrong, expired, already spent, or browser-bound to another session. |
| `signin_failed` | The exchange succeeded but the session could not be created. Retry the sign-in. |

Account matching is strictly on the provider's (issuer, subject) pair — an email never
takes over an account. See [authentication.md](authentication.md#single-sign-on-oidc).
