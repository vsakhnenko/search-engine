package crawler

import (
	"context"
	"github.com/gocolly/colly"
)

type CollyCrawler struct{}

func NewCollyCrawler() Crawler {
	return &CollyCrawler{}
}

func (c *CollyCrawler) Crawl(ctx context.Context, url string) ([]byte, error) {
	var result []byte
	var crawlErr error

	collector := colly.NewCollector()
	collector.OnResponse(func(r *colly.Response) {
		result = r.Body
	})
	collector.OnError(func(_ *colly.Response, err error) {
		crawlErr = err
	})

	err := collector.Visit(url)
	if err != nil {
		return nil, err
	}
	if crawlErr != nil {
		return nil, crawlErr
	}
	return result, nil
}
