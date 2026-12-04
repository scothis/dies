#!/usr/bin/env bash

# Generates the dies and tidies every module, as CI checks they are; then
# hack/verify-versions.sh, hack/lint.sh and hack/test.sh check them.

set -o errexit
set -o nounset
set -o pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
source hack/lib.sh

(cd apis && go generate ./...)
(cd examples && go generate ./...)
# the course's dies and each lesson's solution's, then each lesson's tests,
# copied to its solution, which tests them
(cd tutorials && go generate . && go run ./tutor sync)
# each module tidied on its own, of its own requirements: go work sync would
# raise the released modules' to those of the unreleased ones, such as the
# examples' controller-runtime's
for dir in $(modules); do
    (cd "$dir" && GOWORK=off go mod tidy)
done
