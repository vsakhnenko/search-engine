package crdt

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"search-engine/metrics"
	"sync"
	"time"

	pb "search-engine/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type NetworkReplicator struct {
	pb.UnimplementedCRDTReplicationServiceServer
	nodeID          string
	peers           []string // List of peer node URLs
	publisher       EventPublisher
	storage         *DeltaCRDTDocumentStorage
	mutex           sync.RWMutex
	httpServer      *http.Server
	grpcServer      *grpc.Server
	peerConnections map[string]pb.CRDTReplicationServiceClient
	peerConns       map[string]*grpc.ClientConn
	stopChan        chan struct{}
}

func NewNetworkReplicator(nodeID string, peers []string, publisher EventPublisher, storage *DeltaCRDTDocumentStorage) *NetworkReplicator {
	return &NetworkReplicator{
		nodeID:          nodeID,
		peers:           peers,
		publisher:       publisher,
		storage:         storage,
		peerConnections: make(map[string]pb.CRDTReplicationServiceClient),
		peerConns:       make(map[string]*grpc.ClientConn),
		stopChan:        make(chan struct{}),
	}
}

func (n *NetworkReplicator) StartWithHTTPPort(ctx context.Context, httpPort string) error {
	eventChan, err := n.publisher.Subscribe(ctx)
	if err != nil {
		return err
	}

	go n.replicateEvents(ctx, eventChan)

	lis, err := net.Listen("tcp", ":"+httpPort)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %v", httpPort, err)
	}

	n.grpcServer = grpc.NewServer()
	pb.RegisterCRDTReplicationServiceServer(n.grpcServer, n)

	go func() {
		log.Printf("Starting gRPC replication server on port %s", httpPort)
		if err := n.grpcServer.Serve(lis); err != nil {
			log.Printf("gRPC server error: %v", err)
		}
	}()

	go n.connectToPeers()

	log.Printf("Network replicator started for node %s on port %s", n.nodeID, httpPort)
	return nil
}

func (n *NetworkReplicator) Stop() error {
	close(n.stopChan)

	n.mutex.Lock()
	for peerAddr, conn := range n.peerConns {
		log.Printf("Closing gRPC connection to peer %s", peerAddr)
		if err := conn.Close(); err != nil {
			log.Printf("error closing gRPC connection to peer %s: %v", peerAddr, err)
		}
	}
	n.peerConns = make(map[string]*grpc.ClientConn)
	n.peerConnections = make(map[string]pb.CRDTReplicationServiceClient)
	n.mutex.Unlock()

	if n.grpcServer != nil {
		log.Printf("Stopping gRPC replication server")
		n.grpcServer.GracefulStop()
	}

	if n.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return n.httpServer.Shutdown(ctx)
	}

	log.Printf("Network replicator stopped for node %s", n.nodeID)
	return nil
}

func (n *NetworkReplicator) replicateEvents(ctx context.Context, eventChan <-chan *CRDTEvent) {
	for {
		select {
		case event, ok := <-eventChan:
			if !ok {
				return
			}

			if event.Operation.NodeID == n.nodeID {
				n.broadcastToPeers(ctx, event)
			}

		case <-ctx.Done():
			return
		}
	}
}

func (n *NetworkReplicator) broadcastToPeers(ctx context.Context, event *CRDTEvent) {
	n.mutex.RLock()
	peers := make([]string, len(n.peers))
	copy(peers, n.peers)
	n.mutex.RUnlock()

	for _, peer := range peers {
		go n.sendToPeer(ctx, peer, event)
	}
}

func (n *NetworkReplicator) connectToPeers() {
	for _, peerAddr := range n.peers {
		go n.connectToPeer(peerAddr)
	}
}

func (n *NetworkReplicator) connectToPeer(peerAddr string) {
	for {
		conn, err := grpc.Dial(peerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Printf("Failed to connect to peer %s: %v, retrying in 5s", peerAddr, err)
			time.Sleep(5 * time.Second)
			continue
		}

		client := pb.NewCRDTReplicationServiceClient(conn)

		n.mutex.Lock()
		n.peerConnections[peerAddr] = client
		n.peerConns[peerAddr] = conn
		n.mutex.Unlock()

		log.Printf("Successfully connected to peer %s via gRPC", peerAddr)
		break
	}
}

