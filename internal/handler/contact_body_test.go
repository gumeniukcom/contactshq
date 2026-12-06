package handler_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"

	"github.com/gumeniukcom/contactshq/internal/config"
	"github.com/gumeniukcom/contactshq/internal/handler"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// newContactApp wires the real auth and contact stack over an in-memory database. The question
// these tests ask is what a caller gets back for a body, so the body has to travel through the
// route, the handler and the service exactly as it does in production.
func newContactApp(t *testing.T) (*fiber.App, string) {
	t.Helper()

	// One connection only: with plain ":memory:" every pooled connection gets its own
	// database, so the migration and the queries would not see each other.
	sqldb, err := sql.Open(sqliteshim.ShimName, ":memory:?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	sqldb.SetMaxOpenConns(1)
	db := bun.NewDB(sqldb, sqlitedialect.New())
	t.Cleanup(func() { _ = db.Close() })

	require.NoError(t, repository.Migrate(context.Background(), db))

	userRepo := repository.NewBunUserRepository(db)
	abRepo := repository.NewBunAddressBookRepository(db)
	contactRepo := repository.NewBunContactRepository(db)

	authService := service.NewAuthService(userRepo, abRepo, config.AuthConfig{
		JWTSecret:  "0123456789abcdef0123456789abcdef",
		TokenTTL:   time.Hour,
		RefreshTTL: 24 * time.Hour,
	})

	app := fiber.New()
	handler.Register(app, handler.Services{
		Auth:    authService,
		User:    service.NewUserService(userRepo),
		Contact: service.NewContactService(contactRepo, abRepo),
		DB:      db,
	})

	// The first account can always be created; its sign-in yields the bearer token.
	code, _ := register(t, app, "owner@example.com")
	require.Equal(t, fiber.StatusCreated, code)

	code, body := postJSON(t, app, "/api/v1/auth/login", "", map[string]string{
		"email": "owner@example.com", "password": "correct-horse-battery",
	})
	require.Equal(t, fiber.StatusOK, code)
	token, _ := body["access_token"].(string)
	require.NotEmpty(t, token)

	return app, token
}

// contactTotal is how many contacts the owner has.
func contactTotal(t *testing.T, app *fiber.App, token string) int {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/contacts", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var out struct {
		Total int `json:"total"`
	}
	require.NoError(t, json.Unmarshal(raw, &out))
	return out.Total
}

// postContact creates or updates a contact and returns the status and the decoded body.
func postContact(t *testing.T, app *fiber.App, token, method, path string, body string) (int, map[string]any) {
	t.Helper()

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return resp.StatusCode, out
}

// A key the endpoint does not accept is refused, and named. It used to be dropped on the floor:
// the caller sent a contact with categories and got back a 201 without them.
func TestContactCreate_RefusesAnUnknownTopLevelKey(t *testing.T) {
	app, token := newContactApp(t)

	code, body := postContact(t, app, token, http.MethodPost, "/api/v1/contacts",
		`{"first_name":"Ada","categories":["friends"]}`)

	require.Equal(t, fiber.StatusBadRequest, code)
	require.Equal(t, `unknown field "categories": multi-valued and structured properties go inside "fields"`,
		body["error"])
	require.Zero(t, contactTotal(t, app, token), "a refused contact must not be stored")
}

// The key's parent is part of the answer: "photo" on its own would send the caller looking at the
// top level, when what it sent was a photo inside "fields".
func TestContactCreate_NamesTheParentOfAnUnknownNestedKey(t *testing.T) {
	app, token := newContactApp(t)

	code, body := postContact(t, app, token, http.MethodPost, "/api/v1/contacts",
		`{"fields":{"first_name":"Ada","photo":"data:image/png;base64,AAAA"}}`)

	require.Equal(t, fiber.StatusBadRequest, code)
	require.Equal(t, `unknown field "fields.photo"`, body["error"])
}

