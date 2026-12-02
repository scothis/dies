#!/usr/bin/env bash

# Lints every module of the workspace with golangci-lint, with the linters it
# enables by default, as users' codebases run it: .golangci.yaml lints
# generated code too. It uses the golangci-lint on PATH if it's the version
# below, as CI installs it, or else installs that version once into bin/.

set -o errexit
set -o nounset
set -o pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
source hack/lib.sh

# the version of golangci-lint, which CI reads from here
GOLANGCI_LINT_VERSION=v2.15.0

lint=golangci-lint
if ! command -v "$lint" > /dev/null || [ "v$("$lint" version --short 2> /dev/null)" != "$GOLANGCI_LINT_VERSION" ]; then
    lint="$PWD/bin/golangci-lint-$GOLANGCI_LINT_VERSION"
    if [ ! -x "$lint" ]; then
        echo "installing golangci-lint $GOLANGCI_LINT_VERSION into bin/"
        GOBIN="$PWD/bin" GOWORK=off go install "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$GOLANGCI_LINT_VERSION"
        mv "$PWD/bin/golangci-lint" "$lint"
    fi
fi

for dir in $(modules); do
    echo "== $dir"
    (cd "$dir" && "$lint" run ./...)
done
