package main

import (
	"fmt"
	"net/http"

	"log"
	"net"
	"query-engine/config"
	"query-engine/external"
	"query-engine/proto/query"

	"google.golang.org/grpc"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.LoadConfigFromEnv()

	searchClient, err := external.NewClient(cfg.SearchEngineAddr())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer searchClient.Close()

	// Start metrics endpoint
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Println("Metrics server listening on :8080")
		if err := http.ListenAndServe(":8080", nil); err != nil {
			log.Fatalf("failed to serve metrics: %v", err)
		}
	}()

	lis, err := net.Listen("tcp", ":50055")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	query.RegisterQueryServiceServer(s, &server{searchClient: searchClient})
	fmt.Println("Server is running on port :50055")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}
