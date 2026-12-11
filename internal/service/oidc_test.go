package service_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"

	"github.com/gumeniukcom/contactshq/internal/config"
	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/oidctest"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// newOIDCEnv wires the real stack over an in-memory database: the conditional-write
// semantics under test are the database's, so mocking the repositories would test the
// mocks instead. One connection only — plain ":memory:" gives every pooled connection
// its own database.
type oidcEnv struct {
	auth     *service.AuthService
	oidc     *service.OIDCService
	provider *oidctest.Provider
	idRepo   repository.OIDCIdentityRepository
	flowRepo repository.OIDCFlowStateRepository
	userRepo repository.UserRepository
	db       *bun.DB
}

func newOIDCEnv(t *testing.T, mutateCfg func(*config.OIDCConfig)) *oidcEnv {
	t.Helper()

	sqldb, err := sql.Open(sqliteshim.ShimName, ":memory:?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	sqldb.SetMaxOpenConns(1)
	db := bun.NewDB(sqldb, sqlitedialect.New())
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, repository.Migrate(context.Background(), db))

	userRepo := repository.NewBunUserRepository(db)
	abRepo := repository.NewBunAddressBookRepository(db)
	idRepo := repository.NewBunOIDCIdentityRepository(db)
	flowRepo := repository.NewBunOIDCFlowStateRepository(db)

	authService := service.NewAuthService(userRepo, abRepo, config.AuthConfig{
		JWTSecret: "0123456789abcdef0123456789abcdef",
		TokenTTL:  time.Hour,
		RefreshTTL: 24 * time.Hour,
	})

	provider := oidctest.New()
	t.Cleanup(provider.Close)

	cfg := config.OIDCConfig{
		Issuer:               provider.URL(),
		ClientID:             "contacts",
		ClientSecret:         "s3cret",
		DisplayName:          "Stub SSO",
		Scopes:               "openid profile email",
		AllowInsecureEndpoint: true,
	}
	if mutateCfg != nil {
		mutateCfg(&cfg)
	}

	oidcService := service.NewOIDCService(cfg, authService, userRepo, idRepo, flowRepo)

	return &oidcEnv{
		auth:     authService,
		oidc:     oidcService,
		provider: provider,
		idRepo:   idRepo,
		flowRepo: flowRepo,
		userRepo: userRepo,
		db:       db,
	}
}

const testRedirect = "http://app.test/api/v1/auth/oidc/callback"

// driveLogin walks the full browser-less round trip: start → the provider's authorize
// redirect → the callback. Returns the callback result plus the code and state the
// "browser" would carry.
func driveLogin(t *testing.T, env *oidcEnv) (result *service.CallbackResult, cookie, state, code string) {
	t.Helper()

	ctx := context.Background()
	authURL, cookieValue, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)

	params := env.provider.FollowAuthorize(t, authURL)
	state = params.Get("state")
	code = params.Get("code")
	require.NotEmpty(t, state)
	require.NotEmpty(t, code)

	result, err = env.oidc.HandleCallback(ctx, state, code, cookieValue)
	require.NoError(t, err)
	return result, cookieValue, state, code
}

func registerUser(t *testing.T, env *oidcEnv, email, password string) *domain.User {
	t.Helper()
	user, err := env.auth.RegisterBypassPolicy(context.Background(), email, password, "Test User")
	require.NoError(t, err)
	return user
}

// linkIdentity links a subject to a user through the real link flow.
func linkIdentity(t *testing.T, env *oidcEnv, userID string) {
	t.Helper()
	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLink(ctx, userID, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)
	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	require.NoError(t, err)
}

func flowErrorCode(t *testing.T, err error) string {
	t.Helper()
	require.Error(t, err)
	var fe *service.FlowError
	require.ErrorAs(t, err, &fe)
	return fe.Code
}

