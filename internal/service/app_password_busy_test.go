package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gumeniukcom/contactshq/internal/hashcap"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// Creating an app password hashes the token. With no hashing slot free it is refused as busy and
// nothing is stored — an app password whose token was never hashed would be a credential that
// exists and cannot be used.
func TestAppPassword_CreateIsBoundedByTheHashLimiter(t *testing.T) {
	repo := &memAppPasswordRepo{}
	svc := service.NewAppPasswordService(repo)

	previous := hashcap.Default
	hashcap.Default = hashcap.New(1, 20*time.Millisecond)
	t.Cleanup(func() { hashcap.Default = previous })
	release, err := hashcap.Default.Acquire(context.Background())
	require.NoError(t, err)
	defer release()

	_, _, err = svc.Create(context.Background(), "u1", "device")
	require.ErrorIs(t, err, service.ErrHasherBusy)
	require.Equal(t, 0, repo.creates, "a refused app password must not be stored")
}
