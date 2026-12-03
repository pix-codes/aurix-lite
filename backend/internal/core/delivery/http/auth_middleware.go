package http

import (
	"context"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

const identityKey = "identity"

func authenticatedIdentity(c fiber.Ctx) domain.Identity {
	return c.Locals(identityKey).(domain.Identity)
}

type LoginRateLimitFunc func(ctx context.Context, ip string) (bool, error)

func Authenticate(tokens application.TokenManager) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "missing bearer token")
		}
		identity, err := tokens.Validate(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			return Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token")
		}
		c.Locals(identityKey, identity)
		return c.Next()
	}
}

func RequireRole(role domain.Role) fiber.Handler {
	return func(c fiber.Ctx) error {
		identity, ok := c.Locals(identityKey).(domain.Identity)
		if !ok {
			return Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		}
		if identity.Role != role {
			return Fail(c, fiber.StatusForbidden, "FORBIDDEN", "insufficient role")
		}
		return c.Next()
	}
}

func LoginRateLimit(log *slog.Logger, allow LoginRateLimitFunc) fiber.Handler {
	return func(c fiber.Ctx) error {
		allowed, err := allow(c.Context(), c.IP())
		if err != nil {
			log.Error("login rate limit unavailable", "error", err, "request_id", c.Locals(requestIDKey))
			return c.Next()
		}
		if !allowed {
			return Fail(c, fiber.StatusTooManyRequests, "RATE_LIMITED", "too many login attempts")
		}
		return c.Next()
	}
}
