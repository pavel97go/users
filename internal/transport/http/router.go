package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/pavel97go/users/internal/config"
	"github.com/pavel97go/users/internal/transport/http/handler"
	"github.com/pavel97go/users/internal/transport/http/middleware"
	"github.com/pavel97go/users/internal/usecase"
)

func RegisterRoutes(app *fiber.App, cfg *config.Config, userUC usecase.UserUsecaseInterface) {
	app.Use(logger.New())
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	// if cfg.Env == "local" {
	//     app.Get("/auth/mock", handler.MockAuth(cfg.JWT))
	// }

	api := app.Group("/api")
	api.Use(middleware.NewJWTMiddleware(cfg.JWT))
	handler.RegisterUserRoutes(api, userUC)
}
