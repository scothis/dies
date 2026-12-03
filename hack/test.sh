#!/usr/bin/env bash

# Runs the local test suites: of every module of the workspace but
# conformance, or of those of MODULES (see selected_modules of hack/lib.sh),
# the client's with the race detector. With COVERAGE=1, each module's tests
# write cover.out, of every package of the dies they cover, wherever it is.
# hack/conformance.sh runs the conformance suites, and hack/check.sh checks
# the modules are tidy and build on their own.

set -o errexit
set -o nounset
set -o pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
source hack/lib.sh

for dir in $(selected_modules); do
    if [ "$dir" = "./conformance" ]; then
        continue
    fi
    echo "== $dir"
    (
        cd "$dir"
        flags=("${TEST_FLAGS[@]}")
        if [ "$dir" = "./client" ]; then
            flags+=(-race)
        fi
        # shellcheck disable=SC2207
        flags+=($(cover_flags))
        go test "${flags[@]}" ./...
    )
done
