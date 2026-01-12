package api

import (
	"context"
	"log"
	"time"

	"search-engine/crdt"
	"search-engine/inverted_storage"
	"search-engine/metrics"
	"search-engine/models"
	pb "search-engine/proto"

	"github.com/blevesearch/bleve/v2"
)

type Server struct {
	pb.UnimplementedSearchServiceServer
	index           bleve.Index
	deltaStorage    *crdt.DeltaCRDTDocumentStorage
	invertedStorage inverted_storage.InvertedStorage
}

func NewServer(index bleve.Index, deltaStorage *crdt.DeltaCRDTDocumentStorage, invertedStorage inverted_storage.InvertedStorage) *Server {
	return &Server{
		index:           index,
		deltaStorage:    deltaStorage,
		invertedStorage: invertedStorage,
	}
}

func (s *Server) Index(ctx context.Context, req *pb.IndexRequest) (*pb.IndexResponse, error) {
	start := time.Now()
	log.Printf("Index request: %v", req)

	data := models.Document{
		Type:    "page",
		Name:    req.Name,
		Url:     req.Url,
		Content: req.Content,
		Tags:    req.Tags,
	}

	err := s.deltaStorage.PutWithDelta(ctx, req.Id, &data)
	if err != nil {
		metrics.DocumentsIndexed.WithLabelValues("failure").Inc()
		metrics.RecordGrpcRequest("/search.SearchService/Index", "error", time.Since(start))
		return &pb.IndexResponse{Success: false}, err
	}

	metrics.DocumentsIndexed.WithLabelValues("success").Inc()
	metrics.IndexOperationDuration.Observe(time.Since(start).Seconds())
	metrics.RecordGrpcRequest("/search.SearchService/Index", "success", time.Since(start))

	return &pb.IndexResponse{Success: true, Message: "Document indexed successfully with delta CRDT."}, nil
}

func (s *Server) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	start := time.Now()
	metrics.SearchQueriesTotal.Inc()

	result, err := s.invertedStorage.Search(ctx, req)
	if err != nil {
		metrics.SearchErrors.Inc()
		metrics.RecordGrpcRequest("/search.SearchService/Search", "error", time.Since(start))
		return nil, err
	}

	metrics.SearchResultsTotal.Observe(float64(len(result.Results)))
	metrics.RecordGrpcRequest("/search.SearchService/Search", "success", time.Since(start))

	return result, nil
}
