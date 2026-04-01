package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	AppPort          string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	DefaultPackSizes []int
}

func Load() (Config, error) {
	cfg := Config{
		AppPort:       getEnv("APP_PORT", "8080"),
		RedisAddr:     getEnv("REDIS_ADDR", "redis:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
	}

	redisDB, err := getEnvInt("REDIS_DB", 0)
	if err != nil {
		return Config{}, fmt.Errorf("parse REDIS_DB: %w", err)
	}
	cfg.RedisDB = redisDB

	defaultPackSizes, err := getEnvIntSlice("DEFAULT_PACK_SIZES", []int{250, 500, 1000, 2000, 5000})
	if err != nil {
		return Config{}, fmt.Errorf("parse DEFAULT_PACK_SIZES: %w", err)
	}
	cfg.DefaultPackSizes = defaultPackSizes

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}

	return parsed, nil
}

func getEnvIntSlice(key string, fallback []int) ([]int, error) {
	value := os.Getenv(key)
	if strings.TrimSpace(value) == "" {
		return fallback, nil
	}

	parts := strings.Split(value, ",")
	result := make([]int, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, err
		}

		result = append(result, n)
	}

	if len(result) == 0 {
		return fallback, nil
	}

	return result, nil
}
