package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/repository"
)

// MinPasswordLen matches what the HTTP handler enforces, so a password set through the CLI
// cannot be weaker than one set through the API.
const MinPasswordLen = 8

// ErrPasswordTooShort reports a password below MinPasswordLen.
var ErrPasswordTooShort = errors.New("password is too short")

// ErrLastAdmin refuses the one change an instance cannot undo from the web UI: removing its
// last administrator. Registration gives the role to the first account only, and every later
// appointment is made by an administrator, so with none left nobody can appoint one. The
// command `contactshq set-role` is the way back.
var ErrLastAdmin = errors.New("an instance must keep at least one administrator")

// ErrInvalidRole reports a role that is neither "user" nor "admin". The HTTP handler checks
// this before calling in; the CLI does not, so the service does.
var ErrInvalidRole = errors.New("role must be 'user' or 'admin'")

// CredentialInvalidator is called after a credential stops being valid.
//
// It exists as a function type rather than an interface on the carddav package because
// service must not import carddav: that import cycle is precisely why there are two argon2id
// verifiers in this codebase already.
type CredentialInvalidator func(email string)

type UserService struct {
	userRepo repository.UserRepository

	// invalidate drops any cached authentication verdict for a user. Without it a password
	// change takes up to authCachePositiveTTL (5 minutes) to reach CardDAV, so the old
	// password keeps working after the user was told it no longer does.
	invalidate CredentialInvalidator
}

func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// WithCredentialInvalidator wires the CardDAV verdict cache into credential changes. Nil is
// accepted: tests and the CLI run without a CardDAV server.
func (s *UserService) WithCredentialInvalidator(fn CredentialInvalidator) *UserService {
	s.invalidate = fn
	return s
}

func (s *UserService) invalidateCredentials(email string) {
	if s.invalidate != nil && email != "" {
		s.invalidate(email)
	}
}

func (s *UserService) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	user.ComputeHasPassword()
	return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, id, displayName, email string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if email != "" && email != user.Email {
		existing, err := s.userRepo.GetByEmail(ctx, email)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, ErrEmailTaken
		}
		user.Email = email
	}

	if displayName != "" {
		user.DisplayName = displayName
	}

	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) ChangePassword(ctx context.Context, id, oldPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	// A passwordless account (provisioned via OIDC — the empty hash is the marker) sets
	// its FIRST password without presenting a current one: the JWT already proves the
	// session (spec 011, FR-024). Once a password exists, the old rule stands.
	// Verifying any password against an empty hash always fails — that is the same
	// property that keeps password login impossible for these accounts.
	if user.PasswordHash != "" {
		ok, err := verifyPassword(ctx, oldPassword, user.PasswordHash)
		if err != nil {
			return fmt.Errorf("verify old password: %w", err)
		}
		if !ok {
			return ErrInvalidCredentials
		}
	}

	hash, err := hashPassword(ctx, newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	user.PasswordHash = hash
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	s.invalidateCredentials(user.Email)
	return nil
}

// SetPassword replaces a user's password without knowing the old one. It backs the
// `set-password` subcommand, which is the supported way out of a forgotten password.
//
// It deliberately does not create the account and does not touch the role: recovering access
// must not be a way to grant yourself one.
func (s *UserService) SetPassword(ctx context.Context, email, newPassword string) error {
	if len(newPassword) < MinPasswordLen {
		return fmt.Errorf("%w: at least %d characters required", ErrPasswordTooShort, MinPasswordLen)
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}

	hash, err := hashPassword(ctx, newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user.PasswordHash = hash
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	s.invalidateCredentials(user.Email)
	return nil
}

// isLastAdmin reports whether user is the instance's only administrator. A user who is not an
// administrator, or who does not exist, is never the last one, so callers can ask before any
// removal without a check of their own.
//
// The count and the removal are two statements, so two concurrent requests could each see the
// other administrator and both proceed. Closing that needs a transaction or a conditional
// update; this deployment has no concurrent administrators to speak of, and the command line
// repairs the result if it ever happens.
func (s *UserService) isLastAdmin(ctx context.Context, user *domain.User) (bool, error) {
	if user == nil || user.Role != RoleAdmin {
		return false, nil
	}
	count, err := s.userRepo.CountByRole(ctx, RoleAdmin)
	if err != nil {
		return false, err
	}
	return count <= 1, nil
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	last, err := s.isLastAdmin(ctx, user)
	if err != nil {
		return err
	}
	if last {
		return ErrLastAdmin
	}
	return s.userRepo.Delete(ctx, id)
}

func (s *UserService) List(ctx context.Context, limit, offset int) ([]*domain.User, int, error) {
	return s.userRepo.List(ctx, limit, offset)
}

// UpdateRole sets a user's role. Demotion is the only direction that can be refused: an
// instance with no administrator has no way to appoint one from the web UI.
func (s *UserService) UpdateRole(ctx context.Context, id, role string) error {
	if role != RoleUser && role != RoleAdmin {
		return ErrInvalidRole
	}
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	if role != RoleAdmin {
		last, err := s.isLastAdmin(ctx, user)
		if err != nil {
			return err
		}
		if last {
			return ErrLastAdmin
		}
	}
	user.Role = role
	user.UpdatedAt = time.Now()
	return s.userRepo.Update(ctx, user)
}

// SetRole is the command-line entry point. It addresses the user by email, because an
// operator at a terminal has no user id to hand.
func (s *UserService) SetRole(ctx context.Context, email, role string) error {
	if role != RoleUser && role != RoleAdmin {
		return ErrInvalidRole
	}
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrUserNotFound
	}
	return s.UpdateRole(ctx, user.ID, role)
}
