package mcp_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	chqmcp "github.com/gumeniukcom/contactshq/internal/mcp"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// authTransport stamps the Authorization header on every request the SDK client makes.
type authTransport struct {
	auth string
}

func (a authTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Header.Set("Authorization", a.auth)
	return http.DefaultTransport.RoundTrip(r)
}

// connectClient connects the official SDK client to a test server, the way a real
// assistant would: streamable HTTP, no SSE stream, credentials in the header.
func connectClient(t *testing.T, url, auth string) *sdkmcp.ClientSession {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
	transport := &sdkmcp.StreamableClientTransport{
		Endpoint:             url,
		HTTPClient:           &http.Client{Transport: authTransport{auth: auth}},
		DisableStandaloneSSE: true, // stateless server: no GET stream exists to open
	}
	session, err := client.Connect(ctx, transport, nil)
	require.NoError(t, err, "initialize handshake failed")
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func callTool(t *testing.T, session *sdkmcp.ClientSession, name string, args map[string]any) *sdkmcp.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := session.CallTool(ctx, &sdkmcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err, "CallTool(%s) failed at the protocol level", name)
	return res
}

// toolResultJSON decodes a tool result's structured content back into a Go value.
func toolResultJSON(t *testing.T, res *sdkmcp.CallToolResult, out any) {
	t.Helper()
	require.False(t, res.IsError, "tool call reported an error: %s", toolErrorText(res))
	raw, err := json.Marshal(res.StructuredContent)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, out))
}

func toolErrorText(res *sdkmcp.CallToolResult) string {
	for _, c := range res.Content {
		if tc, ok := c.(*sdkmcp.TextContent); ok {
			return tc.Text
		}
	}
	return ""
}

type toolContact struct {
	ID        string `json:"id"`
	ETag      string `json:"etag"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Note      string `json:"note"`
	Email     string `json:"email"`
}

type toolListResult struct {
	Contacts []struct {
		ID        string `json:"id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		ETag      string `json:"etag"`
	} `json:"contacts"`
	Total int `json:"total"`
	Limit int `json:"limit"`
}

// TestMCPEndToEnd drives initialize → tools/list → every tool, with the official SDK
// client, as the Bearer-authenticated user. This is SC-001's enforcer.
func TestMCPEndToEnd(t *testing.T) {
	stack := newTestStack(t)
	userID := registerUser(t, stack, "u@example.com", "master-password", "Anna", "Pavlova")
	session := connectClient(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"))

	// tools/list: the five tools, with descriptions and schemas.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list, err := session.ListTools(ctx, &sdkmcp.ListToolsParams{})
	require.NoError(t, err)
	names := map[string]bool{}
	for _, tool := range list.Tools {
		names[tool.Name] = true
		require.NotEmpty(t, tool.Description, "tool %s has no description", tool.Name)
		require.NotNil(t, tool.InputSchema, "tool %s has no input schema", tool.Name)
	}
	for _, want := range []string{"list_contacts", "get_contact", "create_contact", "update_contact", "delete_contact"} {
		require.True(t, names[want], "tool %s missing from tools/list", want)
	}
	require.Len(t, names, 5, "exactly five tools in v1")

	// create_contact.
	created := callTool(t, session, "create_contact", map[string]any{
		"first_name": "Sveta", "last_name": "Alexeeva", "note": "met at the conference",
	})
	var newContact toolContact
	toolResultJSON(t, created, &newContact)
	require.NotEmpty(t, newContact.ID)
	require.NotEmpty(t, newContact.ETag)
	require.Equal(t, "Sveta", newContact.FirstName)

	// The HTTP API sees it too — same store, same service.
	stored, err := stack.contacts.GetByID(context.Background(), userID, newContact.ID)
	require.NoError(t, err)
	require.Equal(t, "met at the conference", stored.Note)

	// list_contacts finds it by query.
	listed := callTool(t, session, "list_contacts", map[string]any{"query": "sveta"})
	var page toolListResult
	toolResultJSON(t, listed, &page)
	require.Equal(t, 1, page.Total)
	require.Equal(t, newContact.ID, page.Contacts[0].ID)

	// get_contact returns the full shape, no raw vCard and no photo blob.
	got := callTool(t, session, "get_contact", map[string]any{"id": newContact.ID})
	raw, err := json.Marshal(got.StructuredContent)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "vcard_data")
	require.NotContains(t, string(raw), "photo")
	var shape struct {
		Emails []any `json:"emails"`
	}
	require.NoError(t, json.Unmarshal(raw, &shape))
	require.NotNil(t, shape.Emails, "emails must be a list, never null")

	// update_contact with the current etag.
	updated := callTool(t, session, "update_contact", map[string]any{
		"id": newContact.ID, "etag": newContact.ETag, "email": "sveta@example.com",
	})
	var after toolContact
	toolResultJSON(t, updated, &after)
	require.Equal(t, "sveta@example.com", after.Email)
	require.NotEqual(t, newContact.ETag, after.ETag, "the etag must move on every write")

	// delete_contact with the new etag.
	deleted := callTool(t, session, "delete_contact", map[string]any{"id": newContact.ID, "etag": after.ETag})
	require.False(t, deleted.IsError, "delete failed: %s", toolErrorText(deleted))

	_, err = stack.contacts.GetByID(context.Background(), userID, newContact.ID)
	require.Error(t, err, "contact still readable through the HTTP service after delete")
}

