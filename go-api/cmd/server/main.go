package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/eddy/matrix-pipeline/go-api/internal/config"
	"github.com/eddy/matrix-pipeline/go-api/internal/handler"
	"github.com/eddy/matrix-pipeline/go-api/internal/middleware"
	"github.com/eddy/matrix-pipeline/go-api/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func main() {
	cfg := config.Load()

	statsClient := service.NewStatsClient(cfg.NodeAPIURL, cfg.NodeHTTPTimeout)
	qrService := service.NewQRService()
	authService := service.NewAuthService(cfg)

	app := fiber.New(fiber.Config{
		AppName:      "matrix-go-api",
		ErrorHandler: handler.ErrorHandler,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET,POST,OPTIONS",
	}))

	health := handler.NewHealthHandler("go-api")
	auth := handler.NewAuthHandler(authService)
	matrix := handler.NewMatrixHandler(qrService, statsClient, cfg.JWTSecret)

	app.Get("/health", health.Check)

	v1 := app.Group("/api/v1")
	v1.Post("/auth/token", auth.IssueToken)

	protected := v1.Group("", middleware.JWT(cfg.JWTSecret, cfg.JWTIssuer))
	protected.Post("/matrix/qr", matrix.Factorize)

	go func() {
		log.Printf("go-api listening on :%s", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	_ = app.Shutdown()
}
