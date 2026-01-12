package events

import "time"

// crawling
type StartCrawlingEvent struct {
	URL           string    `json:"url"`
	TransactionID string    `json:"transaction_id"`
	StartTime     time.Time `json:"start_time"`
}

func NewStartCrawlingEvent(url, fileName string) StatusCrawlingEvent {
	return StatusCrawlingEvent{
		URL:      url,
		FileName: fileName,
	}
}

type StatusCrawlingEvent struct {
	URL           string    `json:"url"`
	FileName      string    `json:"file_name"`
	IsSuccess     bool      `json:"is_success"`
	TransactionID string    `json:"transaction_id"`
	StartTime     time.Time `json:"start_time"`
}

// indexing

type StartIndexingEvent struct {
	FileName              string    `json:"file_name"`
	URL                   string    `json:"url"`
	TransactionID         string    `json:"transaction_id"`
	StartTime             time.Time `json:"start_time"`
	CrawlingCompletedTime time.Time `json:"crawling_completed_time"`
}

type StatusIndexingEvent struct {
	URL                   string    `json:"url"`
	FileName              string    `json:"file_name"`
	IsSuccess             bool      `json:"is_success"`
	TransactionID         string    `json:"transaction_id"`
	StartTime             time.Time `json:"start_time"`
	CrawlingCompletedTime time.Time `json:"crawling_completed_time"`
}

//removing

type StartRemovingEvent struct {
	URL string `json:"url"`
}

func NewStartRemovingEvent(url string) StartRemovingEvent {
	return StartRemovingEvent{
		URL: url,
	}
}
