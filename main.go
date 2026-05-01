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
	if err := db.AutoMigrate(&models.Station{}, &models.Command{}, &models.User{}); err != nil {
		logrus.Fatal("Failed to migrate database:", err)
	}

	// Initialize services
	stationService := services.NewStationService(db)
	commandService := services.NewCommandService(db)
	authService := auth.NewAuthService(cfg.JWTSecret)

	// Initialize handlers
	stationHandler := handlers.NewStationHandler(stationService)
	commandHandler := handlers.NewCommandHandler(commandService)
	authHandler := auth.NewAuthHandler(authService)

	// Initialize Gin router
	r := gin.Default()

	// Middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(auth.AuthMiddleware(cfg.JWTSecret))

	// API routes
	api := r.Group("/api/v1")
	{
		// Authentication
		api.POST("/auth/login", authHandler.Login)

		// Stations
		stations := api.Group("/stations")
		stations.Use(auth.RequireAuth())
		{
			stations.GET("", stationHandler.GetStations)
			stations.POST("", stationHandler.CreateStation)
			stations.GET("/:id", stationHandler.GetStation)
			stations.PUT("/:id", stationHandler.UpdateStation)
			stations.DELETE("/:id", stationHandler.DeleteStation)
			stations.POST("/:id/commands", stationHandler.SendCommand)
		}

		// Commands
		commands := api.Group("/commands")
		commands.Use(auth.RequireAuth())
		{
			commands.GET("", commandHandler.GetCommands)
			commands.GET("/:id", commandHandler.GetCommand)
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
