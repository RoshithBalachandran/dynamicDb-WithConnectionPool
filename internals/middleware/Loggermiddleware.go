package middleware

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/roshith/connectionPooling/internals/database"
	"github.com/roshith/connectionPooling/internals/models"
)

func LoggerMiddleware(manager *database.Manager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		var reqBody map[string]any
		if b := c.Body(); len(b) > 0 {
			if err := json.Unmarshal(b, &reqBody); err != nil {
				reqBody = map[string]any{"raw": string(b)}
			}
		}
		var email string
		if e, ok := c.Locals("email").(string); ok {
			email = e
		} else if reqBody != nil {
			if e, ok := reqBody["email"].(string); ok {
				email = e
			}
		}

		err := c.Next()
		duration := time.Since(start).Milliseconds()
		status := c.Response().StatusCode()
		tenant, _ := c.Locals("tenant").(string)
		if tenant == "" && reqBody != nil {
			if t, ok := reqBody["tenant"].(string); ok {
				tenant = t
			}
		}

		db, dbErr := manager.GetDB(tenant)
		if dbErr != nil {
			log.Println("logger db connect failed:", dbErr)
			return err
		}

		jsonData, _ := json.Marshal(reqBody)

		logEntry := &models.TenantLog{
			Email:      email,
			Route:      c.Path(),
			Method:     c.Method(),
			StatusCode: status,
			UserAgent:  c.Get("User-Agent"),
			IP:         c.IP(),
			Duration:   duration,
			Data:       string(jsonData),
			StartedAt:  start,
			CreatedAt:  time.Now(),
		}

		if saveErr := db.Create(logEntry).Error; saveErr != nil {
			log.Println("logger save failed:", saveErr)
		}

		return err
	}
}
