#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

cd "${REPO_ROOT}"

TARGET_DIR="${GOBIN:-$(go env GOBIN)}"
if [[ -z "${TARGET_DIR}" ]]; then
  TARGET_DIR="$(go env GOPATH)/bin"
fi

VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo none)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +"%Y-%m-%dT%H:%M:%SZ")}"

PKG="github.com/STARRY-S/reset-magic-trackpad/pkg/version"
LDFLAGS="-s -w -X ${PKG}.Version=${VERSION} -X ${PKG}.Commit=${COMMIT} -X ${PKG}.Date=${BUILD_DATE}"

echo "[INFO] Installing reset-magic-trackpad (${VERSION}) to ${TARGET_DIR}..."
GOBIN="${TARGET_DIR}" go install -v -ldflags "${LDFLAGS}" .
echo "[INFO] Installed: ${TARGET_DIR}/reset-magic-trackpad"
