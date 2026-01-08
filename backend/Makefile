# Variables
BINARY_NAME=auth-server
MAIN_PATH=cmd/server/main.go
GO_FILES=$(shell find . -name '*.go' -not -path "./vendor/*")

# Tools
GOLANGCI_LINT_VERSION=v1.55.2

.PHONY: all build clean test coverage lint lint-fix run docker-build help

all: build

## build: Build the binary with race detector
build:
	@echo "Building..."
	go build -race -o bin/$(BINARY_NAME) $(MAIN_PATH)

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	go clean

## test: Run tests
test:
	@echo "Running tests..."
	go test -v -race ./...

## coverage: Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

## lint: Run golangci-lint
lint:
	@echo "Running linter..."
	@if ! [ -x "$$(command -v golangci-lint)" ]; then \
		echo "golangci-lint is not installed. Installing..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION); \
	fi
	golangci-lint run

## lint-fix: Run golangci-lint with auto-fix
lint-fix:
	@echo "Running linter with auto-fix..."
	golangci-lint run --fix

## run: Run the application with race detector
run:
	@echo "Running application..."
	go run -race $(MAIN_PATH)

## deps: Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

## docker-build: Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(BINARY_NAME) .

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' |  sed -e 's/^/ /'
