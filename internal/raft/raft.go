package raft

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/raft"
	raftboltdb "github.com/hashicorp/raft-boltdb"
	"go.uber.org/zap"
)

// RaftNode represents a Raft node
type RaftNode struct {
	raft   *raft.Raft
	logger *zap.Logger
	config *Config
}

// Config holds Raft configuration
type Config struct {
	NodeID      string
	Address     string
	DataDir     string
	Bootstrap   bool
	Logger      *zap.Logger
}

// NewRaftNode creates a new Raft node
func NewRaftNode(config *Config) (*RaftNode, error) {
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(config.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	// Create Raft configuration
	raftConfig := raft.DefaultConfig()
	raftConfig.LocalID = raft.ServerID(config.NodeID)
	raftConfig.Logger = &raftLogger{logger: config.Logger}

	// Create transport
	addr, err := net.ResolveTCPAddr("tcp", config.Address)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve address: %w", err)
	}

	transport, err := raft.NewTCPTransport(config.Address, addr, 3, 10*time.Second, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("failed to create transport: %w", err)
	}

	// Create log store
	logStore, err := raftboltdb.NewBoltStore(filepath.Join(config.DataDir, "raft.db"))
	if err != nil {
		return nil, fmt.Errorf("failed to create log store: %w", err)
	}

	// Create stable store
	stableStore, err := raftboltdb.NewBoltStore(filepath.Join(config.DataDir, "stable.db"))
	if err != nil {
		return nil, fmt.Errorf("failed to create stable store: %w", err)
	}

	// Create snapshot store
	snapshotStore, err := raft.NewFileSnapshotStore(config.DataDir, 2, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("failed to create snapshot store: %w", err)
	}

	// Create FSM
	fsm := NewFSM()

	// Create Raft instance
	raftInstance, err := raft.NewRaft(raftConfig, fsm, logStore, stableStore, snapshotStore, transport)
	if err != nil {
		return nil, fmt.Errorf("failed to create raft: %w", err)
	}

	// Bootstrap if this is the first node
	if config.Bootstrap {
		configuration := raft.Configuration{
			Servers: []raft.Server{
				{
					ID:      raft.ServerID(config.NodeID),
					Address: transport.LocalAddr(),
				},
			},
		}
		raftInstance.BootstrapCluster(configuration)
	}

	return &RaftNode{
		raft:   raftInstance,
		logger: config.Logger,
		config: config,
	}, nil
}

// IsLeader returns true if this node is the leader
func (r *RaftNode) IsLeader() bool {
	return r.raft.State() == raft.Leader
}

// Leader returns the current leader's address
func (r *RaftNode) Leader() string {
	return string(r.raft.Leader())
}

// AddVoter adds a new voter to the cluster
func (r *RaftNode) AddVoter(nodeID, address string) error {
	future := r.raft.AddVoter(raft.ServerID(nodeID), raft.ServerAddress(address), 0, 0)
	return future.Error()
}

// RemoveServer removes a server from the cluster
func (r *RaftNode) RemoveServer(nodeID string) error {
	future := r.raft.RemoveServer(raft.ServerID(nodeID), 0, 0)
	return future.Error()
}

// Apply applies a command to the Raft log
func (r *RaftNode) Apply(command []byte) error {
	future := r.raft.Apply(command, 10*time.Second)
	return future.Error()
}

// Shutdown gracefully shuts down the Raft node
func (r *RaftNode) Shutdown() error {
	future := r.raft.Shutdown()
	return future.Error()
}

// raftLogger implements raft.Logger interface
type raftLogger struct {
	logger *zap.Logger
}

func (l *raftLogger) Write(p []byte) (n int, err error) {
	l.logger.Info(string(p))
	return len(p), nil
}
