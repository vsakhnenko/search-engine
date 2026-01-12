package consumer

import (
	"context"
	"crawling-engine/events"
	"crawling-engine/publisher"
	"crawling-engine/storage"
	"encoding/json"
	"log"
)

func ProcessRemovingEvent(
	storageClient storage.StorageClient,
	bucketName string,
) func(context.Context, events.StartRemovingEvent) error {
	return func(ctx context.Context, event events.StartRemovingEvent) error {
		log.Printf("Remove event: %v", event)
		objectName, err := buildObjectName(event.URL)
		if err != nil {
			return err
		}
		if err := storageClient.DeleteObject(ctx, bucketName, objectName); err != nil {
			log.Println("Delete object error:", err)
			return err
		}
		return nil
	}
}

func OnFailureRemoving(successProducer *publisher.Producer) func(context.Context, events.StartRemovingEvent) {
	return func(ctx context.Context, event events.StartRemovingEvent) {
		log.Printf("Failed to process StartRemovingEvent for URL %s file was not removed", event.URL)
	}
}

func NewRemovingEventDecoder() func([]byte) (events.StartRemovingEvent, error) {
	return func(data []byte) (events.StartRemovingEvent, error) {
		var e events.StartRemovingEvent
		err := json.Unmarshal(data, &e)
		return e, err
	}
}
