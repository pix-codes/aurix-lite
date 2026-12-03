package http

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
)

func NewRouter(log *slog.Logger) *fiber.App {
	app := fiber.New()
	app.Use(RequestID())
	app.Use(Logging(log))
	app.Use(Recovery(log))
	app.Get("/healthz", health)
	return app
}
