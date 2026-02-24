package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/roshith/connectionPooling/internals/config"
	"github.com/roshith/connectionPooling/internals/database"
	"github.com/roshith/connectionPooling/internals/handlers"
	"github.com/roshith/connectionPooling/internals/repository"
	"github.com/roshith/connectionPooling/internals/routes"
	"github.com/roshith/connectionPooling/internals/service"
	"github.com/roshith/connectionPooling/internals/utils"
	"go.uber.org/fx"
)

func NewFiber() *fiber.App {
	return fiber.New()
}

func main() {
	fx.New(

		fx.Provide(
			NewFiber,
			config.LoadAppConfig,
			config.NewTenantConfigLoader,
			utils.NewLoginLimiter,
			database.NewManager,
			repository.NewUserRepo,
			service.NewUserService,
			handlers.NewUserHandler,
		),

		fx.Invoke(routes.UserRoutes),

		fx.Invoke(StartServer),
	).Run()
}
