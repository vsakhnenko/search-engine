package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"search-engine/api"
	"search-engine/conf"
	"search-engine/crdt"
	"search-engine/inverted_storage"
	pb "search-engine/proto"
	"search-engine/storage"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type NodeConfig struct {
	NodeID   string
	GRPCPort string
	HTTPPort string
	DataDir  string
	Peers    []string
}

func parseFlags() *NodeConfig {
	var (
		nodeID   = flag.String("id", "1", "Node ID")
		grpcPort = flag.String("grpc-port", "50051", "gRPC port")
		httpPort = flag.String("http-port", "8080", "HTTP port for replication")
		dataDir  = flag.String("data-dir", "", "Data directory (default: node-{id})")
		peers    = flag.String("peers", "", "Comma-separated list of peer HTTP URLs")
	)
	flag.Parse()

	// Set default data directory if not specified
	if *dataDir == "" {
		*dataDir = fmt.Sprintf("node-%s", *nodeID)
	}

	// Parse peers
	var peerList []string
	if *peers != "" {
		peerList = strings.Split(*peers, ",")
	}

	return &NodeConfig{
		NodeID:   fmt.Sprintf("node-%s", *nodeID),
		GRPCPort: *grpcPort,
		HTTPPort: *httpPort,
		DataDir:  *dataDir,
		Peers:    peerList,
	}
}

func main() {
	config := parseFlags()
	ctx := context.Background()

	log.Printf("Starting CRDT Search Engine Node:")
	log.Printf("  Node ID: %s", config.NodeID)
	log.Printf("  gRPC Port: %s", config.GRPCPort)
	log.Printf("  HTTP Port: %s", config.HTTPPort)
	log.Printf("  Data Dir: %s", config.DataDir)
	log.Printf("  Peers: %v", config.Peers)

	// Create data directory
	err := os.MkdirAll(config.DataDir, 0755)
	if err != nil {
		log.Fatalf("failed to create data directory: %v", err)
	}

	// Setup gRPC listener
	lis, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen on gRPC port %s: %v", config.GRPCPort, err)
	}

	// Setup Bleve index with node-specific path
	indexPath := filepath.Join(config.DataDir, "pages.bleve")
	index, err := conf.SetupBleveIndex(indexPath, "mapping/page.json")
	if err != nil {
		log.Fatalf("failed to set up Bleve index: %v", err)
	}

	// Setup BadgerDB with node-specific path
	badgerPath := filepath.Join(config.DataDir, "badger_data")
	badgerStorage, err := storage.NewBadgerDocumentStorage(badgerPath)
	if err != nil {
		log.Fatalf("failed to set up BadgerDB: %v", err)
	}
	defer badgerStorage.Close()

	// Create CRDT event publisher
	eventPublisher := crdt.NewChannelEventPublisher(1000)
	defer eventPublisher.Close()

	// Create delta-based CRDT storage
	deltaStorage := crdt.NewDeltaCRDTDocumentStorage(badgerStorage, eventPublisher, config.NodeID)
	deltaStorage.SetDeltaThreshold(512)

	// Create event-driven inverted storage
	eventDrivenStorage := inverted_storage.NewEventDrivenBleveStorage(index, eventPublisher)
	eventDrivenStorage.SetDocumentRetriever(deltaStorage)

	// Start the event-driven storage
	err = eventDrivenStorage.Start(ctx)
	if err != nil {
		log.Fatalf("failed to start event-driven storage: %v", err)
	}
	defer eventDrivenStorage.Close()

	// Setup network replication if peers are specified
	var networkReplicator *crdt.NetworkReplicator
	if len(config.Peers) > 0 {
		networkReplicator = crdt.NewNetworkReplicator(config.NodeID, config.Peers, eventPublisher, deltaStorage)
		err = networkReplicator.StartWithHTTPPort(ctx, config.HTTPPort)
		if err != nil {
			log.Fatalf("failed to start network replicator: %v", err)
		}
		log.Printf("Network replication enabled with peers: %v", config.Peers)
	} else {
		log.Printf("Running in single-node mode (no peers specified)")
	}

	// Create gRPC server
	s := grpc.NewServer()
	pb.RegisterSearchServiceServer(s, api.NewServer(index, deltaStorage, eventDrivenStorage))
	reflection.Register(s)

	// Start metrics endpoint
	go func() {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		metricsAddr := ":9090"
		log.Printf("Metrics server listening on %s", metricsAddr)
		if err := http.ListenAndServe(metricsAddr, mux); err != nil {
			log.Fatalf("failed to serve metrics: %v", err)
		}
	}()

	// Setup graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-c
		log.Println("Shutting down server...")
		s.GracefulStop()
		eventDrivenStorage.Stop()
		if networkReplicator != nil {
			networkReplicator.Stop()
		}
	}()

	log.Printf("CRDT Search Engine Node %s is running:", config.NodeID)
	log.Printf("  gRPC Server: :%s", config.GRPCPort)
	if networkReplicator != nil {
		log.Printf("  HTTP Replication: :%s", config.HTTPPort)
	}
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
