package external

import (
	"context"
	"coordinator/proto/query"
	"google.golang.org/grpc"
)

type SearchClient struct {
	conn   *grpc.ClientConn
	client query.QueryServiceClient
}

func NewClient(address string) (*SearchClient, error) {
	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}
	c := query.NewQueryServiceClient(conn)
	return &SearchClient{conn: conn, client: c}, nil
}

func (c *SearchClient) Close() {
	c.conn.Close()
}

func (c *SearchClient) Search(ctx context.Context, req *query.SearchRequest) (*query.SearchResponse, error) {
	return c.client.Search(ctx, req)
}
