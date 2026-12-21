#!/usr/bin/env bash
# Runs the gate, then builds the AppLoad app folder for the tablet in
# build/inkboard, on Linux and macOS: the linux/arm64 binary, its manifest and
# its icon. The shared module is fetched beside this repository when missing
# (common.sh); the steps are its build-app.sh, the one every reMarkablePro
# app runs.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
common=$("$here/common.sh")
exec "$common/build-app.sh" "$here" inkboard
