package mcp_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/gumeniukcom/contactshq/internal/authn"
	"github.com/gumeniukcom/contactshq/internal/config"
	chqmcp "github.com/gumeniukcom/contactshq/internal/mcp"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// newTestStack builds the real composition the endpoint runs with in production: sqlite
// in memory, the real repositories and services, one shared Basic authenticator, and the
// MCP handler in front of an httptest server.
type testStack struct {
	ts         *httptest.Server
	logs       *observer.ObservedLogs
	authSvc    *service.AuthService
	contacts   *service.ContactService
	appPw      *service.AppPasswordService
	appPwRepo  repository.AppPasswordRepository
	handler    *chqmcp.Handler
	basicAuthn *authn.Authenticator
}

func newTestStack(t *testing.T, opts ...func(*chqmcp.HandlerOptions)) *testStack {
	t.Helper()
	ctx := context.Background()

	sqldb, err := sql.Open(sqliteshim.ShimName, ":memory:?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	sqldb.SetMaxOpenConns(1)
	db := bun.NewDB(sqldb, sqlitedialect.New())
	t.Cleanup(func() { _ = db.Close() })

	require.NoError(t, repository.Migrate(ctx, db))

	userRepo := repository.NewBunUserRepository(db)
	abRepo := repository.NewBunAddressBookRepository(db)
	contactRepo := repository.NewBunContactRepository(db)
	appPwRepo := repository.NewBunAppPasswordRepository(db)

	authCfg := config.AuthConfig{
		JWTSecret:  "0123456789abcdef0123456789abcdef",
		TokenTTL:   time.Hour,
		RefreshTTL: 168 * time.Hour,
	}
	authSvc := service.NewAuthService(userRepo, abRepo, authCfg)
	contacts := service.NewContactService(contactRepo, abRepo)
	appPw := service.NewAppPasswordService(appPwRepo)

	core, logs := observer.New(zap.InfoLevel)
	logger := zap.New(core)

	basicAuthn := authn.New(userRepo, appPwRepo, nil)
	// The composition root wires credential invalidation into the shared authenticator, so
	// a deleted app password stops opening every Basic mount immediately — this stack
	// mirrors that wiring, which is what the revocation test exercises.
	appPw.WithCredentialInvalidator(userRepo, basicAuthn.InvalidateEmail)

	server := chqmcp.NewServer(chqmcp.ServerOptions{
		Version:        "test",
		Contacts:       contacts,
		Logger:         logger,
		MaxResultBytes: 2 << 20,
	})

	handlerOpts := chqmcp.HandlerOptions{MaxRequestBodyBytes: 2 << 20}
	for _, o := range opts {
		o(&handlerOpts)
	}
	handler := chqmcp.NewHandler(server, basicAuthn, authSvc, logger, handlerOpts)

	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	return &testStack{
		ts:         ts,
		logs:       logs,
		authSvc:    authSvc,
		contacts:   contacts,
		appPw:      appPw,
		appPwRepo:  appPwRepo,
		handler:    handler,
		basicAuthn: basicAuthn,
	}
}

// --- raw JSON-RPC helpers, for the gate and content-type assertions ---

func jsonRPCPost(t *testing.T, url, auth, contentType string, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader([]byte(body)))
	require.NoError(t, err)
	req.Header.Set("Content-Type", contentType)
	// The streamable-HTTP transport requires the client to name what it accepts; the SDK
	// answers 400 otherwise, per protocol §2.1.
	req.Header.Set("Accept", "application/json, text/event-stream")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res, string(raw)
}

func bearerAuth(t *testing.T, stack *testStack, email, password string) string {
	t.Helper()
	pair, err := stack.authSvc.Login(context.Background(), email, password)
	require.NoError(t, err)
	return "Bearer " + pair.AccessToken
}

func basicAuth(email, secret string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(email+":"+secret))
}

func registerUser(t *testing.T, stack *testStack, email, password, firstName, lastName string) string {
	t.Helper()
	user, err := stack.authSvc.RegisterBypassPolicy(context.Background(), email, password, "Test User")
	require.NoError(t, err)
	if firstName != "" || lastName != "" {
		_, err := stack.contacts.Create(context.Background(), user.ID, service.CreateContactInput{
			FirstName: firstName,
			LastName:  lastName,
			Email:     email,
		})
		require.NoError(t, err)
	}
	return user.ID
}

