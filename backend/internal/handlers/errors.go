// Package handlers — HTTP-слой приложения.
package handlers

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
)

// ErrorHandler приводит любую ошибку к единому формату {"error": "<текст>"}.
func ErrorHandler(c fiber.Ctx, err error) error {
	var apiErr *fiber.Error
	if errors.As(err, &apiErr) && apiErr.Code < fiber.StatusInternalServerError {
		return c.Status(apiErr.Code).JSON(fiber.Map{"error": apiErr.Message})
	}

	// Детали внутренних ошибок и паник уходят только в лог.
	log.Printf("%s %s: %v", c.Method(), c.Path(), err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal server error"})
}
