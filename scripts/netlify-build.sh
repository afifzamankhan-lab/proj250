#!/usr/bin/env bash
set -euo pipefail

echo "1. Building Next.js frontend..."
npm ci
npm run build -- --webpack

echo "2. Building Go backend Netlify Function..."
mkdir -p netlify/functions

cd ../backend
if ! GOTOOLCHAIN=auto CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags='-w -s' -o ../frontend/netlify/functions/api ./cmd/netlify; then
  echo "Downloading Go 1.26.4 toolchain for build..."
  curl -fsSL https://go.dev/dl/go1.26.4.linux-amd64.tar.gz | tar -C /tmp -xz
  PATH="/tmp/go/bin:$PATH" CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags='-w -s' -o ../frontend/netlify/functions/api ./cmd/netlify
fi

echo "Build complete!"
