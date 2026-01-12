package crdt

import (
	"context"
	"search-engine/models"
	"time"
)

// OperationType represents the type of CRDT operation
type OperationType string

const (
	OpCreate OperationType = "create"
	OpUpdate OperationType = "update"
	OpDelete OperationType = "delete"
)

// CRDTOperation represents a CRDT delta/operation
type CRDTOperation struct {
	ID        string           `json:"id"`
	Type      OperationType    `json:"type"`
	Document  *models.Document `json:"document,omitempty"`
	Delta     *DocumentDelta   `json:"delta,omitempty"`
	Timestamp time.Time        `json:"timestamp"`
	NodeID    string           `json:"node_id"`
	Version   int64            `json:"version"`
}

// CRDTEvent represents an event to be published
type CRDTEvent struct {
	ID        string         `json:"id"`
	Operation *CRDTOperation `json:"operation"`
	CreatedAt time.Time      `json:"created_at"`
}

// EventPublisher defines the interface for publishing CRDT events
type EventPublisher interface {
	// Publish publishes a CRDT event
	Publish(ctx context.Context, event *CRDTEvent) error

	// Subscribe returns a channel to receive CRDT events
	Subscribe(ctx context.Context) (<-chan *CRDTEvent, error)

	Close() error
}

// EventProcessor defines the interface for processing CRDT events
type EventProcessor interface {
	ProcessEvent(ctx context.Context, event *CRDTEvent) error

	Start(ctx context.Context) error

	Stop() error
}
