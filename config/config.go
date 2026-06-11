package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	Env         string
}

// Load reads configuration from environment variables, falling back to
// defaults suitable for local development against docker-compose.
func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/usersdb?sslmode=disable"),
		Env:         getEnv("APP_ENV", "development"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
