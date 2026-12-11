// Package oidctest provides a controllable OpenID Connect provider for tests: the same
// protocol surface a real IdP offers — discovery, authorize, token, JWKS — with every
// ID token claim mutable per test, so the negative cases (a foreign nonce, a wrong
// audience, an expired token, a withheld email) are one field away.
//
// It is a non-test package on purpose: both internal/service and internal/handler test
// suites drive the same provider, and the handler suite needs the real HTTP redirect
// dance a browser would perform.
package oidctest

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"
)

const stubKeyID = "oidctest-1"

type authRequest struct {
	redirectURI string
	state       string
	challenge   string // S256 code_challenge, "" when none was sent
	nonce       string
	used        bool
}

// Provider is the stub IdP. All methods are safe for concurrent use.
type Provider struct {
	server *httptest.Server
	key    *rsa.PrivateKey
	signer jose.Signer

	mu    sync.Mutex
	codes map[string]*authRequest

	// claims are merged into every issued ID token after the standard set, so a test
	// overrides whatever it needs: {"nonce": "foreign"}, {"aud": "other-client"},
	// {"exp": past}. A nil value deletes the key.
	claims map[string]any

	// authorizeError, when non-empty, makes /authorize redirect back with that OAuth
	// error and no code — the consent-declined path.
	authorizeError string

	// tokenFailure makes /token answer 500 — the provider-unreachable-mid-flow path.
	tokenFailure bool
}

// New starts the stub provider. The caller owns cleanup: t.Cleanup(p.Close).
func New() *Provider {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic("oidctest: generate key: " + err.Error())
	}
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.RS256, Key: key},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader("kid", stubKeyID),
	)
	if err != nil {
		panic("oidctest: create signer: " + err.Error())
	}

	p := &Provider{
		key:    key,
		signer: signer,
		codes:  make(map[string]*authRequest),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", p.handleDiscovery)
	mux.HandleFunc("GET /authorize", p.handleAuthorize)
	mux.HandleFunc("POST /token", p.handleToken)
	mux.HandleFunc("GET /jwks.json", p.handleJWKS)
	p.server = httptest.NewServer(mux)
	return p
}

// URL is the issuer URL the service under test should be configured with.
func (p *Provider) URL() string { return p.server.URL }

// Close stops the server.
func (p *Provider) Close() { p.server.Close() }

// SetClaims merges overrides into every subsequently issued ID token; a nil value
// deletes the key. Passing nil clears all overrides.
func (p *Provider) SetClaims(overrides map[string]any) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if overrides == nil {
		p.claims = nil
		return
	}
	if p.claims == nil {
		p.claims = make(map[string]any)
	}
	for k, v := range overrides {
		p.claims[k] = v
	}
}

// SetAuthorizeError makes /authorize redirect back with an OAuth error and no code.
func (p *Provider) SetAuthorizeError(code string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.authorizeError = code
}

// SetTokenFailure makes /token answer 500.
func (p *Provider) SetTokenFailure(on bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tokenFailure = on
}

// FollowAuthorize simulates the browser's trip to the provider: it GETs the
// authorization URL this service built and returns the query the provider sent back
// (the redirect carrying code and state), without following the redirect — the target
// is the application under test, not something this helper should call.
func (p *Provider) FollowAuthorize(t interface {
	Fatalf(format string, args ...any)
	Helper()
}, authURL string) url.Values {
	t.Helper()

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Timeout: 10 * time.Second,
	}
	resp, err := client.Get(authURL) //nolint:noctx // test helper, bounded by the client timeout
	if err != nil {
		t.Fatalf("oidctest: GET authorize: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("oidctest: authorize answered %d, want 302", resp.StatusCode)
	}
	loc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatalf("oidctest: parse redirect: %v", err)
	}
	return loc.Query()
}

func (p *Provider) handleDiscovery(w http.ResponseWriter, _ *http.Request) {
	iss := p.server.URL
	doc := map[string]any{
		"issuer":                                iss,
		"authorization_endpoint":                iss + "/authorize",
		"token_endpoint":                        iss + "/token",
		"jwks_uri":                              iss + "/jwks.json",
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
	}
	writeJSON(w, http.StatusOK, doc)
}