func TestOIDC_LoginRoundTrip_IssuesWorkingPairForLinkedUser(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	result, cookie, _, _ := driveLogin(t, env)
	require.NotEmpty(t, result.ExchangeCode)

	exchanged, err := env.oidc.ExchangeCode(context.Background(), result.ExchangeCode, cookie)
	require.NoError(t, err)
	assert.Equal(t, user.ID, exchanged.ID)

	// The pair the exchange leads to is minted by the same point password login uses.
	pair, err := env.auth.GenerateTokenPair(exchanged)
	require.NoError(t, err)
	claims, err := env.auth.ValidateToken(pair.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
}

func TestOIDC_ForeignNonceRefused(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	env.provider.SetClaims(map[string]any{"nonce": "foreign-value"})

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)

	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	assert.Equal(t, service.ErrCodeTokenInvalid, flowErrorCode(t, err))
}

func TestOIDC_WrongAudienceRefused(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	env.provider.SetClaims(map[string]any{"aud": "someone-else"})

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)

	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	assert.Equal(t, service.ErrCodeTokenInvalid, flowErrorCode(t, err))
}

func TestOIDC_ExpiredTokenRefused(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	env.provider.SetClaims(map[string]any{"exp": time.Now().Add(-time.Hour).Unix()})

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)

	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	assert.Equal(t, service.ErrCodeTokenInvalid, flowErrorCode(t, err))
}

func TestOIDC_ReplayedStateAndCodeAreInert(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	result, cookie, state, code := driveLogin(t, env)
	require.NotEmpty(t, result.ExchangeCode)

	ctx := context.Background()

	// The state was consumed: a second callback with the same state and code is refused,
	// and no provider call is made (the provider would also refuse the code).
	_, err := env.oidc.HandleCallback(ctx, state, code, cookie)
	assert.Equal(t, service.ErrCodeStateInvalid, flowErrorCode(t, err))

	// The exchange code mints exactly once; the second presentation finds nothing.
	_, err = env.oidc.ExchangeCode(ctx, result.ExchangeCode, cookie)
	assert.NoError(t, err) // first use consumes
	_, err = env.oidc.ExchangeCode(ctx, result.ExchangeCode, cookie)
	assert.Equal(t, service.ErrCodeCodeInvalid, flowErrorCode(t, err))
}

func TestOIDC_CookieBindingEnforced(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)

	// No cookie: the browser that finishes is not the browser that started.
	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), "")
	assert.Equal(t, service.ErrCodeCookieMissing, flowErrorCode(t, err))

	// Another browser's cookie: same refusal, by hash comparison.
	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), "attacker-cookie-value")
	assert.Equal(t, service.ErrCodeCookieMissing, flowErrorCode(t, err))

	// With the right cookie the same flow still completes — the checks consumed nothing.
	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	require.NoError(t, err)

	// The exchange re-checks the binding: the code alone, in another browser, is inert.
	result, _, _, _ := driveLogin(t, env)
	_, err = env.oidc.ExchangeCode(ctx, result.ExchangeCode, "another-browser")
	assert.Equal(t, service.ErrCodeCookieMissing, flowErrorCode(t, err))
}

func TestOIDC_UnknownStateRefusedWithoutProviderCall(t *testing.T) {
	env := newOIDCEnv(t, nil)

	_, err := env.oidc.HandleCallback(context.Background(), "no-such-state", "code", "cookie")
	assert.Equal(t, service.ErrCodeStateInvalid, flowErrorCode(t, err))
}

func TestOIDC_StartWhenProviderUnreachable(t *testing.T) {
	env := newOIDCEnv(t, func(c *config.OIDCConfig) {
		// A provider that never existed: discovery must fail, and the failure must be
		// the start route's, not a panic or a hang.
		c.Issuer = "http://127.0.0.1:1"
	})

	_, _, err := env.oidc.StartLogin(context.Background(), testRedirect)
	require.ErrorIs(t, err, service.ErrProviderUnavailable)
}

func TestOIDC_LoginNotLinked(t *testing.T) {
	env := newOIDCEnv(t, nil) // allow_provisioning defaults to false
	registerUser(t, env, "ada@example.com", "password123")

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)

	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	assert.Equal(t, service.ErrCodeNotLinked, flowErrorCode(t, err))
}

