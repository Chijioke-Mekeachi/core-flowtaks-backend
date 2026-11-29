package db

import (
    "context"
    "fmt"
    "os"

    "github.com/jackc/pgx/v5/pgxpool"
)

var DB *pgxpool.Pool

func ConnectDatabase() (string, error) {
    databaseURL := os.Getenv("DATABASE_URL")

    if databaseURL == "" {
        return "", fmt.Errorf("DATABASE_URL environment variable is missing")
    }

    pool, err := pgxpool.New(context.Background(), databaseURL)
    if err != nil {
        return "Database Failed", fmt.Errorf("failed to connect to database: %w", err)
    }

    if err := pool.Ping(context.Background()); err != nil {
        pool.Close()
        return "Database Failed", fmt.Errorf("database ping failed: %w", err)
    }

    DB = pool

    return "Database connected successfully", nil
}