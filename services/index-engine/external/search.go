package external

import (
	"context"
	"google.golang.org/grpc"
	"index-engine/proto/search"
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

func (c *SearchClient) Index(ctx context.Context, req *search.IndexRequest) (*search.IndexResponse, error) {
	return c.client.Index(ctx, req)
}
