MKFILE_PATH := $(abspath $(lastword $(MAKEFILE_LIST)))
ROOT := $(dir $(MKFILE_PATH))
GOBIN ?= $(ROOT)/tools/bin

GO ?= go
GOFLAGS ?=-mod=vendor

LINTER_NAME := golangci-lint
LINTER_VERSION := v2.16.0

.DEFAULT_GOAL := help

.PHONY: help all build vendor test bench clean install-linter lint fmt \
compose-up compose-down

help: ## Show this help message
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_-]+:.*##/ {printf "  \033[36m%-24s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

all: build test lint ## Build, test and lint

build: ## Build all packages
	$(GO) build $(GOFLAGS) ./...

vendor: ## Vendor all dependencies
	$(GO) mod tidy
	$(GO) mod vendor

test: ## Run tests with race detector and coverage
	$(GO) test $(GOFLAGS) -cover -race ./...

bench: ## Run benchmarks
	$(GO) test $(GOFLAGS) -bench=. -benchmem ./...

clean: ## Remove build cache, coverage file and tools directory
	$(GO) clean
	rm -f coverage.out
	rm -rf $(ROOT)/tools

install-linter: ## Install golangci-lint into tools/bin
	if [ ! -f $(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) ]; then \
		echo INSTALLING $(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) $(LINTER_VERSION) ; \
		curl -sSfL https://golangci-lint.run/install.sh  | sh -s -- -b $(GOBIN)/$(LINTER_VERSION) $(LINTER_VERSION) ; \
		echo DONE ; \
	fi

lint: install-linter ## Run golangci-lint
	$(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) run --config .golangci.yml

fmt: install-linter ## Format code with golangci-lint
	$(GOBIN)/$(LINTER_VERSION)/$(LINTER_NAME) fmt --config .golangci.yml

compose-up: ## Run docker compose with all services for testing
	docker compose -f ./script/docker/docker-compose.yml up --build

compose-down: ## Remove running containers from local host
	docker compose -f ./script/docker/docker-compose.yml down
