import client from './client'
import type { TokenPair } from '@/types'

// The public configuration the sign-in page renders its SSO button from (spec 011,
// FR-028). Absent block = feature off = no button.
export interface AuthConfig {
  registration_open: boolean
  oidc?: {
    display_name: string
    allow_provisioning: boolean
  }
}

export function getAuthConfig() {
  return client.get<AuthConfig>('/auth/config')
}

export function startOidcLogin() {
  return client.post<{ auth_url: string }>('/auth/oidc/start', {})
}

export function exchangeOidcCode(code: string) {
  return client.post<TokenPair>('/auth/oidc/token', { code })
}

export function startOidcLink() {
  return client.post<{ auth_url: string }>('/auth/oidc/link', {})
}

export interface OidcIdentity {
  id: string
  issuer: string
  subject: string
  display_name: string
  created_at: string
}

export function listOidcIdentities() {
  return client.get<{ identities: OidcIdentity[] }>('/auth/oidc/identities')
}

export function unlinkOidcIdentity(id: string) {
  return client.delete(`/auth/oidc/identities/${id}`)
}

// The closed error-code set (spec 011, FR-026). The callback page maps every code to
// its message; a code outside this table renders the fallback rather than a raw string.
export const OIDC_ERROR_MESSAGES: Record<string, string> = {
  state_invalid: 'The sign-in request expired — please try again.',
  cookie_missing: 'Sign-in needs cookies for this site — enable them and try again.',
  consent_refused: 'Access was declined at the provider; nothing was shared.',
  idp_unavailable: 'The sign-in provider could not be reached — try again in a moment.',
  token_invalid: "The provider's sign-in could not be verified.",
  email_missing: 'The sign-in carried no email address — retry and allow the email scope.',
  email_unverified: 'The provider reports that email address as unverified.',
  email_taken:
    'An account with this email already exists — sign in with its password and link single sign-on in Settings.',
  bootstrap_refused: 'The first account on a fresh instance must be created locally.',
  not_linked:
    'No account is linked to this sign-in — sign in with your password and link single sign-on in Settings, or ask your administrator.',
  already_linked: 'That sign-in is already linked to another account.',
  code_invalid: 'The sign-in window closed — please start again.',
  signin_failed: 'Something went wrong on our side — please try again.',
}

export function oidcErrorMessage(code: string | null): string {
  if (!code) return OIDC_ERROR_MESSAGES.signin_failed
  return OIDC_ERROR_MESSAGES[code] ?? OIDC_ERROR_MESSAGES.signin_failed
}
