package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"user-management-api/internal/logger"
)

// Logger middleware logs incoming requests with duration
func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Get request ID from context
		requestID, _ := c.Locals("requestId").(string)

		// Log incoming request
		logger.Log.Info("Incoming request",
			zap.String("request_id", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
		)

		// Continue processing
		err := c.Next()

		// Calculate request duration
		duration := time.Since(start)

		// Log request completion
		logger.Log.Info("Request completed",
			zap.String("request_id", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
		)

		return err
	}
}
