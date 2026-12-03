package http

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"runtime/debug"
	"time"

	"github.com/gofiber/fiber/v3"
)

const requestIDKey = "request_id"

func RequestID() fiber.Handler {
	return func(c fiber.Ctx) error {
		id := c.Get("X-Request-ID")
		if id == "" {
			generated, err := newRequestID()
			if err != nil {
				return Fail(c, fiber.StatusInternalServerError, "INTERNAL", "could not create request id")
			}
			id = generated
		}
		c.Locals(requestIDKey, id)
		c.Set("X-Request-ID", id)
		return c.Next()
	}
}

func newRequestID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func Recovery(log *slog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		defer func() {
			if value := recover(); value != nil {
				log.Error("panic recovered",
					"request_id", c.Locals(requestIDKey),
					"panic", value,
					"stack", string(debug.Stack()),
				)
				if len(c.Response().Body()) == 0 {
					if err := Fail(c, fiber.StatusInternalServerError, "INTERNAL", "internal server error"); err != nil {
						log.Error("could not write panic response", "error", err)
					}
				}
			}
		}()
		return c.Next()
	}
}

// defer is required: a panic unwinds middleware without resuming after c.Next().
func Logging(log *slog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		defer func() {
			path := c.Path()
			if route := c.Route(); route != nil && route.Path != "" {
				path = route.Path
			}
			log.Info("request",
				"request_id", c.Locals(requestIDKey),
				"method", c.Method(),
				"path", path,
				"status", c.Response().StatusCode(),
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}()
		return c.Next()
	}
}
