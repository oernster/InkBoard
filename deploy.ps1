# Copies build\dashboard to the tablet's AppLoad folder over SSH. It never
# touches the settings file unless -SettingsFile names one to upload.
# Close the dashboard on the tablet first: a running binary cannot be
# replaced.
param(
    [Parameter(Mandatory)][string]$Tablet,
    [string]$SettingsFile
)
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

# Folders on the tablet (measured on a Paper Pro with AppLoad 0.6.0). The
# settings folder matches the app's own lookup: the user's config home plus
# the app name.
$appDir = '/home/root/xovi/exthome/appload/dashboard'
$settingsDir = '/home/root/.config/remarkablepro-display'
$build = Join-Path $PSScriptRoot 'build\dashboard'

if (-not (Test-Path (Join-Path $build 'dashboard'))) { throw 'Nothing built yet: run .\build.ps1 first.' }

ssh "root@$Tablet" "mkdir -p $appDir"
if ($LASTEXITCODE -ne 0) { throw "Cannot reach $Tablet over SSH." }
scp (Join-Path $build '*') "root@${Tablet}:$appDir/"
if ($LASTEXITCODE -ne 0) { throw 'Copying the app failed (is the dashboard still open on the tablet?).' }
ssh "root@$Tablet" "chmod +x $appDir/dashboard"
if ($LASTEXITCODE -ne 0) { throw 'Marking the binary executable failed.' }

if ($SettingsFile) {
    ssh "root@$Tablet" "mkdir -p $settingsDir"
    scp $SettingsFile "root@${Tablet}:$settingsDir/settings.json"
    if ($LASTEXITCODE -ne 0) { throw 'Copying the settings failed.' }
    Write-Host "Settings uploaded to $settingsDir/settings.json"
}
Write-Host "Deployed to $Tablet. Open AppLoad on the tablet and start Dashboard."
