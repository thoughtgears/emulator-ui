ifneq (,$(wildcard .env.local))
    include .env.local
    export
else ifneq (,$(wildcard .env))
    include .env
    export
endif

# Variables
APP_NAME := pubsub-ui
BINARY_NAME := $(APP_NAME)
DOCKER_IMAGE := $(APP_NAME):latest
BUILD_DIR := build

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

.PHONY: help dev test build clean docker-build docker-run

# Default target
help:
	@echo "Available targets:"
	@echo "  make dev          - Run the application in development mode"
	@echo "  make test         - Run tests"
	@echo "  make build        - Build the binary"
	@echo "  make clean        - Clean build artifacts"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run Docker Compose"

dev:
	@echo "Starting development server..."
	@echo "Project ID: $(PUBSUB_PROJECT_ID)"
	$(GOCMD) run main.go

test:
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

build:
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=0 GOOS=linux $(GOBUILD) \
		-ldflags="-s -w" \
		-trimpath \
		-o $(BUILD_DIR)/$(BINARY_NAME) \
		main.go
	@echo "Build complete: bin/$(BINARY_NAME)"

docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	@echo "Running Docker container..."
	docker compose up

clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BUILD_DIR)/$(BINARY_NAME)
	rm -f coverage.out coverage.html
	@echo "Clean complete"

deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy