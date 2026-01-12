package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var ServiceName = "coordinator-engine"
var (
	// HTTP metrics
	HttpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"service", "method", "endpoint", "status"},
	)

	HttpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method", "endpoint"},
	)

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

	// SAGA transaction metrics
	SagaTransactionDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "saga_transaction_duration_seconds",
			Help:    "End-to-end SAGA transaction duration from crawl request to indexing completion",
			Buckets: []float64{0.5, 1, 2, 5, 10, 30, 60, 120, 300}, // up to 5 minutes
		},
		[]string{"service", "status"}, // status: success, failure
	)

	SagaTransactionsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "saga_transactions_total",
			Help: "Total number of SAGA transactions completed",
		},
		[]string{"service", "status"},
	)

	// SAGA stage durations
	SagaCrawlingDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "saga_crawling_duration_seconds",
			Help:    "Time spent in crawling stage (from start to crawling completion)",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60}, // up to 1 minute
		},
		[]string{"service", "status"},
	)

	SagaIndexingDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "saga_indexing_duration_seconds",
			Help:    "Time spent in indexing stage (from crawling completion to indexing completion)",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60}, // up to 1 minute
		},
		[]string{"service", "status"},
	)
)

func RecordHttpRequest(method, endpoint, status string, duration time.Duration) {
	HttpRequestsTotal.WithLabelValues(ServiceName, method, endpoint, status).Inc()
	HttpRequestDuration.WithLabelValues(ServiceName, method, endpoint).Observe(duration.Seconds())
}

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

func RecordSagaTransaction(status string, duration time.Duration) {
	SagaTransactionDuration.WithLabelValues(ServiceName, status).Observe(duration.Seconds())
	SagaTransactionsTotal.WithLabelValues(ServiceName, status).Inc()
}

func RecordSagaCrawlingDuration(status string, duration time.Duration) {
	SagaCrawlingDuration.WithLabelValues(ServiceName, status).Observe(duration.Seconds())
}

func RecordSagaIndexingDuration(status string, duration time.Duration) {
	SagaIndexingDuration.WithLabelValues(ServiceName, status).Observe(duration.Seconds())
}
