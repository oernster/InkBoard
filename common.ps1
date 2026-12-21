# Makes sure the shared module, reMarkablePro-common, sits beside this
# repository, cloning it when it is missing; it answers its path. The URL
# comes from this repository's own origin remote with the repository name
# swapped, so it follows wherever this copy was cloned from. A checkout
# already there is left as it is; pull it yourself to update it.
#
# This file is the same in every reMarkablePro app: it runs before the
# shared module exists, so it cannot live there. -Check prints the URL and
# asks the remote whether it exists, without cloning.
param([switch]$Check)
$ErrorActionPreference = 'Stop'

$name = 'reMarkablePro-common'
$dir = Join-Path (Split-Path $PSScriptRoot -Parent) $name

$origin = git -C $PSScriptRoot remote get-url origin
if ($LASTEXITCODE -ne 0 -or -not $origin) { throw 'This repository has no origin remote to find the shared module from.' }
$cut = [Math]::Max($origin.LastIndexOf('/'), $origin.LastIndexOf(':'))
$url = $origin.Substring(0, $cut + 1) + "$name.git"

if ($Check) {
    Write-Output $url
    git ls-remote $url HEAD | Out-Null
    exit $LASTEXITCODE
}
if (-not (Test-Path (Join-Path $dir 'go.mod'))) {
    Write-Host "Fetching the shared module from $url into $dir"
    git clone $url $dir | Out-Host
    if ($LASTEXITCODE -ne 0) { throw "Cloning $url failed." }
}
$dir
