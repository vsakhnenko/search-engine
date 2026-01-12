package consumer

import (
	"context"
	"coordinator/metrics"
	"github.com/segmentio/kafka-go"
	"log"
	"time"
)

type KafkaWorkerConsumer[T any] struct {
	client      *kafka.Reader
	numWorkers  int
	maxRetries  int
	decodeFunc  func([]byte) (T, error)
	processFunc func(context.Context, T) error
	onFailure   func(context.Context, T)
	eventChan   chan RetryableEvent[T]
}

type RetryableEvent[T any] struct {
	Event      T
	RetryCount int
}

func NewKafkaWorkerConsumer[T any](
	client *kafka.Reader,
	numWorkers int,
	maxRetries int,
	decodeFunc func([]byte) (T, error),
	processFunc func(context.Context, T) error,
	onFailure func(context.Context, T),
) *KafkaWorkerConsumer[T] {
	return &KafkaWorkerConsumer[T]{
		client:      client,
		numWorkers:  numWorkers,
		maxRetries:  maxRetries,
		decodeFunc:  decodeFunc,
		processFunc: processFunc,
		onFailure:   onFailure,
		eventChan:   make(chan RetryableEvent[T], numWorkers*2),
	}
}

func (kwc *KafkaWorkerConsumer[T]) Start(ctx context.Context) error {
	// Start workers
	for i := 0; i < kwc.numWorkers; i++ {
		go kwc.worker(ctx)
	}
	defer func() {
		if err := kwc.client.Close(); err != nil {
			log.Printf("error closing kafka reader: %v", err)
		}
	}()
	for {
		m, err := kwc.client.ReadMessage(ctx)
		if err != nil {
			// Record a Kafka consume error (topic unknown in this context)
			metrics.RecordKafkaConsumeError("unknown")
			return err
		}
		// Record successful consumption
		metrics.RecordKafkaConsumed(m.Topic)
		event, err := kwc.decodeFunc(m.Value)
		if err != nil {
			log.Printf("Error decoding message: %v", err)
			// Count decode/consume errors for this topic
			metrics.RecordKafkaConsumeError(m.Topic)
			continue
		}
		// Send event to worker channel
		kwc.eventChan <- RetryableEvent[T]{Event: event}
	}
}

func (kwc *KafkaWorkerConsumer[T]) worker(ctx context.Context) {
	for re := range kwc.eventChan {
		err := kwc.processFunc(ctx, re.Event)
		if err != nil {
			log.Printf("Error processing event: %v", err)
			if re.RetryCount < kwc.maxRetries {
				re.RetryCount++
				go func(re RetryableEvent[T]) {
					time.Sleep(time.Second)
					kwc.eventChan <- re
				}(re)
			} else {
				log.Printf("Event %+v failed after %d retries, dropping", re.Event, kwc.maxRetries)
				if kwc.onFailure != nil {
					kwc.onFailure(ctx, re.Event)
				}
			}
		}
	}
}
