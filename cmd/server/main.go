package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"distributed-kv-store/internal/raft"
	"distributed-kv-store/server"
)

func main() {
	// Parse command line flags
	var (
		nodeID    = flag.String("node-id", "node1", "Unique identifier for this node")
		address   = flag.String("address", "localhost:8080", "Address to bind the gRPC server")
		dataDir   = flag.String("data-dir", "./data", "Directory for Raft logs and storage")
		join      = flag.String("join", "", "Address of an existing node to join")
		logLevel  = flag.String("log-level", "info", "Logging level (debug, info, warn, error)")
		bootstrap = flag.Bool("bootstrap", false, "Bootstrap the cluster (for first node)")
	)
	flag.Parse()

	// Setup logger
	logger := setupLogger(*logLevel)
	defer logger.Sync()

	logger.Info("Starting distributed key-value store server",
		zap.String("node-id", *nodeID),
		zap.String("address", *address),
		zap.String("data-dir", *dataDir),
	)

	// Create Raft node
	raftConfig := &raft.Config{
		NodeID:    *nodeID,
		Address:   *address,
		DataDir:   *dataDir,
		Bootstrap: *bootstrap,
		Logger:    logger,
	}

	raftNode, err := raft.NewRaftNode(raftConfig)
	if err != nil {
		logger.Fatal("Failed to create Raft node", zap.Error(err))
	}

	// If joining an existing cluster
	if *join != "" {
		logger.Info("Joining existing cluster", zap.String("join-address", *join))
		// In a real implementation, you'd make a gRPC call to join the cluster
		// For now, we'll skip this step
	}

	// Create gRPC server
	serverConfig := &server.Config{
		Address:  *address,
		Logger:   logger,
		RaftNode: raftNode,
	}

	grpcServer := server.NewServer(serverConfig)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start server in goroutine
	go func() {
		if err := grpcServer.Start(); err != nil {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Monitor Raft state
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if raftNode.IsLeader() {
					logger.Info("Node is leader")
				} else {
					logger.Info("Node is follower", zap.String("leader", raftNode.Leader()))
				}
			}
		}
	}()

	// Wait for shutdown signal
	<-sigChan
	logger.Info("Shutdown signal received")

	// Graceful shutdown
	grpcServer.Stop()
	if err := raftNode.Shutdown(); err != nil {
		logger.Error("Failed to shutdown Raft node", zap.Error(err))
	}

	logger.Info("Server stopped")
}

func setupLogger(level string) *zap.Logger {
	var config zap.Config
	
	switch level {
	case "debug":
		config = zap.NewDevelopmentConfig()
	case "info", "warn", "error":
		config = zap.NewProductionConfig()
		config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	default:
		config = zap.NewProductionConfig()
	}

	logger, err := config.Build()
	if err != nil {
		panic(fmt.Sprintf("Failed to create logger: %v", err))
	}

	return logger
}
