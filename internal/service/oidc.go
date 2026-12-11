package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gumeniukcom/contactshq/internal/config"
	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// The closed error-code set (spec 011, FR-026). Internal error text never reaches a
// redirect; the handler maps a FlowError's Code to one of these and logs the cause.
const (
	ErrCodeStateInvalid    = "state_invalid"
	ErrCodeCookieMissing   = "cookie_missing"
	ErrCodeConsentRefused  = "consent_refused"
	ErrCodeIDPUnavailable  = "idp_unavailable"
	ErrCodeTokenInvalid    = "token_invalid"
	ErrCodeEmailMissing    = "email_missing"
	ErrCodeEmailUnverified = "email_unverified"
	ErrCodeEmailTaken      = "email_taken"
	ErrCodeBootstrap       = "bootstrap_refused"
	ErrCodeNotLinked       = "not_linked"
	ErrCodeAlreadyLinked   = "already_linked"
	ErrCodeCodeInvalid     = "code_invalid"
	ErrCodeSignInFailed    = "signin_failed"
)

// FlowError carries one code from the closed set. It is the only sign-in failure a
// redirect ever shows; the Cause is for the log. Purpose names the flow that failed
// ("login" or "link") so the handler can send the error to the right SPA page; empty
// means the purpose was never learned (the state itself was unknown).
type FlowError struct {
	Code    string
	Cause   error
	Purpose string
}

func (e *FlowError) Error() string {
	if e.Cause != nil {
		return "oidc flow: " + e.Code + ": " + e.Cause.Error()
	}
	return "oidc flow: " + e.Code
}

func (e *FlowError) Unwrap() error { return e.Cause }

func flowErr(code string, cause error) *FlowError {
	return &FlowError{Code: code, Cause: cause}
}

func flowErrP(purpose, code string, cause error) *FlowError {
	return &FlowError{Code: code, Cause: cause, Purpose: purpose}
}

// ErrProviderUnavailable is the start route's failure: discovery did not complete. It
// answers 503 — every other route stays unaffected (spec 011, FR-006).
var ErrProviderUnavailable = fmt.Errorf("identity provider unreachable")

const (
	oidcHTTPTimeout      = 5 * time.Second
	oidcFlowTTL          = 10 * time.Minute
	oidcExchangeTTL      = 120 * time.Second
	oidcRandomBytes      = 32 // 256 bits ≥ the spec's 122-bit floor
	oidcCookieMaxAgeSecs = 600
)

// OIDCService signs users in through one OpenID Connect provider (spec 011). Authorization
// Code + PKCE S256, identity matched strictly on (issuer, subject), the browser bound to
// the flow by a cookie, and the SPA handed a one-time exchange code — never a token.
type OIDCService struct {
	cfg      config.OIDCConfig
	auth     *AuthService
	userRepo repository.UserRepository
	idRepo   repository.OIDCIdentityRepository
	flowRepo repository.OIDCFlowStateRepository

	httpClient *http.Client

	providerMu   sync.Mutex
	oidcProvider *oidc.Provider
}

// NewOIDCService constructs the service. The caller (main) nil-gates it on
// config.OIDCConfig.Armed() exactly the way the Google sync service is gated.
func NewOIDCService(
	cfg config.OIDCConfig,
	auth *AuthService,
	userRepo repository.UserRepository,
	idRepo repository.OIDCIdentityRepository,
	flowRepo repository.OIDCFlowStateRepository,
) *OIDCService {
	transport := http.DefaultTransport
	if cfg.SkipTLSVerify {
		transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // user-opted in, mirrors the sync credential's accepted risk
		}
	}
	return &OIDCService{
		cfg:      cfg,
		auth:     auth,
		userRepo: userRepo,
		idRepo:   idRepo,
		flowRepo: flowRepo,
		httpClient: &http.Client{
			Timeout:   oidcHTTPTimeout,
			Transport: transport,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return fmt.Errorf("stopped after 3 redirects")
				}
				if len(via) > 0 && !strings.EqualFold(req.URL.Host, via[0].URL.Host) {
					return fmt.Errorf("%s tried to send us to %s", via[0].URL.Host, req.URL.Host)
				}
				return nil
			},
		},
	}
}

