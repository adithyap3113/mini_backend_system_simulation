package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend-assignment/internal/config"
	"backend-assignment/internal/handlers"
	"backend-assignment/internal/repositories"
	"backend-assignment/internal/routes"
	"backend-assignment/internal/services"
	"backend-assignment/internal/utils"
	"backend-assignment/internal/validators"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	if err := utils.InitLogger(cfg.LogLevel); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer utils.Sync()

	utils.Sugar.Info("Starting backend-assignment service...")

	// Initialize validator
	validators.Init()

	// Set Gin mode
	gin.SetMode(cfg.GinMode)

	// Initialize repositories
	productRepo := repositories.NewProductRepository()
	rateLimiterRepo := repositories.NewRateLimiterRepository(cfg.RateLimitMax, cfg.RateLimitWindow)

	// Initialize services
	productService := services.NewProductService(productRepo)
	rateLimiterService := services.NewRateLimiterService(rateLimiterRepo)

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productService)
	rateLimiterHandler := handlers.NewRateLimiterHandler(rateLimiterService)
	healthHandler := handlers.NewHealthHandler()

	// Setup router
	router := gin.New() // Use gin.New() instead of gin.Default() — we add our own middleware
	routes.Setup(router, productHandler, rateLimiterHandler, healthHandler)

	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  cfg.ServerReadTimeout,
		WriteTimeout: cfg.ServerWriteTimeout,
	}

	// Start server in a goroutine
	go func() {
		utils.Sugar.Infof("Server listening on port %s", cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Sugar.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	utils.Sugar.Info("Shutting down server...")

	// Stop background goroutines
	rateLimiterService.Stop()

	// Give outstanding requests 5 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		utils.Sugar.Fatalf("Server forced to shutdown: %v", err)
	}

	utils.Sugar.Info("Server exited gracefully")
}
