package config

import (
	"fmt"
	"os"
)

// Config holds the entire application configuration.
type Config struct {
	App AppConfig
	DB  DBConfig
}

// AppConfig define the application configuration.
type AppConfig struct {
	Env  string
	Port string
}

// DBConfig define the database connection configuration.
type DBConfig struct {
	URL string
}

// Load reads the configuration from the environment variables.
func Load() (*Config, error) {
	cfg := &Config{}

	cfg.App.Env = getEnv("APP_ENV", "development")
	cfg.App.Port = getEnv("APP_PORT", "8080")

	var err error
	cfg.DB.URL, err = requireEnv("DATABASE_URL")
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
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// requireEnv gets the environment variable by key, or returns an error if it is not set.
func requireEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("required env var %q is not set", key)
	}
	return value, nil
}
