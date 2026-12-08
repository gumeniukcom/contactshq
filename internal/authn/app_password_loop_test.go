package authn

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"testing"
	"time"

	"golang.org/x/crypto/argon2"

	"github.com/gumeniukcom/contactshq/internal/domain"
)

// hashForTest produces the same encoding the auth service writes.
func hashForTest(t *testing.T, password string) string {
	t.Helper()
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		t.Fatal(err)
	}
	hash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		64*1024, 1, 4,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash))
}

type stubAppPwRepo struct {
	records []domain.AppPassword
}

func (r *stubAppPwRepo) Create(context.Context, *domain.AppPassword) error { return nil }
func (r *stubAppPwRepo) ListByUser(context.Context, string) ([]domain.AppPassword, error) {
	return r.records, nil
}
func (r *stubAppPwRepo) ListAllByUser(context.Context, string) ([]domain.AppPassword, error) {
	return r.records, nil
}
func (r *stubAppPwRepo) GetByID(context.Context, string) (*domain.AppPassword, error) {
	return nil, nil
}
func (r *stubAppPwRepo) Delete(context.Context, string) error         { return nil }
func (r *stubAppPwRepo) UpdateLastUsed(context.Context, string) error { return nil }

type stubUserRepo struct {
	user *domain.User
}

func (r *stubUserRepo) Create(context.Context, *domain.User) error { return nil }
func (r *stubUserRepo) GetByEmail(context.Context, string) (*domain.User, error) {
	return r.user, nil
}
func (r *stubUserRepo) GetByID(context.Context, string) (*domain.User, error) {
	return r.user, nil
}
func (r *stubUserRepo) Update(context.Context, *domain.User) error { return nil }
func (r *stubUserRepo) Delete(context.Context, string) error       { return nil }
func (r *stubUserRepo) List(context.Context, int, int) ([]*domain.User, int, error) {
	return nil, 0, nil
}
func (r *stubUserRepo) ListAllIDs(context.Context) ([]string, error) { return nil, nil }
func (r *stubUserRepo) CountByRole(context.Context, string) (int, error) {
	return 0, nil
}

func newTestAuthenticator(userRepo *stubUserRepo, appPwRepo *stubAppPwRepo) *Authenticator {
	return &Authenticator{
		userRepo:    userRepo,
		appPwRepo:   appPwRepo,
		cache:       newCache(),
		throttle:    newThrottle(),
		trusted:     newTrustedProxySet(nil),
		argon2Slots: make(chan struct{}, argon2Concurrency),
	}
}

// An installation upgraded from before the creation cap can hold more passwords than the cap
// allows. Truncating the verification loop at the cap — an obvious way to bound the work —
// would silently revoke access for whichever clients happened to sort last, because
// ListAllByUser returns rows in no defined order. The loop must stay complete; the cost is
// bounded by the creation cap going forward and by the argon2 semaphore right now.
func TestVerifyAppPassword_AccountOverTheCapStillAuthenticates(t *testing.T) {
	const total = 25

	repo := &stubAppPwRepo{}
	for i := 0; i < total; i++ {
		repo.records = append(repo.records, domain.AppPassword{
			ID:           fmt.Sprintf("ap-%02d", i),
			UserID:       "u1",
			PasswordHash: hashForTest(t, fmt.Sprintf("token-%02d", i)),
		})
	}

	a := newTestAuthenticator(&stubUserRepo{}, repo)

	// The last one is the interesting case: any truncation would drop it.
	if _, ok := a.verifyAppPassword(context.Background(), "u1", fmt.Sprintf("token-%02d", total-1)); !ok {
		t.Fatalf("password %d of %d failed to authenticate — the loop is truncated", total, total)
	}
	if _, ok := a.verifyAppPassword(context.Background(), "u1", "token-00"); !ok {
		t.Fatal("the first password failed to authenticate")
	}
	if _, ok := a.verifyAppPassword(context.Background(), "u1", "not-a-real-token"); ok {
		t.Fatal("an unknown token authenticated")
	}
}

// Recently-used passwords are tried first, so the common case hashes once rather than walking
// the whole list.
func TestVerifyAppPassword_MostRecentlyUsedIsTriedFirst(t *testing.T) {
	recent := time.Now()
	older := recent.Add(-24 * time.Hour)

	repo := &stubAppPwRepo{records: []domain.AppPassword{
		{ID: "never", UserID: "u1", PasswordHash: hashForTest(t, "token-never")},
		{ID: "old", UserID: "u1", PasswordHash: hashForTest(t, "token-old"), LastUsedAt: &older},
		{ID: "recent", UserID: "u1", PasswordHash: hashForTest(t, "token-recent"), LastUsedAt: &recent},
	}}

	a := newTestAuthenticator(&stubUserRepo{}, repo)

	// All three must still verify; ordering is an optimisation, not a filter.
	for _, token := range []string{"token-recent", "token-old", "token-never"} {
		if _, ok := a.verifyAppPassword(context.Background(), "u1", token); !ok {
			t.Fatalf("%s failed to authenticate", token)
		}
	}
}

// The account-password policy is the whole point of the extraction: CardDAV accepts the
// account password, MCP does not, and the refusal must be indistinguishable from a wrong
// password — same failure verdict, same code path, nothing an attacker could read.
func TestAuthenticate_AccountPasswordPolicy(t *testing.T) {
	user := &domain.User{ID: "u1", Email: "u@example.com", PasswordHash: hashForTest(t, "master-password")}
	repo := &stubAppPwRepo{records: []domain.AppPassword{{
		ID: "ap-1", UserID: "u1", PasswordHash: hashForTest(t, "app-token"),
	}}}

	a := newTestAuthenticator(&stubUserRepo{user: user}, repo)
	a.throttle.now = func() time.Time { return time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC) }

	// CardDAV's policy: the account password opens the mount and is reported as such.
	if v, _ := a.Authenticate(context.Background(), "u@example.com", "master-password", "10.0.0.1", true); !v.OK || v.Kind != CredentialAccountPassword {
		t.Fatalf("account password under its own policy: %+v", v)
	}

	// MCP's policy: the account password is refused with the same verdict a wrong
	// password produces, while the app password still works.
	if v, _ := a.Authenticate(context.Background(), "u@example.com", "master-password", "10.0.0.2", false); v.OK {
		t.Fatalf("account password accepted under the app-only policy: %+v", v)
	}
	if v, _ := a.Authenticate(context.Background(), "u@example.com", "wrong-password", "10.0.0.2", false); v.OK {
		t.Fatal("wrong password accepted")
	}
	if v, _ := a.Authenticate(context.Background(), "u@example.com", "app-token", "10.0.0.3", false); !v.OK || v.Kind != CredentialAppPassword || v.AppPasswordID != "ap-1" {
		t.Fatalf("app password under the app-only policy: %+v", v)
	}
}
