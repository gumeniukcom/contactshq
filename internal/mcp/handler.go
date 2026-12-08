package mcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	"github.com/gumeniukcom/contactshq/internal/authn"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// TokenValidator is the auth service's access-token check, an interface so tests need not
// build a real one. Refresh tokens are rejected by it already: validation is typed to
// access tokens.
type TokenValidator interface {
	ValidateToken(token string) (*service.Claims, error)
}

// Identity is who is calling, established by the wrapper before any MCP parsing and read
// by the tool handlers from the request context. It is never taken from tool arguments.
type Identity struct {
	UserID        string
	Email         string
	Credential    string // "jwt" or an authn.CredentialKind
	AppPasswordID string
}

type identityKey struct{}

func withIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}

func identityFrom(ctx context.Context) Identity {
	id, _ := ctx.Value(identityKey{}).(Identity)
	return id
}

type requestIDKey struct{}

func withRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func requestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// Handler serves the MCP endpoint: it authenticates the request with the instance's own
// credentials, applies the two pre-SDK gates (spec 009 FR-013), and delegates to the
// SDK's stateless streamable-HTTP handler.
//
// Two options carry load-bearing meaning and must both be set: Stateless (no sessions,
// GET/DELETE answered 405) and JSONResponse (every POST answered application/json — the
// SDK default is text/event-stream, and only this option changes it). MaxRequestBodyBytes
// is the 2 MiB policy cap; the SDK default is 4 MiB.
type Handler struct {
	sdk     http.Handler
	auth    *authn.Authenticator
	tokens  TokenValidator
	logger  *zap.Logger
	maxBody int64
}

// HandlerOptions tunes the wrapper. MaxRequestBodyBytes is the body policy cap — the
// same value the JSON API endpoints carry, computed where that policy lives.
type HandlerOptions struct {
	MaxRequestBodyBytes int64
}

// NewHandler wraps an MCP server in the auth and gate layer.
func NewHandler(server *sdkmcp.Server, auth *authn.Authenticator, tokens TokenValidator, logger *zap.Logger, opts HandlerOptions) *Handler {
	sdk := sdkmcp.NewStreamableHTTPHandler(func(*http.Request) *sdkmcp.Server { return server }, &sdkmcp.StreamableHTTPOptions{
		Stateless:           true,
		JSONResponse:        true,
		MaxRequestBodyBytes: opts.MaxRequestBodyBytes,
	})
	return &Handler{
		sdk:     sdk,
		auth:    auth,
		tokens:  tokens,
		logger:  logger,
		maxBody: opts.MaxRequestBodyBytes,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	identity, ok := h.authenticate(w, r)
	if !ok {
		return // 401 or 429 already written
	}

	if r.Method == http.MethodPost {
		if !isJSONContentType(r.Header.Get("Content-Type")) {
			// This gate is the CSRF barrier (spec 009 FR-013): the server ships no CORS,
			// and a browser cannot send this content type with credentials cross-origin
			// without a preflight that nothing here will approve.
			http.Error(w, "content type must be application/json", http.StatusUnsupportedMediaType)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, h.maxBody+1))
		if err != nil {
			http.Error(w, "could not read request body", http.StatusBadRequest)
			return
		}
		if isBatchBody(body) {
			// Exactly one JSON-RPC message per request: the SDK implements batch
			// handling for legacy protocol revisions, and nothing else bounds a body
			// full of thousands of calls.
			http.Error(w, "one JSON-RPC message per request; batches are not accepted", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
	}

	ctx := withRequestID(r.Context(), requestID(r))
	ctx = withIdentity(ctx, identity)
	h.sdk.ServeHTTP(w, r.WithContext(ctx))
}

// authenticate establishes who is calling. The wrapper's precedence is part of the
// contract (spec 009 FR-006.3): 401 (and 429) come before anything the transport would
// answer, including the stateless 405 for bad verbs.
func (h *Handler) authenticate(w http.ResponseWriter, r *http.Request) (Identity, bool) {
	header := r.Header.Get("Authorization")
	parts := strings.SplitN(header, " ", 2)

	if len(parts) == 2 && strings.EqualFold(parts[0], "bearer") {
		claims, err := h.tokens.ValidateToken(parts[1])
		if err != nil {
			unauthorized(w)
			return Identity{}, false
		}
		return Identity{UserID: claims.UserID, Email: claims.Email, Credential: "jwt"}, true
	}

	if len(parts) == 2 && strings.EqualFold(parts[0], "basic") {
		email, password, ok := decodeBasic(parts[1])
		if !ok {
			unauthorized(w)
			return Identity{}, false
		}
		verdict, throttled := h.auth.Authenticate(r.Context(), email, password, h.auth.ClientIP(r), false)
		if throttled {
			w.Header().Set("Retry-After", strconv.Itoa(int(authn.BlockDuration.Seconds())))
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return Identity{}, false
		}
		if !verdict.OK {
			unauthorized(w)
			return Identity{}, false
		}
		return Identity{
			UserID:        verdict.UserID,
			Email:         verdict.UserEmail,
			Credential:    string(verdict.Kind),
			AppPasswordID: verdict.AppPasswordID,
		}, true
	}

	unauthorized(w)
	return Identity{}, false
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="ContactsHQ", Bearer`)
	http.Error(w, "Unauthorized", http.StatusUnauthorized)
}

func decodeBasic(encoded string) (email, password string, ok bool) {
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", "", false
	}
	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func isJSONContentType(ct string) bool {
	if ct == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	return err == nil && mediaType == "application/json"
}

func isBatchBody(body []byte) bool {
	trimmed := bytes.TrimLeft(body, " \t\r\n")
	return len(trimmed) > 0 && trimmed[0] == '['
}

// requestID reuses the X-Request-Id header the request logger keys on, so a client that
// sends one gets correlated lines; otherwise each tool call carries its own id.
func requestID(r *http.Request) string {
	if id := r.Header.Get("X-Request-Id"); id != "" {
		return id
	}
	return newRequestID()
}
