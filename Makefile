.DEFAULT_GOAL := help

.PHONY: build install test verify help

build: ## Build the reset-magic-trackpad binary
	@./scripts/build.sh

install: ## Install reset-magic-trackpad to GOBIN
	@./scripts/install.sh

test: ## Run Go unit tests with race detector
	@./scripts/test.sh

verify: ## Run formatting, module verification, and golangci-lint
	@./scripts/verify.sh

help: ## Show available make targets
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make <target>\n\nTargets:\n"} /^[a-zA-Z0-9_-]+:.*##/ { printf "  %-10s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
