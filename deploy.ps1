# Copies build\dashboard to the tablet's AppLoad folder over SSH; uploads a
# settings file only when -SettingsFile names one. Close the dashboard on
# the tablet first. The steps are the shared module's deploy-app.ps1.
param(
    [Parameter(Mandatory)][string]$Tablet,
    [string]$SettingsFile
)
& (Join-Path (& (Join-Path $PSScriptRoot 'common.ps1')) 'deploy-app.ps1') -Root $PSScriptRoot -Name 'dashboard' -ConfigName 'remarkablepro-display' -Tablet $Tablet -SettingsFile $SettingsFile
