#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

cd "${REPO_ROOT}"

TARGET_DIR="${GOBIN:-$(go env GOBIN)}"
if [[ -z "${TARGET_DIR}" ]]; then
  TARGET_DIR="$(go env GOPATH)/bin"
fi

echo "[INFO] Installing reset-magic-trackpad to ${TARGET_DIR}..."
GOBIN="${TARGET_DIR}" go install -v .
echo "[INFO] Installed: ${TARGET_DIR}/reset-magic-trackpad"
