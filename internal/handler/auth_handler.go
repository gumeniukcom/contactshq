package handler

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
	// oidc is nil unless OIDC sign-in is armed; /auth/config then carries the public
	// block the login page renders its SSO button from (spec 011, FR-028).
	oidc *service.OIDCService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// WithOIDC attaches the OIDC service whose public config /auth/config reports.
func (h *AuthHandler) WithOIDC(svc *service.OIDCService) *AuthHandler {
	h.oidc = svc
	return h
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Register is the public sign-up endpoint; it honours auth.allow_registration.
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	return h.register(c, h.authService.Register)
}

// AdminCreateUser backs POST /admin/users. It is the same flow with the sign-up policy
// bypassed — the route already requires an administrator, so an instance closed to public
// registration must still let its owner add people.
func (h *AuthHandler) AdminCreateUser(c *fiber.Ctx) error {
	return h.register(c, h.authService.RegisterBypassPolicy)
}

type registerFunc func(ctx context.Context, email, password, displayName string) (*domain.User, error)

func (h *AuthHandler) register(c *fiber.Ctx, create registerFunc) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email and password are required"})
	}

	if len(req.Password) < 8 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "password must be at least 8 characters"})
	}

	user, err := create(c.Context(), req.Email, req.Password, req.DisplayName)
	if err != nil {
		if errors.Is(err, service.ErrEmailTaken) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "email already taken"})
		}
		if errors.Is(err, service.ErrRegistrationClosed) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "registration is closed"})
		}
		if errors.Is(err, service.ErrHasherBusy) {
			return hashingBusy(c)
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "registration failed"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user": user,
	})
}

// Config is public and unauthenticated: the login screen reads it to decide whether to offer
// a sign-up form at all.
func (h *AuthHandler) Config(c *fiber.Ctx) error {
	open, err := h.authService.RegistrationOpen(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to read config"})
	}
	resp := fiber.Map{"registration_open": open}
	// The oidc block appears exactly when the feature is armed: display name and
	// provisioning state, nothing else — no issuer URL, no client ID (spec 011, FR-028).
	if h.oidc != nil {
		resp["oidc"] = h.oidc.PublicConfig()
	}
	return c.JSON(resp)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email and password are required"})
	}

	tokens, err := h.authService.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid credentials"})
		}
		if errors.Is(err, service.ErrHasherBusy) {
			return hashingBusy(c)
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "login failed"})
	}

	return c.JSON(tokens)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req refreshRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if req.RefreshToken == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "refresh_token is required"})
	}

	tokens, err := h.authService.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid refresh token"})
	}

	return c.JSON(tokens)
}
