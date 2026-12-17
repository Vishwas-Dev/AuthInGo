package helper

import (
	"fmt"
	"os"
)

func MustGetEnv(key string) (string, error) {
	val, exists := os.LookupEnv(key)

	if !exists || val == "" {
		return "", fmt.Errorf("missing required environment variable: %s", key)
	}

	return val, nil
}
