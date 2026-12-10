param(
    [string]$Repo = (Get-Location).Path,
    [switch]$SoloParche,
    [switch]$NoAbrirInstalador
)
$ErrorActionPreference = 'Stop'
$patch = Join-Path $PSScriptRoot 'kaoru-video-1.1.patch'
$backend = Join-Path $PSScriptRoot 'KaoruBackend.exe'
if (-not (Get-Command git -ErrorAction SilentlyContinue)) { throw 'Git is required.' }
$root = git -C $Repo rev-parse --show-toplevel
if ($LASTEXITCODE -ne 0 -or -not $root) { throw 'Run this script from the kaoru-video repository or pass -Repo.' }
Set-Location $root
if (-not (Test-Path 'web/player.js') -or -not (Test-Path 'go.mod')) { throw 'This is not the Kaoru Video repository.' }
# Do not overwrite local customizations. An already applied patch can be retried.
& git apply --check --whitespace=nowarn $patch 2>$null
if ($LASTEXITCODE -eq 0) {
    & git apply --whitespace=nowarn $patch
    if ($LASTEXITCODE -ne 0) { throw 'Patch could not be applied.' }
    Write-Host 'Patch applied. Existing git history and library data are untouched.' -ForegroundColor Green
} else {
    & git apply --reverse --check --whitespace=nowarn $patch 2>$null
    if ($LASTEXITCODE -ne 0) { throw 'Patch conflicts with current files. No changes were applied. Check git status and resolve before retrying.' }
    Write-Host 'Patch already applied; continuing.'
}
if ($SoloParche) { Write-Host 'Source updated. Commit and push to run GitHub Actions.'; return }
if (Get-Process -Name KaoruVideo,KaoruBackend -ErrorAction SilentlyContinue) {
    throw 'Close the old Kaoru Video (Salir de Kaoru) and any new instance, then rerun this script.'
}
if (-not (Get-Command npm.cmd -ErrorAction SilentlyContinue)) { throw 'Node.js LTS is needed to package locally. Install Node.js or rerun with -SoloParche and use GitHub Actions.' }
# Use Go when available, otherwise use the precompiled backend shipped in the patch.
if (Get-Command go -ErrorAction SilentlyContinue) { & (Join-Path $root 'scripts/build.ps1') }
else { & (Join-Path $root 'scripts/build.ps1') -Backend $backend }
$installer = Get-ChildItem -Path (Join-Path $root 'dist') -Filter 'KaoruVideo-Setup-1.1.0-x64.exe' -File | Select-Object -First 1
if (-not $installer) { throw 'Installer was not found. Inspect dist and the build output.' }
Write-Host ('Installer: ' + $installer.FullName) -ForegroundColor Green
if (-not $NoAbrirInstalador) { Start-Process -FilePath $installer.FullName }
