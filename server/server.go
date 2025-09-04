package server

import (
	"context"
	"fmt"
	"net"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"distributed-kv-store/internal/raft"
	"distributed-kv-store/internal/storage"
)

// Server represents the gRPC server
type Server struct {
	grpcServer *grpc.Server
	raftNode   *raft.RaftNode
	store      *storage.MemoryStore
	logger     *zap.Logger
	address    string
}

// Config holds server configuration
type Config struct {
	Address string
	Logger  *zap.Logger
	RaftNode *raft.RaftNode
}

// NewServer creates a new gRPC server
func NewServer(config *Config) *Server {
	// Create gRPC server
	grpcServer := grpc.NewServer()
	
	// Create local store for non-consensus operations
	store := storage.NewMemoryStore()
	
	server := &Server{
		grpcServer: grpcServer,
		raftNode:   config.RaftNode,
		store:      store,
		logger:     config.Logger,
		address:    config.Address,
	}
	
	// Register services
	// Note: In a real implementation, you'd register the generated gRPC service
	// For now, we'll create a simplified version
	
	// Enable reflection for debugging
	reflection.Register(grpcServer)
	
	return server
}

// Start starts the gRPC server
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.address, err)
	}
	
	s.logger.Info("Starting gRPC server", zap.String("address", s.address))
	
	if err := s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}
	
	return nil
}

// Stop gracefully stops the server
func (s *Server) Stop() {
	s.logger.Info("Stopping gRPC server")
	s.grpcServer.GracefulStop()
}

// HealthCheck returns the health status of the server
func (s *Server) HealthCheck(ctx context.Context) (bool, string) {
	// Check if Raft node is healthy
	if s.raftNode != nil {
		if s.raftNode.IsLeader() {
			return true, "leader"
		}
		return true, "follower"
	}
	
	return true, "standalone"
}

// Get retrieves a value by key
func (s *Server) Get(ctx context.Context, key string) (string, bool, int64, error) {
	// If we have a Raft node, use it for consistency
	if s.raftNode != nil && s.raftNode.IsLeader() {
		// In a real implementation, this would go through Raft
		// For now, use local store
		return s.store.Get(key)
	}
	
	return s.store.Get(key)
}

// Set stores a key-value pair
func (s *Server) Set(ctx context.Context, key, value string, ttl int64) error {
	// If we have a Raft node and we're the leader, replicate the command
	if s.raftNode != nil && s.raftNode.IsLeader() {
		// Create command for Raft
		command := raft.Command{
			Type:  "SET",
			Key:   key,
			Value: value,
			TTL:   ttl,
		}
		
		// Apply through Raft (simplified)
		if err := s.raftNode.Apply(command); err != nil {
			return fmt.Errorf("failed to apply command through Raft: %w", err)
		}
	} else {
		// Direct storage for non-leader or standalone mode
		s.store.Set(key, value, ttl)
	}
	
	return nil
}

// Delete removes a key-value pair
func (s *Server) Delete(ctx context.Context, key string) (bool, error) {
	// If we have a Raft node and we're the leader, replicate the command
	if s.raftNode != nil && s.raftNode.IsLeader() {
		command := raft.Command{
			Type: "DELETE",
			Key:  key,
		}
		
		if err := s.raftNode.Apply(command); err != nil {
			return false, fmt.Errorf("failed to apply command through Raft: %w", err)
		}
		return true, nil
	}
	
	// Direct deletion for non-leader or standalone mode
	existed := s.store.Delete(key)
	return existed, nil
}

// ListKeys returns all keys with optional prefix filter
func (s *Server) ListKeys(ctx context.Context, prefix string, limit int) ([]string, error) {
	keys := s.store.ListKeys(prefix, limit)
	return keys, nil
}
