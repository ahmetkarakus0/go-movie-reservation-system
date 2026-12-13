package config

import (
	"os"
	"time"
)

type Config struct {
	DBHost string
	DBUser string
	DBPass string
	DBName string
	DBPort string

	JWTSecret string
	JWTExpiry time.Duration
}

func Load() Config {
	return Config{
		DBHost: getEnv("POSTGRES_HOST", "localhost"),
		DBUser: getEnv("POSTGRES_USER", "postgres"),
		DBPass: getEnv("POSTGRES_PASSWORD", "postgres"),
		DBName: getEnv("POSTGRES_DB", "movie_reservation"),
		DBPort: getEnv("POSTGRES_PORT", "5432"),

		JWTSecret: getEnv("JWT_SECRET", "dev-secret-change-me"),
		JWTExpiry: getEnvDuration("JWT_EXPIRES_IN", 24*time.Hour),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
