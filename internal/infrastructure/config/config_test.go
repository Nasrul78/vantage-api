package config_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasrul78/vantage/internal/infrastructure/config"
)

func setRequiredEnvs(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://vantage:vantage@localhost:5432/vantage?sslmode=disable")
}

func TestLoad(t *testing.T) {
	t.Run("success with all envs set", func(t *testing.T) {
		setRequiredEnvs(t)

		cfg, err := config.Load()

		assert.NoError(t, err)
		assert.Equal(t, "test", cfg.App.Env)
		assert.Equal(t, "8080", cfg.App.Port)
	})

	t.Run("app config defaults", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "postgres://vantage:vantage@localhost:5432/vantage?sslmode=disable")

		cfg, err := config.Load()

		assert.NoError(t, err)
		assert.Equal(t, "development", cfg.App.Env)
		assert.Equal(t, "8080", cfg.App.Port)
	})
}

func TestMustLoad(t *testing.T) {
	t.Run("fails on missing required env", func(t *testing.T) {
		os.Clearenv()

		defer func() {
			assert.NotNil(t, recover())
		}()

		config.MustLoad()
	})

	t.Run("fails on empty required env", func(t *testing.T) {
		t.Setenv("DATABASE_URL", "")

		defer func() {
			assert.NotNil(t, recover())
		}()

		config.MustLoad()
	})
}
