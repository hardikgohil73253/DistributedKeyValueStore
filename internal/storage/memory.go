package storage

import (
	"sync"
	"time"
)

// Item represents a key-value pair with metadata
type Item struct {
	Value     string
	Timestamp int64
	TTL       int64 // Time to live in seconds
}

// MemoryStore implements an in-memory key-value store
type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]*Item
}

// NewMemoryStore creates a new in-memory store
func NewMemoryStore() *MemoryStore {
	store := &MemoryStore{
		data: make(map[string]*Item),
	}
	
	// Start cleanup goroutine for expired keys
	go store.cleanupExpired()
	
	return store
}

// Get retrieves a value by key
func (s *MemoryStore) Get(key string) (string, bool, int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	item, exists := s.data[key]
	if !exists {
		return "", false, 0
	}
	
	// Check if expired
	if item.TTL > 0 && time.Now().Unix() > item.Timestamp+item.TTL {
		return "", false, 0
	}
	
	return item.Value, true, item.Timestamp
}

// Set stores a key-value pair
func (s *MemoryStore) Set(key, value string, ttl int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.data[key] = &Item{
		Value:     value,
		Timestamp: time.Now().Unix(),
		TTL:       ttl,
	}
}

// Delete removes a key-value pair
func (s *MemoryStore) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	_, exists := s.data[key]
	if exists {
		delete(s.data, key)
	}
	return exists
}

// ListKeys returns all keys, optionally filtered by prefix
func (s *MemoryStore) ListKeys(prefix string, limit int) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	var keys []string
	count := 0
	
	for key := range s.data {
		if prefix == "" || len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			keys = append(keys, key)
			count++
			if limit > 0 && count >= limit {
				break
			}
		}
	}
	
	return keys
}

// cleanupExpired removes expired keys periodically
func (s *MemoryStore) cleanupExpired() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		s.mu.Lock()
		now := time.Now().Unix()
		for key, item := range s.data {
			if item.TTL > 0 && now > item.Timestamp+item.TTL {
				delete(s.data, key)
			}
		}
		s.mu.Unlock()
	}
}
