.PHONY: build run test lint clean install docker

# Binary name and version
BINARY_NAME := portbeat
VERSION := 1.0.0
GO := go
GOFLAGS := -ldflags "-s -w -X main.Version=$(VERSION)"

# Directories
BUILD_DIR := ./bin
CONFIG_DIR := ./config

# Build targets
$(BUILD_DIR)/$(BINARY_NAME): *.go cmd/**/*.go internal/**/*.go
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -o $@ ./cmd/portbeat

build: $(BUILD_DIR)/$(BINARY_NAME)

# Run targets
run: build
	./$(BUILD_DIR)/$(BINARY_NAME) -c $(CONFIG_DIR)/config.yaml

run-once: build
	./$(BUILD_DIR)/$(BINARY_NAME) -c $(CONFIG_DIR)/config.yaml --once

# Test targets
test:
	$(GO) test -v -race -cover ./...

test-coverage:
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Lint
lint:
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && $(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

# Clean
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Install to $GOPATH/bin
install: build
	install -m 755 $(BUILD_DIR)/$(BINARY_NAME) $(shell go env GOPATH)/bin/$(BINARY_NAME)

# Docker
docker:
	docker build -t $(BINARY_NAME):$(VERSION) .
	docker tag $(BINARY_NAME):$(VERSION) $(BINARY_NAME):latest

docker-run:
	docker run -p 9090:9090 \
		-v $(CONFIG_DIR)/config.yaml:/app/config.yaml \
		-v $(shell pwd)/var:/app/var \
		-v $(shell pwd)/log:/app/log \
		$(BINARY_NAME)

# Validate config
validate:
	./$(BUILD_DIR)/$(BINARY_NAME) --validate -c $(CONFIG_DIR)/config.yaml

# Tidy dependencies
tidy:
	$(GO) mod tidy

# Show version
version:
	@echo "$(BINARY_NAME) version $(VERSION)"
