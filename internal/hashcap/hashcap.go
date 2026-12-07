// Package hashcap bounds how many password hashes the process computes at once.
//
// One argon2id computation is configured at 64 MiB (see internal/service). Without a cap, peak
// memory is that times the number of requests that reach a hash at the same moment, and reaching
// one is cheap: ten parallel requests to /auth/login cost about 640 MiB, and the rate limiter in
// front of that route permits them.
//
// The CardDAV mount has its own four slots (internal/carddav). The two pools are separate on
// purpose: a flood of API logins then queues behind other API logins and cannot delay or fail a
// device that is only asking whether its password is still good.
package hashcap

import (
	"context"
	"errors"
	"time"
)

const (
	// Slots is how many hashes may be computed at once. Four is 256 MiB at the configured cost.
	Slots = 4

	// Wait bounds how long one request queues for a slot. Without it a request could park until
	// the server stops: with fasthttp a request's context is cancelled at shutdown and not when
	// the client goes away, so a queue of abandoned requests would never shorten. Four slots
	// turn a hash over in well under a second, so a request that is still waiting after this has
	// a long queue ahead of it and is better told so.
	Wait = 5 * time.Second
)

// ErrBusy reports that no slot became free within the wait.
var ErrBusy = errors.New("password hashing is at capacity")

// Default is the limiter every hash in the process goes through. Production code never assigns
// to it; tests replace it to observe the bound with a short wait or a single slot.
var Default = New(Slots, Wait)

// Limiter is a counted pool of hashing slots.
type Limiter struct {
	slots chan struct{}
	wait  time.Duration
}

// New returns a limiter that hands out slots concurrently and queues for at most wait.
func New(slots int, wait time.Duration) *Limiter {
	return &Limiter{slots: make(chan struct{}, slots), wait: wait}
}

// Acquire takes a slot, queueing for at most the limiter's wait.
//
// It fails with ErrBusy when the wait runs out, and with the context's error when the context
// ends first — at shutdown, or in a test. A request that is already over is refused before the
// pool is touched: a select over a free slot and a finished context picks either at random, and
// a dead request has no business starting a hash. On success the returned function releases the
// slot and must be called exactly once.
func (l *Limiter) Acquire(ctx context.Context) (func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	timer := time.NewTimer(l.wait)
	defer timer.Stop()

	select {
	case l.slots <- struct{}{}:
		return func() { <-l.slots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, ErrBusy
	}
}
