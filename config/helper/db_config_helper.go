package helper

import (
	"log"
	"os"
)

func MustGetEnv(key string) string {
	val, exists := os.LookupEnv(key)
	if !exists || val == "" {
		log.Fatalf("Missing required environment variable: %s", key)
	}
	return val
}
