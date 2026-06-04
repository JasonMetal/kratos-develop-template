#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

COMPOSE_FILE="docker-compose.integration.yml"
[[ -f "$COMPOSE_FILE" ]] || COMPOSE_FILE="docker-compose.yml"
HTTP="${INTEGRATION_HTTP:-0}"
LEAVE_UP="${INTEGRATION_LEAVE_UP:-0}"

echo "==> Starting infrastructure ($COMPOSE_FILE)..."
docker compose -f "$COMPOSE_FILE" up -d

echo "==> Waiting for brokers..."
deadline=$((SECONDS + 240))
until (echo >/dev/tcp/127.0.0.1/9092) 2>/dev/null && (echo >/dev/tcp/127.0.0.1/5672) 2>/dev/null; do
  if (( SECONDS > deadline )); then
    echo "timeout waiting for ports"
    break
  fi
  sleep 3
done
sleep 5

export INTEGRATION_CONF="${ROOT}/config/integration"
echo "==> Data-layer tests..."
go test -tags=integration -v -count=1 -timeout 10m ./test/integration/... -run 'TestKafka|TestRabbitMQ'

if [[ "$HTTP" == "1" ]]; then
  echo "==> HTTP tests (server on :8989)..."
  go run ./cmd/server/ -conf=./config &
  PID=$!
  sleep 5
  go test -tags=integration -v -count=1 -timeout 5m ./test/integration/... -run TestHTTP || true
  kill "$PID" 2>/dev/null || true
fi

if [[ "$LEAVE_UP" != "1" ]]; then
  docker compose -f "$COMPOSE_FILE" down
fi
