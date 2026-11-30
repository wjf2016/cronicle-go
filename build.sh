#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
DIST_DIR="${ROOT_DIR}/dist"

echo "==> 1. 构建前端资源 (Vite 8 + Vue 3)..."
cd "${ROOT_DIR}/frontend"
if [ ! -d "node_modules" ]; then
  npm install
fi
npm run build

mkdir -p "${DIST_DIR}"
cd "${ROOT_DIR}"

echo "==> 2. 编译 Windows amd64 单文件二进制..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "dist/cronicle.exe" ./cmd/cronicle

echo "==> 3. 编译 Linux amd64 单文件二进制..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "dist/cronicle-linux-amd64" ./cmd/cronicle

echo "==> 构建完成！产物目录: ${DIST_DIR}"
ls -lh "${DIST_DIR}"
