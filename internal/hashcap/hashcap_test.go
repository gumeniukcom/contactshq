package hashcap

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// holdEverySlot takes every slot without releasing, the way hashes in progress would.
func holdEverySlot(t *testing.T, l *Limiter, slots int) {
	t.Helper()
	for i := 0; i < slots; i++ {
		release, err := l.Acquire(context.Background())
		if err != nil {
			t.Fatalf("taking slot %d: %v", i+1, err)
		}
		t.Cleanup(release)
	}
}

// However many callers ask at once, no more than the pool's size ever hold a slot. This is the
// whole guarantee: memory is Slots × the cost of one hash, whatever the load.
func TestLimiter_NeverHandsOutMoreThanItsSlots(t *testing.T) {
	const slots, callers = 2, 32
	l := New(slots, 5*time.Second)

	var inFlight, peak, served atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, err := l.Acquire(context.Background())
			if err != nil {
				t.Errorf("Acquire: %v", err)
				return
			}
			for {
				cur := inFlight.Add(1)
				high := peak.Load()
				if cur <= high || peak.CompareAndSwap(high, cur) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond) // long enough for the other callers to pile up
			inFlight.Add(-1)
			release()
			served.Add(1)
		}()
	}
	wg.Wait()

	if got := peak.Load(); got > slots {
		t.Fatalf("%d callers held a slot at once, the pool has %d", got, slots)
	}
	if got := served.Load(); got != callers {
		t.Fatalf("%d of %d callers were served", got, callers)
	}
}

// A caller that waits past the limit is refused with ErrBusy, so it can tell its own caller that
// the server is busy rather than that a password was wrong.
func TestLimiter_RefusesACallerThatWaitsTooLong(t *testing.T) {
	l := New(1, 20*time.Millisecond)
	holdEverySlot(t, l, 1)

	started := time.Now()
	release, err := l.Acquire(context.Background())
	if !errors.Is(err, ErrBusy) {
		t.Fatalf("Acquire() = %v, want ErrBusy", err)
	}
	if release != nil {
		t.Fatal("a refused caller was handed a release function")
	}
	if waited := time.Since(started); waited < 20*time.Millisecond {
		t.Fatalf("Acquire() returned after %v, before its wait had elapsed", waited)
	}
}

// A caller whose request is over must stop waiting at once — and must not take a slot when one
// is free, because nobody would be left to release it.
func TestLimiter_ACancelledCallerNeitherWaitsNorTakesASlot(t *testing.T) {
	l := New(1, 5*time.Second)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if release, err := l.Acquire(ctx); !errors.Is(err, context.Canceled) || release != nil {
		t.Fatalf("Acquire(cancelled) = %v, want the context's error and no slot", err)
	}

	// The pool is still whole: a live caller gets the slot.
	release, err := l.Acquire(context.Background())
	if err != nil {
		t.Fatalf("Acquire() = %v after a cancelled caller, want a slot: it leaked one", err)
	}
	release()
}

// The default limiter is the documented one. Four slots and a five-second wait are the whole of
// the guarantee the rest of the program relies on.
func TestDefault_IsTheDocumentedLimiter(t *testing.T) {
	if cap(Default.slots) != Slots {
		t.Fatalf("the default pool holds %d slots, Slots says %d", cap(Default.slots), Slots)
	}
	if Default.wait != Wait {
		t.Fatalf("the default wait is %v, Wait says %v", Default.wait, Wait)
	}
}
