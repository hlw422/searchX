package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/searchx/searchx/internal/domain/recommend"
	grpcServer "github.com/searchx/searchx/internal/interfaces/grpc"
	"github.com/searchx/searchx/pkg/config"
	"github.com/searchx/searchx/pkg/logger"
	pb "github.com/searchx/searchx/api/proto/recommend/v1"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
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

	log.Info().Msg("Starting Recommend Service")

	// Initialize repositories
	// In production, these would be backed by MySQL/Redis implementations
	// For now, we use in-memory implementations for demonstration
	hotRepo := recommend.NewInMemoryHotContentRepository()
	preferenceRepo := recommend.NewInMemoryUserPreferenceRepository()
	vectorRepo := recommend.NewInMemoryContentVectorRepository()
	repo := recommend.NewInMemoryRecommendationRepository(hotRepo)

	// Initialize recommendation service
	recommendSvc := recommend.NewRecommendationService(
		repo,
		hotRepo,
		preferenceRepo,
		vectorRepo,
		log,
	)

	// Create gRPC server
	grpcSvc := grpc.NewServer()

	// Register RecommendServer
	recommendGrpcServer := grpcServer.NewRecommendServer(recommendSvc, log)
	pb.RegisterRecommendServiceServer(grpcSvc, recommendGrpcServer)

	// Register health check
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcSvc, healthServer)
	healthServer.SetServingStatus("recommend", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcSvc)

	// Start gRPC listener
	grpcPort := cfg.Server.RecommendService.GRPCPort
	if grpcPort == 0 {
		grpcPort = cfg.Server.RecommendService.Port
		if grpcPort == 0 {
			grpcPort = 50054
		}
	}
	grpcAddr := fmt.Sprintf(":%d", grpcPort)
	grpcListener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", grpcAddr).Msg("Failed to listen on gRPC port")
	}

	// Start HTTP metrics server
	metricsPort := cfg.Server.RecommendService.MetricsPort
	if metricsPort == 0 {
		metricsPort = 9094
	}
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	metricsMux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	metricsAddr := fmt.Sprintf(":%d", metricsPort)
	metricsServer := &http.Server{
		Addr:    metricsAddr,
		Handler: metricsMux,
	}

	// Start servers in goroutines
	go func() {
		log.Info().Str("addr", grpcAddr).Msg("Starting gRPC server")
		if err := grpcSvc.Serve(grpcListener); err != nil {
			log.Fatal().Err(err).Msg("Failed to start gRPC server")
		}
	}()

	go func() {
		log.Info().Str("addr", metricsAddr).Msg("Starting metrics server")
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start metrics server")
		}
	}()

	log.Info().Msg("Recommend Service started successfully")

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down Recommend Service...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Stop gRPC server
	grpcSvc.GracefulStop()

	// Stop metrics server
	if err := metricsServer.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Failed to shutdown metrics server")
	}

	log.Info().Msg("Recommend Service stopped")
}