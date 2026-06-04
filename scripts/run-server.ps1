# Start HTTP+gRPC server from project root.
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

if (-not (Test-Path "bin\server")) {
    Write-Host "Building server..."
    go build -o bin/server -ldflags "-X main.Name=kratos-develop-template" ./cmd/server/
}

Write-Host "Starting server on http://0.0.0.0:8989 (config: ./config)"
& ".\bin\server" -conf=./config
