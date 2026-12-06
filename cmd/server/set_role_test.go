package main

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/gumeniukcom/contactshq/internal/config"
	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// seedCLIUserWithRole is seedCLIUser for a role other than administrator. Migrate is idempotent,
// so a second call on the same file only adds its user.
func seedCLIUserWithRole(t *testing.T, dsn, email, role string) {
	t.Helper()
	db, err := repository.NewDB(config.DatabaseConfig{Driver: "sqlite", DSN: dsn})
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	require.NoError(t, repository.Migrate(context.Background(), db))

	user := &domain.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: "placeholder",
		Role:         role,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repository.NewBunUserRepository(db).Create(context.Background(), user))
}

// cliUserRole reads the role back from the database the command wrote to, rather than trusting
// what the command printed.
func cliUserRole(t *testing.T, dsn, email string) string {
	t.Helper()
	db, err := repository.NewDB(config.DatabaseConfig{Driver: "sqlite", DSN: dsn})
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	user, err := repository.NewBunUserRepository(db).GetByEmail(context.Background(), email)
	require.NoError(t, err)
	require.NotNil(t, user)
	return user.Role
}

func TestSetRole_RequiresAnEmailAndARole(t *testing.T) {
	for _, args := range [][]string{{}, {"owner@example.com"}, {"owner@example.com", "admin", "extra"}} {
		_, code, _, _ := runArgs(t, "", append([]string{"set-role"}, args...)...)
		require.Equal(t, exitUsage, code, "arguments %q", args)
	}
}

func TestSetRole_RejectsAnUnknownRole(t *testing.T) {
	_, code, _, stderr := runArgs(t, "", "set-role", "owner@example.com", "root")

	require.Equal(t, exitUsage, code)
	require.Contains(t, stderr, "role must be 'user' or 'admin'")
}

// The command exists for the case an instance can otherwise not recover from, so the test walks
// the whole sequence: appoint a second administrator, step the first one down, and find that the
// last one cannot be stepped down after all.
func TestSetRole_AppointsDemotesAndProtectsTheLastAdmin(t *testing.T) {
	dsn := newCLIDatabaseEnv(t)
	seedCLIUser(t, dsn, "owner@example.com")
	seedCLIUserWithRole(t, dsn, "member@example.com", service.RoleUser)

	_, code, _, stderr := runArgs(t, "", "set-role", "member@example.com", "admin")
	require.Equal(t, exitOK, code, "stderr: %s", stderr)
	require.Equal(t, service.RoleAdmin, cliUserRole(t, dsn, "member@example.com"))

	_, code, _, stderr = runArgs(t, "", "set-role", "owner@example.com", "user")
	require.Equal(t, exitOK, code, "stderr: %s", stderr)
	require.Equal(t, service.RoleUser, cliUserRole(t, dsn, "owner@example.com"))

	_, code, _, stderr = runArgs(t, "", "set-role", "member@example.com", "user")
	require.Equal(t, exitFailure, code, "stderr: %s", stderr)
	require.Contains(t, stderr, "last administrator")
	require.Equal(t, service.RoleAdmin, cliUserRole(t, dsn, "member@example.com"),
		"a refused demotion must leave the role as it was")

	_, code, _, stderr = runArgs(t, "", "set-role", "nobody@example.com", "admin")
	require.Equal(t, exitNoSuchUser, code, "stderr: %s", stderr)
}

func TestSetRole_EpilogueQuotesTheRunningConfiguration(t *testing.T) {
	dsn := newCLIDatabaseEnv(t)
	t.Setenv("CHQ_AUTH_TOKEN_TTL", "4h")
	seedCLIUser(t, dsn, "owner@example.com")
	seedCLIUserWithRole(t, dsn, "member@example.com", service.RoleUser)

	_, code, stdout, stderr := runArgs(t, "", "set-role", "member@example.com", "admin")
	require.Equal(t, exitOK, code, "stderr: %s", stderr)

	require.Contains(t, stdout, "4h", "the epilogue must quote the configured access token lifetime")
	require.NotContains(t, stdout, "24h", "the pre-0.4.0 default must not be printed")
}
