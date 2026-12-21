#!/usr/bin/env bash
# Makes sure the shared module, reMarkablePro-common, sits beside this
# repository, cloning it when it is missing; it prints its path. The same job
# as common.ps1, for Linux and macOS. The URL comes from this repository's
# own origin remote with the repository name swapped, so it follows wherever
# this copy was cloned from. A checkout already there is left as it is; pull
# it yourself to update it.
#
# This file is the same in every reMarkablePro app: it runs before the shared
# module exists, so it cannot live there. --check prints the URL and asks the
# remote whether it exists, without cloning.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
name=reMarkablePro-common
dir="$(dirname "$here")/$name"

origin=$(git -C "$here" remote get-url origin) || { echo 'This repository has no origin remote to find the shared module from.' >&2; exit 1; }
# Cut at the last / or : so both https and ssh remotes work.
base=$(printf '%s' "$origin" | sed 's#[^/:]*$##')
url="$base$name.git"

if [ "${1:-}" = "--check" ]; then
    echo "$url"
    git ls-remote "$url" HEAD > /dev/null
    exit $?
fi
if [ ! -f "$dir/go.mod" ]; then
    echo "Fetching the shared module from $url into $dir" >&2
    git clone "$url" "$dir" >&2 || { echo "Cloning $url failed." >&2; exit 1; }
fi
echo "$dir"
