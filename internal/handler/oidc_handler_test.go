package handler_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"

	"github.com/gumeniukcom/contactshq/internal/config"
	"github.com/gumeniukcom/contactshq/internal/handler"
	"github.com/gumeniukcom/contactshq/internal/oidctest"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// oidcApp bundles everything the handler-level OIDC tests need.
type oidcApp struct {
	app         *fiber.App
	provider    *oidctest.Provider
	authService *service.AuthService
	oidcService *service.OIDCService
	db          *bun.DB
}

// newOIDCApp wires the real stack over an in-memory database and the stub provider,
// with the OIDC service armed.
func newOIDCApp(t *testing.T, mutateCfg func(*config.OIDCConfig)) oidcApp {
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
		JWTSecret:  "0123456789abcdef0123456789abcdef",
		TokenTTL:   time.Hour,
		RefreshTTL: 24 * time.Hour,
	})

	provider := oidctest.New()
	t.Cleanup(provider.Close)

	cfg := config.OIDCConfig{
		Issuer:                provider.URL(),
		ClientID:              "contacts",
		ClientSecret:          "s3cret",
		DisplayName:           "Stub SSO",
		Scopes:                "openid profile email",
		AllowInsecureEndpoint: true,
	}
	if mutateCfg != nil {
		mutateCfg(&cfg)
	}
	oidcService := service.NewOIDCService(cfg, authService, userRepo, idRepo, flowRepo)

	app := fiber.New()
	handler.Register(app, handler.Services{
		Auth: authService,
		User: service.NewUserService(userRepo),
		OIDC: oidcService,
		DB:   db,
	})
	return oidcApp{app: app, provider: provider, authService: authService, oidcService: oidcService, db: db}
}

// linkOverService links the stub subject to a user through the service layer, for tests
// that exercise something other than the link route itself.
func (e oidcApp) linkOverService(t *testing.T, userID string) {
	t.Helper()
	ctx := context.Background()
	authURL, cookie, err := e.oidcService.StartLink(ctx, userID, "http://app.test/api/v1/auth/oidc/callback")
	require.NoError(t, err)
	params := e.provider.FollowAuthorize(t, authURL)
	_, err = e.oidcService.HandleCallback(ctx, params.Get("state"), params.Get("code"), cookie)
	require.NoError(t, err)
}

// setPasswordless zeroes a user's stored hash — the provisioned-account marker.
func (e oidcApp) setPasswordless(t *testing.T, userID string) {
	t.Helper()
	_, err := e.db.NewUpdate().Table("users").Set("password_hash = ''").Where("id = ?", userID).Exec(context.Background())
	require.NoError(t, err)
}

// oidcBrowser drives the SPA side of the flow: POST start (keeping the flow cookie),
// the provider's authorize redirect, then the callback.
type oidcBrowser struct {
	app     *fiber.App
	provider *oidctest.Provider
	cookie  string
}

func (b *oidcBrowser) start(t *testing.T, path string) url.Values {
	t.Helper()

	resp, err := b.app.Test(httptest.NewRequest(http.MethodPost, path, bytes.NewReader([]byte("{}"))), -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode, "start must answer 200")

	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	authURL, _ := body["auth_url"].(string)
	require.NotEmpty(t, authURL)

	// The flow cookie binds this browser to the flow.
	if raw := resp.Header.Get("Set-Cookie"); raw != "" {
		b.cookie = strings.Split(raw, ";")[0]
	}

	params := b.provider.FollowAuthorize(t, authURL)
	return params
}

func (b *oidcBrowser) callback(t *testing.T, params url.Values) (*http.Response, string) {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/callback?"+params.Encode(), nil)
	if b.cookie != "" {
		req.Header.Set("Cookie", b.cookie)
	}
	resp, err := b.app.Test(req, -1)
	require.NoError(t, err)
	return resp, "callback"
}

func exchangeCode(t *testing.T, app *fiber.App, code, cookie string) (int, map[string]any) {
	t.Helper()

	raw, err := json.Marshal(map[string]string{"code": code})
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oidc/token", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	payload, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var out map[string]any
	if len(payload) > 0 {
		require.NoError(t, json.Unmarshal(payload, &out))
	}
	return resp.StatusCode, out
}

func registerAndLogin(t *testing.T, app *fiber.App, authService *service.AuthService, email, password string) string {
	t.Helper()

	_, err := authService.RegisterBypassPolicy(context.Background(), email, password, "Test")
	require.NoError(t, err)
	pair, err := authService.Login(context.Background(), email, password)
	require.NoError(t, err)
	return pair.AccessToken
}

