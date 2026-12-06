package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// set-role lives apart from the dispatch table for the same reason as set-password: it belongs
// to the identity domain (spec 001), while the subcommand machinery beside it belongs to runtime
// and delivery (spec 008).
//
// It exists because an instance with no administrator has no way to appoint one. Registration
// gives the role to the first account only, and every later appointment is made through the
// admin API, which nobody can call by then. Instances did lose their last administrator before
// UserService refused to remove one; this is the way back.
func runSetRole(args []string, _ io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("set-role", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprint(stderr, `Usage: contactshq set-role <email> <role>

Sets a user's role to "admin" or "user". Appointing an administrator is what this is for:
once an instance has none, nothing in the web UI can add one back.
`)
		fs.PrintDefaults()
	}

	positionals, err := parseInterleaved(fs, args)
	if err != nil {
		return exitUsage
	}
	if len(positionals) != 2 {
		fs.Usage()
		return exitUsage
	}
	email := strings.TrimSpace(positionals[0])
	role := strings.TrimSpace(positionals[1])
	if email == "" {
		fs.Usage()
		return exitUsage
	}
	if role != service.RoleUser && role != service.RoleAdmin {
		fmt.Fprintln(stderr, "role must be 'user' or 'admin'")
		return exitUsage
	}

	// The database is opened after the arguments are checked, which is the opposite order from
	// set-password: that command prompts for a secret before it has anything to report, so it
	// opens the database first. Nothing prompts here, and a typo should not cost a connection.
	db, cfg, code := openCLIDatabase(stderr)
	if code != exitOK {
		return code
	}
	defer func() { _ = db.Close() }()

	userSvc := service.NewUserService(repository.NewBunUserRepository(db))

	switch err := userSvc.SetRole(context.Background(), email, role); {
	case err == nil:
	case errors.Is(err, service.ErrUserNotFound):
		fmt.Fprintf(stderr, "no user with email %s\n", email)
		return exitNoSuchUser
	case errors.Is(err, service.ErrLastAdmin):
		fmt.Fprintf(stderr, "%s is the last administrator. Appoint another one first:\n\n"+
			"  contactshq set-role <another-email> admin\n", email)
		return exitFailure
	default:
		fmt.Fprintf(stderr, "failed to set role: %v\n", err)
		return exitFailure
	}

	fmt.Fprintf(stdout, "role of %s set to %s\n", email, role)
	fmt.Fprint(stdout, setRoleEpilogue(cfg.Auth.TokenTTL))
	return exitOK
}

// setRoleEpilogue states what the command leaves alone, because an operator who has just
// locked an account down will assume it is locked down now.
//
// The role travels inside each access token, so a session that is already open keeps acting
// with the role it was issued, in either direction, until that token expires. The lifetime is
// quoted from the configuration this process read, for the reason set-password's epilogue
// gives: a literal went stale once already.
func setRoleEpilogue(tokenTTL time.Duration) string {
	return fmt.Sprintf(`
One thing this does NOT do: it does not refresh sessions that are already open. The role is
carried inside each access token, so a signed-in user keeps the role they started with, for up
to %s. Signing in again applies the new role at once, and rotating CHQ_AUTH_JWT_SECRET and
restarting the server applies it to everyone at once.
`, humanTTL(tokenTTL))
}
