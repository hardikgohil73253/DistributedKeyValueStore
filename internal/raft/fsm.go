package raft

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/hashicorp/raft"
	"distributed-kv-store/internal/storage"
)

// Command represents a command to be applied to the FSM
type Command struct {
	Type  string `json:"type"`
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
	TTL   int64  `json:"ttl,omitempty"`
}

// FSM implements the Raft FSM interface
type FSM struct {
	store *storage.MemoryStore
}

// NewFSM creates a new FSM
func NewFSM() *FSM {
	return &FSM{
		store: storage.NewMemoryStore(),
	}
}

// Apply applies a log entry to the FSM
func (f *FSM) Apply(log *raft.Log) interface{} {
	var cmd Command
	if err := json.Unmarshal(log.Data, &cmd); err != nil {
		return fmt.Errorf("failed to unmarshal command: %w", err)
	}

	switch cmd.Type {
	case "SET":
		f.store.Set(cmd.Key, cmd.Value, cmd.TTL)
		return nil
	case "DELETE":
		f.store.Delete(cmd.Key)
		return nil
	default:
		return fmt.Errorf("unknown command type: %s", cmd.Type)
	}
}

// Snapshot creates a snapshot of the current state
func (f *FSM) Snapshot() (raft.FSMSnapshot, error) {
	return &snapshot{store: f.store}, nil
}

// Restore restores the FSM from a snapshot
func (f *FSM) Restore(rc io.ReadCloser) error {
	defer rc.Close()

	var data map[string]*storage.Item
	if err := json.NewDecoder(rc).Decode(&data); err != nil {
		return fmt.Errorf("failed to decode snapshot: %w", err)
	}

	// Create new store and populate with snapshot data
	f.store = storage.NewMemoryStore()
	for key, item := range data {
		f.store.Set(key, item.Value, item.TTL)
	}

	return nil
}

// Get retrieves a value from the store
func (f *FSM) Get(key string) (string, bool, int64) {
	return f.store.Get(key)
}

// ListKeys returns all keys from the store
func (f *FSM) ListKeys(prefix string, limit int) []string {
	return f.store.ListKeys(prefix, limit)
}

// snapshot implements raft.FSMSnapshot
type snapshot struct {
	store *storage.MemoryStore
}

func (s *snapshot) Persist(sink raft.SnapshotSink) error {
	// Get all data from store
	data := make(map[string]*storage.Item)
	
	// This is a simplified implementation
	// In a real implementation, you'd need to export the store's data
	
	encoder := json.NewEncoder(sink)
	if err := encoder.Encode(data); err != nil {
		sink.Cancel()
		return err
	}

	return sink.Close()
}

func (s *snapshot) Release() {
	// Nothing to release
}
