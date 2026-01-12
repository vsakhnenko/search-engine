package config

import (
	"os"
	"strings"
)

type Config interface {
	KafkaBrokers() []string
	ConsumerGroup() string
	MinIOClient() string
	MinIOUsername() string
	MinIOPassword() string
	SearchEngineAddr() string
	StartIndexingTopic() string
	StatusIndexingTopic() string
}

type EnvConfig struct {
	kafkaBrokers        []string
	consumerGroup       string
	minioClient         string
	minioUsername       string
	minioPassword       string
	searchEngineAddr    string
	startIndexingTopic  string
	statusIndexingTopic string
}

func (c *EnvConfig) KafkaBrokers() []string      { return c.kafkaBrokers }
func (c *EnvConfig) ConsumerGroup() string       { return c.consumerGroup }
func (c *EnvConfig) MinIOClient() string         { return c.minioClient }
func (c *EnvConfig) MinIOUsername() string       { return c.minioUsername }
func (c *EnvConfig) MinIOPassword() string       { return c.minioPassword }
func (c *EnvConfig) SearchEngineAddr() string    { return c.searchEngineAddr }
func (c *EnvConfig) StartIndexingTopic() string  { return c.startIndexingTopic }
func (c *EnvConfig) StatusIndexingTopic() string { return c.statusIndexingTopic }

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func LoadConfigFromEnv() Config {
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	return &EnvConfig{
		kafkaBrokers:        strings.Split(brokers, ","),
		consumerGroup:       getEnv("CONSUMER_GROUP", "index-service"),
		minioClient:         getEnv("MINIO_CLIENT", "localhost:9000"),
		minioUsername:       getEnv("MINIO_USERNAME", "minioadmin"),
		minioPassword:       getEnv("MINIO_PASSWORD", "minioadmin"),
		searchEngineAddr:    getEnv("SEARCH_ENGINE_ADDR", "search-engine:50051"),
		startIndexingTopic:  getEnv("START_INDEXING_TOPIC", "start-indexing"),
		statusIndexingTopic: getEnv("STATUS_INDEXING_TOPIC", "status-indexing"),
	}
}
