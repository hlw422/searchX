package main

import (
	"context"
	"fmt"
	stdhttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/searchx/searchx/internal/infrastructure/cache"
	"github.com/searchx/searchx/internal/interfaces/http"
	"github.com/searchx/searchx/pkg/config"
	"github.com/searchx/searchx/pkg/logger"
	"github.com/searchx/searchx/pkg/middleware"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.Init(cfg.Log.Level, cfg.Log.Format)

	// Initialize Redis
	redisClient, err := cache.NewRedisClient(cache.RedisConfig{
		Host:         cfg.Database.Redis.Host,
		Port:         cfg.Database.Redis.Port,
		Password:     cfg.Database.Redis.Password,
		DB:           cfg.Database.Redis.DB,
		PoolSize:     cfg.Database.Redis.PoolSize,
		MinIdleConns: cfg.Database.Redis.MinIdleConns,
		DialTimeout:  cfg.Database.Redis.DialTimeout,
		ReadTimeout:  cfg.Database.Redis.ReadTimeout,
		WriteTimeout: cfg.Database.Redis.WriteTimeout,
		PoolTimeout:  cfg.Database.Redis.PoolTimeout,
	})
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to initialize Redis")
	}
	defer redisClient.Close()

	// Initialize cache service
	cacheService := cache.NewCacheService(redisClient)

	// Initialize services
	// ... initialize other services

	// Initialize handlers
	searchHandler := http.NewSearchHandler(nil) // Pass actual service

	// Setup Gin router
	if cfg.Server.Gateway.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.RateLimit(cacheService, 100, time.Minute))
	router.Use(middleware.RequestID())
	router.Use(middleware.Metrics())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(stdhttp.StatusOK, gin.H{
			"status":    "healthy",
			"version":   version,
			"buildTime": buildTime,
		})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		searchHandler.RegisterRoutes(v1)
		// Register other routes
	}

	// Create HTTP server
	srv := &stdhttp.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Gateway.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.Gateway.ReadTimeout,
		WriteTimeout: cfg.Server.Gateway.WriteTimeout,
		IdleTimeout:  cfg.Server.Gateway.IdleTimeout,
	}

	// Start server in goroutine
	go func() {
		logger.Info().
			Int("port", cfg.Server.Gateway.Port).
			Str("version", version).
			Msg("Starting gateway server")

		if err := srv.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited properly")
}