package crdt

import (
	"context"
	"fmt"
	"log"
	"search-engine/models"
	"search-engine/storage"
	"time"
)

type DeltaCRDTDocumentStorage struct {
	storage        *storage.BadgerDocumentStorage
	publisher      EventPublisher
	nodeID         string
	deltaGen       *DeltaGenerator
	deltaThreshold int // Size threshold to decide between delta vs full document
}

func NewDeltaCRDTDocumentStorage(storage *storage.BadgerDocumentStorage, publisher EventPublisher, nodeID string) *DeltaCRDTDocumentStorage {
	return &DeltaCRDTDocumentStorage{
		storage:        storage,
		publisher:      publisher,
		nodeID:         nodeID,
		deltaGen:       NewDeltaGenerator(),
		deltaThreshold: 1024,
	}
}

func (c *DeltaCRDTDocumentStorage) PutWithDelta(ctx context.Context, id string, newDoc *models.Document) error {
	currentDoc, err := c.storage.Get(ctx, id)
	if err != nil {
		currentDoc = nil
	}

	delta := c.deltaGen.GenerateDelta(id, currentDoc, newDoc)

	// Decide whether to send delta or full document
	deltaSize := c.deltaGen.EstimateDeltaSize(delta)
	docSize := c.deltaGen.EstimateDocumentSize(newDoc)

	var operation *DeltaCRDTOperation

	if len(delta.Operations) == 0 {
		log.Printf("No changes detected for document %s, skipping", id)
		return nil
	}

	useDelta := deltaSize < c.deltaThreshold && deltaSize < docSize/2

	if useDelta {
		log.Printf("Using delta for document %s (delta: %d bytes, full: %d bytes, operations: %d)",
			id, deltaSize, docSize, len(delta.Operations))

		operation = &DeltaCRDTOperation{
			ID:        id,
			Type:      OpUpdate,
			Delta:     delta,
			Timestamp: time.Now(),
			NodeID:    c.nodeID,
			Version:   time.Now().UnixNano(),
		}
	} else {
		log.Printf("Using full document for document %s (delta: %d bytes, full: %d bytes, operations: %d)",
			id, deltaSize, docSize, len(delta.Operations))

		opType := OpCreate
		if currentDoc != nil {
			opType = OpUpdate
		}

		operation = &DeltaCRDTOperation{
			ID:        id,
			Type:      opType,
			Document:  newDoc,
			Timestamp: time.Now(),
			NodeID:    c.nodeID,
			Version:   time.Now().UnixNano(),
		}
	}

	err = c.storage.Put(ctx, id, newDoc)
	if err != nil {
		return fmt.Errorf("failed to store document: %w", err)
	}

	event := &CRDTEvent{
		ID: fmt.Sprintf("%s-%d", id, operation.Version),
		Operation: &CRDTOperation{
			ID:        operation.ID,
			Type:      operation.Type,
			Document:  operation.Document,
			Delta:     operation.Delta,
			Timestamp: operation.Timestamp,
			NodeID:    operation.NodeID,
			Version:   operation.Version,
		},
		CreatedAt: time.Now(),
	}

	err = c.publisher.Publish(ctx, event)
	if err != nil {
		log.Printf("Failed to publish CRDT event for document %s: %v", id, err)
	}

	return nil
}

func (c *DeltaCRDTDocumentStorage) ApplyDeltaOperation(ctx context.Context, op *CRDTOperation) error {
	log.Printf("Applying delta CRDT operation: %s from node %s", op.ID, op.NodeID)

	var err error

	switch op.Type {
	case OpCreate:
		if op.Document != nil {
			// Full document create
			err = c.storage.Put(ctx, op.ID, op.Document)
		} else if op.Delta != nil {
			// Delta-based create
			newDoc, deltaErr := c.deltaGen.ApplyDelta(nil, op.Delta)
			if deltaErr != nil {
				return fmt.Errorf("failed to apply delta for create: %w", deltaErr)
			}
			err = c.storage.Put(ctx, op.ID, newDoc)
		} else {
			return fmt.Errorf("create operation missing both document and delta")
		}

	case OpUpdate:
		if op.Document != nil {
			// Full document update
			err = c.storage.Put(ctx, op.ID, op.Document)
		} else if op.Delta != nil {
			// Delta-based update
			currentDoc, getErr := c.storage.Get(ctx, op.ID)
			if getErr != nil {
				return fmt.Errorf("failed to get current document for delta update: %w", getErr)
			}

			newDoc, deltaErr := c.deltaGen.ApplyDelta(currentDoc, op.Delta)
			if deltaErr != nil {
				return fmt.Errorf("failed to apply delta for update: %w", deltaErr)
			}

			err = c.storage.Put(ctx, op.ID, newDoc)
		} else {
			return fmt.Errorf("update operation missing both document and delta")
		}

	case OpDelete:
		err = c.storage.Delete(ctx, op.ID)

	default:
		return fmt.Errorf("unknown operation type: %s", op.Type)
	}

	if err != nil {
		return err
	}

	// Publish event to local event bus so other components (like Bleve indexer) can react
	event := &CRDTEvent{
		ID:        fmt.Sprintf("%s-%d", op.ID, op.Version),
		Operation: op,
		CreatedAt: time.Now(),
	}

	publishErr := c.publisher.Publish(ctx, event)
	log.Printf("Published replicated event %s to local event bus", op.ID)
	if publishErr != nil {
		log.Printf("Warning: Failed to publish replicated event %s to local event bus: %v", op.ID, publishErr)
		// Don't fail the replication - document is already in storage
	}

	return nil
}

func (c *DeltaCRDTDocumentStorage) Get(ctx context.Context, id string) (*models.Document, error) {
	return c.storage.Get(ctx, id)
}

func (c *DeltaCRDTDocumentStorage) GetDocument(ctx context.Context, id string) (*models.Document, error) {
	return c.storage.Get(ctx, id)
}

func (c *DeltaCRDTDocumentStorage) Delete(ctx context.Context, id string) error {
	err := c.storage.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	operation := &CRDTOperation{
		ID:        id,
		Type:      OpDelete,
		Timestamp: time.Now(),
		NodeID:    c.nodeID,
		Version:   time.Now().UnixNano(),
	}

	event := &CRDTEvent{
		ID:        fmt.Sprintf("%s-delete-%d", id, operation.Version),
		Operation: operation,
		CreatedAt: time.Now(),
	}

	err = c.publisher.Publish(ctx, event)
	if err != nil {
		log.Printf("Failed to publish CRDT delete event for document %s: %v", id, err)
	}

	return nil
}

func (c *DeltaCRDTDocumentStorage) Close() error {
	return c.storage.Close()
}

func (c *DeltaCRDTDocumentStorage) SetDeltaThreshold(threshold int) {
	c.deltaThreshold = threshold
	log.Printf("Delta threshold set to %d bytes", threshold)
}
