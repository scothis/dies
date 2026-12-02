#!/usr/bin/env bash

# Lints every module of the workspace with golangci-lint, with the linters it
# enables by default, as users' codebases run it: .golangci.yaml lints
# generated code too.

set -o errexit
set -o nounset
set -o pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
source hack/lib.sh

GOLANGCI_LINT="go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0"

for dir in $(modules); do
    echo "== $dir"
    (cd "$dir" && $GOLANGCI_LINT run ./...)
done
