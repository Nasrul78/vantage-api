package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/assert"

	"github.com/nasrul78/vantage/internal/infrastructure/middleware"
)

func setupTestRouter(t *testing.T, buf *bytes.Buffer) *chi.Mux {
	t.Helper()

	prev := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(prev)
	})

	logger := slog.New(slog.NewJSONHandler(buf, nil))
	slog.SetDefault(logger)

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(middleware.RequestLogger)

	return r
}

func parseLog(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()

	var log map[string]any
	err := json.Unmarshal(buf.Bytes(), &log)
	assert.NoError(t, err)

	return log
}

func TestRequestLogger(t *testing.T) {
	t.Run("logs completed request with correct fields", func(t *testing.T) {
		buf := &bytes.Buffer{}
		r := setupTestRouter(t, buf)

		r.Get("/test", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		log := parseLog(t, buf)

		assert.Equal(t, "request completed", log["msg"])
		assert.Equal(t, "GET", log["method"])
		assert.Equal(t, "/test", log["path"])
		assert.Equal(t, float64(http.StatusOK), log["status"])
		assert.NotNil(t, log["duration_ms"])
		assert.NotNil(t, log["request_id"])
	})

	t.Run("logs correct status for not found", func(t *testing.T) {
		buf := &bytes.Buffer{}
		r := setupTestRouter(t, buf)

		// Define at least one route to ensure the router works as expected
		r.Get("/exists", func(w http.ResponseWriter, r *http.Request) {})

		req := httptest.NewRequest(http.MethodGet, "/nonexistent", nil)
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		log := parseLog(t, buf)

		assert.Equal(t, float64(http.StatusNotFound), log["status"])
	})

	t.Run("logs correct method", func(t *testing.T) {
		buf := &bytes.Buffer{}
		r := setupTestRouter(t, buf)

		r.Post("/test", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusCreated)
		})

		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		log := parseLog(t, buf)

		assert.Equal(t, "POST", log["method"])
		assert.Equal(t, float64(http.StatusCreated), log["status"])
	})

	t.Run("logs bytes written", func(t *testing.T) {
		buf := &bytes.Buffer{}
		r := setupTestRouter(t, buf)

		r.Get("/test", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello"))
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)

		log := parseLog(t, buf)

		assert.Equal(t, float64(5), log["bytes"])
	})
}
