// Package router собирает HTTP-приложение и регистрирует маршруты.
package router

import (
	"cool-practice/backend/internal/handlers"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
)

// New создаёт приложение: единый формат ошибок и группа /api/v1.
func New() *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: handlers.ErrorHandler})
	// Паника обработчика становится ошибкой; её стек печатается в stderr.
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))

	// Эндпоинты регистрируются на этой группе.
	app.Group("/api/v1")

	return app
}
