BINARY ?= distil
BIN_DIR ?= dist
CMD_PATH ?= ./cmd/distil
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS ?= -X github.com/exec-io/distil-cli/internal/version.Version=$(VERSION) \
	-X github.com/exec-io/distil-cli/internal/version.Commit=$(COMMIT) \
	-X github.com/exec-io/distil-cli/internal/version.Date=$(BUILD_DATE)

.PHONY: build test fmt

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) $(CMD_PATH)

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./internal

