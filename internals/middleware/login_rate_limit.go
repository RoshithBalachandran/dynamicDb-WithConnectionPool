package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/roshith/connectionPooling/internals/database"
	"github.com/roshith/connectionPooling/internals/utils"
)

func LoginRateLimit(limiter *utils.LoginLimiter, db *database.Manager) fiber.Handler {
	return func(c *fiber.Ctx) error {

		ip := c.IP()

		var body struct {
			Email  string `json:"email"`
			Tenant string `json:"tenant"`
		}

		if err := c.BodyParser(&body); err != nil {
			return fiber.ErrBadRequest
		}
		if body.Email == "" || body.Tenant == "" {
			return fiber.ErrBadRequest
		}
		DB, err := db.ConnectTenantDB(body.Tenant)
		if err != nil {
			return err
		}

		blocked, err := limiter.IsBlocked(DB, ip, body.Email)
		if err != nil {
			return fiber.ErrInternalServerError
		}

		if blocked {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "too many failed login attempts",
			})
		}

		err = c.Next()
		statuscode := c.Response().StatusCode()

		if statuscode == fiber.StatusUnauthorized || statuscode == fiber.StatusBadRequest {
			_ = limiter.Failed(DB, ip, body.Email)
		}

		if statuscode == fiber.StatusOK {
			_ = limiter.Reset(DB, ip, body.Email)
		}

		return err
	}
}
