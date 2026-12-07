package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"

	"github.com/gumeniukcom/contactshq/internal/hashcap"
)

// The handler half of the hashing bound. When no hashing slot is free, every route that checks
// or writes a password answers 503 with Retry-After — not 401, which would tell a user with the
// right password that it is wrong.
func TestHashingBusy_IsA503WithRetryAfterNotA401(t *testing.T) {
	app := newRegistrationApp(t, true)

	// Everything that needs a hash happens while the hasher is free.
	code, _ := register(t, app, "owner@example.com")
	require.Equal(t, fiber.StatusCreated, code)
	code, body := postJSON(t, app, "/api/v1/auth/login", "", map[string]string{
		"email": "owner@example.com", "password": "correct-horse-battery",
	})
	require.Equal(t, fiber.StatusOK, code)
	token, _ := body["access_token"].(string)
	require.NotEmpty(t, token)

	previous := hashcap.Default
	hashcap.Default = hashcap.New(1, 20*time.Millisecond)
	release, err := hashcap.Default.Acquire(context.Background())
	require.NoError(t, err)

	routes := []struct {
		name, method, path, token string
		body                      map[string]string
	}{
		{"login with the correct password", http.MethodPost, "/api/v1/auth/login", "",
			map[string]string{"email": "owner@example.com", "password": "correct-horse-battery"}},
		{"sign-up", http.MethodPost, "/api/v1/auth/register", "",
			map[string]string{"email": "late@example.com", "password": "correct-horse-battery"}},
		{"password change", http.MethodPut, "/api/v1/users/me/password", token,
			map[string]string{"old_password": "correct-horse-battery", "new_password": "a-new-password-42"}},
	}
	for _, r := range routes {
		raw, err := json.Marshal(r.body)
		require.NoError(t, err)
		req := httptest.NewRequest(r.method, r.path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if r.token != "" {
			req.Header.Set("Authorization", "Bearer "+r.token)
		}

		resp, err := app.Test(req, -1)
		require.NoError(t, err, r.name)
		payload, err := io.ReadAll(resp.Body)
		require.NoError(t, err, r.name)
		require.NoError(t, resp.Body.Close(), r.name)

		require.Equal(t, fiber.StatusServiceUnavailable, resp.StatusCode, "%s: status", r.name)
		require.Equal(t, "1", resp.Header.Get("Retry-After"), "%s: Retry-After", r.name)
		require.JSONEq(t, `{"error":"server busy — try again shortly"}`, string(payload), r.name)
	}

	// Nothing happened while the hasher was busy: the old password still signs in, and the
	// sign-up that was refused did not leave an account behind.
	release()
	hashcap.Default = previous

	code, _ = postJSON(t, app, "/api/v1/auth/login", "", map[string]string{
		"email": "owner@example.com", "password": "correct-horse-battery",
	})
	require.Equal(t, fiber.StatusOK, code, "the password change must not have been applied")

	code, _ = register(t, app, "late@example.com")
	require.Equal(t, fiber.StatusCreated, code, "the refused sign-up must not have created an account")
}
