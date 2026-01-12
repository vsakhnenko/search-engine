package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"index-engine/events"
	"index-engine/external"
	"index-engine/extractor"
	"index-engine/metrics"
	"index-engine/proto/search"
	"index-engine/publisher"
	"index-engine/storage"
	"log"
)

func NewIndexHandler(
	storage storage.StorageClient,
	client *external.SearchClient,
	successProducer *publisher.Producer,
	bucketName string,
) func(context.Context, events.StartIndexingEvent) error {
	return func(ctx context.Context, event events.StartIndexingEvent) error {
		start := time.Now()
		log.Printf("StartIndexing event: %v", event)

		file, err := storage.GetObject(ctx, bucketName, event.FileName)
		if err != nil {
			metrics.RecordDocumentIndexed("failure", time.Since(start), 0)
			return err
		}

		fileSize := int64(len(file))

		extractStart := time.Now()
		title, err := extractor.ExtractTitleWithGoquery(file)
		if err != nil {
			metrics.RecordDocumentIndexed("failure", time.Since(start), fileSize)
			return err
		}
		metrics.RecordTextExtraction(time.Since(extractStart))

		fmt.Println(title)
		req := &search.IndexRequest{
			Id:      event.FileName,
			Name:    title,
			Url:     event.URL,
			Content: "test content",
			Tags:    make([]string, 0),
		}
		_, err = client.Index(ctx, req)
		if err != nil {
			metrics.RecordDocumentIndexed("failure", time.Since(start), fileSize)
			return err
		}
		successEvent := events.NewStatusIndexingEvent(event.URL, event.FileName, true, event.TransactionID, event.StartTime, event.CrawlingCompletedTime)
		log.Println("SuccessIndexing event:", successEvent)
		if err := successProducer.Publish(ctx, successEvent); err != nil {
			log.Println("Publish error:", err)
			metrics.RecordDocumentIndexed("failure", time.Since(start), fileSize)
			return err
		}

		metrics.RecordDocumentIndexed("success", time.Since(start), fileSize)
		return err
	}
}

func NewStartIndexingEventDecoder() func([]byte) (events.StartIndexingEvent, error) {
	return func(data []byte) (events.StartIndexingEvent, error) {
		var e events.StartIndexingEvent
		err := json.Unmarshal(data, &e)
		return e, err
	}
}

func OnFailureCrawling(successProducer *publisher.Producer) func(context.Context, events.StartIndexingEvent) {
	return func(ctx context.Context, event events.StartIndexingEvent) {
		failure := events.NewStatusIndexingEvent(event.URL, "", false, event.TransactionID, event.StartTime, event.CrawlingCompletedTime)
		if err := successProducer.Publish(ctx, failure); err != nil {
			log.Println("Publish error:", err)
		}
	}
}
