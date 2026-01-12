package events

import "time"

type StartCrawlingEvent struct {
	URL           string    `json:"url"`
	TransactionID string    `json:"transaction_id"`
	StartTime     time.Time `json:"start_time"`
}

type StatusCrawlingEvent struct {
	URL           string    `json:"url"`
	FileName      string    `json:"file_name"`
	IsSuccess     bool      `json:"is_success"`
	TransactionID string    `json:"transaction_id"`
	StartTime     time.Time `json:"start_time"`
}

func NewStatusCrawlingEvent(url, fileName string, isSuccess bool, transactionID string, startTime time.Time) StatusCrawlingEvent {
	return StatusCrawlingEvent{
		URL:           url,
		FileName:      fileName,
		IsSuccess:     isSuccess,
		TransactionID: transactionID,
		StartTime:     startTime,
	}
}

type StartRemovingEvent struct {
	URL string `json:"url"`
}
