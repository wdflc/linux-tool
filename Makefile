BINARY_NAME=c4p
GO=go
BUILD_DIR=build
COMMIT_HASH=$(shell git rev-parse --short HEAD 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS=-ldflags "-X main.commitHash=$(COMMIT_HASH) -X main.buildTime=$(BUILD_TIME)"

.PHONY: all build clean test lint install uninstall

all: clean build

build: $(BUILD_DIR)/$(BINARY_NAME)

$(BUILD_DIR)/$(BINARY_NAME): $(shell find . -name '*.go' -not -path './vendor/*')
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

build-linux-amd64:
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .

build-linux-arm64:
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=arm64 $(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 .

clean:
	rm -rf $(BUILD_DIR)

test:
	$(GO) test -v -race ./...

test-short:
	$(GO) test -short ./...

lint:
	@command -v golangci-lint >/dev/null 2>&1 || (echo "Installing golangci-lint..."; curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.56.2)
	golangci-lint run ./...

# System installation (requires root)
install: build
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)
	sudo $(BINARY_NAME) install

uninstall:
	-sudo $(BINARY_NAME) uninstall
	sudo rm -f /usr/local/bin/$(BINARY_NAME)

# Quickstart: build and run locally (for testing, no systemd)
run-local: build
	sudo $(BUILD_DIR)/$(BINARY_NAME) daemon --data-dir /tmp/c4p-data

bench:
	$(GO) test -bench=. -benchmem ./...

# Docker-based integration test
docker-test:
	docker build -t c4p-test -f Dockerfile.test .
	docker run --rm --privileged c4p-test

help:
	@echo "Targets:"
	@echo "  build         - Build binary for current platform"
	@echo "  build-linux-amd64 - Cross-compile for linux/amd64"
	@echo "  build-linux-arm64 - Cross-compile for linux/arm64"
	@echo "  clean         - Remove build artifacts"
	@echo "  test          - Run all tests with race detection"
	@echo "  lint          - Run golangci-lint"
	@echo "  install       - Build and install as systemd service"
	@echo "  uninstall     - Remove systemd service and binary"
	@echo "  run-local     - Build and run daemon locally (test mode)"
	@echo "  bench         - Run benchmarks"