// TestMCPClientBasicAuth is the same round trip, authenticated with an app password —
// the long-lived credential story (SC-005's half that needs no clock).
func TestMCPClientBasicAuth(t *testing.T) {
	stack := newTestStack(t)
	userID := registerUser(t, stack, "u@example.com", "master-password", "Anna", "Pavlova")
	token, _, err := stack.appPw.Create(context.Background(), userID, "assistant")
	require.NoError(t, err)

	session := connectClient(t, stack.ts.URL, basicAuth("u@example.com", token))
	listed := callTool(t, session, "list_contacts", nil)
	var page toolListResult
	toolResultJSON(t, listed, &page)
	require.Equal(t, 1, page.Total)
}

// TestTools_CrossUserIdsAreNonexistent: user B cannot see, mutate or delete user A's
// contact — the failure is identical to an unknown id (SC-002).
func TestTools_CrossUserIdsAreNonexistent(t *testing.T) {
	stack := newTestStack(t)
	userA := registerUser(t, stack, "a@example.com", "master-password", "Anna", "Pavlova")
	registerUser(t, stack, "b@example.com", "master-password", "", "")

	contact, err := stack.contacts.Create(context.Background(), userA, service.CreateContactInput{
		FirstName: "Anna", LastName: "Pavlova",
	})
	require.NoError(t, err)

	session := connectClient(t, stack.ts.URL, bearerAuth(t, stack, "b@example.com", "master-password"))

	got := callTool(t, session, "get_contact", map[string]any{"id": contact.ID})
	require.True(t, got.IsError)
	require.Contains(t, toolErrorText(got), "contact not found")

	updated := callTool(t, session, "update_contact", map[string]any{"id": contact.ID, "etag": contact.ETag, "note": "hijack"})
	require.True(t, updated.IsError)
	require.Contains(t, toolErrorText(updated), "contact not found")

	deleted := callTool(t, session, "delete_contact", map[string]any{"id": contact.ID, "etag": contact.ETag})
	require.True(t, deleted.IsError)
	require.Contains(t, toolErrorText(deleted), "contact not found")

	// And nothing was written.
	stored, err := stack.contacts.GetByID(context.Background(), userA, contact.ID)
	require.NoError(t, err)
	require.Empty(t, stored.Note)
}

