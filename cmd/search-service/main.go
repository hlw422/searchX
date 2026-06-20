package main

import (
	"context"
	"fmt"
	"net"
	stdhttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/searchx/searchx/internal/application/query"
	"github.com/searchx/searchx/internal/infrastructure/search"
	grpcHandler "github.com/searchx/searchx/internal/interfaces/grpc"
	"github.com/searchx/searchx/pkg/config"
	"github.com/searchx/searchx/pkg/logger"
	pb "github.com/searchx/searchx/api/proto/search/v1"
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

	log.Info().Msg("Starting Search Service")

	// Initialize Elasticsearch client
	esClient, err := search.NewElasticsearchClient(search.ElasticsearchConfig{
		Addresses: cfg.Database.Elasticsearch.Addresses,
		Username:  cfg.Database.Elasticsearch.Username,
		Password:  cfg.Database.Elasticsearch.Password,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Elasticsearch client")
	}

	// Initialize repositories
	searchRepo := search.NewElasticsearchRepository(esClient)

	// Initialize query handler
	queryHandler := query.NewSearchQueryHandler(
		searchRepo,
		nil, // historyRepo
		nil, // suggestionRepo
		nil, // hotKeywordRepo
		log,
	)

	// Create gRPC server
	grpcServer := grpc.NewServer()
	searchServer := grpcHandler.NewSearchServer(queryHandler, log)
	pb.RegisterSearchServiceServer(grpcServer, searchServer)

	// Register health check
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("search", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC listener
	grpcAddr := fmt.Sprintf(":%d", cfg.Server.SearchService.GRPCPort)
	grpcListener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", grpcAddr).Msg("Failed to listen on gRPC port")
	}

	// Start HTTP metrics server
	metricsMux := stdhttp.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	metricsMux.HandleFunc("/health", func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.WriteHeader(stdhttp.StatusOK)
		w.Write([]byte("OK"))
	})

	metricsAddr := fmt.Sprintf(":%d", cfg.Server.SearchService.MetricsPort)
	metricsServer := &stdhttp.Server{
		Addr:    metricsAddr,
		Handler: metricsMux,
	}

	// Start servers in goroutines
	go func() {
		log.Info().Str("addr", grpcAddr).Msg("Starting gRPC server")
		if err := grpcServer.Serve(grpcListener); err != nil {
			log.Fatal().Err(err).Msg("Failed to start gRPC server")
		}
	}()

	go func() {
		log.Info().Str("addr", metricsAddr).Msg("Starting metrics server")
		if err := metricsServer.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
			log.Fatal().Err(err).Msg("Failed to start metrics server")
		}
	}()

	log.Info().Msg("Search Service started successfully")

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down Search Service...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop gRPC server
	grpcServer.GracefulStop()

	// Stop metrics server
	if err := metricsServer.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to shutdown metrics server")
	}

	log.Info().Msg("Search Service stopped")
}
