package main

import (
	"context"
	"time"

	"log"
	"query-engine/external"
	"query-engine/metrics"
	"query-engine/proto/query"
	"query-engine/proto/search"

	"github.com/jinzhu/copier"
)

type server struct {
	query.UnimplementedQueryServiceServer
	searchClient *external.SearchClient
}

func (s *server) Search(ctx context.Context, sr *query.SearchRequest) (*query.SearchResponse, error) {
	start := time.Now()
	metrics.SearchQueriesTotal.Inc()

	log.Printf("Search Request: %v", sr)
	req := &search.SearchRequest{Query: sr.Term}
	res, err := s.searchClient.Search(ctx, req)
	if err != nil {
		metrics.SearchErrors.Inc()
		metrics.RecordGrpcRequest("/query.QueryService/Search", "error", time.Since(start))
		return nil, err
	}
	results := make([]*query.SearchResult, len(res.Results))
	for i, r := range res.Results {
		q := &query.SearchResult{}
		copier.Copy(q, r)
		results[i] = q
	}
	log.Printf("Search Results: %v", results)

	metrics.SearchResultsTotal.Observe(float64(len(results)))
	metrics.RecordGrpcRequest("/query.QueryService/Search", "success", time.Since(start))

	return &query.SearchResponse{
		Results:   results,
		TotalHits: res.TotalHits,
	}, nil
}
