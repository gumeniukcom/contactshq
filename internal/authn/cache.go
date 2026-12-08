package authn

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"sync"
	"time"
)

// Basic-speaking clients issue many requests per session, and every verification costs a
// 64 MiB argon2id hash — one per app password on a mismatch. The cache memoizes the
// verdict for a short window so a session pays that cost once instead of hundreds of
// times.
//
// Negative verdicts are cached far more briefly: they exist to blunt credential-stuffing
// against a single wrong password, not to persist a decision.
const (
	cachePositiveTTL = 5 * time.Minute
	cacheNegativeTTL = 30 * time.Second
	cacheMaxEntries  = 1024
)

type cache struct {
	mu      sync.Mutex
	entries map[string]Verdict
	now     func() time.Time // injectable for tests
}

func newCache() *cache {
	return &cache{
		entries: make(map[string]Verdict),
		now:     time.Now,
	}
}

// cacheKey derives a cache key from the policy and the presented credentials. The
// password never enters the map: only its SHA-256, which is enough to detect a repeat of
// the same secret. The policy prefix keeps a verdict cached under one mount's
// account-password policy from satisfying another mount that refuses it.
func cacheKey(policy, email, password string) string {
	sum := sha256.Sum256([]byte(password))
	return policy + ":" + email + ":" + hex.EncodeToString(sum[:])
}

func (c *cache) get(key string) (Verdict, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	v, ok := c.entries[key]
	if !ok {
		return Verdict{}, false
	}
	if c.now().After(v.expiresAt) {
		delete(c.entries, key)
		return Verdict{}, false
	}
	return v, true
}

func (c *cache) put(key string, v Verdict) {
	ttl := cacheNegativeTTL
	if v.OK {
		ttl = cachePositiveTTL
	}
	v.expiresAt = c.now().Add(ttl)

	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= cacheMaxEntries {
		c.evictExpiredLocked()
		// Still full: an attacker is churning keys. Drop everything rather than grow
		// unbounded — the worst case is that legitimate clients re-hash once.
		if len(c.entries) >= cacheMaxEntries {
			c.entries = make(map[string]Verdict, cacheMaxEntries)
		}
	}
	c.entries[key] = v
}

// invalidateEmail drops every cached verdict for one account, under every policy.
//
// Cache keys are policy + email + SHA-256 of the presented password, so the entries for a
// given account share the "policy:email:" infix and can be dropped without knowing any
// password.
func (c *cache) invalidateEmail(email string) {
	if email == "" {
		return
	}
	infix := ":" + email + ":"

	c.mu.Lock()
	defer c.mu.Unlock()

	for k := range c.entries {
		if strings.Contains(k, infix) {
			delete(c.entries, k)
		}
	}
}

func (c *cache) evictExpiredLocked() {
	now := c.now()
	for k, v := range c.entries {
		if now.After(v.expiresAt) {
			delete(c.entries, k)
		}
	}
}
