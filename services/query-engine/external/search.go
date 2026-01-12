package external

import (
	"context"
	"google.golang.org/grpc"
	"query-engine/proto/search"
)

type SearchClient struct {
	conn   *grpc.ClientConn
	client search.SearchServiceClient
}

func NewClient(address string) (*SearchClient, error) {
	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	c := search.NewSearchServiceClient(conn)
	return &SearchClient{conn: conn, client: c}, nil
}

func (c *SearchClient) Close() {
	c.conn.Close()
}

func (c *SearchClient) Search(ctx context.Context, req *search.SearchRequest) (*search.SearchResponse, error) {
	return c.client.Search(ctx, req)
}
