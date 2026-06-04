# Generate config/certs for auth/RSA (matches .gitignore *.pem)
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root
go run ./scripts/gencerts/
