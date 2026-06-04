# Windows code generation script (make is not required).
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

Write-Host "==> conf proto"
protoc "-I." "-Ithird_party" --go_out=paths=source_relative:. internal/conf/conf.proto

Write-Host "==> api proto"
protoc "-I." "-Ithird_party" --go_out=paths=source_relative:. --go-http_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. `
    api/hello/v1/hello.proto api/kafka/v1/kafka.proto api/rabbitmq/v1/rabbitmq.proto api/auth/v1/auth.proto api/rsa/v1/rsa.proto

Write-Host "==> wire server"
Push-Location cmd/server
wire
Pop-Location

Write-Host "==> wire task"
Push-Location cmd/task
wire
Pop-Location

if (Get-Command protoc-gen-openapi -ErrorAction SilentlyContinue) {
    Write-Host "==> openapi"
    New-Item -ItemType Directory -Force -Path openapi | Out-Null
    protoc "-I." "-Ithird_party" `
        --openapi_out=fq_schema_naming=true,default_response=false:./openapi `
        api/hello/v1/hello.proto api/kafka/v1/kafka.proto api/rabbitmq/v1/rabbitmq.proto api/auth/v1/auth.proto api/rsa/v1/rsa.proto
} else {
    Write-Host "skip openapi (install: go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest)"
}

Write-Host "Done. Build: go build -o bin/server ./cmd/server/"
