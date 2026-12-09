BIN      := epub2md
PKGS     := ./...
BIN_DIR  := $(CURDIR)/.bin
COVERAGE := coverage.out

GOLANGCI_LINT         := $(BIN_DIR)/golangci-lint
GOLANGCI_LINT_VERSION := v2.16.0

.DEFAULT_GOAL := build
.PHONY: build test cover vet fmt lint ci clean tools help

build: ## Build the CLI to ./epub2md
	go build -o $(BIN) ./cmd/epub2md

test: ## Run all tests
	go test $(PKGS)

cover: ## Run tests with a coverage report
	go test -coverprofile=$(COVERAGE) $(PKGS)
	go tool cover -func=$(COVERAGE)

vet: ## Run go vet
	go vet $(PKGS)

fmt: ## Format all Go files in place
	gofmt -l -w .

lint: $(GOLANGCI_LINT) ## Run golangci-lint
	$(GOLANGCI_LINT) run $(PKGS)

ci: vet test lint ## What CI runs: vet, test, lint

$(GOLANGCI_LINT):
	@mkdir -p $(BIN_DIR)
	GOBIN=$(BIN_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

clean: ## Remove build, coverage, and tool artifacts
	rm -f $(BIN) $(COVERAGE)
	rm -rf $(BIN_DIR)

help: ## List targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-8s %s\n", $$1, $$2}'
