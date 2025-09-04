.PHONY: proto build server client clean test docker

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Directories
PROTO_DIR=proto
SERVER_DIR=cmd/server
CLIENT_DIR=cmd/client

# Binary names
SERVER_BINARY=kv-server
CLIENT_BINARY=kv-client

# Generate Go code from proto files
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/kvstore.proto

# Install dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Build server
server:
	$(GOBUILD) -o $(SERVER_BINARY) -v ./$(SERVER_DIR)

# Build client
client:
	$(GOBUILD) -o $(CLIENT_BINARY) -v ./$(CLIENT_DIR)

# Build all
build: server client

# Run tests
test:
	$(GOTEST) -v ./...

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(SERVER_BINARY) $(CLIENT_BINARY)

# Run server
run-server:
	./$(SERVER_BINARY)

# Run client
run-client:
	./$(CLIENT_BINARY)

# Docker build
docker:
	docker build -t distributed-kv-store .

# Install protoc and protoc-gen-go if not installed
install-tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Setup everything
setup: install-tools deps proto build
