package service

import (
	"context"
	"errors"
	"time"

	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/gumeniukcom/contactshq/internal/config"
	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/hashcap"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"golang.org/x/crypto/argon2"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already taken")
	ErrUserNotFound       = errors.New("user not found")
	ErrWrongTokenType     = errors.New("wrong token type")

	// ErrRegistrationClosed reports a public sign-up attempt on an instance that does not
	// accept them.
	ErrRegistrationClosed = errors.New("registration is closed")

	// ErrHasherBusy reports that password hashing was at capacity and the request did not get a
	// slot in time. It is not "wrong password": a caller that reports it as one locks its user
	// out for exactly as long as the server is busy.
	ErrHasherBusy = hashcap.ErrBusy
)

// User roles.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// Token types. Carried in the "typ" claim so that a refresh token cannot be
// presented as an API bearer token, and an access token cannot mint new pairs.
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

type AuthService struct {
	userRepo repository.UserRepository
	abRepo   repository.AddressBookRepository
	cfg      config.AuthConfig
}

func NewAuthService(userRepo repository.UserRepository, abRepo repository.AddressBookRepository, cfg config.AuthConfig) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		abRepo:   abRepo,
		cfg:      cfg,
	}
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
}

type Claims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	TokenType string `json:"typ"`
	jwt.RegisteredClaims
}

// Register creates an account through the public sign-up path.
//
// It is refused when the instance has an owner already and auth.allow_registration is off.
// Creating the very first account is always allowed: that is how an instance is bootstrapped,
// and closing it would leave a fresh deployment with no way in at all.
func (s *AuthService) Register(ctx context.Context, email, password, displayName string) (*domain.User, error) {
	return s.register(ctx, email, password, displayName, false)
}

// RegisterBypassPolicy creates an account regardless of auth.allow_registration. It backs the
// admin "create user" endpoint, which already sits behind AdminOnly — an administrator adding
// a colleague must keep working on an instance closed to public sign-up.
func (s *AuthService) RegisterBypassPolicy(ctx context.Context, email, password, displayName string) (*domain.User, error) {
	return s.register(ctx, email, password, displayName, true)
}

// RegistrationOpen reports whether the public sign-up path currently accepts an account. The
// login screen asks so it can hide a form that would only ever return 403.
func (s *AuthService) RegistrationOpen(ctx context.Context) (bool, error) {
	if s.cfg.AllowRegistration {
		return true, nil
	}
	_, total, err := s.userRepo.List(ctx, 1, 0)
	if err != nil {
		return false, fmt.Errorf("count users: %w", err)
	}
	return total == 0, nil
}

func (s *AuthService) register(ctx context.Context, email, password, displayName string, bypassPolicy bool) (*domain.User, error) {
	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	// One count answers both questions: whether this account may be created at all, and
	// whether it is the first one and therefore the administrator.
	_, total, err := s.userRepo.List(ctx, 1, 0)
	if err != nil {
		return nil, fmt.Errorf("count users: %w", err)
	}

	if total > 0 && !bypassPolicy && !s.cfg.AllowRegistration {
		return nil, ErrRegistrationClosed
	}

	hash, err := hashPassword(ctx, password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	role := RoleUser
	if total == 0 {
		role = RoleAdmin
	}

	now := time.Now()
	user := &domain.User{
		ID:           uuid.New().String(),
		Email:        email,
		PasswordHash: hash,
		DisplayName:  displayName,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	if err := s.createDefaultAddressBook(ctx, user.ID, now); err != nil {
		return nil, err
	}

	return user, nil
}

// The first account becomes the administrator (see register).
//
// Nothing else in the system ever assigns the admin role, so the admin endpoints and the
// admin-only UI would otherwise be unreachable on every installation: the only way in was
// hand-editing the database. Two registrations racing for the very first account could both
// come out as admin; on a self-hosted instance whose first user is its owner, that is not a
// meaningful exposure.

func (s *AuthService) Login(ctx context.Context, email, password string) (*TokenPair, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}

	ok, err := verifyPassword(ctx, password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return nil, ErrInvalidCredentials
	}

	return s.generateTokenPair(user)
}

// GenerateTokenPair mints a pair for an authenticated user. Exported for the OIDC
// sign-in exchange (spec 011, FR-013): the pair it hands out is minted by exactly the
// same code path password login uses — one signing point, one token shape, one set of
// lifetimes. There is no second mint.
func (s *AuthService) GenerateTokenPair(user *domain.User) (*TokenPair, error) {
	return s.generateTokenPair(user)
}

// CreateProvisionedUser creates a passwordless account for a first-time OIDC sign-in
// (spec 011, FR-017/FR-019): the same user-plus-address-book sequence register runs,
// with an empty password hash (password login then always fails — verifyPassword
// rejects the empty stored hash before any comparison) and the role pinned to user.
// The registration policy is deliberately not consulted: provisioning is gated by
// oidc.allow_provisioning and the provider, and the zero-instance bootstrap refusal has
// already happened in the caller. This method never assigns the admin role.
func (s *AuthService) CreateProvisionedUser(ctx context.Context, email, displayName string) (*domain.User, error) {
	now := time.Now()
	user := &domain.User{
		ID:           uuid.New().String(),
		Email:        email,
		PasswordHash: "",
		DisplayName:  displayName,
		Role:         RoleUser,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	if err := s.createDefaultAddressBook(ctx, user.ID, now); err != nil {
		return nil, err
	}
	return user, nil
}

// createDefaultAddressBook is the address-book half of account creation, shared by
// register and provisioning so the two sequences cannot drift.
func (s *AuthService) createDefaultAddressBook(ctx context.Context, userID string, now time.Time) error {
	ab := &domain.AddressBook{
		ID:        uuid.New().String(),
		UserID:    userID,
		Name:      "Contacts",
		CreatedAt: now,
		UpdatedAt: now,
	}
	return s.abRepo.Create(ctx, ab)
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenStr string) (*TokenPair, error) {
	claims, err := s.ValidateRefreshToken(refreshTokenStr)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	return s.generateTokenPair(user)
}

// ValidateToken accepts only access tokens; it is what the API auth middleware calls.
func (s *AuthService) ValidateToken(tokenStr string) (*Claims, error) {
	return s.validateToken(tokenStr, TokenTypeAccess)
}

// ValidateRefreshToken accepts only refresh tokens.
func (s *AuthService) ValidateRefreshToken(tokenStr string) (*Claims, error) {
	return s.validateToken(tokenStr, TokenTypeRefresh)
}

func (s *AuthService) validateToken(tokenStr, want string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidCredentials
	}

	if claims.TokenType != want {
		return nil, fmt.Errorf("%w: want %s, got %q", ErrWrongTokenType, want, claims.TokenType)
	}

	return claims, nil
}

func (s *AuthService) generateTokenPair(user *domain.User) (*TokenPair, error) {
	now := time.Now()
	expiresAt := now.Add(s.cfg.TokenTTL)

	accessClaims := &Claims{
		UserID:    user.ID,
		Email:     user.Email,
		Role:      user.Role,
		TokenType: TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   user.ID,
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenStr, err := accessToken.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, err
	}

	refreshClaims := &Claims{
		UserID:    user.ID,
		Email:     user.Email,
		Role:      user.Role,
		TokenType: TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.RefreshTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   user.ID,
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenStr, err := refreshToken.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshTokenStr,
		ExpiresAt:    expiresAt.Unix(),
	}, nil
}

// Argon2id password hashing

const (
	argonTime    = 1
	argonMemory  = 64 * 1024
	argonThreads = 4
	argonKeyLen  = 32
	argonSaltLen = 16
)

// hashPassword derives the argon2id encoding of a password.
//
// It holds a hashing slot for the whole computation, and so does verifyPassword. The bound sits
// here rather than at the handlers because every route that hashes goes through one of these
// two — login, registration, a password change, an app password — and a new one will too,
// without anyone having to remember it.
func hashPassword(ctx context.Context, password string) (string, error) {
	release, err := hashcap.Default.Acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()

	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads, b64Salt, b64Hash), nil
}

// verifyPassword checks a password against a stored argon2id encoding.
//
// A false with a nil error means the password does not match. An error means the check was not
// performed — no hashing slot in time, or the request was cancelled — and callers must keep the
// two apart.
func verifyPassword(ctx context.Context, password, encodedHash string) (bool, error) {
	release, err := hashcap.Default.Acquire(ctx)
	if err != nil {
		return false, err
	}
	defer release()

	var memory uint32
	var time uint32
	var threads uint8
	var b64Salt, b64Hash string

	_, err = fmt.Sscanf(encodedHash, "$argon2id$v=19$m=%d,t=%d,p=%d$%s",
		&memory, &time, &threads, &b64Salt)
	if err != nil {
		return false, nil
	}

	// Split salt$hash from b64Salt
	parts := splitLast(b64Salt, "$")
	if len(parts) != 2 {
		return false, nil
	}
	b64Salt = parts[0]
	b64Hash = parts[1]

	salt, err := base64.RawStdEncoding.DecodeString(b64Salt)
	if err != nil {
		return false, nil
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(b64Hash)
	if err != nil {
		return false, nil
	}

	computedHash := argon2.IDKey([]byte(password), salt, time, memory, threads, argonKeyLen)

	return subtle.ConstantTimeCompare(expectedHash, computedHash) == 1, nil
}

func splitLast(s, sep string) []string {
	for i := len(s) - 1; i >= 0; i-- {
		if string(s[i]) == sep {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}
