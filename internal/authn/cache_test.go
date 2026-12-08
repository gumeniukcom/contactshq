package authn

import (
	"testing"
	"time"
)

func newTestCache(now *time.Time) *cache {
	c := newCache()
	c.now = func() time.Time { return *now }
	return c
}

func TestCacheHitAndMiss(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	c := newTestCache(&now)
	key := cacheKey("acct", "a@example.com", "hunter2")

	if _, ok := c.get(key); ok {
		t.Fatal("empty cache returned a verdict")
	}

	c.put(key, Verdict{OK: true, UserID: "u1", UserEmail: "a@example.com"})

	v, ok := c.get(key)
	if !ok || !v.OK || v.UserID != "u1" {
		t.Fatalf("get() = %+v, %v; want cached positive for u1", v, ok)
	}
}

func TestCachePositiveExpires(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	c := newTestCache(&now)
	key := cacheKey("acct", "a@example.com", "hunter2")

	c.put(key, Verdict{OK: true, UserID: "u1"})

	now = now.Add(cachePositiveTTL - time.Second)
	if _, ok := c.get(key); !ok {
		t.Fatal("positive verdict expired early")
	}

	now = now.Add(2 * time.Second)
	if _, ok := c.get(key); ok {
		t.Fatal("positive verdict outlived its TTL")
	}
}

// Negative verdicts must expire much sooner than positive ones, so a password fix
// is not shadowed by a stale rejection.
func TestCacheNegativeExpiresSooner(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	c := newTestCache(&now)
	key := cacheKey("acct", "a@example.com", "wrong")

	c.put(key, Verdict{})

	now = now.Add(cacheNegativeTTL + time.Second)
	if _, ok := c.get(key); ok {
		t.Fatal("negative verdict outlived its TTL")
	}

	if cacheNegativeTTL >= cachePositiveTTL {
		t.Fatal("negative TTL must be shorter than positive TTL")
	}
}

func TestCacheKeyIsolatesPasswordUserAndPolicy(t *testing.T) {
	if cacheKey("acct", "a@example.com", "p1") == cacheKey("acct", "a@example.com", "p2") {
		t.Error("different passwords collide")
	}
	if cacheKey("acct", "a@example.com", "p") == cacheKey("acct", "b@example.com", "p") {
		t.Error("different users collide")
	}
	if cacheKey("acct", "a@example.com", "p") == cacheKey("apponly", "a@example.com", "p") {
		t.Error("different policies collide")
	}
	if got := cacheKey("acct", "a@example.com", "p"); len(got) < 64 {
		t.Errorf("key %q looks unhashed", got)
	}
}

// The policy is part of the key: a positive verdict cached for a mount that accepts the
// account password must never satisfy a mount that refuses it, and vice versa. Without
// this, one Basic credential verified for /dav would open /mcp too.
func TestCachePolicySeparation(t *testing.T) {
	c := newCache()
	c.put(cacheKey("acct", "u@example.com", "hunter2"),
		Verdict{OK: true, UserID: "u1", UserEmail: "u@example.com", Kind: CredentialAccountPassword})

	if _, ok := c.get(cacheKey("apponly", "u@example.com", "hunter2")); ok {
		t.Fatal("an account-password verdict satisfied the app-only policy")
	}
}

// A verdict carries the credential kind and app-password id, because the audit line reads
// them on cache hits too — the first call may be the only one that ever touched the
// database.
func TestCacheRoundTripsCredentialAttribution(t *testing.T) {
	c := newCache()
	c.put(cacheKey("apponly", "u@example.com", "token"),
		Verdict{OK: true, UserID: "u1", UserEmail: "u@example.com", Kind: CredentialAppPassword, AppPasswordID: "ap-7"})

	v, ok := c.get(cacheKey("apponly", "u@example.com", "token"))
	if !ok {
		t.Fatal("verdict not cached")
	}
	if v.Kind != CredentialAppPassword || v.AppPasswordID != "ap-7" {
		t.Fatalf("cached verdict = %+v; want app password ap-7", v)
	}
}

// A credential-stuffing run churns unique keys; the cache must stay bounded.
func TestCacheBounded(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	c := newTestCache(&now)

	for i := 0; i < cacheMaxEntries*3; i++ {
		c.put(cacheKey("acct", "a@example.com", string(rune(i))), Verdict{})
	}

	c.mu.Lock()
	size := len(c.entries)
	c.mu.Unlock()

	if size > cacheMaxEntries {
		t.Fatalf("cache grew to %d entries, want <= %d", size, cacheMaxEntries)
	}
}

func TestCache_InvalidateEmailDropsOnlyThatAccount(t *testing.T) {
	c := newCache()

	keep := cacheKey("acct", "other@example.com", "their-password")
	c.put(cacheKey("acct", "owner@example.com", "password-one"), Verdict{OK: true, UserID: "u1"})
	c.put(cacheKey("acct", "owner@example.com", "password-two"), Verdict{OK: true, UserID: "u1"})
	c.put(cacheKey("apponly", "owner@example.com", "app-token"), Verdict{OK: true, UserID: "u1"})
	c.put(keep, Verdict{OK: true, UserID: "u2"})

	c.invalidateEmail("owner@example.com")

	if _, ok := c.get(cacheKey("acct", "owner@example.com", "password-one")); ok {
		t.Fatal("a verdict for the invalidated account survived")
	}
	if _, ok := c.get(cacheKey("acct", "owner@example.com", "password-two")); ok {
		t.Fatal("a second verdict for the invalidated account survived")
	}
	if _, ok := c.get(cacheKey("apponly", "owner@example.com", "app-token")); ok {
		t.Fatal("an app-only verdict survived an invalidation that must drop every policy")
	}
	if _, ok := c.get(keep); !ok {
		t.Fatal("another account's verdict was dropped")
	}
}

func TestCache_InvalidateEmailIgnoresBlankAndUnknown(t *testing.T) {
	c := newCache()
	key := cacheKey("acct", "owner@example.com", "password")
	c.put(key, Verdict{OK: true, UserID: "u1"})

	c.invalidateEmail("")
	c.invalidateEmail("nobody@example.com")

	if _, ok := c.get(key); !ok {
		t.Fatal("an unrelated invalidation dropped a live verdict")
	}
}

func TestCache_InvalidateEmailDoesNotMatchOnInfixAlone(t *testing.T) {
	c := newCache()

	short := cacheKey("acct", "bob@example.com", "pw")
	long := cacheKey("acct", "bob@example.com.attacker.net", "pw")
	c.put(short, Verdict{OK: true})
	c.put(long, Verdict{OK: true})

	c.invalidateEmail("bob@example.com")

	if _, ok := c.get(short); ok {
		t.Fatal("the target account was not invalidated")
	}
	if _, ok := c.get(long); !ok {
		t.Fatal("a different account whose email starts with the target's was invalidated too")
	}
}

// The authenticator-level entry point is what production calls.
func TestAuthenticator_InvalidateEmail(t *testing.T) {
	a := &Authenticator{cache: newCache()}

	key := cacheKey("acct", "owner@example.com", "password")
	a.cache.put(key, Verdict{OK: true, UserID: "u1"})

	a.InvalidateEmail("owner@example.com")

	if _, ok := a.cache.get(key); ok {
		t.Fatal("InvalidateEmail left the verdict in place — the old password would keep working")
	}
}
