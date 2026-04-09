package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds the entire application configuration.
type Config struct {
	App AppConfig
	DB  DBConfig
}

// AppConfig defines the application configuration.
type AppConfig struct {
	Env            string
	Port           string
	AllowedOrigins []string
}

// DBConfig defines the database connection configuration.
type DBConfig struct {
	URL string
}

// Load reads the configuration from the environment variables.
func Load() (*Config, error) {
	cfg := &Config{}

	cfg.App.Env = getEnv("APP_ENV", "development")
	cfg.App.Port = getEnv("APP_PORT", "8080")
	cfg.App.AllowedOrigins = strings.Split(getEnv("APP_ALLOWED_ORIGINS", "http://localhost:3000"), ",")
	for _, origin := range cfg.App.AllowedOrigins {
		if origin == "*" {
			return nil, fmt.Errorf("allowed origins cannot be '*' when allow credentials is true")
		}
	}

	var err error
	cfg.DB.URL, err = requireEnv("DB_URL")
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// MustLoad calls Load and panics if there is an error.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}

// getEnv gets the environment variable by key, or returns the fallback value.
func getEnv(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}
	return value
}

// requireEnv gets the environment variable by key, or returns an error if it is not set or empty.
func requireEnv(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return "", fmt.Errorf("required env var %q is not set", key)
	}
	if value == "" {
		return "", fmt.Errorf("required env var %q is empty", key)
	}
	return value, nil
}
