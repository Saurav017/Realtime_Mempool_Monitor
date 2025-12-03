package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AlchemyWS   string
	RedisURL    string
	RedisStream string
	PostgresURL string
}

func Load() *Config {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Warning: .env file not found, using system env")
	}

	return &Config{
		AlchemyWS:   getEnv("ALCHEMY_WS"),
		RedisURL:    getEnv("REDIS_URL"),
		RedisStream: getEnv("REDIS_STREAM"),
		PostgresURL: getEnv("POSTGRES_URL"),
	}
}

func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("❌ Missing required environment variable: %s", key)
	}
	return value
}
