package main

import (
	"log/slog"
	"os"
)

// setupLogger initializes the logger.
func setupLogger() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
}
