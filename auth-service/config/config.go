package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	Environment   string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	JWTExpiration time.Duration
}

func Load() (*Config, error) {
	// Load .env file if it exists (optional for production)
	_ = godotenv.Load()

	port := getEnv("PORT", "8081")
	env := getEnv("ENVIRONMENT", "development")
	dbURL := getEnv("DATABASE_URL", "")
	redisURL := getEnv("REDIS_URL", "redis://localhost:6379/0")
	jwtSecret := getEnv("JWT_SECRET", "")
	jwtExpirationStr := getEnv("JWT_EXPIRATION_MINUTES", "15") // Default 15 minutes

	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	jwtExpirationMinutes, err := strconv.Atoi(jwtExpirationStr)
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRATION_MINUTES: %v", err)
	}

	cfg := &Config{
		Port:          port,
		Environment:   env,
		DatabaseURL:   dbURL,
		RedisURL:      redisURL,
		JWTSecret:     jwtSecret,
		JWTExpiration: time.Duration(jwtExpirationMinutes) * time.Minute,
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
