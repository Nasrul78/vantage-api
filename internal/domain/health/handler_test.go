package health_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasrul78/vantage/internal/domain/health"
	"github.com/nasrul78/vantage/internal/infrastructure/config"
	"github.com/nasrul78/vantage/internal/infrastructure/database"
)

// newTestDB is a temporary function to create a database connection for testing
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

func TestHandler(t *testing.T) {
	t.Run("returns 200 when database is reachable", func(t *testing.T) {
		// TODO: replace with mock db when mock layer is set up
		if os.Getenv("DB_URL") == "" {
			t.Skip("skipping: DB_URL not set")
		}

		db := newTestDB(t)

		r := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		w := httptest.NewRecorder()

		health.Handler(db)(w, r)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"status":"ok"}`, w.Body.String())
	})

	t.Run("returns 503 when database is unreachable", func(t *testing.T) {
		db := &database.DB{} // empty pool — ping will fail

		r := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		w := httptest.NewRecorder()

		health.Handler(db)(w, r)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
		assert.JSONEq(t, `{"status":"unreachable"}`, w.Body.String())
	})
}
