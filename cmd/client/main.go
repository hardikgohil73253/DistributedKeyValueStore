package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	var (
		serverAddr = flag.String("server", "localhost:8080", "Server address")
		command    = flag.String("command", "", "Command to execute (get, set, delete, list)")
		key        = flag.String("key", "", "Key for the operation")
		value      = flag.String("value", "", "Value for set operation")
		ttl        = flag.Int64("ttl", 0, "TTL in seconds for set operation")
		prefix     = flag.String("prefix", "", "Prefix for list operation")
		limit      = flag.Int("limit", 100, "Limit for list operation")
	)
	flag.Parse()

	if *command == "" {
		fmt.Println("Usage: kv-client --command=<command> [options]")
		fmt.Println("Commands:")
		fmt.Println("  get    --key=<key>")
		fmt.Println("  set    --key=<key> --value=<value> [--ttl=<seconds>]")
		fmt.Println("  delete --key=<key>")
		fmt.Println("  list   [--prefix=<prefix>] [--limit=<number>]")
		fmt.Println("")
		fmt.Println("Options:")
		fmt.Println("  --server=<address>  Server address (default: localhost:8080)")
		os.Exit(1)
	}

	// Create client
	client := NewClient(*serverAddr)

	switch strings.ToLower(*command) {
	case "get":
		if *key == "" {
			log.Fatal("Key is required for get command")
		}
		value, found, timestamp, err := client.Get(*key)
		if err != nil {
			log.Fatalf("Error getting key: %v", err)
		}
		if found {
			fmt.Printf("Key: %s\nValue: %s\nTimestamp: %d\n", *key, value, timestamp)
		} else {
			fmt.Printf("Key '%s' not found\n", *key)
		}

	case "set":
		if *key == "" || *value == "" {
			log.Fatal("Key and value are required for set command")
		}
		err := client.Set(*key, *value, *ttl)
		if err != nil {
			log.Fatalf("Error setting key: %v", err)
		}
		fmt.Printf("Successfully set key '%s' to '%s'\n", *key, *value)

	case "delete":
		if *key == "" {
			log.Fatal("Key is required for delete command")
		}
		existed, err := client.Delete(*key)
		if err != nil {
			log.Fatalf("Error deleting key: %v", err)
		}
		if existed {
			fmt.Printf("Successfully deleted key '%s'\n", *key)
		} else {
			fmt.Printf("Key '%s' was not found\n", *key)
		}

	case "list":
		keys, err := client.ListKeys(*prefix, *limit)
		if err != nil {
			log.Fatalf("Error listing keys: %v", err)
		}
		if len(keys) == 0 {
			fmt.Println("No keys found")
		} else {
			fmt.Printf("Found %d keys:\n", len(keys))
			for _, key := range keys {
				fmt.Printf("  %s\n", key)
			}
		}

	default:
		log.Fatalf("Unknown command: %s", *command)
	}
}

// Client represents a simple client for the key-value store
type Client struct {
	serverAddr string
}

// NewClient creates a new client
func NewClient(serverAddr string) *Client {
	return &Client{
		serverAddr: serverAddr,
	}
}

// Get retrieves a value by key
func (c *Client) Get(key string) (string, bool, int64, error) {
	// In a real implementation, this would make a gRPC call
	// For now, return a mock response
	return "", false, 0, fmt.Errorf("gRPC client not implemented yet")
}

// Set stores a key-value pair
func (c *Client) Set(key, value string, ttl int64) error {
	// In a real implementation, this would make a gRPC call
	return fmt.Errorf("gRPC client not implemented yet")
}

// Delete removes a key-value pair
func (c *Client) Delete(key string) (bool, error) {
	// In a real implementation, this would make a gRPC call
	return false, fmt.Errorf("gRPC client not implemented yet")
}

// ListKeys returns all keys with optional prefix filter
func (c *Client) ListKeys(prefix string, limit int) ([]string, error) {
	// In a real implementation, this would make a gRPC call
	return nil, fmt.Errorf("gRPC client not implemented yet")
}
