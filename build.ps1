# Runs the gate, then builds the AppLoad app folder for the tablet in
# build\dashboard: the linux/arm64 binary, its manifest and its icon. The
# steps are the shared module's build-app.ps1, the one every
# reMarkablePro app runs.
& (Join-Path $PSScriptRoot '..\reMarkablePro-common\build-app.ps1') -Root $PSScriptRoot -Name 'dashboard'
