package main

import (
	"context"
	"net/http"

	"index-engine/config"
	"index-engine/consumer"
	"index-engine/external"
	kafka_common "index-engine/kafka"
	"index-engine/publisher"
	"index-engine/storage"
	"log"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.LoadConfigFromEnv()
	ctx := context.Background()

	// Start metrics endpoint
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("Metrics server listening on :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatalf("failed to serve metrics: %v", err)
		}
	}()

	searchClient, err := external.NewClient(cfg.SearchEngineAddr())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer searchClient.Close()

	minio, err := storage.NewStorageClient("minio", cfg)
	if err != nil {
		panic(err)
	}
	kafkaWriter := kafka_common.NewWriter(cfg.KafkaBrokers(), cfg.StatusIndexingTopic())
	publisher := publisher.NewProducer(kafkaWriter)

	kafkaReader := kafka_common.NewReader(cfg.KafkaBrokers(), cfg.StartIndexingTopic(), cfg.ConsumerGroup())
	cons := consumer.NewKafkaWorkerConsumer(
		kafkaReader,
		4, // numWorkers
		5, // maxRetries
		consumer.NewStartIndexingEventDecoder(),
		consumer.NewIndexHandler(minio, searchClient, publisher, "html-pages"),
		consumer.OnFailureCrawling(publisher),
	)

	if err := cons.Start(ctx); err != nil {
		log.Printf("Consumer stopped: %v", err)
	}

}
