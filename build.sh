#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DIST_DIR="${ROOT_DIR}/dist"

echo "==> 1. Building frontend (Vite 8 + Vue 3)..."
cd "${ROOT_DIR}/frontend"
if [ ! -d "node_modules" ]; then
  npm install
fi
npm run build

mkdir -p "${DIST_DIR}"
cd "${ROOT_DIR}"

echo "==> 2. Building Windows amd64 binary..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "${DIST_DIR}/cronicle.exe" ./cmd/cronicle

echo "==> 3. Building Linux amd64 binary..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "${DIST_DIR}/cronicle-linux-amd64" ./cmd/cronicle

echo "==> Done! Artifacts in ${DIST_DIR}:"
ls -lh "${DIST_DIR}"
