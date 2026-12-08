package authn

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gumeniukcom/contactshq/internal/domain"
)

// blockingUserRepo parks inside GetByEmail so a test can observe how many verifications are
// in flight at once.
type blockingUserRepo struct {
	inFlight atomic.Int32
	peak     atomic.Int32
	release  chan struct{}
	entered  chan struct{}
}

func (r *blockingUserRepo) GetByEmail(_ context.Context, _ string) (*domain.User, error) {
	cur := r.inFlight.Add(1)
	for {
		peak := r.peak.Load()
		if cur <= peak || r.peak.CompareAndSwap(peak, cur) {
			break
		}
	}
	r.entered <- struct{}{}
	<-r.release
	r.inFlight.Add(-1)
	return nil, nil // no such user: the caller runs the dummy hash and fails
}

func (r *blockingUserRepo) Create(context.Context, *domain.User) error { return nil }
func (r *blockingUserRepo) GetByID(context.Context, string) (*domain.User, error) {
	return nil, nil
}
func (r *blockingUserRepo) Update(context.Context, *domain.User) error { return nil }
func (r *blockingUserRepo) Delete(context.Context, string) error       { return nil }
func (r *blockingUserRepo) List(context.Context, int, int) ([]*domain.User, int, error) {
	return nil, 0, nil
}
func (r *blockingUserRepo) ListAllIDs(context.Context) ([]string, error) { return nil, nil }
func (r *blockingUserRepo) CountByRole(context.Context, string) (int, error) {
	return 0, nil
}

// The semaphore is what actually bounds memory: argon2id here is configured at 64 MiB, so
// without a cap the peak is 64 MiB × concurrent requests, and nothing else in the
// Basic-auth path limits that.
func TestVerifyCredentials_ConcurrencyIsCapped(t *testing.T) {
	repo := &blockingUserRepo{
		release: make(chan struct{}),
		entered: make(chan struct{}, 64),
	}

	a := newTestAuthenticator(&stubUserRepo{}, nil)
	a.userRepo = repo

	const attempts = 32
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.verifyCredentials(context.Background(), "nobody@example.com", "pw", true)
		}()
	}

	// Wait until the slots are saturated, then confirm nothing more got in.
	for i := 0; i < argon2Concurrency; i++ {
		select {
		case <-repo.entered:
		case <-time.After(5 * time.Second):
			t.Fatal("verifications never started")
		}
	}
	time.Sleep(100 * time.Millisecond) // give any excess goroutine a chance to slip through

	if got := repo.inFlight.Load(); got > argon2Concurrency {
		t.Fatalf("%d verifications in flight, cap is %d", got, argon2Concurrency)
	}

	close(repo.release)
	wg.Wait()

	if peak := repo.peak.Load(); peak > argon2Concurrency {
		t.Fatalf("peak concurrency was %d, cap is %d", peak, argon2Concurrency)
	}
}

// A caller that goes away must not keep holding a slot.
func TestVerifyCredentials_CancelledContextDoesNotTakeASlot(t *testing.T) {
	a := newTestAuthenticator(&stubUserRepo{}, nil)
	a.userRepo = &blockingUserRepo{release: make(chan struct{}), entered: make(chan struct{}, 1)}

	// Fill every slot.
	for i := 0; i < argon2Concurrency; i++ {
		a.argon2Slots <- struct{}{}
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		a.verifyCredentials(ctx, "nobody@example.com", "pw", true)
	}()

	select {
	case <-done:
		t.Fatal("verification proceeded with all slots held")
	case <-time.After(50 * time.Millisecond):
	}

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled verification never returned")
	}
}

// Unknown accounts still pay for one hash: the dummy verification runs inside the slot, so
// timing does not reveal which accounts exist. The observable is the slot itself — if the
// dummy hash were skipped, this verification would complete while every slot is held.
func TestVerifyCredentials_UnknownAccountStillHashes(t *testing.T) {
	a := newTestAuthenticator(&stubUserRepo{}, nil)

	// Fill every slot.
	for i := 0; i < argon2Concurrency; i++ {
		a.argon2Slots <- struct{}{}
	}

	done := make(chan Verdict)
	go func() {
		done <- a.verifyCredentials(context.Background(), "ghost@example.com", "pw", false)
	}()

	select {
	case v := <-done:
		t.Fatalf("unknown account verified while all slots were held: %+v", v)
	case <-time.After(100 * time.Millisecond):
	}

	// Drain one slot; now it must complete, and fail.
	<-a.argon2Slots
	select {
	case v := <-done:
		if v.OK {
			t.Fatalf("unknown account authenticated: %+v", v)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("verification never completed after a slot was freed")
	}
}
