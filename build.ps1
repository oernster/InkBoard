# Runs the gate, then builds the AppLoad app folder for the tablet in
# build\dashboard: the linux/arm64 binary, its manifest and its icon. The
# shared module is fetched beside this repository when missing
# (common.ps1); the steps are its build-app.ps1, the one every
# reMarkablePro app runs.
& (Join-Path (& (Join-Path $PSScriptRoot 'common.ps1')) 'build-app.ps1') -Root $PSScriptRoot -Name 'dashboard'