func (n *NetworkReplicator) sendToPeer(ctx context.Context, peerURL string, event *CRDTEvent) {
	n.mutex.RLock()
	client, exists := n.peerConnections[peerURL]
	n.mutex.RUnlock()

	if !exists {
		log.Printf("No gRPC connection to peer %s, skipping event %s", peerURL, event.ID)
		metrics.RecordReplicationSent(peerURL, "no_connection", 0, 0)
		return
	}

	data, err := json.Marshal(event)
	if err != nil {
		log.Printf("Error marshaling event for peer %s: %v", peerURL, err)
		metrics.RecordReplicationSent(peerURL, "marshal_error", 0, 0)
		return
	}

	pbEvent := &pb.CRDTEvent{
		Id:         event.ID,
		NodeId:     n.nodeID,
		Timestamp:  time.Now().Unix(),
		DocumentId: "",
		EventType:  pb.CRDTEventType_PUT,
		Data:       data,
		IsDelta:    false,
		DataSize:   int32(len(data)),
	}

	if event.Operation != nil {
		pbEvent.NodeId = event.Operation.NodeID
		pbEvent.Timestamp = event.Operation.Timestamp.Unix()
		switch event.Operation.Type {
		case OpCreate:
			pbEvent.EventType = pb.CRDTEventType_PUT
		case OpUpdate:
			pbEvent.EventType = pb.CRDTEventType_UPDATE
		case OpDelete:
			pbEvent.EventType = pb.CRDTEventType_DELETE
		}
		if event.Operation.Delta != nil {
			pbEvent.IsDelta = true
		}
		if event.Operation.Document != nil {
			pbEvent.DocumentId = fmt.Sprintf("doc-%s", event.ID)
		}
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	start := time.Now()
	resp, err := client.ReplicateEvent(ctxTimeout, pbEvent)
	latency := time.Since(start)
	deltaSize := int(pbEvent.DataSize)
	if err != nil {
		log.Printf("Failed to replicate event %s to peer %s via gRPC: %v", event.ID, peerURL, err)
		metrics.RecordReplicationSent(peerURL, "error", latency, deltaSize)
		return
	}

	if resp.Success {
		log.Printf("Successfully replicated event %s to peer %s via gRPC", event.ID, peerURL)
		metrics.RecordReplicationSent(peerURL, "success", latency, deltaSize)
	} else {
		log.Printf("Peer %s rejected event %s: %s", peerURL, event.ID, resp.Message)
		metrics.RecordReplicationSent(peerURL, "rejected", latency, deltaSize)
	}
}

func (n *NetworkReplicator) ReplicateEvent(ctx context.Context, event *pb.CRDTEvent) (*pb.ReplicationResponse, error) {
	if event.NodeId == n.nodeID {
		return &pb.ReplicationResponse{
			Success: true,
			Message: "Event ignored (same node)",
			NodeId:  n.nodeID,
			EventId: event.Id,
		}, nil
	}

	var internalEvent CRDTEvent
	// record that we received a replication request
	metrics.RecordReplicationReceived()
	err := json.Unmarshal(event.Data, &internalEvent)
	if err != nil {
		log.Printf("Error unmarshaling event data from peer %s: %v", event.NodeId, err)
		return &pb.ReplicationResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to unmarshal event: %v", err),
			NodeId:  n.nodeID,
			EventId: event.Id,
		}, nil
	}

	if internalEvent.Operation != nil {
		// ApplyDeltaOperation will handle both storage and event publishing
		err = n.storage.ApplyDeltaOperation(ctx, internalEvent.Operation)
		if err != nil {
			log.Printf("Error applying CRDT operation from peer %s: %v", event.NodeId, err)
			return &pb.ReplicationResponse{
				Success: false,
				Message: fmt.Sprintf("Failed to apply operation: %v", err),
				NodeId:  n.nodeID,
				EventId: event.Id,
			}, nil
		}

		log.Printf("Applied CRDT operation %s from peer %s via gRPC", internalEvent.Operation.ID, event.NodeId)
	}

	return &pb.ReplicationResponse{
		Success: true,
		Message: "Event applied successfully",
		NodeId:  n.nodeID,
		EventId: event.Id,
	}, nil
}

func (n *NetworkReplicator) ReplicateEventStream(stream pb.CRDTReplicationService_ReplicateEventStreamServer) error {
	for {
		event, err := stream.Recv()
		if err != nil {
			return err
		}

		resp, err := n.ReplicateEvent(stream.Context(), event)
		if err != nil {
			return err
		}

		if err := stream.Send(resp); err != nil {
			return err
		}
	}
}

func (n *NetworkReplicator) AddPeer(peerURL string) {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	n.peers = append(n.peers, peerURL)
	log.Printf("Added peer: %s", peerURL)
}

func (n *NetworkReplicator) RemovePeer(peerURL string) {
	n.mutex.Lock()
	defer n.mutex.Unlock()

	for i, peer := range n.peers {
		if peer == peerURL {
			n.peers = append(n.peers[:i], n.peers[i+1:]...)
			log.Printf("Removed peer: %s", peerURL)
			break
		}
	}
}
