package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/nexusgrc/prototype/services/api/internal/platform"
	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("create logger: %v", err)
	}
	defer logger.Sync()

	addr := getenv("API_ADDR", ":8080")
	dsn := getenv("DATABASE_URL", "postgres://nexus:nexus@localhost:5432/nexusgrc?sslmode=disable")

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Fatal("open database", zap.Error(err))
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		logger.Fatal("ping database", zap.Error(err))
	}

	app := platform.NewApp(db, platform.Config{
		CORSOrigin:      getenv("CORS_ORIGIN", "http://localhost:5173"),
		Version:         "0.1.0",
		MinIOHealth:     getenv("MINIO_HEALTH_URL", "http://minio:9000/minio/health/live"),
		RedisAddr:       getenv("REDIS_ADDR", "redis:6379"),
		JWTSecret:       getenv("JWT_SECRET", "nexusgrc-local-demo-secret"),
		EnableTelemetry: getenv("OTEL_ENABLED", "false") == "true",
		ServiceName:     getenv("OTEL_SERVICE_NAME", "nexusgrc-api"),
		Environment:     getenv("OTEL_ENVIRONMENT", "development"),
	}, logger)

	if len(os.Args) > 1 && os.Args[1] == "--migrate-only" {
		if err := app.Migrate(ctx); err != nil {
			logger.Fatal("migrate", zap.Error(err))
		}
		logger.Info("schema migration complete")
		return
	}
	if err := app.Bootstrap(ctx); err != nil {
		logger.Fatal("bootstrap", zap.Error(err))
	}

	app.StartRelay(context.Background())
	defer app.StopRelay()

	server := &http.Server{
		Addr:              addr,
		Handler:           app.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		s := <-sig
		logger.Info("shutdown signal received", zap.String("signal", s.String()))
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown error", zap.Error(err))
		}
	}()

	logger.Info("NexusGRC API listening", zap.String("addr", addr))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal("server", zap.Error(err))
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
