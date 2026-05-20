package routes

import (
	"backend-assignment/internal/handlers"
	"backend-assignment/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Setup configures all routes and middleware on the Gin engine.
func Setup(
	router *gin.Engine,
	productHandler *handlers.ProductHandler,
	rateLimiterHandler *handlers.RateLimiterHandler,
	healthHandler *handlers.HealthHandler,
) {
	// Global middleware
	router.Use(middleware.RequestID())
	router.Use(middleware.Recovery())
	router.Use(middleware.Logger())

	// Health check
	router.GET("/health", healthHandler.Health)

	// Part 1 — Rate Limited API
	router.POST("/request", rateLimiterHandler.HandleRequest)
	router.GET("/stats", rateLimiterHandler.GetStats)

	// Part 2 — Product Catalog
	products := router.Group("/products")
	{
		products.POST("", productHandler.CreateProduct)
		products.GET("", productHandler.ListProducts)
		products.GET("/:id", productHandler.GetProduct)
		products.POST("/:id/media", productHandler.AddMedia)
	}
}