const toolsListRequest = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`

// --- the auth wrapper and the pre-SDK gates ---

func TestHandler_UnauthenticatedRequestsAreRefusedBeforeParsing(t *testing.T) {
	stack := newTestStack(t)

	cases := []struct {
		name string
		auth string
	}{
		{"no header", ""},
		{"empty bearer", "Bearer "},
		{"garbage token", "Bearer not-a-jwt"},
		{"unknown scheme", "Digest dGVzdA=="},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, _ := jsonRPCPost(t, stack.ts.URL, tc.auth, "application/json", toolsListRequest)
			require.Equal(t, http.StatusUnauthorized, res.StatusCode, tc.name)
			require.Contains(t, res.Header.Get("WWW-Authenticate"), `Basic realm="ContactsHQ"`)
			require.Contains(t, res.Header.Get("WWW-Authenticate"), "Bearer")
		})
	}
}

func TestHandler_RefreshTokenIsRejected(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")
	pair, err := stack.authSvc.Login(context.Background(), "u@example.com", "master-password")
	require.NoError(t, err)

	res, _ := jsonRPCPost(t, stack.ts.URL, "Bearer "+pair.RefreshToken, "application/json", toolsListRequest)
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestHandler_ValidBearerPasses(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")

	res, body := jsonRPCPost(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"), "application/json", toolsListRequest)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, body, "list_contacts")
}

func TestHandler_BasicWithAppPasswordPassesAndAccountPasswordDoesNot(t *testing.T) {
	stack := newTestStack(t)
	userID := registerUser(t, stack, "u@example.com", "master-password", "", "")

	token, _, err := stack.appPw.Create(context.Background(), userID, "mcp")
	require.NoError(t, err)

	// The app password opens the endpoint.
	res, body := jsonRPCPost(t, stack.ts.URL, basicAuth("u@example.com", token), "application/json", toolsListRequest)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Contains(t, body, "list_contacts")

	// The account password does not — and the refusal looks exactly like a wrong password.
	resAcct, _ := jsonRPCPost(t, stack.ts.URL, basicAuth("u@example.com", "master-password"), "application/json", toolsListRequest)
	resWrong, _ := jsonRPCPost(t, stack.ts.URL, basicAuth("u@example.com", "not-the-password"), "application/json", toolsListRequest)
	require.Equal(t, resWrong.StatusCode, resAcct.StatusCode)
	require.Equal(t, resWrong.Status, resAcct.Status)

	// Deletion revokes immediately: the very next call is 401, no TTL grace. The service
	// path is the production path — it fires the invalidation a repository-only delete
	// would not.
	pw, err := stack.appPwRepo.ListByUser(context.Background(), userID)
	require.NoError(t, err)
	require.NoError(t, stack.appPw.Delete(context.Background(), userID, pw[0].ID))
	resAfter, _ := jsonRPCPost(t, stack.ts.URL, basicAuth("u@example.com", token), "application/json", toolsListRequest)
	require.Equal(t, http.StatusUnauthorized, resAfter.StatusCode)
}

func TestHandler_GarbageBasicFloodIsThrottled(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")

	auth := basicAuth("u@example.com", "wrong-password")
	var saw429 bool
	for i := 0; i < 12 && !saw429; i++ {
		res, _ := jsonRPCPost(t, stack.ts.URL, auth, "application/json", toolsListRequest)
		if res.StatusCode == http.StatusTooManyRequests {
			saw429 = true
			require.NotEmpty(t, res.Header.Get("Retry-After"))
		}
	}
	require.True(t, saw429, "a source that keeps guessing was never throttled")
}

func TestHandler_NonJSONContentTypeIsRefused(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")

	res, _ := jsonRPCPost(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"), "text/plain", toolsListRequest)
	require.Equal(t, http.StatusUnsupportedMediaType, res.StatusCode)
}

func TestHandler_TopLevelArrayIsRefused(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")

	batch := `[` + toolsListRequest + `,` + toolsListRequest + `]`
	res, _ := jsonRPCPost(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"), "application/json", batch)
	require.Equal(t, http.StatusBadRequest, res.StatusCode)

	// Nothing beyond the gate ran: the flood of messages inside never reached the SDK.
}

func TestHandler_ResponsesAreApplicationJSON(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")

	res, _ := jsonRPCPost(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"), "application/json", toolsListRequest)
	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, "application/json", res.Header.Get("Content-Type"))
}

func TestHandler_BadVerbsGet401Before405WhenUnauthenticated(t *testing.T) {
	stack := newTestStack(t)

	req, err := http.NewRequest(http.MethodGet, stack.ts.URL, nil)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	// The wrapper's precedence: unauthenticated GET is 401, not the transport's 405.
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

// --- an authenticated bad verb reaches the SDK's stateless 405 ---

func TestHandler_AuthenticatedBadVerbGets405(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")

	req, err := http.NewRequest(http.MethodGet, stack.ts.URL, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", bearerAuth(t, stack, "u@example.com", "master-password"))
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer res.Body.Close()
	require.Equal(t, http.StatusMethodNotAllowed, res.StatusCode)
}

// --- SDK-level protocol errors stay static: no internals on the wire ---

func TestHandler_MalformedFramesGetStaticErrors(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")
	auth := bearerAuth(t, stack, "u@example.com", "master-password")

	for name, body := range map[string]string{
		"not json":        `~not json at all~`,
		"unknown method":  `{"jsonrpc":"2.0","id":7,"method":"water/inject"}`,
		"missing jsonrpc": `{"id":7,"method":"tools/list"}`,
	} {
		t.Run(name, func(t *testing.T) {
			res, raw := jsonRPCPost(t, stack.ts.URL, auth, "application/json", body)
			require.Contains(t, []int{http.StatusOK, http.StatusBadRequest}, res.StatusCode)
			// Whatever the SDK answered, it must not leak Go internals or file paths.
			for _, leak := range []string{".go", "goroutine", "panic", "sql", "/private/"} {
				require.NotContains(t, raw, leak)
			}
		})
	}
}
