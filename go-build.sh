#!/bin/bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
cd "$ROOT"

echo "==> generate"
if command -v make >/dev/null 2>&1; then
  make generate wire
else
  bash scripts/generate.ps1 2>/dev/null || powershell -ExecutionPolicy Bypass -File scripts/generate.ps1
fi

echo "==> build"
mkdir -p bin
go build -o bin/server -ldflags "-X main.Name=kratos-develop-template" ./cmd/server/
go build -o bin/task ./cmd/task/
echo "Build complete: bin/server bin/task"
