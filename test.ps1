# The gate: the shared module's gate.ps1 run over this tree (formatting, vet
# on both targets, staticcheck, the whole suite and the coverage floor on
# domain and application). Exit code 0 means every step passed. build.ps1
# runs this first and stops on failure.
& (Join-Path (& (Join-Path $PSScriptRoot 'common.ps1')) 'gate.ps1') -Root $PSScriptRoot -Format 'cmd', 'internal', 'tests' -Floored './internal/domain/...', './internal/application/...' -Name 'remarkablepro-display'
exit $LASTEXITCODE
