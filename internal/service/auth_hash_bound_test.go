package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gumeniukcom/contactshq/internal/hashcap"
)

// mustHash and matchesHash are hashPassword and verifyPassword for a test that expects the check
// to run. A hashing error fails that test instead of reading as "no match".
func mustHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := hashPassword(context.Background(), password)
	if err != nil {
		t.Fatalf("hashPassword(%q): %v", password, err)
	}
	return hash
}

func matchesHash(t *testing.T, password, encodedHash string) bool {
	t.Helper()
	ok, err := verifyPassword(context.Background(), password, encodedHash)
	if err != nil {
		t.Fatalf("verifyPassword(%q): %v", password, err)
	}
	return ok
}

// useHashLimiter replaces the limiter every hash in the process goes through, for one test.
//
// The test must not run in parallel: while it holds the replacement, any other test that hashes
// is sharing a limiter with one slot and a twenty-millisecond wait.
func useHashLimiter(t *testing.T, slots int, wait time.Duration) {
	t.Helper()
	previous := hashcap.Default
	hashcap.Default = hashcap.New(slots, wait)
	t.Cleanup(func() { hashcap.Default = previous })
}

// holdSlots occupies every slot of the current limiter until the test ends, the way requests in
// the middle of a hash would.
func holdSlots(t *testing.T, slots int) {
	t.Helper()
	for i := 0; i < slots; i++ {
		release, err := hashcap.Default.Acquire(context.Background())
		if err != nil {
			t.Fatalf("taking hashing slot %d: %v", i+1, err)
		}
		t.Cleanup(release)
	}
}

// A login that hashes goes through the process-wide limiter, with nothing wired up to make it so.
// With every default slot taken, a cancelled request returns the context's error: it reached the
// limiter and stopped there instead of computing a hash.
func TestLogin_GoesThroughTheProcessWideHashLimiter(t *testing.T) {
	svc, user := newTestAuthService(t)
	user.PasswordHash = mustHash(t, "correct-password")

	holdSlots(t, hashcap.Slots)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.Login(ctx, user.Email, "correct-password")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Login() = %v, want the context's error: the limiter must be consulted before hashing", err)
	}
}

// A request that cannot get a slot in time is told the server is busy — in those words. To call
// the password wrong instead would lock out a user who typed it correctly, for as long as the
// server is busy.
func TestLogin_ReportsBusyRatherThanAWrongPassword(t *testing.T) {
	useHashLimiter(t, 1, 20*time.Millisecond)
	svc, user := newTestAuthService(t)
	user.PasswordHash = mustHash(t, "correct-password")

	holdSlots(t, 1)

	_, err := svc.Login(context.Background(), user.Email, "correct-password")
	if !errors.Is(err, ErrHasherBusy) {
		t.Fatalf("Login() = %v, want ErrHasherBusy", err)
	}
	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("a busy server reported a correct password as invalid")
	}
}

// Waiting is the normal case, not an error: a slot held only briefly delays the login, and the
// login then succeeds.
func TestLogin_WaitsForASlotThatFreesUp(t *testing.T) {
	useHashLimiter(t, 1, 5*time.Second)
	svc, user := newTestAuthService(t)
	user.PasswordHash = mustHash(t, "correct-password")

	release, err := hashcap.Default.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(30*time.Millisecond, release)

	started := time.Now()
	tokens, err := svc.Login(context.Background(), user.Email, "correct-password")
	if err != nil {
		t.Fatalf("Login() = %v, want success after a short wait", err)
	}
	if tokens == nil || tokens.AccessToken == "" {
		t.Fatal("Login() returned no access token")
	}
	if waited := time.Since(started); waited < 30*time.Millisecond {
		t.Fatalf("Login() returned after %v; it did not wait for the slot", waited)
	}
}

// Registration hashes too, and anyone can reach it while sign-up is open or the instance has no
// owner. A refused registration must leave no account behind.
func TestRegister_ReportsBusyAndCreatesNothing(t *testing.T) {
	useHashLimiter(t, 1, 20*time.Millisecond)
	svc := newAuthServiceWithRegistration(true)

	holdSlots(t, 1)

	_, err := svc.Register(context.Background(), "new@example.com", "a-long-enough-password", "New")
	if !errors.Is(err, ErrHasherBusy) {
		t.Fatalf("Register() = %v, want ErrHasherBusy", err)
	}

	_, total, err := svc.userRepo.List(context.Background(), 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Fatalf("%d account(s) were created by a registration that was refused", total)
	}
}

// A password change checks the old password first, which hashes. Under load it is refused as
// busy, not as "incorrect old password", and the stored hash is left alone.
func TestChangePassword_ReportsBusyAndKeepsTheHash(t *testing.T) {
	user := seedUser(t)
	svc, _ := newUserServiceWith(t, user)
	before := user.PasswordHash

	useHashLimiter(t, 1, 20*time.Millisecond)
	holdSlots(t, 1)

	err := svc.ChangePassword(context.Background(), user.ID, "old-password", "brand-new-password")
	if !errors.Is(err, ErrHasherBusy) {
		t.Fatalf("ChangePassword() = %v, want ErrHasherBusy", err)
	}
	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatal("a busy server reported a correct old password as incorrect")
	}
	if user.PasswordHash != before {
		t.Fatal("a refused password change altered the stored hash")
	}
}
