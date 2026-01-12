package inverted_storage

import (
	"context"
	"fmt"
	"log"
	"search-engine/crdt"
	"search-engine/models"
)

type DocumentRetriever interface {
	GetDocument(ctx context.Context, id string) (*models.Document, error)
}

type BleveEventProcessorWithRetriever struct {
	*BleveEventProcessor
	docRetriever DocumentRetriever
}

func NewBleveEventProcessorWithRetriever(processor *BleveEventProcessor, retriever DocumentRetriever) *BleveEventProcessorWithRetriever {
	return &BleveEventProcessorWithRetriever{
		BleveEventProcessor: processor,
		docRetriever:        retriever,
	}
}

func (p *BleveEventProcessorWithRetriever) ProcessDeltaEvent(ctx context.Context, event *crdt.CRDTEvent) error {
	log.Printf("Processing delta CRDT event: %s for operation %s", event.ID, event.Operation.ID)

	switch event.Operation.Type {
	case crdt.OpCreate:
		if event.Operation.Document != nil {
			return p.indexDocument(event.Operation.ID, event.Operation.Document)
		} else if event.Operation.Delta != nil {
			newDoc, err := p.deltaGen.ApplyDelta(nil, event.Operation.Delta)
			if err != nil {
				return fmt.Errorf("failed to apply delta for create: %w", err)
			}
			return p.indexDocument(event.Operation.ID, newDoc)
		}
		return fmt.Errorf("create operation missing both document and delta")

	case crdt.OpUpdate:
		if event.Operation.Document != nil {
			return p.indexDocument(event.Operation.ID, event.Operation.Document)
		} else if event.Operation.Delta != nil {
			currentDoc, err := p.docRetriever.GetDocument(ctx, event.Operation.ID)
			if err != nil {
				log.Printf("Warning: Could not retrieve current document %s for delta update: %v", event.Operation.ID, err)
				currentDoc = nil
			}

			newDoc, err := p.deltaGen.ApplyDelta(currentDoc, event.Operation.Delta)
			if err != nil {
				return fmt.Errorf("failed to apply delta for update: %w", err)
			}

			return p.indexDocument(event.Operation.ID, newDoc)
		}
		return fmt.Errorf("update operation missing both document and delta")

	case crdt.OpDelete:
		err := p.index.Delete(event.Operation.ID)
		if err != nil {
			log.Printf("Error deleting document %s from Bleve: %v", event.Operation.ID, err)
			return err
		}

		log.Printf("Successfully deleted document %s from Bleve", event.Operation.ID)
		return nil

	default:
		log.Printf("Unknown operation type: %s for event %s", event.Operation.Type, event.ID)
		return nil
	}
}

func (p *BleveEventProcessorWithRetriever) indexDocument(id string, doc *models.Document) error {
	err := p.index.Index(id, doc)
	if err != nil {
		log.Printf("Error indexing document %s in Bleve: %v", id, err)
		return err
	}

	log.Printf("Successfully indexed document %s in Bleve", id)
	return nil
}
