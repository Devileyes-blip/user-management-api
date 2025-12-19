package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RequestID middleware adds a unique request ID to each request
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Generate a new UUID for this request
		requestID := uuid.New().String()

		// Store it in the context
		c.Locals("requestId", requestID)

		// Add it to the response header
		c.Set("X-Request-ID", requestID)

		return c.Next()
	}
}
