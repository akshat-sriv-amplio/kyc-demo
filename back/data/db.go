package data

import (
	"context"
	// "database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewPostgresDB(ctx context.Context) (*pgxpool.Pool, error) {
	databaseURL := os.Getenv("DB_URL")

	if databaseURL == "" {
		return nil, fmt.Errorf("Database URL is missing or not configured")
	}
	config, err := pgxpool.ParseConfig(databaseURL)

	if err != nil {
		return nil, fmt.Errorf("Failed to open database :%w", err)
	}

	// Configuring connection pool
	maxOpenConns := getEnvInt("DB_MAX_OPEN_CONNS", 25)

	config.MaxConns = int32(maxOpenConns)
	config.MaxConnLifetime = 5 * time.Minute
	config.MaxConnIdleTime = 1 * time.Minute

	db, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		return nil, fmt.Errorf("failed to create PostgreSQL pool: %w", err)
	}

	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	return db, nil

}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return fallback
	}

	return parsed
}
