package authn

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Basic-auth is the cheapest unauthenticated way to make this server work hard: every
// miss costs a 64 MiB argon2id hash, multiplied by the number of app passwords the account
// has, and neither mount that accepts Basic has request-rate limiting of its own.
//
// Two independent measures apply, because they address different things:
//
//   - argon2Concurrency caps how much of that work can happen at once. It bounds peak
//     memory at 64 MiB × N regardless of who is asking or from how many addresses, and it
//     cannot lock anybody out — a legitimate client is at worst delayed.
//   - the per-IP failure counter stops one source from grinding away indefinitely.
//
// There is deliberately no bucket keyed on email. The email is the login and is
// usually public, so a failure counter on it is a ready-made way for anyone to lock the
// owner's phone out of sync. A defence must not be a better denial of service than the
// thing it defends against.
const (
	argon2Concurrency = 4
	failureLimit      = 10
	failureWindow     = 5 * time.Minute
	blockDuration     = 5 * time.Minute
	throttleMaxIPs    = 1024
)

// BlockDuration is how long a throttled address stays shut out, exported so each mount
// can put it in the Retry-After header it answers with.
const BlockDuration = blockDuration

type failureRecord struct {
	count        int
	firstFailure time.Time
	blockedUntil time.Time
}

type throttle struct {
	mu      sync.Mutex
	records map[string]failureRecord
	now     func() time.Time // injectable for tests
}

func newThrottle() *throttle {
	return &throttle{
		records: make(map[string]failureRecord),
		now:     time.Now,
	}
}

// blocked reports whether this address is currently shut out.
func (t *throttle) blocked(ip string) bool {
	if ip == "" {
		return false
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	rec, ok := t.records[ip]
	if !ok {
		return false
	}
	if t.now().Before(rec.blockedUntil) {
		return true
	}
	if !rec.blockedUntil.IsZero() {
		// The block has expired; start this address over rather than leaving it one
		// failure away from being blocked again.
		delete(t.records, ip)
	}
	return false
}

// recordFailure counts a rejected attempt and blocks the address once it crosses the limit.
func (t *throttle) recordFailure(ip string) {
	if ip == "" {
		return
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now()
	rec, ok := t.records[ip]

	// The window is a sliding start: failures spread thinner than the window never add up.
	if !ok || now.Sub(rec.firstFailure) > failureWindow {
		rec = failureRecord{firstFailure: now}
	}
	rec.count++
	if rec.count >= failureLimit {
		rec.blockedUntil = now.Add(blockDuration)
	}

	if len(t.records) >= throttleMaxIPs {
		t.evictStaleLocked(now)
		// Still full: someone is churning source addresses. Drop everything rather than let
		// the defence itself become the memory-growth vector.
		if len(t.records) >= throttleMaxIPs {
			t.records = make(map[string]failureRecord, throttleMaxIPs)
		}
	}
	t.records[ip] = rec
}

// recordSuccess clears the counter, so an occasional typo never accumulates towards a block.
func (t *throttle) recordSuccess(ip string) {
	if ip == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.records, ip)
}

func (t *throttle) evictStaleLocked(now time.Time) {
	for ip, rec := range t.records {
		if now.After(rec.blockedUntil) && now.Sub(rec.firstFailure) > failureWindow {
			delete(t.records, ip)
		}
	}
}

// trustedProxySet answers whether a direct peer is a proxy whose X-Forwarded-For may be
// believed, as an IP or a CIDR range.
type trustedProxySet struct {
	ips  []net.IP
	nets []*net.IPNet
}

func newTrustedProxySet(entries []string) *trustedProxySet {
	set := &trustedProxySet{}
	for _, entry := range entries {
		if ip := net.ParseIP(entry); ip != nil {
			set.ips = append(set.ips, ip)
			continue
		}
		if _, cidr, err := net.ParseCIDR(entry); err == nil {
			set.nets = append(set.nets, cidr)
		}
		// Malformed entries are rejected at config load; ignore them here.
	}
	return set
}

func (s *trustedProxySet) contains(ip net.IP) bool {
	if ip == nil || s == nil {
		return false
	}
	for _, trusted := range s.ips {
		if trusted.Equal(ip) {
			return true
		}
	}
	for _, cidr := range s.nets {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// clientIP determines who to hold responsible for a failed attempt.
//
// The mounts served through net/http bridges see a request whose RemoteAddr is the TCP
// peer. Fiber's own trusted-proxy handling applies to fiber.Ctx and never reaches them, so
// this is the only place the attribution happens for Basic-auth throttling.
func clientIP(r *http.Request, trusted *trustedProxySet) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	host = strings.TrimSpace(host)

	peer := net.ParseIP(host)
	if !trusted.contains(peer) {
		return host
	}

	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded == "" {
		return host
	}
	// Leftmost entry is the original client.
	first := strings.TrimSpace(strings.Split(forwarded, ",")[0])
	if first == "" || net.ParseIP(first) == nil {
		return host
	}
	return first
}
