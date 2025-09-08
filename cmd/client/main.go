package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "distributed-kv-store/proto"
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
	client, err := NewClient(*serverAddr)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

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
	conn      *grpc.ClientConn
	rpc       pb.KeyValueStoreClient
}

// NewClient creates a new client
func NewClient(serverAddr string) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", serverAddr, err)
	}

	return &Client{
		serverAddr: serverAddr,
		conn:       conn,
		rpc:        pb.NewKeyValueStoreClient(conn),
	}, nil
}

// Close closes the gRPC connection
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Get retrieves a value by key
func (c *Client) Get(key string) (string, bool, int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.rpc.Get(ctx, &pb.GetRequest{Key: key})
	if err != nil {
		return "", false, 0, err
	}
	if resp.GetError() != "" {
		return "", false, 0, fmt.Errorf(resp.GetError())
	}
	return resp.GetValue(), resp.GetFound(), resp.GetTimestamp(), nil
}

// Set stores a key-value pair
func (c *Client) Set(key, value string, ttl int64) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.rpc.Set(ctx, &pb.SetRequest{Key: key, Value: value, Ttl: ttl})
	if err != nil {
		return err
	}
	if resp.GetError() != "" {
		return fmt.Errorf(resp.GetError())
	}
	if !resp.GetSuccess() {
		return fmt.Errorf("set operation failed")
	}
	return nil
}

// Delete removes a key-value pair
func (c *Client) Delete(key string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.rpc.Delete(ctx, &pb.DeleteRequest{Key: key})
	if err != nil {
		return false, err
	}
	if resp.GetError() != "" {
		return false, fmt.Errorf(resp.GetError())
	}
	if !resp.GetSuccess() {
		return false, nil
	}
	return resp.GetExisted(), nil
}

// ListKeys returns all keys with optional prefix filter
func (c *Client) ListKeys(prefix string, limit int) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := c.rpc.ListKeys(ctx, &pb.ListKeysRequest{Prefix: prefix, Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	if resp.GetError() != "" {
		return nil, fmt.Errorf(resp.GetError())
	}
	return resp.GetKeys(), nil
}
