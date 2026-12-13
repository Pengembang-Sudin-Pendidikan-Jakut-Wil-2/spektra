package routes

import (
	"net/http"
	"spektra-backend/src/config"
	"spektra-backend/src/middleware"
	"spektra-backend/src/modules/controllers"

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

	// SPEKTRA API v1 routes
	spektra := router.Group("/spektra")
	v1 := spektra.Group("/v1")
	{
		// Public routes
		public := v1.Group("")
		{
			// Auth routes
			authController := controllers.NewAuthController(db, cfg)
			public.POST("/login-users", authController.Login)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// Auth routes (protected)
			authController := controllers.NewAuthController(db, cfg)
			protected.POST("/logout-users", authController.Logout)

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
