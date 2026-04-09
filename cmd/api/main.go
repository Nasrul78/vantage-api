package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/nasrul78/vantage/internal/infrastructure/config"
	"github.com/nasrul78/vantage/internal/infrastructure/database"
)

// version is injected at build time via:
//
//	go build -ldflags "-X main.version=$(git rev-parse --short HEAD)" ./cmd/api
var version = "dev"

// Dependencies holds all shared services passed into the router and handlers.
type Dependencies struct {
	Config *config.Config
	DB     *database.DB
}

// main is the entry point of the application.
func main() {
	if err := run(); err != nil {
		slog.Error("application error", "error", err)
		os.Exit(1)
	}
}

// run initializes the application and starts the server.
func run() error {
	cfg := config.MustLoad()
	setupLogger(cfg.App.Env)

	slog.Info("starting application", "env", cfg.App.Env, "version", version)

	db, err := setupDatabase(cfg)
	if err != nil {
		return fmt.Errorf("database setup: %w", err)
	}
	defer db.Close()

	deps := &Dependencies{Config: cfg, DB: db}

	r := setupRouter(deps)
	srv := setupServer(cfg, r)
	return serve(srv)
}
