package consumer

import (
	"context"
	"coordinator/events"
	"coordinator/metrics"
	"coordinator/publisher"
	"encoding/json"
	"log"
	"time"
)

func NewStatusIndexEventDecoder() func([]byte) (events.StatusIndexingEvent, error) {
	return func(data []byte) (events.StatusIndexingEvent, error) {
		var e events.StatusIndexingEvent
		err := json.Unmarshal(data, &e)
		return e, err
	}
}

func ProcessStatusIndexEvent(removerProducer *publisher.Producer) func(context.Context, events.StatusIndexingEvent) error {
	return func(ctx context.Context, event events.StatusIndexingEvent) error {
		// Calculate end-to-end SAGA transaction duration
		totalDuration := time.Since(event.StartTime)

		// Calculate indexing stage duration (from crawling completion to now)
		indexingDuration := time.Since(event.CrawlingCompletedTime)

		status := "success"

		if !event.IsSuccess {
			log.Printf("Indexing failed for URL: %s\n", event.URL)
			status = "failure"
			removingEvent := events.NewStartRemovingEvent(event.URL)
			publishRemovingEvent(ctx, removerProducer, removingEvent)
		} else {
			log.Printf("Received success index event: %+v\n", event)
			log.Printf("SAGA Transaction completed: ID=%s, TotalDuration=%v, CrawlingDuration=%v, IndexingDuration=%v\n",
				event.TransactionID, totalDuration, event.CrawlingCompletedTime.Sub(event.StartTime), indexingDuration)
			removingEvent := events.NewStartRemovingEvent(event.URL)
			publishRemovingEvent(ctx, removerProducer, removingEvent)
		}

		// Record SAGA metrics
		metrics.RecordSagaTransaction(status, totalDuration)
		metrics.RecordSagaIndexingDuration(status, indexingDuration)

		return nil
	}
}

func OnFailureStatusIndexing(removerProducer *publisher.Producer) func(context.Context, events.StatusIndexingEvent) {
	return func(ctx context.Context, event events.StatusIndexingEvent) {
		log.Printf("Failed to process StatusIndexingEvent for URL %s", event.URL)
		removingEvent := events.NewStartRemovingEvent(event.URL)
		publishRemovingEvent(ctx, removerProducer, removingEvent)
	}
}

func publishRemovingEvent(ctx context.Context, removerProducer *publisher.Producer, removingEvent events.StartRemovingEvent) {
	log.Printf("Publish Removing Event: %+v\n", removingEvent)
	if err := removerProducer.Publish(ctx, removingEvent); err != nil {
		log.Printf("Failed to publish Removing Event: %+v\n", err)
	}
}