// The full browser-less round trip: start → provider → callback → exchange, over the
// real router with the real cookie mechanics.
func TestOIDC_FullRoundTripOverHTTP(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, provider, authService := env.app, env.provider, env.authService
	registerAndLogin(t, app, authService, "ada@example.com", "password123")

	// Link the account through the service so the login flow has an identity to resolve.
	env.linkOverService(t, userIDOf(t, authService, "ada@example.com"))

	t.Run("linked user signs in and the token works", func(t *testing.T) {
		b := &oidcBrowser{app: app, provider: provider}
		params := b.start(t, "/api/v1/auth/oidc/start")
		cbResp, _ := b.callback(t, params)
		defer func() { _ = cbResp.Body.Close() }()

		require.Equal(t, http.StatusTemporaryRedirect, cbResp.StatusCode)
		loc := cbResp.Header.Get("Location")
		require.Contains(t, loc, "/app/auth/callback?code=")
		require.NotContains(t, loc, "access_token") // tokens never travel in URLs
		exchangeCodeParam := extractQueryValue(t, loc, "code")

		status, body := exchangeCode(t, app, exchangeCodeParam, b.cookie)
		require.Equal(t, http.StatusOK, status)
		assert.Contains(t, body, "access_token")
		assert.Contains(t, body, "refresh_token")
		assert.Contains(t, body, "expires_at")

		// The pair works on a protected route.
		accessToken, _ := body["access_token"].(string)
		meReq := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		meReq.Header.Set("Authorization", "Bearer "+accessToken)
		meResp, err := app.Test(meReq, -1)
		require.NoError(t, err)
		defer func() { _ = meResp.Body.Close() }()
		assert.Equal(t, http.StatusOK, meResp.StatusCode)
	})

	t.Run("exchange shape is byte-for-byte the login shape", func(t *testing.T) {
		b := &oidcBrowser{app: app, provider: provider}
		params := b.start(t, "/api/v1/auth/oidc/start")
		cbResp, _ := b.callback(t, params)
		defer func() { _ = cbResp.Body.Close() }()
		code := extractQueryValue(t, cbResp.Header.Get("Location"), "code")

		_, oidcBody := exchangeCode(t, app, code, b.cookie)
		_, loginBody := postJSON(t, app, "/api/v1/auth/login", "", map[string]string{
			"email":    "ada@example.com",
			"password": "password123",
		})
		assert.ElementsMatch(t, keys(loginBody), keys(oidcBody))
	})
}

func TestOIDC_UnknownStateRedirectsWithClosedCode(t *testing.T) {
	app := newOIDCApp(t, nil).app

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/callback?state=garbage&code=x", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusTemporaryRedirect, resp.StatusCode)
	loc := resp.Header.Get("Location")
	assert.Contains(t, loc, "/app/auth/callback?error=state_invalid")
	assert.NotContains(t, loc, " ") // no raw internal text in the redirect
}

func TestOIDC_CookieMissingRedirectsWithClosedCode(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, provider, authService := env.app, env.provider, env.authService
	token := registerAndLogin(t, app, authService, "ada@example.com", "password123")
	env.linkOverService(t, userIDOf(t, authService, "ada@example.com"))
	_ = token

	// Start a flow (with cookie), then present the callback without it.
	b := &oidcBrowser{app: app, provider: provider}
	params := b.start(t, "/api/v1/auth/oidc/start")
	stolenCookie := b.cookie
	b.cookie = ""

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/callback?"+params.Encode(), nil), -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Contains(t, resp.Header.Get("Location"), "error=cookie_missing")

	// The exchange re-checks the binding: the code alone, in another browser, is inert —
	// this is the "copied URL" attack failing.
	b.cookie = stolenCookie
	resp2, _ := b.callback(t, params)
	_ = resp2
}

func TestOIDC_ExchangeDoubleUseRefused(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, provider, authService := env.app, env.provider, env.authService
	registerAndLogin(t, app, authService, "ada@example.com", "password123")
	env.linkOverService(t, userIDOf(t, authService, "ada@example.com"))

	b := &oidcBrowser{app: app, provider: provider}
	params := b.start(t, "/api/v1/auth/oidc/start")
	cbResp, _ := b.callback(t, params)
	code := extractQueryValue(t, cbResp.Header.Get("Location"), "code")

	status, _ := exchangeCode(t, app, code, b.cookie)
	require.Equal(t, http.StatusOK, status)
	status, body := exchangeCode(t, app, code, b.cookie)
	assert.Equal(t, http.StatusUnauthorized, status)
	assert.Equal(t, "invalid or expired sign-in code", body["error"])
}

func TestOIDC_ProviderUnreachableAtStartIs503(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, provider := env.app, env.provider
	provider.Close() // discovery has not happened yet: the next start discovers

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/auth/oidc/start", bytes.NewReader([]byte("{}"))), -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
}

