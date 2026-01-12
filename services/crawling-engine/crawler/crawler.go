package crawler

import (
	"context"
)

type Crawler interface {
	Crawl(ctx context.Context, url string) ([]byte, error)
}
