#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

cd "${REPO_ROOT}"

if ! command -v golangci-lint >/dev/null 2>&1; then
  echo "[ERROR] golangci-lint is not installed. Install it with: brew install golangci-lint" >&2
  exit 1
fi

echo "[INFO] Checking Go formatting..."
unformatted="$(gofmt -l .)"
if [[ -n "${unformatted}" ]]; then
  echo "[ERROR] The following files are not formatted with gofmt:" >&2
  echo "${unformatted}" >&2
  exit 1
fi

echo "[INFO] Verifying Go modules..."
go mod verify

echo "[INFO] Running golangci-lint..."
golangci-lint run ./...

echo "[INFO] Verification succeeded."
