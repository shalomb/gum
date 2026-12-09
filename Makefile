#!/usr/bin/make -f

.ONESHELL:
SHELL             := /bin/bash
SHELLFLAGS := -u nounset -ec

MAKE          := make
MAKEFILE      := $(realpath $(lastword $(MAKEFILE_LIST)))
MAKEFLAGS     += --no-print-directory
MAKEFLAGS     += --warn-undefined-variables
THIS_DIR      := $(shell dirname $(MAKEFILE))
THIS_PROJECT  := kenno

# https://dustinrue.com/2021/08/parameters-in-a-makefile/
# setup arguments
RUN_ARGS          := $(wordlist 2,$(words $(MAKECMDGOALS)),$(MAKECMDGOALS))
# ...and turn them into do-nothing targets
$(eval $(RUN_ARGS):;@:)

.PHONY: test-scripts build check ci docs install install-user lint test test-unit test-integration test-coverage test-clean

build: build-env
	go mod tidy
	go build -ldflags "$(LDFLAGS)" -o kenno

# Build flags for version information
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

LDFLAGS := -X 'github.com/shalomb/kenno/cmd.Version=$(VERSION)' \
           -X 'github.com/shalomb/kenno/cmd.GitCommit=$(GIT_COMMIT)' \
           -X 'github.com/shalomb/kenno/cmd.BuildDate=$(BUILD_DATE)'

install: build
	@# Prefer ~/.local/bin, else /usr/local/bin (with sudo if needed)
	@if [ -d "$$HOME/.local/bin" ]; then \
		./scripts/install.sh kenno "$$HOME/.local/bin"; \
	elif [ -w /usr/local/bin ]; then \
		./scripts/install.sh kenno /usr/local/bin; \
	else \
		sudo ./scripts/install.sh kenno /usr/local/bin; \
	fi

install-user: build
	@mkdir -p "$$HOME/.local/bin"
	@./scripts/install.sh kenno "$$HOME/.local/bin"
	@echo "Make sure ~/.local/bin is in your PATH"

build-env:
	go mod download

# Regenerate docs/reference/commands.md from --help
docs: build
	./scripts/gen-command-reference.sh ./kenno

# Station: commit gate (R0-R1 + unit tests), offline
check: lint test-unit-quiet test-scripts

# Station: merge gate (what CI runs)
ci: lint test-scripts
	go test -race ./cmd/... ./internal/...
	$(MAKE) build

test-scripts:
	./scripts/install_test.sh

test-unit-quiet:
	go test ./cmd/... ./internal/...

# Static checks (also run in CI)
lint:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w ."; exit 1; }
	go vet ./...

# Run all unit tests (excluding integration tests)
test-unit:
	go test ./internal/... ./cmd -v

# Run all tests including integration tests
test-integration:
	go test ./... -v

# Run tests with coverage reporting
test-coverage: test-unit
	go test ./internal/... ./cmd -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

# Clean test artifacts
test-clean:
	rm -f coverage.out coverage.html

# Run specific test package
test-pkg:
	go test ./$(PKG) -v

# Run tests with race detection
test-race:
	go test ./internal/... ./cmd -race -v

# Run benchmarks
test-bench:
	go test ./internal/... ./cmd -bench=. -benchmem

# Default test target (unit tests only)
test: test-unit
