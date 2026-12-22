#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
OUTPUT="${OUTPUT:-reset-magic-trackpad}"

cd "${REPO_ROOT}"

echo "[INFO] Building ${OUTPUT}..."
go build -v -o "${OUTPUT}" .
echo "[INFO] Build succeeded: ${REPO_ROOT}/${OUTPUT}"
