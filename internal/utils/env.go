package utils

import "os"

// GetEnvOrDefault returns a default value when the env key is unset.
func GetEnvOrDefault(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
