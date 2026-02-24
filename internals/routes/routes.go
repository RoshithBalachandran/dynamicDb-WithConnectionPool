package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/roshith/connectionPooling/internals/config"
	"github.com/roshith/connectionPooling/internals/database"
	"github.com/roshith/connectionPooling/internals/handlers"
	"github.com/roshith/connectionPooling/internals/middleware"
	"github.com/roshith/connectionPooling/internals/utils"
)

func UserRoutes(
	app *fiber.App,
	handler *handlers.UserHandler,
	cfg *config.AppConfig,
	db *database.Manager,
	limiter *utils.LoginLimiter,
) {

	api := app.Group("/api")

	api.Post("/register", handler.Register)

	api.Post("/login",
		middleware.LoginRateLimit(limiter, db),
		middleware.LoggerMiddleware(db),
		handler.Login,
	)

	protected := api.Group("/", middleware.AuthMiddleware(cfg.Secret), middleware.LoggerMiddleware(db))

	protected.Get("/profile", handler.GetProfile)
	protected.Put("/profile", handler.UpdateProfile)
	protected.Get("/all", handler.GetAllUsers)
	protected.Delete("/:id", handler.DeleteUser)
	protected.Get("/logs", handler.GetLogerForSpecificUser)
	protected.Get("/logall", handler.GetAllLogs)
}
