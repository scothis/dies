#!/usr/bin/env bash

# Runs the local test suites: every module of the workspace but conformance,
# the client's with the race detector. Every module, conformance's included,
# is checked to be tidy, and each released module to build on its own,
# without the workspace, as its published go.mod says, which consumers build
# by. An unreleased module is only ever built in the workspace, and built on
# its own it would compile its dependencies again, of other versions than
# the workspace's, for nothing. With COVERAGE=1, each module's tests
# write cover.out, of every package of the dies they cover, wherever it is.
# hack/conformance.sh runs the conformance suites.

set -o errexit
set -o nounset
set -o pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
source hack/lib.sh

for dir in $(modules); do
    echo "== $dir"
    (
        cd "$dir"
        GOWORK=off go mod tidy -diff
        if released "$dir"; then
            GOWORK=off go build ./...
        fi
        go vet ./...
        if [ "$dir" = "./conformance" ]; then
            exit 0
        fi
        flags=()
        if [ "$dir" = "./client" ]; then
            flags+=(-race)
        fi
        # shellcheck disable=SC2207
        flags+=($(cover_flags))
        go test "${flags[@]}" ./...
    )
done
