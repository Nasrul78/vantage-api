package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/nasrul78/vantage/internal/infrastructure/config"
	"github.com/nasrul78/vantage/internal/infrastructure/database"
)

// setupDatabase initializes the database connection.
func setupDatabase(cfg *config.Config) (*database.DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.New(ctx, &cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	slog.Info("connected to database")

	return db, nil
}
