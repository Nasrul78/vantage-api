package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/nasrul78/vantage/internal/infrastructure/config"
)

var version = "dev"

// main is the entry point of the application.
func main() {
	if err := run(); err != nil {
		slog.Error("application error", "error", err)
		os.Exit(1)
	}
}

// run initializes the application and starts the server.
func run() error {
	setupLogger()

	cfg := config.MustLoad()
	slog.Info("starting application", "env", cfg.App.Env, "version", version)

	db, err := setupDatabase(cfg)
	if err != nil {
		return fmt.Errorf("database setup: %w", err)
	}
	defer db.Close()

	r := setupRouter(cfg, db)
	srv := setupServer(cfg, r)

	return serve(srv)
}
