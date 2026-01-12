package config

import (
	"os"
	"strings"
)

type Config interface {
	KafkaBrokers() []string
	StartCrawlingTopic() string
	StartIndexingTopic() string
	SuccessCrawlingTopic() string
	ConsumerGroup() string
	SearchEngineAddr() string
	StatusIndexTopic() string
	FileRemoveTopic() string
}

type EnvConfig struct {
	kafkaBrokers         []string
	startCrawlingTopic   string
	startIndexingTopic   string
	successCrawlingTopic string
	consumerGroup        string
	searchEngineAddr     string
	statusIndexTopic     string
	fileRemoveTopic      string
}

func (c *EnvConfig) KafkaBrokers() []string       { return c.kafkaBrokers }
func (c *EnvConfig) StartCrawlingTopic() string   { return c.startCrawlingTopic }
func (c *EnvConfig) StartIndexingTopic() string   { return c.startIndexingTopic }
func (c *EnvConfig) SuccessCrawlingTopic() string { return c.successCrawlingTopic }
func (c *EnvConfig) ConsumerGroup() string        { return c.consumerGroup }
func (c *EnvConfig) SearchEngineAddr() string     { return c.searchEngineAddr }
func (c *EnvConfig) StatusIndexTopic() string     { return c.statusIndexTopic }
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
		startIndexingTopic:   getEnv("START_INDEXING_TOPIC", "start-indexing"),
		successCrawlingTopic: getEnv("STATUS_CRAWLING_TOPIC", "status-crawling"),
		consumerGroup:        getEnv("CONSUMER_GROUP", "coordinator-service"),
		searchEngineAddr:     getEnv("SEARCH_ENGINE_ADDR", "query-engine:50055"),
		statusIndexTopic:     getEnv("STATUS_INDEXING_TOPIC", "status-indexing"),
		fileRemoveTopic:      getEnv("FILE_REMOVE_TOPIC", "file-remove"),
	}
}