// A refused update leaves the contact as it was. This is the case that made the silent drop
// dangerous: a caller updating a contact with a key it did not know was ignored got a 200.
func TestContactUpdate_RefusesAnUnknownKeyAndChangesNothing(t *testing.T) {
	app, token := newContactApp(t)

	code, created := postContact(t, app, token, http.MethodPost, "/api/v1/contacts",
		`{"first_name":"Ada","last_name":"Lovelace"}`)
	require.Equal(t, fiber.StatusCreated, code)
	id, _ := created["id"].(string)
	require.NotEmpty(t, id)

	code, body := postContact(t, app, token, http.MethodPut, "/api/v1/contacts/"+id,
		`{"first_name":"Grace","urls":[{"value":"https://example.com"}]}`)

	require.Equal(t, fiber.StatusBadRequest, code)
	require.Equal(t, `unknown field "urls": multi-valued and structured properties go inside "fields"`,
		body["error"])

	code, after := postContact(t, app, token, http.MethodGet, "/api/v1/contacts/"+id, "")
	require.Equal(t, fiber.StatusOK, code)
	require.Equal(t, "Ada", after["first_name"], "a refused update must leave the contact unchanged")
}

// The web form's own payload must keep working. This is every key `toFieldsPayload` emits
// (web/src/utils/contact-form.ts): the strict decoder would otherwise turn a form edit into a
// 400 the moment the two lists disagreed.
func TestContactCreate_AcceptsEverythingTheWebFormSends(t *testing.T) {
	app, token := newContactApp(t)

	code, body := postContact(t, app, token, http.MethodPost, "/api/v1/contacts", `{
		"fields": {
			"first_name": "Ada", "last_name": "Lovelace", "middle_name": "Augusta",
			"name_prefix": "", "name_suffix": "", "nickname": "",
			"org": "Analytical Engines", "department": "Mathematics", "title": "Author",
			"role": "Engineer", "note": "First programmer", "gender": "F", "tz": "Europe/London",
			"geo": "51.53;-0.13", "bday": "1815-12-10", "anniversary": "",
			"emails": [{"value": "ada@example.com", "type": "home", "pref": 1, "label": ""}],
			"phones": [{"value": "+44 20 7946 0000", "type": "cell", "pref": 0, "label": ""}],
			"urls": [{"value": "https://example.com/ada", "type": "", "pref": 0, "label": ""}],
			"ims": [{"value": "ada", "type": "xmpp", "pref": 0, "label": ""}],
			"addresses": [{"type": "home", "street": "12 St James's Square", "city": "London",
				"region": "", "postal_code": "SW1Y 4JH", "country": "United Kingdom"}],
			"categories": ["mathematics", "computing"]
		}
	}`)

	require.Equal(t, fiber.StatusCreated, code, "the web form's payload must be accepted, got %v", body["error"])
	require.Equal(t, "Ada", body["first_name"])
	require.Equal(t, "Lovelace", body["last_name"])
	require.Equal(t, 1, contactTotal(t, app, token))
}

// The flat form is the other documented shape of a contact, and it is unaffected.
func TestContactCreate_AcceptsTheFlatFields(t *testing.T) {
	app, token := newContactApp(t)

	code, body := postContact(t, app, token, http.MethodPost, "/api/v1/contacts",
		`{"first_name":"Grace","last_name":"Hopper","email":"grace@example.com",
		  "phone":"+1 555 0100","org":"US Navy","title":"Rear Admiral","note":"COBOL"}`)

	require.Equal(t, fiber.StatusCreated, code, body["error"])
	require.Equal(t, "Grace", body["first_name"])
	require.Equal(t, "grace@example.com", body["email"])
}

// A body that is not one JSON value was never meaningful; it is still refused, without being
// mistaken for an unknown key.
func TestContactCreate_RefusesTrailingData(t *testing.T) {
	app, token := newContactApp(t)

	code, body := postContact(t, app, token, http.MethodPost, "/api/v1/contacts",
		`{"first_name":"Ada"} {"first_name":"Grace"}`)

	require.Equal(t, fiber.StatusBadRequest, code)
	require.Equal(t, "invalid request body", body["error"])
	require.Zero(t, contactTotal(t, app, token))
}
