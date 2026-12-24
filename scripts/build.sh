#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
OUTPUT="${OUTPUT:-reset-magic-trackpad}"

cd "${REPO_ROOT}"

VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)}"
COMMIT="${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo none)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +"%Y-%m-%dT%H:%M:%SZ")}"

PKG="github.com/STARRY-S/reset-magic-trackpad/pkg/version"
LDFLAGS="-s -w -X ${PKG}.Version=${VERSION} -X ${PKG}.Commit=${COMMIT} -X ${PKG}.Date=${BUILD_DATE}"

echo "[INFO] Building ${OUTPUT} (${VERSION})..."
go build -v -ldflags "${LDFLAGS}" -o "${OUTPUT}" .
echo "[INFO] Build succeeded: ${REPO_ROOT}/${OUTPUT}"
