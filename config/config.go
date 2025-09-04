package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds the application configuration
type Config struct {
	NodeID    string
	Address   string
	DataDir   string
	Join      string
	LogLevel  string
	Bootstrap bool
}

// LoadFromEnv loads configuration from environment variables
func LoadFromEnv() *Config {
	return &Config{
		NodeID:    getEnv("NODE_ID", "node1"),
		Address:   getEnv("ADDRESS", "localhost:8080"),
		DataDir:   getEnv("DATA_DIR", "./data"),
		Join:      getEnv("JOIN", ""),
		LogLevel:  getEnv("LOG_LEVEL", "info"),
		Bootstrap: getEnvBool("BOOTSTRAP", false),
	}
}

// LoadFromFlags loads configuration from command line flags
func LoadFromFlags(nodeID, address, dataDir, join, logLevel string, bootstrap bool) *Config {
	return &Config{
		NodeID:    nodeID,
		Address:   address,
		DataDir:   dataDir,
		Join:      join,
		LogLevel:  logLevel,
		Bootstrap: bootstrap,
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.NodeID == "" {
		return fmt.Errorf("node-id cannot be empty")
	}
	
	if c.Address == "" {
		return fmt.Errorf("address cannot be empty")
	}
	
	if c.DataDir == "" {
		return fmt.Errorf("data-dir cannot be empty")
	}
	
	validLogLevels := []string{"debug", "info", "warn", "error"}
	if !contains(validLogLevels, c.LogLevel) {
		return fmt.Errorf("invalid log-level: %s, must be one of %s", c.LogLevel, strings.Join(validLogLevels, ", "))
	}
	
	return nil
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool gets a boolean environment variable with a default value
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// contains checks if a slice contains a string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
