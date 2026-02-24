package main

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/roshith/connectionPooling/internals/config"
	"go.uber.org/fx"
)

func StartServer(lc fx.Lifecycle, app *fiber.App, cfg *config.AppConfig) {
	lc.Append(fx.Hook{

		OnStart: func(ctx context.Context) error {
			go func() {
				addr := ":" + cfg.AppPort
				fmt.Println("Server starting on", addr)

				if err := app.Listen(addr); err != nil {
					panic(err)
				}
			}()
			return nil
		},

		OnStop: func(ctx context.Context) error {
			fmt.Println("Server shutting down")
			return app.Shutdown()
		},
	})
}
