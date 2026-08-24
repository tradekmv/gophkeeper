.PHONY: build run test clean deps lint fmt docker-build docker-run

# Build variables
BINARY_SERVER=gophkeeper-server
BINARY_CLIENT=gophkeeper
BUILD_DIR=bin
GO=go
GOFLAGS=-ldflags="-s -w"
VERSION?=dev
BUILD_DATE=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
BUILD_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "N/A")

# Database
DATABASE_URI?=postgres://postgres:postgres@localhost:5432/gophkeeper?sslmode=disable
SERVER_ADDRESS=:8080
AUTH_SECRET_KEY?=change-me-in-production

# Docker
DOCKER_IMAGE=gophkeeper
DOCKER_TAG=latest

# Test coverage
COVERAGE_DIR=coverage

all: build

## Build all binaries
build: build-server build-client

## Build server
build-server:
	@echo "Building server $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_SERVER) \
		-ldflags="-X main.buildVersion=$(VERSION) -X main.buildDate=$(BUILD_DATE) -X main.buildCommit=$(BUILD_COMMIT)" \
		./cmd/server

## Build client
build-client:
	@echo "Building client $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_CLIENT) \
		-ldflags="-X main.buildVersion=$(VERSION) -X main.buildDate=$(BUILD_DATE) -X main.buildCommit=$(BUILD_COMMIT)" \
		./cmd/client

## Run server
run: build-server
	DATABASE_URI=$(DATABASE_URI) \
	AUTH_SECRET_KEY=$(AUTH_SECRET_KEY) \
	SERVER_ADDRESS=$(SERVER_ADDRESS) \
	./$(BUILD_DIR)/$(BINARY_SERVER)

## Run server with migrations
run-migrate: migrate run-server

## Run client
run-client: build-client
	./$(BUILD_DIR)/$(BINARY_CLIENT) --server http://localhost:8080

## Run TUI client
run-tui: build-tui
	./$(BUILD_DIR)/$(BINARY_CLIENT)-tui --server http://localhost:8080

## Build TUI client
build-tui:
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(BINARY_CLIENT)-tui \
		-ldflags="-X main.buildVersion=$(VERSION) -X main.buildDate=$(BUILD_DATE) -X main.buildCommit=$(BUILD_COMMIT)" \
		./cmd/tui

## Run tests
test:
	$(GO) test -v -race -coverprofile=$(COVERAGE_DIR)/coverage.out ./...

## Run tests with coverage report
test-coverage: $(COVERAGE_DIR)
	$(GO) test -coverprofile=$(COVERAGE_DIR)/coverage.out ./...
	$(GO) tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html

## Run short tests (no race)
test-short:
	$(GO) test -v -short ./...

## Watch tests
watch:
	reflex -t '*.go' -- $(GO) test -v ./...

## Lint
lint:
	golangci-lint run ./...

## Format code
fmt:
	$(GO) fmt ./...
	goimports -w .

## Tidy dependencies
deps:
	$(GO) mod tidy
	$(GO) mod verify

## Download dependencies
vendor:
	$(GO) mod download
	$(GO) mod vendor

## Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -rf $(COVERAGE_DIR)
	rm -f coverage.out coverage.html

## Run database migrations
migrate:
	migrate -path migrations -database "$(DATABASE_URI)" up

## Rollback last migration
migrate-down:
	migrate -path migrations -database "$(DATABASE_URI)" down 1

## Create migration
migration:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

## Docker build
docker-build:
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

## Docker run
docker-run:
	docker run -p 8080:8080 \
		-e DATABASE_URI=$(DATABASE_URI) \
		-e AUTH_SECRET_KEY=$(AUTH_SECRET_KEY) \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

## Docker compose up
docker-up:
	docker-compose up -d

## Docker compose down
docker-down:
	docker-compose down

## Generate mocks
mocks:
	$(GO) generate ./...

## Generate swagger docs
swagger:
	swag init -g cmd/server/main.go -o api/

## Show help
help:
	@echo "GophKeeper Makefile"
	@echo ""
	@echo "Usage:"
	@echo "  make build           Build all binaries"
	@echo "  make run            Run server"
	@echo "  make test           Run tests"
	@echo "  make test-coverage  Run tests with coverage"
	@echo "  make lint           Run linter"
	@echo "  make fmt            Format code"
	@echo "  make clean          Clean artifacts"
	@echo "  make docker-build   Build Docker image"
	@echo ""
	@echo "Environment:"
	@echo "  DATABASE_URI=$(DATABASE_URI)"
	@echo "  SERVER_ADDRESS=$(SERVER_ADDRESS)"

$(COVERAGE_DIR):
	mkdir -p $(COVERAGE_DIR)