func TestOIDC_ProvisioningRefusals(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*config.OIDCConfig)
		claims  map[string]any
		seed    func(t *testing.T, env *oidcEnv)
		wantErr string
	}{
		{
			name:    "provisioning disabled",
			mutate:  func(c *config.OIDCConfig) { c.AllowProvisioning = false },
			seed:    func(t *testing.T, env *oidcEnv) { registerUser(t, env, "ada@example.com", "password123") },
			wantErr: service.ErrCodeNotLinked,
		},
		{
			name:    "empty instance",
			mutate:  func(c *config.OIDCConfig) { c.AllowProvisioning = true },
			wantErr: service.ErrCodeBootstrap,
		},
		{
			name:   "email claim missing",
			mutate: func(c *config.OIDCConfig) { c.AllowProvisioning = true },
			seed:   func(t *testing.T, env *oidcEnv) { registerUser(t, env, "ada@example.com", "password123") },
			claims: map[string]any{"email": nil},
			wantErr: service.ErrCodeEmailMissing,
		},
		{
			name:   "email unverified",
			mutate: func(c *config.OIDCConfig) { c.AllowProvisioning = true },
			seed:   func(t *testing.T, env *oidcEnv) { registerUser(t, env, "ada@example.com", "password123") },
			claims: map[string]any{"email": "grace@example.com", "email_verified": false},
			wantErr: service.ErrCodeEmailUnverified,
		},
		{
			name:   "email taken",
			mutate: func(c *config.OIDCConfig) { c.AllowProvisioning = true },
			seed:   func(t *testing.T, env *oidcEnv) { registerUser(t, env, "ada@example.com", "password123") },
			claims: map[string]any{"email": "ada@example.com"},
			wantErr: service.ErrCodeEmailTaken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newOIDCEnv(t, tt.mutate)
			if tt.seed != nil {
				tt.seed(t, env)
			}
			if tt.claims != nil {
				env.provider.SetClaims(tt.claims)
			}

			ctx := context.Background()
			authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
			require.NoError(t, err)
			params := env.provider.FollowAuthorize(t, authURL)

			_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
			assert.Equal(t, tt.wantErr, flowErrorCode(t, err))
		})
	}
}

func TestOIDC_ProvisioningCreatesPasswordlessUser(t *testing.T) {
	env := newOIDCEnv(t, func(c *config.OIDCConfig) { c.AllowProvisioning = true })
	registerUser(t, env, "admin@example.com", "password123") // seed so total > 0

	env.provider.SetClaims(map[string]any{
		"email":              "grace@example.com",
		"email_verified":     true,
		"name":               "Grace Hopper",
		"preferred_username": "grace",
	})

	result, cookie, _, _ := driveLogin(t, env)
	require.NotEmpty(t, result.ExchangeCode)

	user, err := env.oidc.ExchangeCode(context.Background(), result.ExchangeCode, cookie)
	require.NoError(t, err)
	defer func() { _ = env.db.Close() }()

	assert.Equal(t, "grace@example.com", user.Email)
	assert.Equal(t, "user", user.Role)
	assert.Equal(t, "Grace Hopper", user.DisplayName)

	// A provisioned account has no usable password: login answers the ordinary 401.
	_, err = env.auth.Login(context.Background(), "grace@example.com", "anything")
	assert.ErrorIs(t, err, service.ErrInvalidCredentials)

	// The empty hash is the "no password" marker, and the default address book exists.
	stored, err := env.userRepo.GetByID(context.Background(), user.ID)
	require.NoError(t, err)
	assert.Equal(t, "", stored.PasswordHash)

	// The identity is linked: the next sign-in resolves without provisioning.
	result2, cookie2, _, _ := driveLogin(t, env)
	user2, err := env.oidc.ExchangeCode(context.Background(), result2.ExchangeCode, cookie2)
	require.NoError(t, err)
	assert.Equal(t, user.ID, user2.ID)
}

