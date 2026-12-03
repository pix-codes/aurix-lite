package http

import "github.com/gofiber/fiber/v3"

func JSON(c fiber.Ctx, status int, body any) error {
	c.Status(status)
	return c.JSON(body)
}

func Fail(c fiber.Ctx, status int, code, message string) error {
	c.Status(status)
	return c.JSON(fiber.Map{
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}
