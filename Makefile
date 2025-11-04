.PHONY: help build test coverage bench run-api run-example clean deps fmt lint vet

# Default target
help:
	@echo "Concurrent Job Processing System - Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  make deps        - Download dependencies"
	@echo "  make build       - Build all binaries"
	@echo "  make test        - Run all tests"
	@echo "  make coverage    - Run tests with coverage report"
	@echo "  make bench       - Run benchmark tests"
	@echo "  make run-api     - Run the API server"
	@echo "  make run-example - Run the example client"
	@echo "  make fmt         - Format code"
	@echo "  make lint        - Run linter"
	@echo "  make vet         - Run go vet"
	@echo "  make clean       - Clean build artifacts"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Build all binaries
build: deps
	@echo "Building binaries..."
	go build -o bin/server ./cmd/server
	go build -o bin/example ./cmd/example
	@echo "Build complete! Binaries are in ./bin/"

# Run all tests
test:
	@echo "Running tests..."
	go test -v -race ./...

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run benchmark tests
bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem ./...

# Run the API server
run-api: build
	@echo "Starting API server..."
	./bin/server

# Run the example client
run-example: build
	@echo "Running example..."
	./bin/example

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# Run go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -rf output/
	@echo "Clean complete!"

# Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed!"

# Run all quality checks
check: fmt vet lint test
	@echo "All checks passed!"

# Quick start - build and run example
quickstart: build
	@echo "Quick start - Running example..."
	./bin/example

