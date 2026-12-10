param([string]$Backend = '')
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
if (-not (Get-Command npm.cmd -ErrorAction SilentlyContinue)) { throw 'Instala Node.js LTS (https://nodejs.org/) y vuelve a ejecutar.' }
New-Item -ItemType Directory -Force build-bin | Out-Null
if ($Backend) {
    Copy-Item -LiteralPath $Backend -Destination 'build-bin/KaoruBackend.exe' -Force
} else {
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw 'Instala Go desde https://go.dev/dl/ o usa -Backend con el binario incluido en el parche.' }
    $env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags '-s -w' -o build-bin/KaoruBackend.exe .
    if ($LASTEXITCODE -ne 0) { throw 'Error al compilar el servicio local.' }
}
if (Test-Path package-lock.json) { npm.cmd ci --no-audit --no-fund } else { npm.cmd install --no-audit --no-fund }
if ($LASTEXITCODE -ne 0) { throw 'No se pudo instalar Electron y electron-builder. Comprueba Internet y Node.js.' }
$env:CSC_IDENTITY_AUTO_DISCOVERY = 'false'
npm.cmd run package:win
if ($LASTEXITCODE -ne 0) { throw 'Error al empaquetar Kaoru Video.' }
Write-Host 'Instalador listo: dist\KaoruVideo-Setup-1.1.0-x64.exe' -ForegroundColor Green
