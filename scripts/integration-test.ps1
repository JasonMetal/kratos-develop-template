# Kafka + RabbitMQ integration tests (Docker required)
param(
    [switch]$Http,
    [switch]$LeaveUp
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

$ComposeFile = "docker-compose.integration.yml"
if (-not (Test-Path $ComposeFile)) {
    $ComposeFile = "docker-compose.yml"
}

Write-Host "==> Starting infrastructure ($ComposeFile)..."
docker compose -f $ComposeFile up -d
if ($LASTEXITCODE -ne 0) { throw "docker compose failed — is Docker Desktop running?" }

Write-Host "==> Waiting for ports 9092 (Kafka/Redpanda) and 5672 (RabbitMQ)..."
$deadline = (Get-Date).AddMinutes(4)
$ready = $false
while ((Get-Date) -lt $deadline) {
    $k = Test-NetConnection -ComputerName 127.0.0.1 -Port 9092 -WarningAction SilentlyContinue
    $r = Test-NetConnection -ComputerName 127.0.0.1 -Port 5672 -WarningAction SilentlyContinue
    if ($k.TcpTestSucceeded -and $r.TcpTestSucceeded) {
        Start-Sleep -Seconds 5
        $ready = $true
        break
    }
    Start-Sleep -Seconds 3
}
if (-not $ready) {
    Write-Warning "Ports not ready in time; tests may skip. Check: docker compose -f $ComposeFile logs"
}

$env:INTEGRATION_CONF = Join-Path $Root "config\integration"
$env:INTEGRATION_WAIT = "1"

Write-Host "==> Running data-layer integration tests..."
go test -tags=integration -v -count=1 -timeout 10m ./test/integration/... -run "TestIntegrationConfig|TestKafka|TestRabbitMQ"
$dataCode = $LASTEXITCODE

$httpCode = 0
if ($Http) {
    Write-Host "==> Running in-process server HTTP integration tests..."
    go test -tags=integration -v -count=1 -timeout 10m ./cmd/server/... -run "TestIntegration_ServerHTTPRoutes"
    $httpCode = $LASTEXITCODE
    if ($httpCode -eq 0) {
        $env:INTEGRATION_HTTP = "1"
        Write-Host "==> Running external HTTP client tests (optional)..."
        go test -tags=integration -v -count=1 -timeout 5m ./test/integration/... -run "TestHTTP"
        if ($LASTEXITCODE -ne 0) { $httpCode = $LASTEXITCODE }
    }
}

if ($LeaveUp -or $env:INTEGRATION_LEAVE_UP -eq "1") {
    Write-Host "Containers left running (INTEGRATION_LEAVE_UP=1)."
} else {
    Write-Host "==> Stopping containers..."
    docker compose -f $ComposeFile down
}

if ($dataCode -ne 0 -or $httpCode -ne 0) { exit 1 }
Write-Host "All integration tests passed."
