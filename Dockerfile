FROM golang:1.21 AS builder

ARG APP_RELATIVE_PATH=cmd/server

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

WORKDIR /build/${APP_RELATIVE_PATH}
RUN go build -o ../../bin/server -ldflags "-X main.Name=kratos-develop-template" .

FROM debian:stable-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

ENV TZ=Asia/Shanghai

WORKDIR /data

COPY --from=builder /build/bin/server ./bin/
COPY config/ ./config/

EXPOSE 8989 50052

ENTRYPOINT ["./bin/server", "-conf", "./config"]
