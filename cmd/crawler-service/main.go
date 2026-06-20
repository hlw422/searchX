package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/searchx/searchx/pkg/config"
	"github.com/searchx/searchx/pkg/logger"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	log := logger.New(cfg.Logger)

	log.Info().Msg("Starting Crawler Service")

	// Initialize crawler components
	// - Sitemap parser
	// - RSS parser
	// - Web page parser
	// - Robots.txt parser
	// - Content extractor

	// Start HTTP metrics server
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	metricsMux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	metricsAddr := fmt.Sprintf(":%d", cfg.Services.CrawlerService.MetricsPort)
	metricsServer := &http.Server{
		Addr:    metricsAddr,
		Handler: metricsMux,
	}

	// Start metrics server
	go func() {
		log.Info().Str("addr", metricsAddr).Msg("Starting metrics server")
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start metrics server")
		}
	}()

	log.Info().Msg("Crawler Service started successfully")

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down Crawler Service...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop metrics server
	if err := metricsServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to shutdown metrics server")
	}

	log.Info().Msg("Crawler Service stopped")
}