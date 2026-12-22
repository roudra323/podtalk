# Run "make help" to see every target.

BINARY  := bin/podtalk
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
# Run from web/, so that the pnpm version pinned in web/package.json is used.
PNPM    := cd web && pnpm

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "  %-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.PHONY: tools
tools: ## Check that the required tools are installed
	@./scripts/check-tools.sh

# --- Build ---

.PHONY: build
build: web ## Build the web UI and bin/podtalk
	go build -trimpath -ldflags "-X main.version=$(VERSION)" -o $(BINARY) ./cmd/podtalk

.PHONY: web
web: web-deps ## Build the web UI into web/dist
	$(PNPM) run build

.PHONY: web-deps
web-deps:
	$(PNPM) install --frozen-lockfile

.PHONY: dev
dev: web-deps ## Run the web UI with live reload (the Go server joins in M3)
	$(PNPM) run dev

# --- Checks ---

.PHONY: lint
lint: lint-go lint-web ## Lint the Go code and the web UI

.PHONY: lint-go
lint-go:
	golangci-lint run ./...

.PHONY: lint-web
lint-web: web-deps
	$(PNPM) run lint

.PHONY: test
test: test-go test-web ## Test the Go code (with -race) and the web UI

.PHONY: test-go
test-go:
	go test -race ./...

.PHONY: test-web
test-web: web-deps
	$(PNPM) run test

.PHONY: vuln
vuln: web-deps ## Look for known vulnerabilities in dependencies
	@# Put the Go version from go.mod first on PATH, or an older installed Go breaks the scan.
	PATH="$$(go env GOROOT)/bin:$$PATH" govulncheck ./...
	$(PNPM) audit --prod

.PHONY: fmt
fmt: web-deps ## Format the Go code and the web UI
	golangci-lint fmt
	$(PNPM) run format

# --- Demo and evals ---

.PHONY: demo-up
demo-up: ## Create the kind-podtalk cluster and the broken demo workloads
	./scripts/demo-up.sh

.PHONY: demo-down
demo-down: ## Delete the demo cluster and containers
	./scripts/demo-down.sh

.PHONY: evals
evals: ## Run the model evals (arrives in M4)
	@echo "The eval runner arrives in milestone M4. See docs/evals.md." >&2; exit 1