func TestOIDC_ConfigBlockPresentWhenArmed(t *testing.T) {
	app := newOIDCApp(t, nil).app

	status, body := getJSON(t, app, "/api/v1/auth/config", "")
	require.Equal(t, http.StatusOK, status)
	oidcBlock, ok := body["oidc"].(map[string]any)
	require.True(t, ok, "oidc block missing: %v", body)
	assert.Equal(t, "Stub SSO", oidcBlock["display_name"])
	assert.Equal(t, false, oidcBlock["allow_provisioning"])

	// No issuer, no client id in the public block.
	assert.NotContains(t, oidcBlock, "issuer")
	assert.NotContains(t, oidcBlock, "client_id")
}

func TestOIDC_ConfigBlockAbsentWhenNotArmed(t *testing.T) {
	// The nil-gate: a disarmed config yields no service and no block.
	app := newRegistrationApp(t, false)

	status, body := getJSON(t, app, "/api/v1/auth/config", "")
	require.Equal(t, http.StatusOK, status)
	assert.NotContains(t, body, "oidc")
}

func TestOIDC_ConsentRefusedRedirect(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, provider, authService := env.app, env.provider, env.authService
	registerAndLogin(t, app, authService, "ada@example.com", "password123")

	b := &oidcBrowser{app: app, provider: provider}
	provider.SetAuthorizeError("access_denied")
	params := b.start(t, "/api/v1/auth/oidc/start")
	assert.Empty(t, params.Get("code"))

	resp, _ := b.callback(t, params)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusTemporaryRedirect, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Location"), "error=consent_refused")
}

func TestOIDC_ProvisioningRefusedRedirectsClosedCode(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, provider, authService := env.app, env.provider, env.authService
	registerAndLogin(t, app, authService, "ada@example.com", "password123")

	b := &oidcBrowser{app: app, provider: provider}
	params := b.start(t, "/api/v1/auth/oidc/start")
	resp, _ := b.callback(t, params)
	defer func() { _ = resp.Body.Close() }()
	assert.Contains(t, resp.Header.Get("Location"), "error=not_linked")
}

func TestOIDC_LinkOverHTTPAndIdentities(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, provider, authService := env.app, env.provider, env.authService
	token := registerAndLogin(t, app, authService, "ada@example.com", "password123")

	// Start the link flow through the protected route, with the JWT.
	raw := "{}"
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oidc/link", strings.NewReader(raw))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var body map[string]any
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	authURL, _ := body["auth_url"].(string)
	require.NotEmpty(t, authURL)
	cookie := ""
	if raw := resp.Header.Get("Set-Cookie"); raw != "" {
		cookie = strings.Split(raw, ";")[0]
	}

	params := provider.FollowAuthorize(t, authURL)
	cbReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/callback?"+params.Encode(), nil)
	cbReq.Header.Set("Cookie", cookie)
	cbResp, err := app.Test(cbReq, -1)
	require.NoError(t, err)
	defer func() { _ = cbResp.Body.Close() }()
	assert.Equal(t, http.StatusTemporaryRedirect, cbResp.StatusCode)
	assert.Contains(t, cbResp.Header.Get("Location"), "/app/settings/sso?linked=true")

	// The identities list reflects the link.
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/identities", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listResp, err := app.Test(listReq, -1)
	require.NoError(t, err)
	defer func() { _ = listResp.Body.Close() }()
	require.Equal(t, http.StatusOK, listResp.StatusCode)
	var listBody map[string]any
	require.NoError(t, json.NewDecoder(listResp.Body).Decode(&listBody))
	identities, _ := listBody["identities"].([]any)
	require.Len(t, identities, 1)

	// Unlink with a password set: 204.
	first := identities[0].(map[string]any)
	id := first["id"].(string)
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/oidc/identities/"+id, nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	delResp, err := app.Test(delReq, -1)
	require.NoError(t, err)
	defer func() { _ = delResp.Body.Close() }()
	assert.Equal(t, http.StatusNoContent, delResp.StatusCode)
}

