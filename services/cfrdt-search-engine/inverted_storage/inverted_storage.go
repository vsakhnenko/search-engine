package inverted_storage

import (
	"context"
	"search-engine/models"
	pb "search-engine/proto"
)

type InvertedStorage interface {
	Index(ctx context.Context, id string, document *models.Document) error

	Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error)

	Close() error

	Delete(ctx context.Context, id string) error
}
