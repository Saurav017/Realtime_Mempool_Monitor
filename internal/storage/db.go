package storage

import (
	"context"
	"log"

	"realtime-mempool-monitor/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func Connect(cfg *config.Config) {
	pool, err := pgxpool.New(context.Background(), cfg.PostgresURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to PostgreSQL: %v", err)
	}

	DB = pool
	log.Println("🗄️ Connected to PostgreSQL")
}