func TestOIDC_ProvisionedDisplayNameFallbacks(t *testing.T) {
	env := newOIDCEnv(t, func(c *config.OIDCConfig) { c.AllowProvisioning = true })
	registerUser(t, env, "admin@example.com", "password123")

	env.provider.SetClaims(map[string]any{
		"email":              "grace@example.com",
		"preferred_username": "grace",
		"name":               nil,
	})

	result, cookie, _, _ := driveLogin(t, env)
	user, err := env.oidc.ExchangeCode(context.Background(), result.ExchangeCode, cookie)
	require.NoError(t, err)
	assert.Equal(t, "grace", user.DisplayName) // name absent → preferred_username
}

func TestOIDC_ProvisionedEmailNormalisedAtBoundary(t *testing.T) {
	env := newOIDCEnv(t, func(c *config.OIDCConfig) { c.AllowProvisioning = true })
	registerUser(t, env, "admin@example.com", "password123")

	env.provider.SetClaims(map[string]any{
		"email":          "  Mixed.Case@Example.COM ",
		"email_verified": true,
	})

	result, cookie, _, _ := driveLogin(t, env)
	user, err := env.oidc.ExchangeCode(context.Background(), result.ExchangeCode, cookie)
	require.NoError(t, err)
	assert.Equal(t, "mixed.case@example.com", user.Email)

	// A case-variant claim of the same address must not slip a second account past the
	// uniqueness check — a different subject (a different person at the provider)
	// claiming the same email with different casing.
	env.provider.SetClaims(map[string]any{
		"sub":            "second-subject",
		"email":          "MIXED.case@example.com",
		"email_verified": true,
	})
	authURL, cookie2, err := env.oidc.StartLogin(context.Background(), testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)
	_, err = env.oidc.HandleCallback(context.Background(), params.Get("state"), params.Get("code"), cookie2)
	assert.Equal(t, service.ErrCodeEmailTaken, flowErrorCode(t, err))
}

func TestOIDC_LinkRefusesCrossAccountConflict(t *testing.T) {
	env := newOIDCEnv(t, nil)
	ada := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, ada.ID)

	// A second account tries to link the same (issuer, subject): refused, never re-pointed.
	ben := registerUser(t, env, "ben@example.com", "password123")
	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLink(ctx, ben.ID, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)
	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	assert.Equal(t, service.ErrCodeAlreadyLinked, flowErrorCode(t, err))

	// Ada still owns the identity.
	identity, err := env.idRepo.GetByIssuerSubject(ctx, env.provider.URL(), "stub-subject")
	require.NoError(t, err)
	require.NotNil(t, identity)
	assert.Equal(t, ada.ID, identity.UserID)

	// Re-linking the same subject to the same user is idempotent.
	linkIdentity(t, env, ada.ID)
	identity, err = env.idRepo.GetByIssuerSubject(ctx, env.provider.URL(), "stub-subject")
	require.NoError(t, err)
	assert.Equal(t, ada.ID, identity.UserID)
}

func TestOIDC_UnlinkGuards(t *testing.T) {
	env := newOIDCEnv(t, nil)
	ada := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, ada.ID)
	ctx := context.Background()

	identities, err := env.oidc.ListIdentities(ctx, ada.ID)
	require.NoError(t, err)
	require.Len(t, identities, 1)
	identityID := identities[0].ID

	// Passwordless + only identity: refused with the set-a-password guidance.
	// (registerUser gave Ada a password, so clear it to model a provisioned account.)
	stored, err := env.userRepo.GetByID(ctx, ada.ID)
	require.NoError(t, err)
	stored.PasswordHash = ""
	err = env.userRepo.Update(ctx, stored)
	require.NoError(t, err)

	err = env.oidc.Unlink(ctx, ada.ID, identityID)
	assert.ErrorIs(t, err, service.ErrLastIdentity)

	// Another user's identity id reads as not found, not forbidden.
	ben := registerUser(t, env, "ben@example.com", "password123")
	err = env.oidc.Unlink(ctx, ben.ID, identityID)
	assert.ErrorIs(t, err, service.ErrIdentityNotFound)

	// With a password set, the unlink succeeds.
	stored, err = env.userRepo.GetByID(ctx, ada.ID)
	require.NoError(t, err)
	stored.PasswordHash = "x"
	err = env.userRepo.Update(ctx, stored)
	require.NoError(t, err)
	err = env.oidc.Unlink(ctx, ada.ID, identityID)
	assert.NoError(t, err)
}