// PublicConfig is the /auth/config block: display name and provisioning state, nothing
// else — no issuer URL, no client ID (spec 011, FR-028).
type OIDCPublicConfig struct {
	DisplayName      string `json:"display_name"`
	AllowProvision   bool   `json:"allow_provisioning"`
}

func (s *OIDCService) PublicConfig() OIDCPublicConfig {
	return OIDCPublicConfig{DisplayName: s.cfg.DisplayName, AllowProvision: s.cfg.AllowProvisioning}
}

// CookieMaxAge is the flow cookie's lifetime in seconds — the handler sets the cookie,
// the service owns the number.
func (s *OIDCService) CookieMaxAge() int { return oidcCookieMaxAgeSecs }

// provider runs discovery lazily and caches the result for the process (spec 011,
// FR-006). The single context line wires our bounded client into discovery AND the key
// set — go-oidc stores the client from the context and attaches it to the lazily-created
// remote key set, so without ClientContext the JWKS fetches would fall back to
// http.DefaultClient with no timeout.
func (s *OIDCService) provider(ctx context.Context) (*oidc.Provider, error) {
	s.providerMu.Lock()
	defer s.providerMu.Unlock()
	if s.oidcProvider != nil {
		return s.oidcProvider, nil
	}
	p, err := oidc.NewProvider(oidc.ClientContext(ctx, s.httpClient), s.cfg.Issuer)
	if err != nil {
		// Not cached: the next start retries. Retrying per request is bounded by the
		// start route's rate limit, and an outage must not become permanent.
		return nil, fmt.Errorf("%w: discovery against %s failed: %v", ErrProviderUnavailable, s.cfg.Issuer, err)
	}
	s.oidcProvider = p
	return p, nil
}

func (s *OIDCService) oauth2Config(p *oidc.Provider, redirectURI string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     s.cfg.ClientID,
		ClientSecret: s.cfg.ClientSecret,
		Endpoint:     p.Endpoint(),
		RedirectURL:  redirectURI,
		Scopes:       s.scopes(),
	}
}

// scopes returns the configured scope list with openid forced in — the ID token is the
// whole point of the flow, so its scope is not the operator's to drop (config validation
// also refuses a list without it; this is the belt to that braces).
func (s *OIDCService) scopes() []string {
	fields := strings.Fields(s.cfg.Scopes)
	out := make([]string, 0, len(fields)+1)
	hasOpenID := false
	for _, f := range fields {
		if f == "openid" {
			hasOpenID = true
		}
		out = append(out, f)
	}
	if !hasOpenID {
		out = append(out, "openid")
	}
	return out
}

// StartLogin begins a login flow: a state row (whose id IS the state token), PKCE S256
// verifier and nonce, the resolved redirect URI stored for verbatim reuse at exchange,
// and a browser-binding cookie value whose hash the row also stores. The response
// carries only the authorization URL. derivedRedirect is the callback URL the handler
// derived from the request; the configured oidc.redirect_url, when set, wins.
func (s *OIDCService) StartLogin(ctx context.Context, derivedRedirect string) (authURL, cookieValue string, err error) {
	return s.startFlow(ctx, domain.OIDCPurposeLogin, "", derivedRedirect)
}

// StartLink begins a link flow for an authenticated user: the state row is bound to the
// initiating account — the BACKLOG's standing decision that OAuth state binds to a user
// wherever a user exists.
func (s *OIDCService) StartLink(ctx context.Context, userID, derivedRedirect string) (authURL, cookieValue string, err error) {
	return s.startFlow(ctx, domain.OIDCPurposeLink, userID, derivedRedirect)
}

