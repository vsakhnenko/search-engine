package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var ServiceName = "index-engine"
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

	// Indexing-specific metrics
	DocumentsIndexed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "indexing_engine_documents_indexed_total",
			Help: "Total number of documents indexed",
		},
		[]string{"status"}, // success, failure
	)

	IndexingDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "indexing_engine_indexing_duration_seconds",
			Help:    "Time taken to index a document",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30},
		},
	)

	DocumentSizeBytes = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "indexing_engine_document_size_bytes",
			Help:    "Size of documents being indexed",
			Buckets: prometheus.ExponentialBuckets(1024, 2, 15),
		},
	)

	TextExtractionDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "indexing_engine_text_extraction_duration_seconds",
			Help:    "Time taken to extract text from HTML",
			Buckets: []float64{0.01, 0.05, 0.1, 0.5, 1, 2, 5},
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

func RecordDocumentIndexed(status string, duration time.Duration, sizeBytes int64) {
	DocumentsIndexed.WithLabelValues(status).Inc()
	IndexingDuration.Observe(duration.Seconds())
	if sizeBytes > 0 {
		DocumentSizeBytes.Observe(float64(sizeBytes))
	}
}

func RecordTextExtraction(duration time.Duration) {
	TextExtractionDuration.Observe(duration.Seconds())
}
