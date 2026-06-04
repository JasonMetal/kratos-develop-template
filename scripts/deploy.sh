#!/usr/bin/env bash
# Simplified deploy script for kratos-develop-template (from gin-develop-template/go-build.sh)
set -euo pipefail

ENV="${1:-develop}"
PROJECT="${2:-kratos-template}"
HTTP_PORT="${3:-8989}"

RUN_ENV="$ENV"
case "$ENV" in
  develop) RUN_ENV="test" ;;
  master)  RUN_ENV="prod" ;;
  release) RUN_ENV="bvt" ;;
esac

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "==> generate"
if command -v make >/dev/null 2>&1; then
  make generate && make wire
else
  powershell -ExecutionPolicy Bypass -File scripts/generate.ps1 || true
fi

echo "==> build"
go build -o bin/server -ldflags "-X main.Name=kratos-develop-template" ./cmd/server/

echo "==> docker"
TAG="${PROJECT}-http/${ENV}"
docker build -t "$TAG" .

if [ "$ENV" = "develop" ]; then
  docker stop "${PROJECT}-http-${HTTP_PORT}" 2>/dev/null || true
  docker rm "${PROJECT}-http-${HTTP_PORT}" 2>/dev/null || true
  docker run --restart=unless-stopped -d \
    -p "${HTTP_PORT}:8989" -p "$((HTTP_PORT+1)):50052" \
    --name "${PROJECT}-http-${HTTP_PORT}" \
    -e TZ=Asia/Shanghai \
    "$TAG:latest"
  echo "started container ${PROJECT}-http-${HTTP_PORT} (http:${HTTP_PORT}, grpc:$((HTTP_PORT+1)))"
else
  echo "non-develop env: image built as $TAG (push to registry manually)"
fi
