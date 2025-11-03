.PHONY: build run test clean fmt tidy help

# Build the server
build:
	@echo "Building server..."
	go build -o bin/server cmd/server/main.go
	@echo "✓ Build complete: bin/server"

# Run the server
run:
	@echo "Starting server..."
	go run cmd/server/main.go --log-level debug

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	@echo "✓ Clean complete"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Format complete"

# Tidy dependencies
tidy:
	@echo "Tidying dependencies..."
	go mod tidy
	@echo "✓ Tidy complete"

# Install dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	@echo "✓ Dependencies downloaded"

# Build and run
all: fmt tidy build

# Show help
help:
	@echo "Available targets:"
	@echo "  build  - Build the server binary"
	@echo "  run    - Run the server with debug logging"
	@echo "  test   - Run all tests"
	@echo "  clean  - Remove build artifacts"
	@echo "  fmt    - Format all Go code"
	@echo "  tidy   - Tidy Go modules"
	@echo "  deps   - Download dependencies"
	@echo "  all    - Format, tidy, and build"
	@echo "  help   - Show this help message"
