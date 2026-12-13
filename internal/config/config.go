package config

import (
	"os"
)

type Config struct {
	DBHost string
	DBUser string
	DBPass string
	DBName string
	DBPort string
}

func Load() Config {
	return Config{
		DBHost: getEnv("POSTGRES_HOST", "localhost"),
		DBUser: getEnv("POSTGRES_USER", "postgres"),
		DBPass: getEnv("POSTGRES_PASSWORD", "postgres"),
		DBName: getEnv("POSTGRES_DB", "movie_reservation"),
		DBPort: getEnv("POSTGRES_PORT", "5432"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
