package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"user-management-api/config"
	"user-management-api/internal/handler"
	"user-management-api/internal/logger"
	"user-management-api/internal/repository"
	"user-management-api/internal/routes"
	"user-management-api/internal/service"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	if err := logger.Init(cfg.LogLevel); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Log.Sync()

	logger.Log.Info("Starting User Management API",
		zap.String("port", cfg.ServerPort),
		zap.String("db_host", cfg.DBHost),
	)

	// Connect to database
	db, err := sql.Open("postgres", cfg.GetDSN())
	if err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Verify database connection
	if err := db.Ping(); err != nil {
		logger.Log.Fatal("Failed to ping database", zap.Error(err))
	}
	logger.Log.Info("Successfully connected to database")

	// Initialize layers
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ErrorHandler: customErrorHandler,
		AppName:      "User Management API v1.0",
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(cors.New())

	// Setup routes
	routes.SetupRoutes(app, userHandler)

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf(":%s", cfg.ServerPort)
		logger.Log.Info("Server starting", zap.String("address", addr))
		if err := app.Listen(addr); err != nil {
			logger.Log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Shutting down server...")
	if err := app.Shutdown(); err != nil {
		logger.Log.Error("Error during shutdown", zap.Error(err))
	}
	logger.Log.Info("Server stopped gracefully")
}

// customErrorHandler handles errors globally
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	logger.Log.Error("Request error",
		zap.Int("status", code),
		zap.String("message", message),
		zap.Error(err),
	)

	return c.Status(code).JSON(fiber.Map{
		"error": message,
	})
}
