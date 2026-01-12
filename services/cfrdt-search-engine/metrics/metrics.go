package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var ServiceName = "cfrdt-search-engine"
var (
	// gRPC metrics
	GrpcRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests",
		},
		[]string{"service", "method", "status"},
	)

	GrpcRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_duration_seconds",
			Help:    "gRPC request latency in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method"},
	)

	// Search metrics
	SearchQueriesTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cfrdt_search_queries_total",
			Help: "Total number of search queries processed",
		},
	)

	SearchResultsTotal = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "cfrdt_search_results_count",
			Help:    "Number of search results returned",
			Buckets: []float64{0, 1, 5, 10, 25, 50, 100, 250, 500, 1000},
		},
	)

	SearchErrors = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cfrdt_search_errors_total",
			Help: "Total number of search errors",
		},
	)

	// Indexing metrics
	DocumentsIndexed = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cfrdt_documents_indexed_total",
			Help: "Total number of documents indexed",
		},
		[]string{"status"},
	)

	IndexOperationDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "cfrdt_index_operation_duration_seconds",
			Help:    "Time taken for index operations",
			Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 2},
		},
	)

	CrdtReplicationsSent = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cfrdt_replications_sent_total",
			Help: "Total number of replication messages sent to peers",
		},
		[]string{"peer", "status"},
	)

	CrdtReplicationsReceived = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "cfrdt_replications_received_total",
			Help: "Total number of replication messages received from peers",
		},
	)

	CrdtReplicationLatency = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "cfrdt_replication_latency_seconds",
			Help:    "Time taken for replication to complete",
			Buckets: []float64{0.001, 0.01, 0.05, 0.1, 0.5, 1, 5, 10},
		},
	)

	CrdtDeltaSize = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "cfrdt_delta_size_bytes",
			Help:    "Size of CRDT delta messages in bytes",
			Buckets: prometheus.ExponentialBuckets(100, 2, 12), // 100B to ~400KB
		},
	)
)

func RecordGrpcRequest(method, status string, duration time.Duration) {
	GrpcRequestsTotal.WithLabelValues(ServiceName, method, status).Inc()
	GrpcRequestDuration.WithLabelValues(ServiceName, method).Observe(duration.Seconds())
}

func RecordReplicationSent(peer, status string, latency time.Duration, deltaSize int) {
	CrdtReplicationsSent.WithLabelValues(peer, status).Inc()
	if status == "success" {
		CrdtReplicationLatency.Observe(latency.Seconds())
		if deltaSize > 0 {
			CrdtDeltaSize.Observe(float64(deltaSize))
		}
	}
}

func RecordReplicationReceived() {
	CrdtReplicationsReceived.Inc()
}
