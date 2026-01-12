package config

import (
	"os"
)

type Config interface {
	SearchEngineAddr() string
}

type EnvConfig struct {
	searchEngineAddr string
}

func (c *EnvConfig) SearchEngineAddr() string { return c.searchEngineAddr }

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func LoadConfigFromEnv() Config {
	return &EnvConfig{
		searchEngineAddr: getEnv("SEARCH_ENGINE_ADDR", "search-engine:50051"),
	}
}
