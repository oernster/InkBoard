# Runs the gate, then builds the AppLoad app folder for the tablet in
# build\dashboard: the linux/arm64 binary, its manifest and its icon.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

& .\test.ps1
if ($LASTEXITCODE -ne 0) { throw 'The gate failed; nothing was built.' }

$version = (Get-Content VERSION -Raw).Trim()
$out = Join-Path $PSScriptRoot 'build\dashboard'
if (Test-Path $out) { Remove-Item $out -Recurse -Force }
New-Item -ItemType Directory -Force $out | Out-Null

Write-Host "== building $version for linux/arm64"
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'
try {
    go build -trimpath -ldflags "-s -w -X main.version=$version" -o (Join-Path $out 'dashboard') ./cmd/dashboard
    if ($LASTEXITCODE -ne 0) { throw 'go build failed' }
} finally {
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
}

Write-Host '== drawing the icon'
go run ./cmd/genicon (Join-Path $out 'icon.png')
if ($LASTEXITCODE -ne 0) { throw 'genicon failed' }

Write-Host '== writing the manifest'
$manifest = Get-Content appload\external.manifest.json -Raw | ConvertFrom-Json
$manifest | Add-Member -NotePropertyName version -NotePropertyValue $version
$manifest | ConvertTo-Json | Set-Content (Join-Path $out 'external.manifest.json')

Get-ChildItem $out | Select-Object Name, Length | Format-Table -AutoSize
Write-Host "Built $version in $out"
