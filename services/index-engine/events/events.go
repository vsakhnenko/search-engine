package events

import "time"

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

func NewStatusIndexingEvent(url, fileName string, isSuccess bool, transactionID string, startTime time.Time, crawlingCompletedTime time.Time) StatusIndexingEvent {
	return StatusIndexingEvent{
		URL:                   url,
		FileName:              fileName,
		IsSuccess:             isSuccess,
		TransactionID:         transactionID,
		StartTime:             startTime,
		CrawlingCompletedTime: crawlingCompletedTime,
	}
}
