package storage

import (
	"testing"
	"time"
)

func TestMemoryStore_SetAndGet(t *testing.T) {
	store := NewMemoryStore()
	
	// Test basic set and get
	store.Set("key1", "value1", 0)
	value, found, timestamp := store.Get("key1")
	
	if !found {
		t.Error("Expected key1 to be found")
	}
	if value != "value1" {
		t.Errorf("Expected value 'value1', got '%s'", value)
	}
	if timestamp == 0 {
		t.Error("Expected timestamp to be set")
	}
}

func TestMemoryStore_GetNonExistent(t *testing.T) {
	store := NewMemoryStore()
	
	value, found, timestamp := store.Get("nonexistent")
	
	if found {
		t.Error("Expected nonexistent key to not be found")
	}
	if value != "" {
		t.Errorf("Expected empty value, got '%s'", value)
	}
	if timestamp != 0 {
		t.Error("Expected zero timestamp for nonexistent key")
	}
}

func TestMemoryStore_Delete(t *testing.T) {
	store := NewMemoryStore()
	
	// Set a key
	store.Set("key1", "value1", 0)
	
	// Delete it
	existed := store.Delete("key1")
	if !existed {
		t.Error("Expected key1 to exist before deletion")
	}
	
	// Try to get it again
	_, found, _ := store.Get("key1")
	if found {
		t.Error("Expected key1 to not be found after deletion")
	}
}

func TestMemoryStore_DeleteNonExistent(t *testing.T) {
	store := NewMemoryStore()
	
	existed := store.Delete("nonexistent")
	if existed {
		t.Error("Expected nonexistent key deletion to return false")
	}
}

func TestMemoryStore_ListKeys(t *testing.T) {
	store := NewMemoryStore()
	
	// Set multiple keys
	store.Set("key1", "value1", 0)
	store.Set("key2", "value2", 0)
	store.Set("prefix_key1", "value3", 0)
	store.Set("prefix_key2", "value4", 0)
	
	// List all keys
	allKeys := store.ListKeys("", 0)
	if len(allKeys) != 4 {
		t.Errorf("Expected 4 keys, got %d", len(allKeys))
	}
	
	// List keys with prefix
	prefixKeys := store.ListKeys("prefix_", 0)
	if len(prefixKeys) != 2 {
		t.Errorf("Expected 2 prefix keys, got %d", len(prefixKeys))
	}
	
	// List keys with limit
	limitedKeys := store.ListKeys("", 2)
	if len(limitedKeys) != 2 {
		t.Errorf("Expected 2 keys with limit, got %d", len(limitedKeys))
	}
}

func TestMemoryStore_TTL(t *testing.T) {
	store := NewMemoryStore()
	
	// Set a key with TTL
	store.Set("key1", "value1", 1) // 1 second TTL
	
	// Should be found immediately
	_, found, _ := store.Get("key1")
	if !found {
		t.Error("Expected key1 to be found immediately")
	}
	
	// Wait for expiration
	time.Sleep(2 * time.Second)
	
	// Should not be found after expiration
	_, found, _ = store.Get("key1")
	if found {
		t.Error("Expected key1 to be expired")
	}
}
