package storage

import (
	"context"
	"search-engine/models"
)

type DocumentStorage interface {
	Get(ctx context.Context, id string) (*models.Document, error)
	Put(ctx context.Context, id string, doc *models.Document) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context) ([]*models.Document, error)
	Close() error
}
