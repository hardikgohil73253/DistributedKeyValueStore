# Installation Guide

This guide will help you install and set up the Distributed Key-Value Store.

## Prerequisites

### 1. Install Go

Download and install Go from [https://golang.org/dl/](https://golang.org/dl/)

**Windows:**
1. Download the Windows installer
2. Run the installer and follow the instructions
3. Add Go to your PATH environment variable
4. Verify installation: `go version`

**macOS:**
```bash
# Using Homebrew
brew install go

# Or download from the official website
```

**Linux:**
```bash
# Ubuntu/Debian
sudo apt update
sudo apt install golang-go

# Or download from the official website
```

### 2. Install Protocol Buffers Compiler

**Windows:**
1. Download protoc from [https://github.com/protocolbuffers/protobuf/releases](https://github.com/protocolbuffers/protobuf/releases)
2. Extract to a directory (e.g., `C:\protoc`)
3. Add `C:\protoc\bin` to your PATH

**macOS:**
```bash
# Using Homebrew
brew install protobuf
```

**Linux:**
```bash
# Ubuntu/Debian
sudo apt install protobuf-compiler

# Or download from GitHub releases
```

### 3. Install Make (Optional)

**Windows:**
- Install via Chocolatey: `choco install make`
- Or use the provided PowerShell scripts instead of Makefile

**macOS:**
```bash
# Usually pre-installed, or install via Xcode Command Line Tools
xcode-select --install
```

**Linux:**
```bash
# Ubuntu/Debian
sudo apt install make
```

## Installation Steps

### 1. Clone the Repository

```bash
git clone <repository-url>
cd distributed-kv-store
```

### 2. Install Go Dependencies

```bash
go mod download
go mod tidy
```

### 3. Install Protocol Buffer Tools

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 4. Generate Protocol Buffer Code

```bash
# Using Make (if available)
make proto

# Or manually
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/kvstore.proto
```

### 5. Build the Application

```bash
# Using Make (if available)
make build

# Or manually
go build -o kv-server ./cmd/server
go build -o kv-client ./cmd/client
```

## Running the Application

### Single Node (Standalone Mode)

```bash
./kv-server --node-id=node1 --address=localhost:8080 --data-dir=./data/node1 --bootstrap=true
```

### Multi-Node Cluster

**Terminal 1 (Leader):**
```bash
./kv-server --node-id=node1 --address=localhost:8080 --data-dir=./data/node1 --bootstrap=true
```

**Terminal 2 (Follower):**
```bash
./kv-server --node-id=node2 --address=localhost:8081 --data-dir=./data/node2 --join=localhost:8080
```

**Terminal 3 (Follower):**
```bash
./kv-server --node-id=node3 --address=localhost:8082 --data-dir=./data/node3 --join=localhost:8080
```

### Using the Client

```bash
# Set a key-value pair
./kv-client --server=localhost:8080 --command=set --key=mykey --value=myvalue

# Get a value
./kv-client --server=localhost:8080 --command=get --key=mykey

# List all keys
./kv-client --server=localhost:8080 --command=list

# Delete a key
./kv-client --server=localhost:8080 --command=delete --key=mykey
```

## Docker Setup

### Build Docker Image

```bash
docker build -t distributed-kv-store .
```

### Run Single Container

```bash
docker run -p 8080:8080 distributed-kv-store
```

### Run Cluster with Docker Compose

```bash
docker-compose up -d
```

This will start a 3-node cluster:
- Node 1: `localhost:8080`
- Node 2: `localhost:8081`
- Node 3: `localhost:8082`

## Troubleshooting

### Common Issues

1. **"go: command not found"**
   - Ensure Go is installed and added to PATH
   - Restart your terminal after installation

2. **"protoc: command not found"**
   - Install Protocol Buffers compiler
   - Add protoc to your PATH

3. **"module not found" errors**
   - Run `go mod download` and `go mod tidy`
   - Ensure you're in the project root directory

4. **Port already in use**
   - Change the port using `--address` flag
   - Kill existing processes using the port

5. **Permission denied errors**
   - On Unix systems, ensure the binary has execute permissions: `chmod +x kv-server kv-client`
   - On Windows, run as Administrator if needed

### Logs and Debugging

Enable debug logging:
```bash
./kv-server --log-level=debug --node-id=node1 --address=localhost:8080 --data-dir=./data/node1
```

Check server health:
```bash
curl http://localhost:8080/health
```

## Next Steps

- Read the [README.md](README.md) for detailed usage instructions
- Check the [API documentation](README.md#api-reference) for gRPC methods
- Explore the [project structure](README.md#development) for customization