func (s *OIDCService) startFlow(ctx context.Context, purpose, userID, derivedRedirect string) (string, string, error) {
	redirectURI := s.cfg.RedirectURL
	if redirectURI == "" {
		if derivedRedirect == "" {
			return "", "", fmt.Errorf("redirect URI is required")
		}
		redirectURI = derivedRedirect
	}

	p, err := s.provider(ctx)
	if err != nil {
		return "", "", err
	}

	// Lazy GC: purging on every start bounds the table without a background job.
	// Best-effort — a failed purge must not block sign-in; the rows expire on their own.
	_ = s.flowRepo.PurgeExpired(ctx, time.Now())

	verifier, err := randomToken()
	if err != nil {
		return "", "", err
	}
	nonce, err := randomToken()
	if err != nil {
		return "", "", err
	}
	cookieValue, err := randomToken()
	if err != nil {
		return "", "", err
	}
	state, err := randomToken()
	if err != nil {
		return "", "", err
	}

	now := time.Now()
	flow := &domain.OIDCFlowState{
		ID:        state,
		Purpose:   purpose,
		Issuer:    s.cfg.Issuer,
		Redirect:  redirectURI,
		Verifier:  verifier,
		Nonce:     nonce,
		Binding:   sha256Hex(cookieValue),
		ExpiresAt: now.Add(oidcFlowTTL),
		CreatedAt: now,
	}
	if purpose == domain.OIDCPurposeLink {
		flow.UserID = userID
	}
	if err := s.flowRepo.Create(ctx, flow); err != nil {
		return "", "", fmt.Errorf("create flow: %w", err)
	}

	challenge := s256Challenge(verifier)
	authURL := s.oauth2Config(p, redirectURI).AuthCodeURL(
		state,
		oauth2.SetAuthURLParam("code_challenge", challenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("nonce", nonce),
	)
	return authURL, cookieValue, nil
}

// CallbackResult tells the handler what to redirect to.
type CallbackResult struct {
	// ExchangeCode is set when a login resolved: the one-time code the SPA exchanges.
	ExchangeCode string
	// Linked is true when a link flow completed (or was already complete).
	Linked bool
}

// idTokenClaims is the claim subset this application reads after verification: the
// email pair for provisioning and the display-name order for a provisioned account.
type idTokenClaims struct {
	Email             string `json:"email"`
	EmailVerified     *bool  `json:"email_verified"`
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
}

// ConsumeState discards a flow without contacting the provider — the consent-declined
// path: the provider redirected back with an OAuth error and no code, and the state
// must still be single-use. Best-effort; an unknown state is already gone.
func (s *OIDCService) ConsumeState(ctx context.Context, state string) {
	flow, err := s.flowRepo.Get(ctx, state)
	if err != nil || flow == nil {
		return
	}
	_, _ = s.flowRepo.DeleteCAS(ctx, flow.ID, flow.Verifier)
}

// HandleCallback consumes the flow: binding check, code exchange against the row's stored
// redirect URI, ID token verification (library signature/iss/aud/exp + OUR nonce check),
// then the purpose-specific work — identity link, or login resolution with optional
// provisioning. Single-use is enforced by conditional writes; a lost race answers
// state_invalid.
func (s *OIDCService) HandleCallback(ctx context.Context, state, code, cookieValue string) (*CallbackResult, error) {
	// flowPurpose rides every flow error after the row is known, so the handler can
	// send the failure to the SPA page the user came from.
	var flowPurpose string
	ferr := func(errCode string, cause error) *FlowError {
		return &FlowError{Code: errCode, Cause: cause, Purpose: flowPurpose}
	}

	flow, err := s.flowRepo.Get(ctx, state)
	if err != nil {
		return nil, err
	}
	if flow == nil {
		return nil, ferr(ErrCodeStateInvalid, nil)
	}
	flowPurpose = flow.Purpose
	if time.Now().After(flow.ExpiresAt) {
		return nil, ferr(ErrCodeStateInvalid, nil)
	}
	// A row already in its exchange window is a consumed state — a replay of the login
	// redirect lands here.
	if flow.ExCode != "" {
		return nil, ferr(ErrCodeStateInvalid, nil)
	}
	if !bindingMatches(flow.Binding, cookieValue) {
		return nil, ferr(ErrCodeCookieMissing, nil)
	}

	p, err := s.provider(ctx)
	if err != nil {
		return nil, ferr(ErrCodeIDPUnavailable, err)
	}

	// The exchange presents the row's stored redirect URI verbatim, never a re-derived
	// one — some providers validate redirect_uri byte-for-byte.
	tok, err := s.oauth2Config(p, flow.Redirect).Exchange(
		oidc.ClientContext(ctx, s.httpClient),
		code,
		oauth2.SetAuthURLParam("code_verifier", flow.Verifier),
	)
	if err != nil {
		// Exchange errors are dominated by the provider being unreachable mid-flow;
		// an invalid_grant from a genuine double-callback is indistinguishable here and
		// gets the same "try again" message, which is also the correct advice.
		return nil, ferr(ErrCodeIDPUnavailable, err)
	}

	rawIDToken, _ := tok.Extra("id_token").(string)
	if rawIDToken == "" {
		return nil, ferr(ErrCodeTokenInvalid, fmt.Errorf("token response carried no id_token"))
	}
	idToken, err := p.Verifier(&oidc.Config{ClientID: s.cfg.ClientID}).Verify(ctx, rawIDToken)
	if err != nil {
		return nil, ferr(ErrCodeTokenInvalid, err)
	}

	// The nonce is OUR responsibility — go-oidc's own documentation says it does not
	// check it (spec 011, FR-011). Constant time, refuse on mismatch.
	if subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(flow.Nonce)) != 1 {
		return nil, ferr(ErrCodeTokenInvalid, fmt.Errorf("nonce mismatch"))
	}

	if idToken.Subject == "" {
		return nil, ferr(ErrCodeTokenInvalid, fmt.Errorf("empty subject"))
	}

	var claims idTokenClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, ferr(ErrCodeTokenInvalid, err)
	}

	if flow.Purpose == domain.OIDCPurposeLink {
		return s.finishLink(ctx, flow, idToken.Subject)
	}
	return s.finishLogin(ctx, flow, idToken.Subject, claims)
}

