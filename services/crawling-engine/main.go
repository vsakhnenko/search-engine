package main

import (
	"context"
	"net/http"

	"crawling-engine/config"
	"crawling-engine/consumer"
	"crawling-engine/crawler"
	kafkacommon "crawling-engine/kafka"
	"crawling-engine/publisher"
	"crawling-engine/storage"
	"fmt"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.LoadConfigFromEnv()

	// Start metrics endpoint
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		fmt.Println("Metrics server listening on :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			fmt.Printf("failed to serve metrics: %v\n", err)
		}
	}()

	storageClient, err := storage.NewStorageClient("minio", cfg)
	if err != nil {
		panic(err)
	}
	c := crawler.NewCollyCrawler()
	//make publisher to use chan as well
	kafkaWriter := kafkacommon.NewWriter(cfg.KafkaBrokers(), cfg.SuccessCrawlingTopic())
	publisher := publisher.NewProducer(kafkaWriter)

	kafkaCrawlingReader := kafkacommon.NewReader(cfg.KafkaBrokers(), cfg.StartCrawlingTopic(), cfg.ConsumerGroup())
	crawlingConsumer := consumer.NewKafkaWorkerConsumer(
		kafkaCrawlingReader,
		4, // numWorkers
		5, // maxRetries
		consumer.NewStartCrawlingEventDecoder(),
		consumer.ProcessCrawlingEvent(
			c,
			storageClient,
			"html-pages",
			"text/html",
			publisher,
		),
		consumer.OnFailureCrawling(publisher),
	)

	go func() {
		if err := crawlingConsumer.Start(context.Background()); err != nil {
			fmt.Println("Consumer stopped:", err)
		}
	}()

	kafkaRemoveReader := kafkacommon.NewReader(cfg.KafkaBrokers(), cfg.FileRemoveTopic(), cfg.ConsumerGroup())
	removeConsumer := consumer.NewKafkaWorkerConsumer(
		kafkaRemoveReader,
		2,  // numWorkers
		10, // maxRetries
		consumer.NewRemovingEventDecoder(),
		consumer.ProcessRemovingEvent(
			storageClient,
			"html-pages",
		),
		consumer.OnFailureRemoving(publisher),
	)
	
	if err := removeConsumer.Start(context.Background()); err != nil {
		fmt.Println("Consumer stopped:", err)
	}

}
