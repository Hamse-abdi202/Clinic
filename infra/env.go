package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from .env
func LoadEnv() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Warning: .env file not found, using system environment variables")
	}

	// Required environment variables
	required := []string{
		"JWT_SECRET",
		"DB_HOST",
		"DB_PORT",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
	}

	// Check required variables
	for _, key := range required {
		if os.Getenv(key) == "" {
			log.Fatalf("❌ Missing required environment variable: %s", key)
		}
	}

	log.Println("✅ Environment variables loaded successfully")
}

// GetEnv returns environment variable
// or fallback value if it doesn't exist.
func GetEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
