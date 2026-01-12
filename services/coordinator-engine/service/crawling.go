package service

import (
	"coordinator/events"
	"coordinator/external"
	"coordinator/proto/query"
	"coordinator/publisher"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type CrawlRequest struct {
	URL string `json:"url"`
}

type CrawlResponse struct {
	Success bool `json:"success"`
}

var kafkaProducer *publisher.Producer

func SetKafkaProducer(p *publisher.Producer) {
	kafkaProducer = p
}

var searchClient *external.SearchClient

func SetSearchClient(client *external.SearchClient) {
	searchClient = client
}

func CrawlHandler(w http.ResponseWriter, r *http.Request) {
	var req CrawlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Generate transaction ID and timestamp for end-to-end tracking
	transactionID := uuid.New().String()
	startTime := time.Now()

	// send kafka event with transaction tracking
	event := events.StartCrawlingEvent{
		URL:           req.URL,
		TransactionID: transactionID,
		StartTime:     startTime,
	}
	if err := kafkaProducer.Publish(r.Context(), event); err != nil {
		log.Printf("Failed to publish event: %v\n", err)
		http.Error(w, "Failed to publish event", http.StatusInternalServerError)
		return
	}
	log.Printf("Published start crawling event: %+v (Transaction ID: %s)\n", event, transactionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CrawlResponse{Success: true})
}

type SearchRequest struct {
	Term string `json:"term"`
}

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Term == "" {
		http.Error(w, "Invalid request: missing 'term'", http.StatusBadRequest)
		return
	}

	log.Printf("Search request: %+v\n", req)
	result, err := searchClient.Search(r.Context(), &query.SearchRequest{Term: req.Term})
	if err != nil {
		http.Error(w, "Search error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
