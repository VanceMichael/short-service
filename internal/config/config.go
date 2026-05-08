package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort       string
	PostgresURL      string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	ShortCodeLength  int
	GeneratorType    string
	WorkerID         int64
	ClickSyncInterval time.Duration
}

func Load() *Config {
	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		PostgresURL: getEnv("POSTGRES_URL", "postgres://postgres:postgres@localhost:5432/short_service?sslmode=disable"),
		RedisAddr: getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB: getEnvAsInt("REDIS_DB", 0),
		ShortCodeLength: getEnvAsInt("SHORT_CODE_LENGTH", 6),
		GeneratorType: getEnv("GENERATOR_TYPE", "base62"),
		WorkerID: int64(getEnvAsInt("WORKER_ID", 0)),
		ClickSyncInterval: getEnvAsDuration("CLICK_SYNC_INTERVAL", 10*time.Second),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
