package config

import (
	"os"
	"strings"
)

type Config interface {
	KafkaBrokers() []string
	StartCrawlingTopic() string
	FileRemoveTopic() string
	SuccessCrawlingTopic() string
	ConsumerGroup() string
	MinIOClient() string
	MinIOUsername() string
	MinIOPassword() string
}

type EnvConfig struct {
	kafkaBrokers         []string
	startCrawlingTopic   string
	fileRemoveTopic      string
	successCrawlingTopic string
	consumerGroup        string
	minioClient          string
	minioUsername        string
	minioPassword        string
}

func (c *EnvConfig) KafkaBrokers() []string       { return c.kafkaBrokers }
func (c *EnvConfig) StartCrawlingTopic() string   { return c.startCrawlingTopic }
func (c *EnvConfig) SuccessCrawlingTopic() string { return c.successCrawlingTopic }
func (c *EnvConfig) ConsumerGroup() string        { return c.consumerGroup }
func (c *EnvConfig) MinIOClient() string          { return c.minioClient }
func (c *EnvConfig) MinIOUsername() string        { return c.minioUsername }
func (c *EnvConfig) MinIOPassword() string        { return c.minioPassword }
func (c *EnvConfig) FileRemoveTopic() string      { return c.fileRemoveTopic }

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func LoadConfigFromEnv() Config {
	brokers := getEnv("KAFKA_BROKERS", "localhost:9092")
	return &EnvConfig{
		kafkaBrokers:         strings.Split(brokers, ","),
		startCrawlingTopic:   getEnv("START_CRAWLING_TOPIC", "start-crawling"),
		successCrawlingTopic: getEnv("STATUS_CRAWLING_TOPIC", "status-crawling"),
		fileRemoveTopic:      getEnv("FILE_REMOVE_TOPIC", "file-remove"),
		consumerGroup:        getEnv("CONSUMER_GROUP", "crawling-service"),
		minioClient:          getEnv("MINIO_CLIENT", "localhost:9000"),
		minioUsername:        getEnv("MINIO_USERNAME", "minioadmin"),
		minioPassword:        getEnv("MINIO_PASSWORD", "minioadmin"),
	}
}
