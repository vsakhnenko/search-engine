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

func ProcessStatusCrawlingEvent(indexProducer *publisher.Producer, removerProducer *publisher.Producer) func(context.Context, events.StatusCrawlingEvent) error {
	return func(ctx context.Context, event events.StatusCrawlingEvent) error {
		crawlingCompletedTime := time.Now()
		crawlingDuration := crawlingCompletedTime.Sub(event.StartTime)
		status := "success"

		if !event.IsSuccess {
			log.Printf("Crawling failed for URL: %s, not publishing indexing event.\n", event.URL)
			status = "failure"
			removingEvent := events.NewStartRemovingEvent(event.URL)
			publishRemovingEvent(ctx, removerProducer, removingEvent)
			metrics.RecordSagaCrawlingDuration(status, crawlingDuration)
			return nil
		}

		log.Printf("Received success crawling event: %+v\n", event)
		log.Printf("Crawling stage completed: ID=%s, Duration=%v\n", event.TransactionID, crawlingDuration)

		// Record crawling stage duration
		metrics.RecordSagaCrawlingDuration(status, crawlingDuration)

		indexEvent := events.StartIndexingEvent{
			FileName:              event.FileName,
			URL:                   event.URL,
			TransactionID:         event.TransactionID,
			StartTime:             event.StartTime,
			CrawlingCompletedTime: crawlingCompletedTime,
		}
		log.Printf("Publish Indexing Event: %+v\n", indexEvent)
		return indexProducer.Publish(ctx, indexEvent)
	}
}

func OnFailureStatusCrawling(removerProducer *publisher.Producer) func(context.Context, events.StatusCrawlingEvent) {
	return func(ctx context.Context, event events.StatusCrawlingEvent) {
		log.Printf("Failed to process StatusCrawlingEvent for URL %s", event.URL)
		removingEvent := events.NewStartRemovingEvent(event.URL)
		publishRemovingEvent(ctx, removerProducer, removingEvent)
	}
}
func NewStatusCrawlingEventDecoder() func([]byte) (events.StatusCrawlingEvent, error) {
	return func(data []byte) (events.StatusCrawlingEvent, error) {
		var e events.StatusCrawlingEvent
		err := json.Unmarshal(data, &e)
		return e, err
	}
}
