package middlewares

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func SetupRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{

		Max: 10,

		Expiration: 1 * time.Minute,

		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Too many requests. Please try again after 1 minute.",
			})
		},
	})
}