// finishLink records the identity against the initiating account. The pair is never
// re-pointed: a conflict on another account is refused outright (spec 011, FR-021), and
// the only idempotent case is the pair already belonging to the same user.
func (s *OIDCService) finishLink(ctx context.Context, flow *domain.OIDCFlowState, subject string) (*CallbackResult, error) {
	// Consume first — the compare-and-swap on the verifier is the single-use gate.
	won, err := s.flowRepo.DeleteCAS(ctx, flow.ID, flow.Verifier)
	if err != nil {
		return nil, err
	}
	if !won {
		return nil, flowErrP(domain.OIDCPurposeLink, ErrCodeStateInvalid, nil)
	}

	existing, err := s.idRepo.GetByIssuerSubject(ctx, flow.Issuer, subject)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		identity := &domain.OIDCIdentity{
			ID:        uuid.New().String(),
			UserID:    flow.UserID,
			Issuer:    flow.Issuer,
			Subject:   subject,
			CreatedAt: time.Now(),
		}
		if err := s.idRepo.Create(ctx, identity); err != nil {
			if err == repository.ErrIdentityConflict {
				return nil, flowErrP(domain.OIDCPurposeLink, ErrCodeAlreadyLinked, nil)
			}
			return nil, err
		}
	} else if existing.UserID != flow.UserID {
		return nil, flowErrP(domain.OIDCPurposeLink, ErrCodeAlreadyLinked, nil)
	}
	return &CallbackResult{Linked: true}, nil
}

