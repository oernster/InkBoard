#!/usr/bin/env bash
# The gate on Linux and macOS: the shared module's gate.sh run over this tree
# (formatting, vet on both targets, staticcheck, the whole suite and the
# coverage floor on domain and application). Exit code 0 means every step
# passed. build.sh runs this first and stops on failure.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
common=$("$here/common.sh")
exec "$common/gate.sh" "$here" inkboard cmd internal tests -- ./internal/domain/... ./internal/application/...
