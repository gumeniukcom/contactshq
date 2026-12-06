package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

// An internal error must not reach the client verbatim: its text can name tables, file paths
// or hosts. It belongs in the log, and the client gets a fixed string.
func TestErrorHandler_InternalErrorIsNotDisclosed(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)

	app := fiber.New(fiber.Config{ErrorHandler: newErrorHandler(zap.New(core))})
	app.Get("/boom", func(_ *fiber.Ctx) error {
		return errors.New("pq: relation \"users\" does not exist at /var/lib/secret")
	})

	req := httptest.NewRequest("GET", "/boom", nil)
	req.Header.Set("X-Request-ID", "req-42")
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	require.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	require.NotContains(t, string(body), "relation")
	require.NotContains(t, string(body), "/var/lib/secret")
	// The body shape is part of the contract: web/src/api/client.ts reads {"error": "..."}.
	require.JSONEq(t, `{"error":"internal server error"}`, string(body))

	entries := logs.FilterMessage("unhandled request error").All()
	require.Len(t, entries, 1, "the cause must be logged")
	require.Contains(t, entries[0].ContextMap()["error"], "relation")
	require.Equal(t, "req-42", entries[0].ContextMap()["request_id"])
}

// A *fiber.Error carries a message this application chose, so it stays visible — otherwise
// every 404 and 413 would degrade into the same opaque string.
func TestErrorHandler_FiberErrorKeepsItsMessageAndStatus(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)

	app := fiber.New(fiber.Config{ErrorHandler: newErrorHandler(zap.New(core))})
	app.Get("/nope", func(_ *fiber.Ctx) error {
		return fiber.NewError(fiber.StatusNotFound, "contact not found")
	})

	resp, err := app.Test(httptest.NewRequest("GET", "/nope", nil))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	require.Equal(t, fiber.StatusNotFound, resp.StatusCode)
	require.JSONEq(t, `{"error":"contact not found"}`, string(body))
	require.Zero(t, logs.Len(), "a deliberate 4xx is not an internal failure")
}

// Fiber's own 404 for an unrouted path travels the same handler and must keep its status.
func TestErrorHandler_UnroutedPathStays404(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: newErrorHandler(zap.NewNop())})

	resp, err := app.Test(httptest.NewRequest("GET", "/no/such/route", nil))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	require.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

// newMiddlewareApp is the global middleware stack over one route, so a test can see what runs
// ahead of every route without booting the server.
func newMiddlewareApp(t *testing.T, logs *zap.Logger) *fiber.App {
	t.Helper()

	app := fiber.New(fiber.Config{ErrorHandler: newErrorHandler(logs)})
	registerMiddleware(app, logs)
	app.Get("/boom", func(_ *fiber.Ctx) error {
		panic("pq: password authentication failed for user \"contactshq\"")
	})
	return app
}

// A panic in a route must not take the process down, and the recovery must go through the
// application's error handler: the panic text names internals and stays in the log.
func TestRegisterMiddleware_RecoversAPanicWithoutDisclosingIt(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	app := newMiddlewareApp(t, zap.New(core))

	resp, err := app.Test(httptest.NewRequest("GET", "/boom", nil))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	require.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	require.JSONEq(t, `{"error":"internal server error"}`, string(body))

	// The request logger runs ahead of the route: it assigned this request an id and echoed it.
	require.NotEmpty(t, resp.Header.Get("X-Request-Id"))

	// The panic was recorded, with the id an operator can search for.
	require.Len(t, logs.FilterMessage("unhandled request error").All(), 1)
	require.Contains(t, logs.All()[0].Message+" "+logs.All()[0].ContextMap()["error"].(string), "password authentication failed")
}

// Nothing in the product is served from another origin, so the server sends no CORS headers —
// not on a simple request, and not on a preflight. It used to install the framework's default,
// which answers every Origin.
func TestRegisterMiddleware_SendsNoCORSHeaders(t *testing.T) {
	app := newMiddlewareApp(t, zap.NewNop())

	simple := httptest.NewRequest("GET", "/boom", nil)
	simple.Header.Set("Origin", "https://somewhere-else.example")
	resp, err := app.Test(simple)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	for name, values := range resp.Header {
		if strings.HasPrefix(name, "Access-Control-") {
			t.Fatalf("simple request: unexpected CORS header %s: %v", name, values)
		}
	}

	preflight := httptest.NewRequest(http.MethodOptions, "/boom", nil)
	preflight.Header.Set("Origin", "https://somewhere-else.example")
	preflight.Header.Set("Access-Control-Request-Method", "POST")
	resp, err = app.Test(preflight)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	for name, values := range resp.Header {
		if strings.HasPrefix(name, "Access-Control-") {
			t.Fatalf("preflight: unexpected CORS header %s: %v", name, values)
		}
	}
}