// TestTools_StaleETagBlocksMutations: both update and delete refuse an etag the caller
// read before someone else wrote (SC-006), and nothing changes.
func TestTools_StaleETagBlocksMutations(t *testing.T) {
	stack := newTestStack(t)
	userID := registerUser(t, stack, "u@example.com", "master-password", "", "")

	contact, err := stack.contacts.Create(context.Background(), userID, service.CreateContactInput{
		FirstName: "Anna", LastName: "Pavlova", Note: "original",
	})
	require.NoError(t, err)
	staleETag := contact.ETag

	// Someone else writes between the read and the mutation.
	_, err = stack.contacts.Update(context.Background(), userID, contact.ID, service.UpdateContactInput{
		Note: ptr("changed by someone else"),
	})
	require.NoError(t, err)

	session := connectClient(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"))

	updated := callTool(t, session, "update_contact", map[string]any{
		"id": contact.ID, "etag": staleETag, "note": "stale write attempt",
	})
	require.True(t, updated.IsError)
	require.Contains(t, toolErrorText(updated), "changed since it was read")

	deleted := callTool(t, session, "delete_contact", map[string]any{"id": contact.ID, "etag": staleETag})
	require.True(t, deleted.IsError)
	require.Contains(t, toolErrorText(deleted), "changed since it was read")

	// Nothing was written by either attempt.
	stored, err := stack.contacts.GetByID(context.Background(), userID, contact.ID)
	require.NoError(t, err)
	require.Equal(t, "changed by someone else", stored.Note)
}

// TestTools_AuditLineRecordsIdentityNotContent: every tools/call leaves one structured
// line with who and which credential; argument content never appears (FR-009.1).
func TestTools_AuditLineRecordsIdentityNotContent(t *testing.T) {
	stack := newTestStack(t)
	userID := registerUser(t, stack, "u@example.com", "master-password", "", "")
	token, _, err := stack.appPw.Create(context.Background(), userID, "assistant")
	require.NoError(t, err)

	session := connectClient(t, stack.ts.URL, basicAuth("u@example.com", token))
	sentinel := "super-secret-note-content"
	callTool(t, session, "create_contact", map[string]any{
		"first_name": "Anna", "last_name": "Pavlova", "note": sentinel,
	})

	var sawAudit bool
	for _, entry := range stack.logs.All() {
		if entry.Message == "mcp tool call" {
			sawAudit = true
			ctxMap := fmt.Sprint(entry.ContextMap())
			require.Contains(t, ctxMap, "create_contact")
			require.Contains(t, ctxMap, userID)
			require.Contains(t, ctxMap, "app_password")
		}
	}
	require.True(t, sawAudit, "no audit line was written for the tool call")

	// The argument content never appears — in the audit line or anywhere else.
	for _, entry := range stack.logs.All() {
		require.NotContains(t, fmt.Sprint(entry), sentinel)
	}
}

// TestTools_ResultBound: a projection larger than the configured bound is an explicit
// error naming the HTTP API, never a truncated body (FR-011).
func TestTools_ResultBound(t *testing.T) {
	stack := newTestStack(t)
	userID := registerUser(t, stack, "u@example.com", "master-password", "", "")

	contact, err := stack.contacts.Create(context.Background(), userID, service.CreateContactInput{
		FirstName: "Big", LastName: "Card", Note: "x",
	})
	require.NoError(t, err)

	// A second handler over the same stack with a bound no full contact can fit under.
	tinyServer := chqmcp.NewServer(chqmcp.ServerOptions{
		Version:        "test",
		Contacts:       stack.contacts,
		MaxResultBytes: 16,
	})
	tinyHandler := chqmcp.NewHandler(tinyServer, stack.basicAuthn, stack.authSvc, nil, chqmcp.HandlerOptions{
		MaxRequestBodyBytes: 2 << 20,
	})
	tinyTS := httptest.NewServer(tinyHandler)
	t.Cleanup(tinyTS.Close)

	session := connectClient(t, tinyTS.URL, bearerAuth(t, stack, "u@example.com", "master-password"))
	got := callTool(t, session, "get_contact", map[string]any{"id": contact.ID})
	require.True(t, got.IsError)
	require.Contains(t, toolErrorText(got), "too large")
}

// TestTools_UnknownArgumentKeyIsRejected: a typo'd field must fail the call, not vanish
// into a silent no-op — parity with the HTTP API's strict body decoding (FR-004.6).
func TestTools_UnknownArgumentKeyIsRejected(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")
	session := connectClient(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name:      "create_contact",
		Arguments: map[string]any{"first_name": "Typo", "frist_name": "Typo"},
	})
	require.NoError(t, err)
	// The call must fail loudly — silently dropping the unknown key would create a
	// contact named nothing.
	require.True(t, res.IsError, "unknown argument key was accepted")
	// The SDK's schema validation refuses the extra property, naming only the argument
	// name — argument names may appear in errors, values may not (FR-010).
	require.Contains(t, toolErrorText(res), "frist_name")
	for _, leak := range []string{"Typo", "first_name"} {
		require.NotContains(t, toolErrorText(res), leak)
	}

	// And nothing was created by the rejected call.
	listed := callTool(t, session, "list_contacts", nil)
	var page toolListResult
	toolResultJSON(t, listed, &page)
	require.Equal(t, 0, page.Total)
}

// TestAdvertisedMetadata: descriptions carry the load-bearing warnings — the
// full-replacement semantics on update, the etag gate, the permanence of delete.
func TestAdvertisedMetadata(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")
	session := connectClient(t, stack.ts.URL, bearerAuth(t, stack, "u@example.com", "master-password"))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	list, err := session.ListTools(ctx, &sdkmcp.ListToolsParams{})
	require.NoError(t, err)

	desc := map[string]string{}
	for _, tool := range list.Tools {
		desc[tool.Name] = tool.Description
	}
	require.Contains(t, desc["update_contact"], "REPLACES", "the full-replacement warning is missing")
	require.Contains(t, desc["update_contact"], "etag", "the etag gate is missing from update_contact")
	require.Contains(t, desc["delete_contact"], "permanent", "the permanence warning is missing")
	require.Contains(t, desc["delete_contact"], "no undo", "the no-undo warning is missing")
}

// TestBasicAuthSharedBudget: hammering /mcp with garbage Basic credentials throttles the
// address for the whole process — the budget is shared with CardDAV's authenticator.
func TestBasicAuthSharedBudget(t *testing.T) {
	stack := newTestStack(t)
	registerUser(t, stack, "u@example.com", "master-password", "", "")

	auth := basicAuth("u@example.com", "wrong-password")
	var saw429 bool
	for i := 0; i < 12 && !saw429; i++ {
		res, _ := jsonRPCPost(t, stack.ts.URL, auth, "application/json", toolsListRequest)
		if res.StatusCode == http.StatusTooManyRequests {
			saw429 = true
		}
	}
	require.True(t, saw429, "a source that keeps guessing was never throttled")
}

func ptr(s string) *string { return &s }