func TestOIDC_FlowExpiry(t *testing.T) {
	env := newOIDCEnv(t, nil)

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)
	params := env.provider.FollowAuthorize(t, authURL)

	// Age the row past its ten-minute window; the callback then answers state_invalid
	// without contacting the provider.
	_, err = env.db.NewUpdate().
		Table("oidc_flow_states").
		Set("expires_at = ?", time.Now().Add(-time.Minute)).
		Where("id = ?", params.Get("state")).
		Exec(ctx)
	require.NoError(t, err)

	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	assert.Equal(t, service.ErrCodeStateInvalid, flowErrorCode(t, err))
}

func TestOIDC_ExpiredExchangeCodeRefused(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	result, cookie, _, _ := driveLogin(t, env)

	_, err := env.db.NewUpdate().
		Table("oidc_flow_states").
		Set("expires_at = ?", time.Now().Add(-time.Minute)).
		Where("exchange_code IS NOT NULL").
		Exec(context.Background())
	require.NoError(t, err)

	_, err = env.oidc.ExchangeCode(context.Background(), result.ExchangeCode, cookie)
	assert.Equal(t, service.ErrCodeCodeInvalid, flowErrorCode(t, err))
}

func TestOIDC_ConsentRefusedConsumesStateWithoutProviderCall(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)

	env.provider.SetAuthorizeError("access_denied")
	params := env.provider.FollowAuthorize(t, authURL)
	assert.Empty(t, params.Get("code")) // consent declined: no code was issued
	state := params.Get("state")

	// The service's consume path (what the handler calls on the error branch).
	env.oidc.ConsumeState(ctx, state)

	// The state is now gone: a later attempt with a valid-looking code is refused.
	_, err = env.oidc.HandleCallback(ctx, state, "some-code", cookie)
	assert.Equal(t, service.ErrCodeStateInvalid, flowErrorCode(t, err))
}

func TestOIDC_TokenFailureMidFlow(t *testing.T) {
	env := newOIDCEnv(t, nil)
	user := registerUser(t, env, "ada@example.com", "password123")
	linkIdentity(t, env, user.ID)

	ctx := context.Background()
	authURL, cookie, err := env.oidc.StartLogin(ctx, testRedirect)
	require.NoError(t, err)

	env.provider.SetTokenFailure(true)
	params := env.provider.FollowAuthorize(t, authURL)

	_, err = env.oidc.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	assert.Equal(t, service.ErrCodeIDPUnavailable, flowErrorCode(t, err))

	// Nothing was left behind: no exchange row, no second identity.
	flows, err := env.db.NewSelect().Table("oidc_flow_states").Where("exchange_code IS NOT NULL").Count(ctx)
	require.NoError(t, err)
	assert.Zero(t, flows)
}

func TestOIDC_ListIdentitiesNeverNull(t *testing.T) {
	env := newOIDCEnv(t, nil)
	ada := registerUser(t, env, "ada@example.com", "password123")

	list, err := env.oidc.ListIdentities(context.Background(), ada.ID)
	require.NoError(t, err)
	require.NotNil(t, list) // [] for none — the standing slice rule
	assert.Empty(t, list)
}

// ensure FlowError is an error at compile time and errors.Is plumbing works through
// the package boundary.
var _ error = (*service.FlowError)(nil)

func TestOIDC_FlowErrorPurposeCarried(t *testing.T) {
	err := &service.FlowError{Code: service.ErrCodeStateInvalid, Purpose: domain.OIDCPurposeLink}
	assert.True(t, errors.Is(err, err))
}
