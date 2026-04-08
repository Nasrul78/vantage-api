package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasrul78/vantage/internal/infrastructure/config"
)

func TestLoad(t *testing.T) {
	t.Run("success with all envs set", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		t.Setenv("APP_PORT", "8080")
		t.Setenv("APP_ALLOWED_ORIGINS", "http://localhost:3000")
		t.Setenv("DB_URL", "postgres://vantage:vantage@localhost:5432/vantage?sslmode=disable")

		cfg, err := config.Load()

		assert.NoError(t, err)
		assert.Equal(t, "test", cfg.App.Env)
		assert.Equal(t, "8080", cfg.App.Port)
		assert.Equal(t, []string{"http://localhost:3000"}, cfg.App.AllowedOrigins)
		assert.Equal(t, "postgres://vantage:vantage@localhost:5432/vantage?sslmode=disable", cfg.DB.URL)
	})

	t.Run("app config defaults", func(t *testing.T) {
		t.Setenv("APP_ENV", "")
		t.Setenv("APP_PORT", "")
		t.Setenv("APP_ALLOWED_ORIGINS", "")
		t.Setenv("DB_URL", "unused") // Required to prevent panic; not under test here

		cfg, err := config.Load()

		assert.NoError(t, err)
		assert.Equal(t, "development", cfg.App.Env)
		assert.Equal(t, "8080", cfg.App.Port)
		assert.Equal(t, []string{"http://localhost:3000"}, cfg.App.AllowedOrigins)
	})
}

func TestMustLoad(t *testing.T) {
	t.Run("fails on missing required env", func(t *testing.T) {
		assert.Panics(t, func() {
			config.MustLoad()
		})
	})

	t.Run("fails on empty required env", func(t *testing.T) {
		t.Setenv("DB_URL", "")

		assert.Panics(t, func() {
			config.MustLoad()
		})
	})
}
