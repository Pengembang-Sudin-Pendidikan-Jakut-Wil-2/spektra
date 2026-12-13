package routes

import (
	"net/http"
	"spektra-backend/src/config"
	"spektra-backend/src/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(cfg *config.Config, db *gorm.DB) *gin.Engine {
	router := gin.New()

	// Global middlewares
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(middleware.CORSMiddleware(cfg))

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "SPEKTRA Backend API is running",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes
		public := v1.Group("")
		{
			// Example: Auth routes
			// auth := public.Group("/auth")
			// {
			// 	authController := controllers.NewAuthController(db, cfg)
			// 	auth.POST("/register", authController.Register)
			// 	auth.POST("/login", authController.Login)
			// }

			_ = public // Avoid unused variable error for now
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// Example: Ekstrakurikuler routes
			// ekskul := protected.Group("/ekstrakurikuler")
			// {
			// 	ekskulController := controllers.NewEkstrakurikulerController(db)
			// 	ekskul.GET("", ekskulController.GetAll)
			// 	ekskul.GET("/:id", ekskulController.GetByID)
			// 	ekskul.POST("", middleware.RoleMiddleware("admin"), ekskulController.Create)
			// 	ekskul.PUT("/:id", middleware.RoleMiddleware("admin"), ekskulController.Update)
			// 	ekskul.DELETE("/:id", middleware.RoleMiddleware("admin"), ekskulController.Delete)
			// }

			_ = protected // Avoid unused variable error for now
		}
	}

	// 404 handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Route not found",
		})
	})

	return router
}
