package consumer

import (
	"context"
	"time"

	"crawling-engine/crawler"
	"crawling-engine/events"
	"crawling-engine/metrics"
	"crawling-engine/publisher"
	"crawling-engine/storage"
	"encoding/json"
	"log"
	"net/url"
	"strings"
)

func ProcessCrawlingEvent(
	crawler crawler.Crawler,
	storageClient storage.StorageClient,
	bucketName, contentType string,
	successProducer *publisher.Producer,
) func(context.Context, events.StartCrawlingEvent) error {
	return func(ctx context.Context, event events.StartCrawlingEvent) error {
		start := time.Now()
		log.Printf("StartCrawling event: %v", event)

		data, err := crawler.Crawl(ctx, event.URL)
		if err != nil {
			log.Println("Crawl error:", err)
			metrics.RecordPageCrawled("failure", time.Since(start), 0)
			return err
		}

		pageSize := int64(len(data))

		if err := storageClient.MakeBucket(ctx, bucketName); err != nil {
			log.Println("MakeBucket error:", err)
			metrics.RecordPageCrawled("failure", time.Since(start), pageSize)
			return err
		}
		objectName, err := buildObjectName(event.URL)
		if err != nil {
			metrics.RecordPageCrawled("failure", time.Since(start), pageSize)
			return err
		}
		if err := storageClient.PutObject(ctx, bucketName, objectName, data, contentType); err != nil {
			log.Println("PutObject error:", err)
			metrics.RecordPageCrawled("failure", time.Since(start), pageSize)
			return err
		}

		successEvent := events.NewStatusCrawlingEvent(event.URL, objectName, true, event.TransactionID, event.StartTime)
		log.Println("SuccessCrawling event:", successEvent)
		if err := successProducer.Publish(ctx, successEvent); err != nil {
			log.Println("Publish error:", err)
			metrics.RecordPageCrawled("failure", time.Since(start), pageSize)
			return err
		}

		metrics.RecordPageCrawled("success", time.Since(start), pageSize)
		return nil
	}
}

func OnFailureCrawling(successProducer *publisher.Producer) func(context.Context, events.StartCrawlingEvent) {
	return func(ctx context.Context, event events.StartCrawlingEvent) {
		failure := events.NewStatusCrawlingEvent(event.URL, "", false, event.TransactionID, event.StartTime)
		if err := successProducer.Publish(ctx, failure); err != nil {
			log.Println("Publish error:", err)
		}
	}
}

func NewStartCrawlingEventDecoder() func([]byte) (events.StartCrawlingEvent, error) {
	return func(data []byte) (events.StartCrawlingEvent, error) {
		var e events.StartCrawlingEvent
		err := json.Unmarshal(data, &e)
		return e, err
	}
}

func buildObjectName(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	objectPath := strings.Trim(strings.TrimSuffix(parsedURL.Path, "/"), "/")
	objectPath = strings.ReplaceAll(objectPath, "/", "_")
	objectName := parsedURL.Hostname() + "/" + objectPath
	if objectName == parsedURL.Hostname()+"/" || objectName == parsedURL.Hostname() {
		objectName += "index.html"
	} else {
		objectName += ".html"
	}
	return objectName, nil
}
