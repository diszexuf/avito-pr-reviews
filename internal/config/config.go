package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	ServerPort string
}

func Load() Config {
	get := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return fallback
	}

	getInt := func(key string, fallback int) int {
		if v := os.Getenv(key); v != "" {
			if i, err := strconv.Atoi(v); err == nil {
				return i
			}
		}
		return fallback
	}

	return Config{
		DBHost:     get("DB_HOST", "127.0.0.1"),
		DBPort:     getInt("DB_PORT", 5432),
		DBUser:     get("DB_USER", "user"),
		DBPassword: get("DB_PASSWORD", "password"),
		DBName:     get("DB_NAME", "pr_db"),
		DBSSLMode:  get("DB_SSLMODE", "disable"),
		ServerPort: get("SERVER_PORT", "8080"),
	}
}
