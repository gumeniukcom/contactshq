package handler

import (
	"errors"
	"net/url"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/service"
)

// The OIDC SPA surfaces the redirects target (spec 011, FR-026/FR-029).
const (
	oidcCookieName = "chq_oidc_flow"
	oidcSPASignIn  = "/app/auth/callback"
	oidcSPASettings = "/app/settings/sso"
)

type OIDCHandler struct {
	svc    *service.OIDCService
	auth   *service.AuthService
	logger *zap.Logger
}

func NewOIDCHandler(svc *service.OIDCService, auth *service.AuthService, logger *zap.Logger) *OIDCHandler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &OIDCHandler{svc: svc, auth: auth, logger: logger}
}

// Start begins a login flow. Public, rate-limited. The response carries only the
// authorization URL — the SPA navigates the top-level window to it; the flow cookie this
// response sets is what binds the finishing browser to the starting one.
func (h *OIDCHandler) Start(c *fiber.Ctx) error {
	authURL, cookieValue, err := h.svc.StartLogin(c.Context(), h.derivedRedirect(c))
	if err != nil {
		if errors.Is(err, service.ErrProviderUnavailable) {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "identity provider unreachable"})
		}
		h.logger.Error("oidc start failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to start sign-in"})
	}
	h.setFlowCookie(c, cookieValue, h.svc.CookieMaxAge())
	return c.JSON(fiber.Map{"auth_url": authURL})
}

// Link begins a link flow for the authenticated caller. The state row is bound to this
// account, and the same flow cookie mechanics apply.
func (h *OIDCHandler) Link(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	authURL, cookieValue, err := h.svc.StartLink(c.Context(), userID, h.derivedRedirect(c))
	if err != nil {
		if errors.Is(err, service.ErrProviderUnavailable) {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "identity provider unreachable"})
		}
		h.logger.Error("oidc link start failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to start linking"})
	}
	h.setFlowCookie(c, cookieValue, h.svc.CookieMaxAge())
	return c.JSON(fiber.Map{"auth_url": authURL})
}

// Callback is where the provider sends the browser back. Every outcome is a redirect
// carrying either the one-time exchange code (login), a linked marker (link), or exactly
// one code from the closed error set — never internal error text (the Google callback's
// behaviour here is a wart this spec refuses to inherit; the constitution's
// errors-leak-nothing principle).
func (h *OIDCHandler) Callback(c *fiber.Ctx) error {
	state := c.Query("state")

	// The provider may redirect back with an OAuth error and no code — consent
	// declined. The flow is consumed without contacting the provider.
	if errParam := c.Query("error"); errParam != "" {
		h.svc.ConsumeState(c.Context(), state)
		return h.redirectError(c, domain.OIDCPurposeLogin, service.ErrCodeConsentRefused)
	}

	result, err := h.svc.HandleCallback(c.Context(), state, c.Query("code"), h.flowCookie(c))
	if err != nil {
		var fe *service.FlowError
		code, purpose := service.ErrCodeSignInFailed, ""
		if errors.As(err, &fe) {
			code, purpose = fe.Code, fe.Purpose
		} else {
			// Internal errors log their detail; the browser gets the one code that
			// says "our side" and nothing else.
			h.logger.Error("oidc callback failed", zap.Error(err))
		}
		return h.redirectError(c, purpose, code)
	}

	if result.Linked {
		return c.Redirect(oidcSPASettings+"?linked=true", fiber.StatusTemporaryRedirect)
	}
	return c.Redirect(oidcSPASignIn+"?code="+url.QueryEscape(result.ExchangeCode), fiber.StatusTemporaryRedirect)
}

// Exchange turns the one-time code into the local session. Public, rate-limited. The
// response is byte-for-byte the login shape, minted by the same code path; the code is
// consumed by the conditional delete inside the service, and the flow cookie cleared.
func (h *OIDCHandler) Exchange(c *fiber.Ctx) error {
	var req struct {
		Code string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil || req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	user, err := h.svc.ExchangeCode(c.Context(), req.Code, h.flowCookie(c))
	if err != nil {
		var fe *service.FlowError
		if errors.As(err, &fe) {
			h.logger.Info("oidc exchange refused", zap.String("code", fe.Code), zap.Error(fe.Cause))
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid or expired sign-in code"})
		}
		h.logger.Error("oidc exchange failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to complete sign-in"})
	}

	pair, err := h.auth.GenerateTokenPair(user)
	if err != nil {
		h.logger.Error("oidc exchange mint failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to complete sign-in"})
	}

	h.clearFlowCookie(c)
	return c.JSON(pair)
}

// Identities lists the caller's linked identities. [] for none, never null.
func (h *OIDCHandler) Identities(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	list, err := h.svc.ListIdentities(c.Context(), userID)
	if err != nil {
		h.logger.Error("oidc identities list failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list identities"})
	}
	return c.JSON(fiber.Map{"identities": list})
}

// Unlink removes one of the caller's own identities. 404 for anyone else's id; 409 with
// guidance when it would leave a passwordless account with no way in.
func (h *OIDCHandler) Unlink(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	err := h.svc.Unlink(c.Context(), userID, c.Params("id"))
	switch {
	case err == nil:
		return c.SendStatus(fiber.StatusNoContent)
	case errors.Is(err, service.ErrIdentityNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	case errors.Is(err, service.ErrLastIdentity):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	default:
		h.logger.Error("oidc unlink failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to unlink"})
	}
}

// derivedRedirect builds the callback URL from the request's own host and scheme,
// honouring Fiber's trusted-proxy handling — the same derivation the Google flow uses,
// so one binary serves any deployment hostname without per-host configuration.
func (h *OIDCHandler) derivedRedirect(c *fiber.Ctx) string {
	return c.Protocol() + "://" + c.Hostname() + "/api/v1/auth/oidc/callback"
}

// setFlowCookie writes the browser binding: HttpOnly, SameSite=Lax, scoped to the OIDC
// route path, ten-minute max age, Secure when the request arrived over https. Its value
// is random; the row stores only its hash.
func (h *OIDCHandler) setFlowCookie(c *fiber.Ctx, value string, maxAge int) {
	c.Cookie(&fiber.Cookie{
		Name:     oidcCookieName,
		Value:    value,
		Path:     "/api/v1/auth/oidc",
		MaxAge:   maxAge,
		Secure:   c.Protocol() == "https",
		HTTPOnly: true,
		SameSite: "Lax",
	})
}

func (h *OIDCHandler) clearFlowCookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     oidcCookieName,
		Value:    "",
		Path:     "/api/v1/auth/oidc",
		MaxAge:   -1,
		HTTPOnly: true,
		SameSite: "Lax",
	})
}

func (h *OIDCHandler) flowCookie(c *fiber.Ctx) string {
	return c.Cookies(oidcCookieName)
}

// redirectError sends the browser to the SPA page the flow came from, carrying exactly
// one code from the closed set — never internal text.
func (h *OIDCHandler) redirectError(c *fiber.Ctx, purpose, code string) error {
	target := oidcSPASignIn
	if purpose == domain.OIDCPurposeLink {
		target = oidcSPASettings
	}
	return c.Redirect(target+"?error="+url.QueryEscape(code), fiber.StatusTemporaryRedirect)
}
