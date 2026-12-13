package main

import (
	"log"
	"spektra-backend/pkg"
	"spektra-backend/src/config"
	"spektra-backend/src/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize logger
	log.Printf("Starting %s in %s mode on port %s", cfg.App.Name, cfg.App.Env, cfg.App.Port)

	// Connect to database
	db := pkg.ConnectDatabase(cfg)

	// Auto migrate models
	// Uncomment when you're ready to migrate
	// pkg.AutoMigrate(db,
	// 	&models.User{},
	// 	&models.Ekstrakurikuler{},
	// 	&models.Pendaftaran{},
	// )

	// Set Gin mode
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize router
	router := routes.SetupRouter(cfg, db)

	// Start server
	log.Printf("Server running on http://localhost:%s", cfg.App.Port)
	if err := router.Run(":" + cfg.App.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
