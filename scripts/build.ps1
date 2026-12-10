$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw 'Instala Go desde https://go.dev/dl/ y vuelve a ejecutar.' }
New-Item -ItemType Directory -Force dist | Out-Null
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go build -trimpath -ldflags '-H=windowsgui -s -w' -o dist/KaoruVideo.exe .
if ($LASTEXITCODE -ne 0) { throw 'Error al compilar' }
Write-Host 'Listo: dist\KaoruVideo.exe'
