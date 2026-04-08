package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/nasrul78/vantage/internal/domain/health"
	"github.com/nasrul78/vantage/internal/infrastructure/config"
	"github.com/nasrul78/vantage/internal/infrastructure/database"
	chimiddleware "github.com/nasrul78/vantage/internal/infrastructure/middleware"
)

// setupRouter initializes the router.
func setupRouter(cfg *config.Config, db *database.DB) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.App.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link", "X-Request-Id"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(middleware.Recoverer)

	r.Use(chimiddleware.RequestLogger)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", health.Handler(db))
	})

	return r
}
