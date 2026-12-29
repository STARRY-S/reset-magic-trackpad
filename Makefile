.DEFAULT_GOAL := help

.PHONY: build install install-agent uninstall-agent test verify help

build: ## Build the reset-magic-trackpad binary
	@./scripts/build.sh

install: ## Install reset-magic-trackpad to GOBIN
	@./scripts/install.sh

install-agent: ## Install and load macOS launchd agent (USB reset on wake or every 1h when idle)
	@./scripts/install-launchd.sh

uninstall-agent: ## Unload and remove macOS launchd agent
	@./scripts/uninstall-launchd.sh

test: ## Run Go unit tests with race detector
	@./scripts/test.sh

verify: ## Run formatting, module verification, and golangci-lint
	@./scripts/verify.sh

help: ## Show available make targets
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make <target>\n\nTargets:\n"} /^[a-zA-Z0-9_-]+:.*##/ { printf "  %-16s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
