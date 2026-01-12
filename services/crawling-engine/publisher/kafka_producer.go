package publisher

import (
	"context"
	"crawling-engine/metrics"
	"encoding/json"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(writer *kafka.Writer) *Producer {
	return &Producer{writer: writer}
}

func (p *Producer) Publish(ctx context.Context, event interface{}) error {
	value, err := json.Marshal(event)
	if err != nil {
		metrics.RecordKafkaProduceError(p.writer.Topic)
		return err
	}
	msg := kafka.Message{
		Value: value,
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		metrics.RecordKafkaProduceError(p.writer.Topic)
		return err
	}
	metrics.RecordKafkaProduced(p.writer.Topic)
	return nil
}