func (p *Provider) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	p.mu.Lock()
	authErr := p.authorizeError
	p.mu.Unlock()
	if authErr != "" {
		redirectWith(w, q.Get("redirect_uri"), url.Values{"error": {authErr}})
		return
	}

	redirectURI := q.Get("redirect_uri")
	if redirectURI == "" {
		http.Error(w, "redirect_uri required", http.StatusBadRequest)
		return
	}

	code := randomCode()
	p.mu.Lock()
	p.codes[code] = &authRequest{
		redirectURI: redirectURI,
		state:       q.Get("state"),
		challenge:   q.Get("code_challenge"),
		nonce:       q.Get("nonce"),
	}
	p.mu.Unlock()

	params := url.Values{"code": {code}}
	if st := q.Get("state"); st != "" {
		params.Set("state", st)
	}
	redirectWith(w, redirectURI, params)
}

func (p *Provider) handleToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	code := r.PostFormValue("code")
	clientID := r.PostFormValue("client_id")
	if clientID == "" {
		if u, pw, ok := r.BasicAuth(); ok {
			clientID, _ = u, pw
		}
	}

	p.mu.Lock()
	fail := p.tokenFailure
	p.mu.Unlock()
	if fail {
		http.Error(w, "stub provider failure", http.StatusInternalServerError)
		return
	}

	p.mu.Lock()
	req, exists := p.codes[code]
	p.mu.Unlock()
	if !exists || req.used {
		http.Error(w, "invalid_grant", http.StatusBadRequest)
		return
	}

	// PKCE: when the authorization request carried a challenge, the verifier must match.
	if req.challenge != "" {
		verifier := r.PostFormValue("code_verifier")
		if s256(verifier) != req.challenge {
			http.Error(w, "invalid_grant: pkce", http.StatusBadRequest)
			return
		}
	}

	now := time.Now()
	claims := map[string]any{
		"iss": p.server.URL,
		"sub": "stub-subject",
		"aud": clientID,
		"exp": now.Add(time.Hour).Unix(),
		"iat": now.Unix(),
	}
	if req.nonce != "" {
		claims["nonce"] = req.nonce
	}

	p.mu.Lock()
	for k, v := range p.claims {
		if v == nil {
			delete(claims, k)
			continue
		}
		claims[k] = v
	}
	p.mu.Unlock()

	payload, err := json.Marshal(claims)
	if err != nil {
		http.Error(w, "marshal claims", http.StatusInternalServerError)
		return
	}
	object, err := p.signer.Sign(payload)
	if err != nil {
		http.Error(w, "sign id token", http.StatusInternalServerError)
		return
	}
	signed, err := object.CompactSerialize()
	if err != nil {
		http.Error(w, "serialize id token", http.StatusInternalServerError)
		return
	}

	p.mu.Lock()
	req.used = true
	p.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": "stub-access-token",
		"token_type":   "Bearer",
		"expires_in":   3600,
		"id_token":     signed,
	})
}

func (p *Provider) handleJWKS(w http.ResponseWriter, _ *http.Request) {
	pub := p.key.PublicKey
	writeJSON(w, http.StatusOK, map[string]any{
		"keys": []map[string]any{{
			"kty": "RSA",
			"kid": stubKeyID,
			"alg": "RS256",
			"use": "sig",
			"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}},
	})
}

func redirectWith(w http.ResponseWriter, target string, params url.Values) {
	loc := target
	if len(params) > 0 {
		sep := "?"
		if u, err := url.Parse(target); err == nil && u.RawQuery != "" {
			sep = "&"
		}
		loc = target + sep + params.Encode()
	}
	w.Header().Set("Location", loc)
	w.WriteHeader(http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func randomCode() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("oidctest: read random: " + err.Error())
	}
	return fmt.Sprintf("%x", b)
}

func s256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// UnixTimeClaim renders a time as the numeric exp/iat claims use, so a test can pass
// time values in SetClaims without format guessing.
func UnixTimeClaim(t time.Time) any { return t.Unix() }
