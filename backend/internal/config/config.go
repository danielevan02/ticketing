package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string;
	DatabaseURL string;
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env not found, using environment OS")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL must be filled on .env")
	}

	return &Config{
		Port: getEnv("PORT", "8080"),
		DatabaseURL: dbURL,
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}