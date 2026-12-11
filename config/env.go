package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()

	if err != nil {
		log.Println("No .env file found")
	}

	port := getEnv("PORT", "8080")

	// Validate port
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		return nil, fmt.Errorf("PORT must be a number: %w", err)
	}

	// Validate port range
	if portNumber < 1 || portNumber > 65535 {
		return nil, fmt.Errorf("PORT must be between 1 and 65535")
	}

	return &Config{
		Port: port,
	}, nil
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