// finishLogin resolves the account on (issuer, subject) alone — email is never a match
// key (spec 011, FR-015) — provisioning when allowed, then moves the flow into its
// exchange window.
func (s *OIDCService) finishLogin(ctx context.Context, flow *domain.OIDCFlowState, subject string, claims idTokenClaims) (*CallbackResult, error) {
	identity, err := s.idRepo.GetByIssuerSubject(ctx, flow.Issuer, subject)
	if err != nil {
		return nil, err
	}

	if identity == nil {
		identity, err = s.provision(ctx, flow.Issuer, subject, claims)
		if err != nil {
			return nil, err
		}
	}

	user, err := s.userRepo.GetByID(ctx, identity.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		// Identities cascade with their user; a dangling row here means something raced
		// a deletion. Fail closed: the sign-in simply does not resolve.
		return nil, flowErrP(domain.OIDCPurposeLogin, ErrCodeNotLinked, nil)
	}

	exchangeCode, err := randomToken()
	if err != nil {
		return nil, err
	}
	won, err := s.flowRepo.TransitionToExchange(ctx, flow.ID, sha256Hex(exchangeCode), user.ID, time.Now().Add(oidcExchangeTTL))
	if err != nil {
		return nil, err
	}
	if !won {
		return nil, flowErrP(domain.OIDCPurposeLogin, ErrCodeStateInvalid, nil)
	}
	return &CallbackResult{ExchangeCode: exchangeCode}, nil
}

// provision creates a passwordless account for a first-time provider user. Every guard
// from the spec fires here: allow_provisioning, the zero-instance bootstrap refusal,
// the email claim requirements, and the email-taken refusal. The role is always user —
// no OIDC code path assigns the admin role.
func (s *OIDCService) provision(ctx context.Context, issuer, subject string, claims idTokenClaims) (*domain.OIDCIdentity, error) {
	if !s.cfg.AllowProvisioning {
		return nil, flowErrP(domain.OIDCPurposeLogin, ErrCodeNotLinked, nil)
	}

	// The bootstrap invariant (spec 001 FR-001/FR-002): the first account is a local
	// registration, so an IdP user can never mint the instance's administrator. The role
	// decision reads a count that must exceed zero for provisioning to proceed at all —
	// no interleaving with a concurrent registration changes that.
	_, total, err := s.userRepo.List(ctx, 1, 0)
	if err != nil {
		return nil, err
	}
	if total == 0 {
		return nil, flowErrP(domain.OIDCPurposeLogin, ErrCodeBootstrap, nil)
	}

	// The email is trimmed and lower-cased at the boundary — deliberately stricter than
	// registration, which stores what it is given — so a case-variant claim cannot
	// manufacture a second account.
	email := strings.ToLower(strings.TrimSpace(claims.Email))
	if email == "" {
		return nil, flowErrP(domain.OIDCPurposeLogin, ErrCodeEmailMissing, nil)
	}
	if claims.EmailVerified != nil && !*claims.EmailVerified {
		return nil, flowErrP(domain.OIDCPurposeLogin, ErrCodeEmailUnverified, nil)
	}
	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, flowErrP(domain.OIDCPurposeLogin, ErrCodeEmailTaken, nil)
	}

	displayName := claims.Name
	if displayName == "" {
		displayName = claims.PreferredUsername
	}
	if displayName == "" {
		displayName = email
	}

	user, err := s.auth.CreateProvisionedUser(ctx, email, displayName)
	if err != nil {
		return nil, err
	}

	identity := &domain.OIDCIdentity{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		Issuer:    issuer,
		Subject:   subject,
		CreatedAt: time.Now(),
	}
	if err := s.idRepo.Create(ctx, identity); err != nil {
		if err == repository.ErrIdentityConflict {
			// Another flow provisioned this subject between our lookup and here — the
			// account exists; sign in with it.
			if existing, lookupErr := s.idRepo.GetByIssuerSubject(ctx, issuer, subject); lookupErr == nil && existing != nil {
				return existing, nil
			}
		}
		return nil, err
	}
	return identity, nil
}

