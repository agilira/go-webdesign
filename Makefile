# Go Makefile - AGILira Standard
# Usage: make help

.PHONY: help test short race fmt vet lint security vulncheck mod-verify fuzz check tools
.DEFAULT_GOAL := help

TOOLS_DIR := $(HOME)/go/bin
# Discovered, not written down: a list kept by hand falls behind the code.
FUZZ_TARGETS := $(shell grep -rhoE '^func (Fuzz[A-Za-z0-9_]+)' *_test.go | sed 's/^func //' | sort -u)

help: ## Show this help message
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

test: ## Run every test, in Chrome and WebKit when they are here
	go test ./...

short: ## Run the tests that open no browser
	go test -short ./...

race: ## Run the tests with the race detector
	go test -race $(SHORT) ./...

fmt: ## Say which files are not formatted
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

vet: ## Run go vet
	go vet ./...

lint: ## Run staticcheck, errcheck, gocyclo and what an editor says
	$(TOOLS_DIR)/staticcheck ./...
	$(TOOLS_DIR)/errcheck ./...
	$(TOOLS_DIR)/gocyclo -over 9 .
	@said="$$($(TOOLS_DIR)/gopls check -severity=hint *.go)" || exit 1; test -z "$$said" || { echo "$$said"; exit 1; }

security: ## Run gosec
	$(TOOLS_DIR)/gosec -quiet ./...

vulncheck: ## Run govulncheck
	$(TOOLS_DIR)/govulncheck ./...

mod-verify: ## Verify the dependencies
	go mod verify

fuzz: ## Run every fuzz target (30s each)
	@for target in $(FUZZ_TARGETS); do go test -run='^$$' -fuzz="^$$target$$" -fuzztime=30s . || exit 1; done

check: mod-verify fmt vet lint security vulncheck race ## Run all checks

tools: ## Install the development tools
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install golang.org/x/tools/gopls@v0.24.0
	go install github.com/kisielk/errcheck@v1.30.0
	go install github.com/fzipp/gocyclo/cmd/gocyclo@latest
	go install github.com/securego/gosec/v2/cmd/gosec@v2.29.1-0.20261015133444-707f2271f665
	go install golang.org/x/vuln/cmd/govulncheck@latest
