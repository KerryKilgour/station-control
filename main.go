package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"station-control/internal/auth"
	"station-control/internal/config"
	"station-control/internal/handlers"
	"station-control/internal/models"
	"station-control/internal/services"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found")
	}

	// Initialize logger
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetLevel(logrus.InfoLevel)

	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(&models.Station{}, &models.Command{}, &models.User{}, &models.StationTelemetry{}); err != nil {
		logrus.Fatal("Failed to migrate database:", err)
	}

	// Initialize services
	stationService := services.NewStationService(db)
	commandService := services.NewCommandService(db)
	commandProcessor := services.NewCommandProcessor(db)
	telemetryService := services.NewTelemetryService(db)
	authService := auth.NewAuthService(cfg.JWTSecret)
	authService.SetDB(db)

	// Initialize handlers
	stationHandler := handlers.NewStationHandler(stationService, commandProcessor)
	commandHandler := handlers.NewCommandHandler(commandService)
	telemetryHandler := handlers.NewTelemetryHandler(telemetryService)
	authHandler := auth.NewAuthHandler(authService)

	// Start command processor
	commandProcessor.Start()
	defer commandProcessor.Stop()

	// Initialize Gin router
	r := gin.Default()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// API routes
	api := r.Group("/api/v1")
	{
		// Authentication
		api.POST("/auth/login", authHandler.Login)

		protected := api.Group("")
		protected.Use(auth.AuthMiddleware(cfg.JWTSecret))
		{
			// Stations
			stations := protected.Group("/stations")
			{
				stations.GET("", auth.RequireAuth(), stationHandler.GetStations)
				stations.POST("", auth.RequireRoles("admin", "operator"), stationHandler.CreateStation)
				stations.GET("/:id", auth.RequireAuth(), stationHandler.GetStation)
				stations.PUT("/:id", auth.RequireRoles("admin", "operator"), stationHandler.UpdateStation)
				stations.DELETE("/:id", auth.RequireRoles("admin"), stationHandler.DeleteStation)
				stations.POST("/:id/commands", auth.RequireRoles("admin", "operator"), stationHandler.SendCommand)
				stations.POST("/:id/telemetry", auth.RequireRoles("admin", "operator"), telemetryHandler.PublishTelemetry)
				stations.GET("/:id/telemetry", auth.RequireAuth(), telemetryHandler.GetTelemetry)
				stations.GET("/:id/status", auth.RequireAuth(), telemetryHandler.GetStationStatus)
			}

			// Commands
			commands := protected.Group("/commands")
			{
				commands.GET("", auth.RequireAuth(), commandHandler.GetCommands)
				commands.GET("/:id", auth.RequireAuth(), commandHandler.GetCommand)
			}
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	logrus.Info("Starting server on port ", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
