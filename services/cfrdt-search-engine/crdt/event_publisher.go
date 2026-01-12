package crdt

import (
	"context"
	"fmt"
	"log"
	"sync"
)

type ChannelEventPublisher struct {
	eventChan   chan *CRDTEvent
	subscribers []chan *CRDTEvent
	mutex       sync.RWMutex
	closed      bool
}

func NewChannelEventPublisher(bufferSize int) *ChannelEventPublisher {
	return &ChannelEventPublisher{
		eventChan:   make(chan *CRDTEvent, bufferSize),
		subscribers: make([]chan *CRDTEvent, 0),
	}
}

func (p *ChannelEventPublisher) Publish(ctx context.Context, event *CRDTEvent) error {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	if p.closed {
		return fmt.Errorf("publisher is closed")
	}

	select {
	case p.eventChan <- event:
		log.Printf("Published event: %s for operation %s", event.ID, event.Operation.ID)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("event channel is full")
	}
}

func (p *ChannelEventPublisher) Subscribe(ctx context.Context) (<-chan *CRDTEvent, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.closed {
		return nil, fmt.Errorf("publisher is closed")
	}

	subscriberChan := make(chan *CRDTEvent, 100)
	p.subscribers = append(p.subscribers, subscriberChan)

	go p.forwardEvents()

	return subscriberChan, nil
}

func (p *ChannelEventPublisher) forwardEvents() {
	for event := range p.eventChan {
		p.mutex.RLock()
		for _, subChan := range p.subscribers {
			select {
			case subChan <- event:
			default:
				log.Printf("Subscriber channel full, dropping event %s", event.ID)
			}
		}
		p.mutex.RUnlock()
	}
}

func (p *ChannelEventPublisher) Close() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.closed {
		return nil
	}

	p.closed = true
	close(p.eventChan)

	// Close all subscriber channels
	for _, subChan := range p.subscribers {
		close(subChan)
	}

	log.Println("Event publisher closed")
	return nil
}
