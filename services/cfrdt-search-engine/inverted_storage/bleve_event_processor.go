package inverted_storage

import (
	"context"
	"log"
	"search-engine/crdt"

	"github.com/blevesearch/bleve/v2"
)

type BleveEventProcessor struct {
	index    bleve.Index
	deltaGen *crdt.DeltaGenerator
}

func NewBleveEventProcessor(index bleve.Index) *BleveEventProcessor {
	return &BleveEventProcessor{
		index:    index,
		deltaGen: crdt.NewDeltaGenerator(),
	}
}

func (p *BleveEventProcessor) ProcessEvent(ctx context.Context, event *crdt.CRDTEvent) error {
	log.Printf("Processing CRDT event: %s for operation %s", event.ID, event.Operation.ID)

	switch event.Operation.Type {
	case crdt.OpCreate, crdt.OpUpdate:
		if event.Operation.Document == nil {
			log.Printf("Warning: Document is nil for operation %s", event.Operation.ID)
			return nil
		}

		err := p.index.Index(event.Operation.ID, event.Operation.Document)
		if err != nil {
			log.Printf("Error indexing document %s in Bleve: %v", event.Operation.ID, err)
			return err
		}

		log.Printf("Successfully indexed document %s in Bleve", event.Operation.ID)
		return nil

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

// to satisfy the interface
func (p *BleveEventProcessor) Start(ctx context.Context) error {
	return nil
}

// to satisfy the interface
func (p *BleveEventProcessor) Stop() error {
	return nil
}
