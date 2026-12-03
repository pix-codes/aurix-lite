package http

import "github.com/gofiber/fiber/v3"

func health(c fiber.Ctx) error {
	return JSON(c, fiber.StatusOK, fiber.Map{"status": "ok", "service": "core"})
}
