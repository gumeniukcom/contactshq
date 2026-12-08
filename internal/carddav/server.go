package carddav

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gumeniukcom/contactshq/internal/authn"
	"github.com/gumeniukcom/go-webdav/carddav"
)

// Prefix is where the CardDAV server is mounted, and the only value it takes.
//
// It is deliberately not configurable. The iOS profile and the Settings page write this path
// literally, so a different value never moved the whole product — only the server, which left
// both onboarding surfaces pointing at a path that did not answer.
const Prefix = "/dav"

// Server serves the CardDAV protocol over a Backend, authenticating every request with
// Basic credentials verified by the shared authn.Authenticator.
type Server struct {
	handler *carddav.Handler
	backend *Backend
	auth    *authn.Authenticator
}

// NewServer builds the CardDAV server. The authenticator is shared with every other
// Basic-speaking mount, so its verdict cache, failure throttle and argon2 budget are
// one budget for the whole process; CardDAV accepts the account password, MCP does not.
func NewServer(backend *Backend, auth *authn.Authenticator, prefix string) *Server {
	handler := &carddav.Handler{
		Backend: backend,
		Prefix:  prefix,
	}

	return &Server{
		handler: handler,
		backend: backend,
		auth:    auth,
	}
}

// InvalidateUser drops every cached authentication verdict for an account.
//
// Call it whenever a credential stops being valid — a changed password, a deleted app
// password. Without it the old secret keeps opening every Basic mount for up to the
// verdict cache's positive TTL, which is five minutes of the user believing they revoked
// access when they had not.
func (s *Server) InvalidateUser(email string) {
	s.auth.InvalidateEmail(email)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Basic ") {
		w.Header().Set("WWW-Authenticate", `Basic realm="ContactsHQ CardDAV"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	decoded, err := base64.StdEncoding.DecodeString(authHeader[6:])
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	email, password := parts[0], parts[1]

	verdict, throttled := s.auth.Authenticate(r.Context(), email, password, s.auth.ClientIP(r), true)
	if throttled {
		w.Header().Set("Retry-After", strconv.Itoa(int(authn.BlockDuration.Seconds())))
		http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		return
	}
	if !verdict.OK {
		w.Header().Set("WWW-Authenticate", `Basic realm="ContactsHQ CardDAV"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	ctx := WithUserID(r.Context(), verdict.UserID)
	ctx = WithUserEmail(ctx, verdict.UserEmail)
	r = r.WithContext(ctx)

	if s.serveSyncExtensions(w, r) {
		return
	}

	s.handler.ServeHTTP(w, r)
}

// serveOptionsAnswersFor replaces go-webdav's OPTIONS listing on this mount.
//
// The library hard-codes two Allow lists: address book paths get "OPTIONS, PROPFIND, REPORT,
// DELETE, MKCOL" and object paths a GET/PUT set without REPORT — neither is what this server
// actually answers. The truth is simpler: one Allow for the whole mount, because every path
// below it accepts the same verbs, plus the two capabilities a CardDAV client looks for. An
// honest Allow header is not decoration: some clients use it to decide whether to attempt a
// write at all.
func (s *Server) serveOptionsFor(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodOptions {
		return false
	}

	w.Header().Add("DAV", "1, 3, addressbook")
	w.Header().Add("Allow", strings.Join([]string{
		http.MethodOptions, http.MethodGet, http.MethodHead, http.MethodPut,
		http.MethodDelete, "PROPFIND", "REPORT",
	}, ", "))
	w.WriteHeader(http.StatusNoContent)
	return true
}

// serveSyncExtensions answers the two requests go-webdav cannot: the CalendarServer CTag
// and RFC 6578 sync-collection. Everything else falls through untouched.
func (s *Server) serveSyncExtensions(w http.ResponseWriter, r *http.Request) bool {
	if s.serveOptionsFor(w, r) {
		return true
	}
	if r.Method != "PROPFIND" && r.Method != "REPORT" {
		return false
	}
	if !isAddressBookPath(r.URL.Path, s.backend.prefix, GetUserEmail(r.Context())) {
		return false
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxSyncRequestBody))
	if err != nil {
		return false
	}
	// The delegated handler still needs to read the body.
	r.Body = io.NopCloser(bytes.NewReader(body))

	switch r.Method {
	case "PROPFIND":
		return s.handlePropfindCTag(w, r, body)
	case "REPORT":
		return s.handleSyncCollection(w, r, body)
	}
	return false
}

// maxSyncRequestBody bounds the XML we buffer before deciding who handles the request.
const maxSyncRequestBody = 1 << 20

func isAddressBookPath(path, prefix, email string) bool {
	if email == "" {
		return false
	}
	want := AddressBookPath(prefix, email)
	return path == want || path+"/" == want
}
