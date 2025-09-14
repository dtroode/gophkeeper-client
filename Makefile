.PHONY: build run clean test lint

APP_NAME=gophkeeper
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DATE ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
BUILD_COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS=-ldflags "-X main.buildVersion=$(VERSION) -X main.buildDate=$(BUILD_DATE) -X main.buildCommit=$(BUILD_COMMIT)"

build:
	go build $(LDFLAGS) -o $(APP_NAME) ./cmd

run:
	go run $(LDFLAGS) ./cmd $(ARGS)

clean:
	rm -f $(APP_NAME)

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install $(LDFLAGS) ./cmd

.DEFAULT_GOAL := build