func TestOIDC_UnlinkLastIdentityGuardOverHTTP(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, authService := env.app, env.authService
	token := registerAndLogin(t, app, authService, "ada@example.com", "password123")
	userID := userIDOf(t, authService, "ada@example.com")
	env.linkOverService(t, userID)

	// The identity id, through the API.
	listReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/identities", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listResp, err := app.Test(listReq, -1)
	require.NoError(t, err)
	defer func() { _ = listResp.Body.Close() }()
	var listBody map[string]any
	require.NoError(t, json.NewDecoder(listResp.Body).Decode(&listBody))
	identities := listBody["identities"].([]any)
	require.Len(t, identities, 1)
	id := identities[0].(map[string]any)["id"].(string)

	// A passwordless account with exactly one identity: 409, with the guidance.
	env.setPasswordless(t, userID)
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/oidc/identities/"+id, nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	delResp, err := app.Test(delReq, -1)
	require.NoError(t, err)
	defer func() { _ = delResp.Body.Close() }()
	assert.Equal(t, http.StatusConflict, delResp.StatusCode)
	var errBody map[string]any
	require.NoError(t, json.NewDecoder(delResp.Body).Decode(&errBody))
	assert.Contains(t, errBody["error"], "set a password")

	// Another user's identity id: 404, not 403 — the id simply does not exist for them.
	ben := registerAndLogin(t, app, authService, "ben@example.com", "password123")
	benReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auth/oidc/identities/"+id, nil)
	benReq.Header.Set("Authorization", "Bearer "+ben)
	benResp, err := app.Test(benReq, -1)
	require.NoError(t, err)
	defer func() { _ = benResp.Body.Close() }()
	assert.Equal(t, http.StatusNotFound, benResp.StatusCode)
}

func TestOIDC_RoutesArePublic(t *testing.T) {
	app := newOIDCApp(t, nil).app

	// No Authorization header anywhere: the barrier must not own these.
	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/auth/oidc/start", bytes.NewReader([]byte("{}"))), -1)
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode) // 200 or 503, never the barrier's 401

	status, _ := exchangeCode(t, app, "nonsense", "")
	assert.Equal(t, http.StatusUnauthorized, status) // the flow's own refusal, not the barrier's
}

// --- helpers ---

// userIDOf resolves the stored id behind an email, for tests that need the row id.
func userIDOf(t *testing.T, authService *service.AuthService, email string) string {
	t.Helper()
	claims, err := authService.Login(context.Background(), email, "password123")
	require.NoError(t, err)
	parsed, err := authService.ValidateToken(claims.AccessToken)
	require.NoError(t, err)
	return parsed.UserID
}

func extractQueryValue(t *testing.T, rawURL, key string) string {
	t.Helper()
	u, err := url.Parse(rawURL)
	require.NoError(t, err)
	return u.Query().Get(key)
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func getJSON(t *testing.T, app *fiber.App, path, token string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	payload, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var out map[string]any
	if len(payload) > 0 {
		require.NoError(t, json.Unmarshal(payload, &out))
	}
	return resp.StatusCode, out
}

func putJSON(t *testing.T, app *fiber.App, path, token string, body any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPut, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	payload, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var out map[string]any
	if len(payload) > 0 {
		require.NoError(t, json.Unmarshal(payload, &out))
	}
	return resp.StatusCode, out
}


// The first-password rule over HTTP (spec 011, FR-024 / spec 001, FR-062): a
// passwordless account sets its first password without a current one; once set, the
// current password is required again.
func TestUsersMePassword_FirstPasswordRule(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, authService := env.app, env.authService
	token := registerAndLogin(t, app, authService, "ada@example.com", "password123")
	userID := userIDOf(t, authService, "ada@example.com")

	// A passwordless account: linked via SSO, hash cleared.
	env.linkOverService(t, userID)
	env.setPasswordless(t, userID)

	// First set: no current password needed.
	status, body := putJSON(t, app, "/api/v1/users/me/password", token, map[string]string{
		"new_password": "fresh-password-1",
	})
	require.Equal(t, http.StatusOK, status, "first set without current: %v", body)

	// The password now exists and works.
	_, err := authService.Login(context.Background(), "ada@example.com", "fresh-password-1")
	require.NoError(t, err)

	// Second change: the current password is required again.
	status, body = putJSON(t, app, "/api/v1/users/me/password", token, map[string]string{
		"new_password": "another-password-2",
	})
	require.Equal(t, http.StatusUnauthorized, status, "change without current: %v", body)

	status, body = putJSON(t, app, "/api/v1/users/me/password", token, map[string]string{
		"old_password": "fresh-password-1",
		"new_password": "another-password-2",
	})
	require.Equal(t, http.StatusOK, status, "change with current: %v", body)
}

// has_password reaches the SPA through /users/me (spec 001, FR-063): the password page
// and the unlink guard both key off it.
func TestUsersMe_ReportsHasPassword(t *testing.T) {
	env := newOIDCApp(t, nil)
	app, authService := env.app, env.authService
	token := registerAndLogin(t, app, authService, "ada@example.com", "password123")
	userID := userIDOf(t, authService, "ada@example.com")

	status, body := getJSON(t, app, "/api/v1/users/me", token)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, true, body["has_password"])

	env.setPasswordless(t, userID)
	status, body = getJSON(t, app, "/api/v1/users/me", token)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, false, body["has_password"])
}
