package database_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasrul78/vantage/internal/infrastructure/config"
	"github.com/nasrul78/vantage/internal/infrastructure/database"
)

func newTestDB(t *testing.T) *database.DB {
	t.Helper()

	cfg := config.MustLoad()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.New(ctx, &cfg.DB)
	require.NoError(t, err)

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

func TestNew(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		if os.Getenv("DB_URL") == "" {
			t.Skip("skipping: DB_URL not set")
		}

		db := newTestDB(t)
		assert.NotNil(t, db)
	})

	t.Run("fails with invalid url", func(t *testing.T) {
		cfg := &config.Config{
			DB: config.DBConfig{
				URL: "postgres://invalid:invalid@localhost:9999/invalid",
			},
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		db, err := database.New(ctx, &cfg.DB)
		assert.Error(t, err)
		assert.Nil(t, db)
	})
}

func TestPing(t *testing.T) {
	if os.Getenv("DB_URL") == "" {
		t.Skip("skipping: DB_URL not set")
	}

	t.Run("succeeds on healthy connection", func(t *testing.T) {
		db := newTestDB(t)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := db.Ping(ctx)
		assert.NoError(t, err)
	})
}

func TestClose(t *testing.T) {
	if os.Getenv("DB_URL") == "" {
		t.Skip("skipping: DB_URL not set")
	}

	t.Run("pool rejects ping after close", func(t *testing.T) {
		// Don't use newTestDB here because we need to control when Close() is called
		// and newTestDB registers a cleanup that would double-close the connection.
		cfg := config.MustLoad()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		db, err := database.New(ctx, &cfg.DB)
		require.NoError(t, err)

		db.Close()

		err = db.Ping(ctx)
		assert.Error(t, err)
	})
}
