package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Environment string
	MongoURL    string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port := getEnv("PORT", "8085")
	env := getEnv("ENVIRONMENT", "development")
	mongoURL := getEnv("MONGODB_URL", "")

	if mongoURL == "" {
		return nil, fmt.Errorf("MONGODB_URL is required")
	}

	return &Config{
		Port:        port,
		Environment: env,
		MongoURL:    mongoURL,
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
