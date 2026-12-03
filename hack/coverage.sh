#!/usr/bin/env bash

# Runs every test suite, the local ones and the conformance ones, with
# coverage of every package of the dies, in any module, and merges their
# profiles into coverage.out, adding each block's counts, and reports the
# total. A suite's profile counts what it covers of every module's packages,
# not only its own module's. With MODULES (see selected_modules of
# hack/lib.sh), only the suites of those modules run, the conformance suites
# when it names ./conformance: CI runs its groups of modules in parallel, each
# uploading its own coverage.out, which Codecov merges.

set -o errexit
set -o nounset
set -o pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
source hack/lib.sh

find . -name 'cover*.out' -delete
COVERAGE=1 ./hack/test.sh
if selected ./conformance; then
    COVERAGE=1 ./hack/conformance.sh
fi

# merge: the mode line once, then each block, of its file, range and
# statements, with the counts of every profile added
find . -name 'cover*.out' -not -path ./coverage.out -print0 | xargs -0 cat |
    awk 'NR == 1 && /^mode:/ { print; next } /^mode:/ { next } { k = $1 " " $2; if (!(k in n)) order[++i] = k; n[k] += $3 } END { for (j = 1; j <= i; j++) print order[j], n[order[j]] }' > coverage.out
go tool cover -func=coverage.out | tail -n 1
