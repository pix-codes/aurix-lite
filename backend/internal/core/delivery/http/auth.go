package http

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/parakram/aurixpay-lite/backend/internal/core/application"
	"github.com/parakram/aurixpay-lite/backend/internal/core/domain"
)

type AuthDeps struct {
	Login      *application.LoginUseCase
	Tokens     application.TokenManager
	AllowLogin LoginRateLimitFunc
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func RegisterAuthRoutes(app *fiber.App, log *slog.Logger, deps AuthDeps) {
	group := app.Group("/api/v1/auth")
	group.Post("/login", LoginRateLimit(log, deps.AllowLogin), loginHandler(deps.Login))
	group.Get("/me", Authenticate(deps.Tokens), meHandler)
}

func loginHandler(login *application.LoginUseCase) fiber.Handler {
	return func(c fiber.Ctx) error {
		var request loginRequest
		if err := c.Bind().JSON(&request); err != nil {
			return Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
		}
		email := strings.TrimSpace(request.Email)
		if email == "" || request.Password == "" {
			return Fail(c, fiber.StatusBadRequest, "VALIDATION", "email and password are required")
		}
		token, err := login.Login(c.Context(), email, request.Password)
		if errors.Is(err, application.ErrInvalidCredentials) {
			return Fail(c, fiber.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid email or password")
		}
		if err != nil {
			return Fail(c, fiber.StatusInternalServerError, "INTERNAL", "could not complete login")
		}
		return JSON(c, fiber.StatusOK, fiber.Map{"token": token, "token_type": "Bearer"})
	}
}

func meHandler(c fiber.Ctx) error {
	identity := c.Locals(identityKey).(domain.Identity)
	return JSON(c, fiber.StatusOK, fiber.Map{"user_id": identity.UserID, "role": identity.Role})
}
