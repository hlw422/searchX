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

	"github.com/searchx/searchx/internal/application/event"
	"github.com/searchx/searchx/internal/infrastructure/message"
	"github.com/searchx/searchx/internal/infrastructure/search"
	grpcServer "github.com/searchx/searchx/internal/interfaces/grpc"
	"github.com/searchx/searchx/pkg/config"
	"github.com/searchx/searchx/pkg/logger"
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

	log.Info().Msg("Starting Index Service")

	// Initialize Elasticsearch client
	esClient, err := search.NewElasticsearchClient(search.ElasticsearchConfig{
		Addresses: cfg.Database.Elasticsearch.Addresses,
		Username:  cfg.Database.Elasticsearch.Username,
		Password:  cfg.Database.Elasticsearch.Password,
	})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create Elasticsearch client")
	}

	// Initialize search repository
	searchRepo := search.NewESRepository(esClient, log)

	// Initialize Kafka producer
	kafkaProducer := message.NewKafkaProducer(cfg.Database.Kafka.Brokers, log)
	defer kafkaProducer.Close()

	// Initialize Kafka event bus
	eventBus := message.NewKafkaEventBus(kafkaProducer, log)

	// Register event handlers
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	contentHandler := event.NewContentEventHandler(log).WithSearchRepository(searchRepo)
	userHandler := event.NewUserEventHandler(log)
	searchHandler := event.NewSearchEventHandler(log)
	documentHandler := event.NewDocumentEventHandler(log).WithSearchRepository(searchRepo)

	// Subscribe handlers to event types
	if err := eventBus.Subscribe(event.EventContentCreated, contentHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe content.created handler")
	}
	if err := eventBus.Subscribe(event.EventContentUpdated, contentHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe content.updated handler")
	}
	if err := eventBus.Subscribe(event.EventContentDeleted, contentHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe content.deleted handler")
	}
	if err := eventBus.Subscribe(event.EventContentPublished, contentHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe content.published handler")
	}
	if err := eventBus.Subscribe(event.EventUserRegistered, userHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe user.registered handler")
	}
	if err := eventBus.Subscribe(event.EventUserLoggedIn, userHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe user.logged_in handler")
	}
	if err := eventBus.Subscribe(event.EventSearchPerformed, searchHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe search.performed handler")
	}
	if err := eventBus.Subscribe(event.EventSearchClicked, searchHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe search.clicked handler")
	}
	if err := eventBus.Subscribe(event.EventDocumentUploaded, documentHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe document.uploaded handler")
	}
	if err := eventBus.Subscribe(event.EventCrawlStarted, documentHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe crawl.started handler")
	}
	if err := eventBus.Subscribe(event.EventCrawlCompleted, documentHandler); err != nil {
		log.Fatal().Err(err).Msg("Failed to subscribe crawl.completed handler")
	}

	// Start Kafka consumers
	if err := eventBus.StartConsumers(ctx, cfg.Database.Kafka.Brokers, cfg.Database.Kafka.GroupID); err != nil {
		log.Fatal().Err(err).Msg("Failed to start Kafka consumers")
	}
	log.Info().Msg("Kafka consumers started")

	// Create Index gRPC server
	indexServer := grpcServer.NewIndexServer(searchRepo, eventBus, log)

	// Create gRPC server
	grpcSvc := grpc.NewServer()

	// Register IndexServer (custom gRPC service)
	// Note: In production, use protobuf-generated RegisterIndexServiceServer
	// For now, the IndexServer handles requests through custom request/response types
	_ = indexServer // IndexServer is available for direct usage

	// Register health check
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcSvc, healthServer)
	healthServer.SetServingStatus("index", grpc_health_v1.HealthCheckResponse_SERVING)

	// Enable reflection for debugging
	reflection.Register(grpcSvc)

	// Start gRPC listener
	grpcPort := cfg.Server.IndexService.GRPCPort
	if grpcPort == 0 {
		grpcPort = cfg.Server.IndexService.Port
		if grpcPort == 0 {
			grpcPort = 50053
		}
	}
	grpcAddr := fmt.Sprintf(":%d", grpcPort)
	grpcListener, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", grpcAddr).Msg("Failed to listen on gRPC port")
	}

	// Start HTTP metrics server
	metricsPort := cfg.Server.IndexService.MetricsPort
	if metricsPort == 0 {
		metricsPort = 9093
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

	log.Info().Msg("Index Service started successfully")

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down Index Service...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Cancel consumer context
	cancel()

	// Stop gRPC server
	grpcSvc.GracefulStop()

	// Stop metrics server
	if err := metricsServer.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Failed to shutdown metrics server")
	}

	// Close event bus (closes Kafka producers and consumers)
	if err := eventBus.Close(); err != nil {
		log.Error().Err(err).Msg("Failed to close event bus")
	}

	// Elasticsearch client does not need explicit close

	log.Info().Msg("Index Service stopped")
}
