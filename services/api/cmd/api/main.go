package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/nexusgrc/prototype/services/api/internal/platform"
)

func main() {
	addr := getenv("API_ADDR", ":8080")
	dsn := getenv("DATABASE_URL", "postgres://nexus:nexus@localhost:5432/nexusgrc?sslmode=disable")

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	app := platform.NewApp(db, platform.Config{
		CORSOrigin:  getenv("CORS_ORIGIN", "http://localhost:5173"),
		Version:     "0.1.0",
		MinIOHealth: getenv("MINIO_HEALTH_URL", "http://minio:9000/minio/health/live"),
		RedisAddr:   getenv("REDIS_ADDR", "redis:6379"),
	})
	if len(os.Args) > 1 && os.Args[1] == "--migrate-only" {
		if err := app.Migrate(ctx); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		log.Print("schema migration complete")
		return
	}
	if err := app.Bootstrap(ctx); err != nil {
		log.Fatalf("bootstrap: %v", err)
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           app.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("NexusGRC API listening on %s", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
