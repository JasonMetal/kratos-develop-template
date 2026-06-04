# Generate conf proto
.PHONY: conf
conf:
	protoc --proto_path=. --proto_path=./third_party \
	       --go_out=paths=source_relative:. \
	       internal/conf/conf.proto

# Generate API proto
.PHONY: api
api:
	protoc --proto_path=. --proto_path=./third_party \
	       --go_out=paths=source_relative:. \
	       --go-http_out=paths=source_relative:. \
	       --go-grpc_out=paths=source_relative:. \
	       $(shell find api -name *.proto)

# Generate OpenAPI (optional, requires protoc-gen-openapi)
.PHONY: openapi
openapi:
	@mkdir -p openapi
	protoc --proto_path=. --proto_path=./third_party \
	       --openapi_out=fq_schema_naming=true,default_response=false:./openapi \
	       $(shell find api -name *.proto)

# Generate all proto code
.PHONY: generate
generate: conf api

.PHONY: test
test:
	go test ./...

# Integration tests (Kafka + RabbitMQ via docker compose)
COMPOSE_INT ?= docker-compose.integration.yml

.PHONY: test-integration
test-integration:
	docker compose -f $(COMPOSE_INT) up -d
	@echo "waiting for brokers..." && sleep 15
	INTEGRATION_CONF=./config/integration go test -tags=integration -v -count=1 -timeout 10m ./test/integration/... -run 'TestKafka|TestRabbitMQ'

.PHONY: test-integration-http
test-integration-http: test-integration
	INTEGRATION_CONF=./config/integration INTEGRATION_WAIT=1 go test -tags=integration -v -count=1 -timeout 10m ./cmd/server/... -run TestIntegration_ServerHTTPRoutes
	INTEGRATION_CONF=./config/integration INTEGRATION_HTTP=1 go test -tags=integration -v -count=1 -timeout 5m ./test/integration/... -run TestHTTP

.PHONY: test-integration-down
test-integration-down:
	docker compose -f $(COMPOSE_INT) down

.PHONY: all
all: generate wire build test

# Generate wire dependencies
.PHONY: wire
wire:
	cd cmd/server && go generate ./...

# Build
.PHONY: certs
certs:
	go run ./scripts/gencerts/

.PHONY: build
build:
	@mkdir -p bin
	go build -o bin/server -ldflags "-X main.Name=kratos-develop-template" ./cmd/server/
	go build -o bin/task ./cmd/task/

# Run
.PHONY: run
run:
	go run -ldflags "-X main.Name=kratos-develop-template" ./cmd/server/ -conf=./config

# Docker build
.PHONY: docker
docker:
	docker build -t kratos-develop-template:latest .
