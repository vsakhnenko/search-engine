package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var ServiceName = "crawling-engine"
var (
	// Kafka metrics
	KafkaMessagesProduced = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kafka_messages_produced_total",
			Help: "Total number of messages produced to Kafka",
		},
		[]string{"service", "topic"},
	)

	KafkaMessagesConsumed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kafka_messages_consumed_total",
			Help: "Total number of messages consumed from Kafka",
		},
		[]string{"service", "topic"},
	)

	KafkaProduceErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kafka_produce_errors_total",
			Help: "Total number of Kafka produce errors",
		},
		[]string{"service", "topic"},
	)

	KafkaConsumeErrors = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "kafka_consume_errors_total",
			Help: "Total number of Kafka consume errors",
		},
		[]string{"service", "topic"},
	)

	// Crawling-specific metrics
	PagesCrawled = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "crawling_engine_pages_crawled_total",
			Help: "Total number of pages crawled",
		},
		[]string{"status"},
	)

	CrawlDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "crawling_engine_crawl_duration_seconds",
			Help:    "Time taken to crawl a page",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60},
		},
	)

	PageSizeBytes = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "crawling_engine_page_size_bytes",
			Help:    "Size of crawled pages in bytes",
			Buckets: prometheus.ExponentialBuckets(1024, 2, 15), // 1KB to 16MB
		},
	)
)

func RecordKafkaProduced(topic string) {
	KafkaMessagesProduced.WithLabelValues(ServiceName, topic).Inc()
}

func RecordKafkaConsumed(topic string) {
	KafkaMessagesConsumed.WithLabelValues(ServiceName, topic).Inc()
}

func RecordKafkaProduceError(topic string) {
	KafkaProduceErrors.WithLabelValues(ServiceName, topic).Inc()
}

func RecordKafkaConsumeError(topic string) {
	KafkaConsumeErrors.WithLabelValues(ServiceName, topic).Inc()
}

func RecordPageCrawled(status string, duration time.Duration, sizeBytes int64) {
	PagesCrawled.WithLabelValues(status).Inc()
	CrawlDuration.Observe(duration.Seconds())
	if sizeBytes > 0 {
		PageSizeBytes.Observe(float64(sizeBytes))
	}
}