// ExchangeCode validates the one-time code and the browser binding, consumes the code
// with a conditional DELETE, and returns the user whose pair the caller may mint. The
// code is not a token: it grants exactly one minting (spec 011, FR-013).
func (s *OIDCService) ExchangeCode(ctx context.Context, code, cookieValue string) (*domain.User, error) {
	codeHash := sha256Hex(code)
	flow, err := s.flowRepo.GetByExchangeCode(ctx, codeHash)
	if err != nil {
		return nil, err
	}
	if flow == nil || time.Now().After(flow.ExpiresAt) {
		return nil, flowErr(ErrCodeCodeInvalid, nil)
	}
	if !bindingMatches(flow.Binding, cookieValue) {
		return nil, flowErr(ErrCodeCookieMissing, nil)
	}

	// The DELETE is the gate: the first caller to affect a row owns the exchange.
	won, err := s.flowRepo.DeleteByExchangeCode(ctx, codeHash)
	if err != nil {
		return nil, err
	}
	if !won {
		return nil, flowErr(ErrCodeCodeInvalid, nil)
	}

	user, err := s.userRepo.GetByID(ctx, flow.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		// The account was deleted inside the 120-second window.
		return nil, flowErr(ErrCodeCodeInvalid, nil)
	}
	return user, nil
}

// ListIdentities returns the caller's linked identities with the provider display name
// from config. The slice is [] for none — never null.
func (s *OIDCService) ListIdentities(ctx context.Context, userID string) ([]OIDCIdentityView, error) {
	rows, err := s.idRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]OIDCIdentityView, 0, len(rows))
	for _, r := range rows {
		out = append(out, OIDCIdentityView{
			ID:          r.ID,
			Issuer:      r.Issuer,
			Subject:     r.Subject,
			DisplayName: s.cfg.DisplayName,
			CreatedAt:   r.CreatedAt,
		})
	}
	return out, nil
}

// OIDCIdentityView is the API shape of a linked identity: the identity's public
// coordinates plus the configured display name. No secrets exist to hide.
type OIDCIdentityView struct {
	ID          string    `json:"id"`
	Issuer      string    `json:"issuer"`
	Subject     string    `json:"subject"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

// ErrLastIdentity is the unlink guard: the account has no usable password and this is
// its only sign-in method (spec 011, FR-023). The handler answers 409 with guidance.
var ErrLastIdentity = fmt.Errorf("set a password before removing your last sign-in method")

// ErrIdentityNotFound is the unlink miss: the id is not one of the caller's identities.
var ErrIdentityNotFound = fmt.Errorf("identity not found")

// Unlink removes one of the caller's own identities, refusing when it would leave a
// passwordless account with no way in.
func (s *OIDCService) Unlink(ctx context.Context, userID, identityID string) error {
	identities, err := s.idRepo.ListByUser(ctx, userID)
	if err != nil {
		return err
	}
	found := false
	for _, i := range identities {
		if i.ID == identityID {
			found = true
			break
		}
	}
	if !found {
		return ErrIdentityNotFound
	}

	// The guard: only a second sign-in method makes the unlink safe.
	if len(identities) == 1 {
		user, err := s.userRepo.GetByID(ctx, userID)
		if err != nil {
			return err
		}
		if user != nil && user.PasswordHash == "" {
			return ErrLastIdentity
		}
	}

	return s.idRepo.Delete(ctx, identityID, userID)
}

// ValidateIssuerURLShape re-checks the issuer before it is used — the load-time check is
// not sufficient on its own; this is the same posture the sync engine's endpoint
// validation carries (spec 011, FR-007). Exported for the handler's start path.
func (s *OIDCService) ValidateIssuerURLShape() error {
	u, err := url.Parse(s.cfg.Issuer)
	if err != nil || u.Host == "" || (u.Scheme != "https" && !s.cfg.AllowInsecureEndpoint) {
		return fmt.Errorf("invalid issuer %q", s.cfg.Issuer)
	}
	return nil
}

func bindingMatches(storedHash, cookieValue string) bool {
	if storedHash == "" || cookieValue == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(storedHash), []byte(sha256Hex(cookieValue))) == 1
}

func randomToken() (string, error) {
	b := make([]byte, oidcRandomBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func sha256Hex(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

func s256Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
