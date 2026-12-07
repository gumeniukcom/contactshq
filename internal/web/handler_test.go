package web_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"

	"github.com/gumeniukcom/contactshq/internal/web"
)

func newWebApp(t *testing.T) *fiber.App {
	t.Helper()
	app := fiber.New()
	web.RegisterRoutes(app)
	return app
}

func getBody(t *testing.T, app *fiber.App, path string) (int, http.Header, string) {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, resp.Header, string(raw)
}

// The pages' stylesheet is served by the server itself. It replaced a Tailwind CDN script, which
// left an air-gapped instance serving both pages unstyled and made every visitor's browser phone
// a third party just to view them.
func TestServerCSS_IsServedByTheServer(t *testing.T) {
	app := newWebApp(t)

	code, header, body := getBody(t, app, "/static/server.css")
	require.Equal(t, fiber.StatusOK, code)
	require.Equal(t, "text/css; charset=utf-8", header.Get("Content-Type"))
	require.NotEmpty(t, header.Get("Cache-Control"), "an immutable stylesheet should be cacheable")
	require.NotEmpty(t, body)
	require.Contains(t, body, "ContactsHQ", "the served bytes are the embedded file, not an empty route")
}

// Both server-rendered pages link the local stylesheet and reference no remote resource. The
// setup guide does contain https URLs in its text — the CardDAV addresses it tells a user to
// type — so the assertion is about references the browser fetches, not about the words on the
// page.
func TestServerPages_LinkTheLocalStylesheetAndNothingRemote(t *testing.T) {
	app := newWebApp(t)

	for _, path := range []string{"/", "/setup"} {
		code, _, body := getBody(t, app, path)
		require.Equal(t, fiber.StatusOK, code, path)
		require.Contains(t, body, `<link rel="stylesheet" href="/static/server.css" />`, path)
		require.NotContains(t, body, "cdn.tailwindcss.com", path)
		for _, attr := range []string{`src="http`, `href="http`} {
			require.NotContains(t, body, attr, "%s must not load a remote resource", path)
		}
	}
}

// The stylesheet is hand-written against the class names the two templates use. This is the pin
// that keeps that true: a class added to a template without a rule here fails the build instead
// of silently rendering unstyled.
func TestServerCSS_CoversEveryClassTheTemplatesUse(t *testing.T) {
	app := newWebApp(t)

	// Every class token that appears in a class attribute of either template.
	used := map[string]bool{}
	for _, path := range []string{"/", "/setup"} {
		_, _, body := getBody(t, app, path)
		for _, m := range regexp.MustCompile(`class="([^"]+)"`).FindAllStringSubmatch(body, -1) {
			for _, token := range strings.Fields(m[1]) {
				used[token] = true
			}
		}
	}
	require.NotEmpty(t, used)

	// Every selector the stylesheet declares, as bare class names.
	_, _, css := getBody(t, app, "/static/server.css")
	declared := map[string]bool{}
	for _, m := range regexp.MustCompile(`\.([A-Za-z0-9_-]+(?:\\:[A-Za-z0-9_-]+)*)`).FindAllStringSubmatch(css, -1) {
		declared[strings.ReplaceAll(m[1], `\`, "")] = true
	}

	missing := []string{}
	for token := range used {
		if !declared[token] {
			missing = append(missing, token)
		}
	}
	require.Empty(t, missing,
		"classes used by the templates with no rule in server.css — they would render unstyled")
}
