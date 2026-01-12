package inverted_storage

import (
	"context"
	"log"
	"search-engine/crdt"
	"search-engine/models"
	pb "search-engine/proto"
	"sync"

	"github.com/blevesearch/bleve/v2"
)

const (
	FieldName    = "Name"
	FieldUrl     = "Url"
	FieldContent = "Content"
	FieldTags    = "Tags"
)

type EventDrivenBleveStorage struct {
	index          bleve.Index
	publisher      crdt.EventPublisher
	processor      crdt.EventProcessor
	deltaProcessor *BleveEventProcessorWithRetriever
	stopChan       chan struct{}
	wg             sync.WaitGroup
}

func NewEventDrivenBleveStorage(index bleve.Index, publisher crdt.EventPublisher) *EventDrivenBleveStorage {
	storage := &EventDrivenBleveStorage{
		index:     index,
		publisher: publisher,
		stopChan:  make(chan struct{}),
	}

	baseProcessor := NewBleveEventProcessor(index)
	storage.processor = baseProcessor

	return storage
}

func (e *EventDrivenBleveStorage) SetDocumentRetriever(retriever DocumentRetriever) {
	baseProcessor := NewBleveEventProcessor(e.index)
	e.deltaProcessor = NewBleveEventProcessorWithRetriever(baseProcessor, retriever)
}

func (e *EventDrivenBleveStorage) Start(ctx context.Context) error {
	eventChan, err := e.publisher.Subscribe(ctx)
	if err != nil {
		return err
	}

	e.wg.Add(1)
	go e.processEvents(ctx, eventChan)

	log.Println("Event-driven Bleve storage started")
	return nil
}

func (e *EventDrivenBleveStorage) processEvents(ctx context.Context, eventChan <-chan *crdt.CRDTEvent) {
	defer e.wg.Done()

	for {
		select {
		case event, ok := <-eventChan:
			if !ok {
				log.Println("Event channel closed, stopping event processing")
				return
			}

			var err error
			if e.deltaProcessor != nil {
				err = e.deltaProcessor.ProcessDeltaEvent(ctx, event)
			} else {
				err = e.processor.ProcessEvent(ctx, event)
			}

			if err != nil {
				log.Printf("Error processing event %s: %v", event.ID, err)
			}

		case <-e.stopChan:
			log.Println("Stopping event processing")
			return

		case <-ctx.Done():
			log.Println("Context cancelled, stopping event processing")
			return
		}
	}
}

func (e *EventDrivenBleveStorage) Index(ctx context.Context, id string, document *models.Document) error {
	log.Printf("Direct indexing called for document %s - this should use CRDT events instead", id)
	return nil
}

func (e *EventDrivenBleveStorage) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	log.Printf("Search request: %v", req)

	// Use multi-field query to search in Name, Content, and Tags
	nameQuery := bleve.NewMatchQuery(req.Query)
	nameQuery.SetField(FieldName)

	contentQuery := bleve.NewMatchQuery(req.Query)
	contentQuery.SetField(FieldContent)

	tagsQuery := bleve.NewMatchQuery(req.Query)
	tagsQuery.SetField("Tags")

	// Combine all queries with OR (disjunction)
	query := bleve.NewDisjunctionQuery(nameQuery, contentQuery, tagsQuery)

	search := bleve.NewSearchRequest(query)
	search.Fields = []string{"*"}

	search.Highlight = bleve.NewHighlightWithStyle("html")
	search.Highlight.AddField(FieldContent)

	if req.Limit > 0 {
		search.Size = int(req.Limit)
	}
	if req.Offset > 0 {
		search.From = int(req.Offset)
	}

	searchResults, err := e.index.Search(search)
	if err != nil {
		log.Printf("Search error: %v", err)
		return nil, err
	}

	var results []*pb.SearchResult
	for _, hit := range searchResults.Hits {
		var snippet string
		if fragments, ok := hit.Fragments[FieldContent]; ok && len(fragments) > 0 {
			snippet = fragments[0]
		}

		name := ""
		if nameField, ok := hit.Fields[FieldName]; ok {
			if nameStr, ok := nameField.(string); ok {
				name = nameStr
			}
		}

		url := ""
		if urlField, ok := hit.Fields[FieldUrl]; ok {
			if urlStr, ok := urlField.(string); ok {
				url = urlStr
			}
		}

		var tags []string
		if tagsField, ok := hit.Fields[FieldTags].([]interface{}); ok {
			for _, tag := range tagsField {
				if tagStr, ok := tag.(string); ok {
					tags = append(tags, tagStr)
				}
			}
		}

		results = append(results, &pb.SearchResult{
			Id:      hit.ID,
			Name:    name,
			Url:     url,
			Snippet: snippet,
			Tags:    tags,
		})
	}

	log.Printf("Found %d results for query: %s", len(results), req.Query)
	return &pb.SearchResponse{
		Results:   results,
		TotalHits: int32(searchResults.Total),
	}, nil
}

func (e *EventDrivenBleveStorage) Delete(ctx context.Context, id string) error {
	log.Printf("Direct delete called for document %s - this should use CRDT events instead", id)
	return nil
}

func (e *EventDrivenBleveStorage) Stop() error {
	close(e.stopChan)
	e.wg.Wait()
	log.Println("Event-driven Bleve storage stopped")
	return nil
}

func (e *EventDrivenBleveStorage) Close() error {
	e.Stop()
	return e.index.Close()
}
