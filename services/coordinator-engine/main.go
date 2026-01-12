package main

import (
	"context"
	"coordinator/api"
	"coordinator/config"
	"coordinator/consumer"
	"coordinator/external"
	kafka_common "coordinator/kafka"
	"coordinator/middleware"
	"coordinator/publisher"
	"coordinator/service"
	"log"
	"net/http"
)

func main() {
	cfg := config.LoadConfigFromEnv()
	ctx := context.Background()

	startWriter := kafka_common.NewWriter(cfg.KafkaBrokers(), cfg.StartCrawlingTopic())
	startProducer := publisher.NewProducer(startWriter)
	service.SetKafkaProducer(startProducer)

	indexWriter := kafka_common.NewWriter(cfg.KafkaBrokers(), cfg.StartIndexingTopic())
	indexProducer := publisher.NewProducer(indexWriter)

	removerWriter := kafka_common.NewWriter(cfg.KafkaBrokers(), cfg.FileRemoveTopic())
	removerProducer := publisher.NewProducer(removerWriter)

	kafkaReaderCrawling := kafka_common.NewReader(cfg.KafkaBrokers(), cfg.SuccessCrawlingTopic(), cfg.ConsumerGroup())
	crawlingConsumer := consumer.NewKafkaWorkerConsumer(
		kafkaReaderCrawling,
		4, // numWorkers
		5, // maxRetries
		consumer.NewStatusCrawlingEventDecoder(),
		consumer.ProcessStatusCrawlingEvent(indexProducer, removerProducer),
		consumer.OnFailureStatusCrawling(removerProducer),
	)

	go func() {
		if err := crawlingConsumer.Start(ctx); err != nil {
			log.Printf("Consumer stopped: %v", err)
		}
	}()

	kafkaReaderIndexing := kafka_common.NewReader(cfg.KafkaBrokers(), cfg.StatusIndexTopic(), cfg.ConsumerGroup())
	indexConsumer := consumer.NewKafkaWorkerConsumer(
		kafkaReaderIndexing,
		4, // numWorkers
		5, // maxRetries
		consumer.NewStatusIndexEventDecoder(),
		consumer.ProcessStatusIndexEvent(removerProducer),
		consumer.OnFailureStatusIndexing(removerProducer),
	)

	go func() {
		if err := indexConsumer.Start(ctx); err != nil {
			log.Printf("Consumer stopped: %v", err)
		}
	}()

	searchClient, err := external.NewClient(cfg.SearchEngineAddr())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	service.SetSearchClient(searchClient)
	defer searchClient.Close()

	router := api.NewRouter()

	// Wrap router with metrics middleware
	handler := middleware.MetricsMiddleware(router)

	serverAddr := ":8080"
	log.Printf("Starting server on %s", serverAddr)
	log.Printf("Metrics available at %s/metrics", serverAddr)
	if err := http.ListenAndServe(serverAddr, handler); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
