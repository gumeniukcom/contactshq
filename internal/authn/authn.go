// Package authn verifies user credentials at the transport boundary: passwords, app
// passwords, argon2id. It was extracted from internal/carddav, where it was born as the
// CardDAV Basic-auth machinery, so that every mount that speaks Basic can share one
// implementation instead of growing per-endpoint copies — the CardDAV mount and the MCP
// mount are the two today. Spec 001 owns it; the mounts consume it.
//
// The argon2id verifier remains duplicated from internal/service on purpose: importing
// that package here would be a cycle. Both copies must move together.
package authn

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/gumeniukcom/contactshq/internal/repository"
)

// CredentialKind names what satisfied authentication. It reaches the audit log (FR-009.1
// of spec 009) and nothing else: kind and, for app passwords, the password's id.
type CredentialKind string

const (
	CredentialAccountPassword CredentialKind = "account_password"
	CredentialAppPassword     CredentialKind = "app_password"
)

// Verdict is the outcome of one authentication attempt. The zero value is the failure
// verdict — Authenticate never returns an error for a bad credential, only for none.
type Verdict struct {
	OK            bool
	UserID        string
	UserEmail     string
	Kind          CredentialKind
	AppPasswordID string

	expiresAt time.Time
}

// Authenticator verifies email + password pairs, consulting a short-lived verdict cache
// first, and reports which credential matched. One instance serves every Basic-speaking
// mount, so the cache, the failure throttle and the argon2 slot pool are shared: an
// attacker hammering one mount cannot get a cheaper path through another.
type Authenticator struct {
	userRepo  repository.UserRepository
	appPwRepo repository.AppPasswordRepository

	cache    *cache
	throttle *throttle
	trusted  *trustedProxySet

	// argon2Slots bounds how many password verifications may run at once, capping peak
	// memory at 64 MiB per slot no matter how many requests arrive.
	argon2Slots chan struct{}
}

// New builds an Authenticator over the identity repositories. trustedProxies lists the
// reverse proxies whose X-Forwarded-For header may be believed — mounts served through
// net/http bridges never see Fiber's own proxy handling, so this is the only place the
// client address is attributed.
func New(userRepo repository.UserRepository, appPwRepo repository.AppPasswordRepository, trustedProxies []string) *Authenticator {
	return &Authenticator{
		userRepo:    userRepo,
		appPwRepo:   appPwRepo,
		cache:       newCache(),
		throttle:    newThrottle(),
		trusted:     newTrustedProxySet(trustedProxies),
		argon2Slots: make(chan struct{}, argon2Concurrency),
	}
}

// Authenticate verifies Basic-auth credentials for one mount, consulting the verdict
// cache first. allowAccountPassword is the mount's policy: CardDAV accepts the account
// password, MCP does not (a client capable of Basic with the master password is capable
// of the login flow). The policy is part of the cache key, so a positive verdict cached
// for one policy can never satisfy the other.
//
// Order matters. A cached positive is answered before the throttle is even consulted, so
// a client whose credentials work keeps working while some other address is blocked. Only
// then is the failure counter checked, and only then is an argon2id slot taken.
//
// The returned bool reports throttling, which is the caller's to answer (429 +
// Retry-After at the transport layer).
func (a *Authenticator) Authenticate(ctx context.Context, email, password, ip string, allowAccountPassword bool) (Verdict, bool) {
	key := cacheKey(policyTag(allowAccountPassword), email, password)
	cached, isCached := a.cache.get(key)
	if isCached && cached.OK {
		// Refreshing last-used bookkeeping is skipped on cache hits by design:
		// it would defeat the point of not touching the DB per request.
		return cached, false
	}

	if a.throttle.blocked(ip) {
		return Verdict{}, true
	}

	if isCached {
		// A known-bad credential: cheap to answer, but it still counts as an attempt.
		a.throttle.recordFailure(ip)
		return Verdict{}, false
	}

	v := a.verifyCredentials(ctx, email, password, allowAccountPassword)
	a.cache.put(key, v)

	if v.OK {
		a.throttle.recordSuccess(ip)
	} else {
		a.throttle.recordFailure(ip)
	}
	return v, false
}

// ClientIP attributes a request to a client address, honouring the trusted-proxy list.
// Mounts served through net/http bridges call this because Fiber's own handling never
// reaches them.
func (a *Authenticator) ClientIP(r *http.Request) string {
	return clientIP(r, a.trusted)
}

// InvalidateEmail drops every cached verdict for an account, across both policies.
//
// Call it whenever a credential stops being valid — a changed password, a deleted app
// password. Without it the old secret keeps working for up to cachePositiveTTL, which is
// five minutes of the user believing they revoked access when they had not.
func (a *Authenticator) InvalidateEmail(email string) {
	a.cache.invalidateEmail(email)
}

func policyTag(allowAccountPassword bool) string {
	if allowAccountPassword {
		return "acct"
	}
	return "apponly"
}

func (a *Authenticator) verifyCredentials(ctx context.Context, email, password string, allowAccountPassword bool) Verdict {
	// Everything past this point hashes; hold a slot for all of it, including the app
	// password loop, which hashes once per stored password.
	select {
	case a.argon2Slots <- struct{}{}:
		defer func() { <-a.argon2Slots }()
	case <-ctx.Done():
		return Verdict{}
	}

	user, err := a.userRepo.GetByEmail(ctx, email)
	if err != nil || user == nil {
		// One dummy verification, so the response time for an unknown account matches
		// the one-hash floor of a real one: timing must not reveal which accounts exist.
		VerifyArgon2id(password, dummyArgon2Hash)
		return Verdict{}
	}

	if allowAccountPassword && VerifyArgon2id(password, user.PasswordHash) {
		return Verdict{OK: true, UserID: user.ID, UserEmail: user.Email, Kind: CredentialAccountPassword}
	}

	if apID, ok := a.verifyAppPassword(ctx, user.ID, password); ok {
		return Verdict{OK: true, UserID: user.ID, UserEmail: user.Email, Kind: CredentialAppPassword, AppPasswordID: apID}
	}

	// Reaching here with allowAccountPassword=false and the account password in hand is
	// indistinguishable from a wrong password: the app-password loop ran, the answer is
	// the same failure verdict, and the timing envelope is the loop's. That
	// indistinguishability is load-bearing — a distinguishable rejection would confirm
	// the master password to anyone probing the mount that refuses it.
	return Verdict{}
}

// verifyAppPassword tries every app password the account has, returning the id of the one
// that matched.
//
// The loop is deliberately not capped: ListAllByUser returns rows in no particular order, so
// truncating it at the creation limit would silently revoke access for whichever clients
// happened to sort last on an account that already exceeded it. The cost is bounded by the
// creation limit for new passwords and by the argon2 slot for everything else.
func (a *Authenticator) verifyAppPassword(ctx context.Context, userID, password string) (string, bool) {
	if a.appPwRepo == nil {
		return "", false
	}
	passwords, err := a.appPwRepo.ListAllByUser(ctx, userID)
	if err != nil || len(passwords) == 0 {
		return "", false
	}

	// Most-recently-used first, so the common case hashes once.
	sort.SliceStable(passwords, func(i, j int) bool {
		li, lj := passwords[i].LastUsedAt, passwords[j].LastUsedAt
		if li == nil {
			return false
		}
		if lj == nil {
			return true
		}
		return li.After(*lj)
	})

	for _, ap := range passwords {
		if VerifyArgon2id(password, ap.PasswordHash) {
			_ = a.appPwRepo.UpdateLastUsed(ctx, ap.ID)
			return ap.ID, true
		}
	}
	return "", false
}
