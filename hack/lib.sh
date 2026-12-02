# Shared by the hack scripts, which source it from the repository's root.

# The released modules, by their directory, each tagged at the same version:
# the core at vX, the others at <dir>/vX.
RELEASED_DIRS=(. apis client)
RELEASED_PATHS=(reconciler.io/dies/v2 reconciler.io/dies/apis/v2 reconciler.io/dies/client/v2)

# modules lists the directories of the workspace's modules, as go.work uses
# them, released or not.
modules() {
    go work edit -json | sed -n 's/^[[:space:]]*"DiskPath": "\(.*\)",\{0,1\}$/\1/p'
}

# tag_prefix returns the prefix of a released module's tags, by its
# directory: none for the core.
tag_prefix() {
    if [ "$1" = "." ]; then echo ""; else echo "$1/"; fi
}

# k8s_minor returns the minor of the Kubernetes API the generated dies are of,
# as apis/go.mod requires k8s.io/api: 37 of v0.37.0.
k8s_minor() {
    (cd apis && go mod edit -json) | sed -n '/"Path": "k8s.io\/api"/{n;s/.*"v0\.\([0-9]*\)\..*/\1/p;}'
}

# required returns the version a module, by its directory, requires of
# another, by its path, or nothing.
required() {
    (cd "$1" && go mod edit -json) | tr -d ' \n\t' | grep -o "{\"Path\":\"$2\",\"Version\":\"[^\"]*\"" | sed 's/.*"Version":"\(.*\)"/\1/' || true
}

# replaces reports whether a module, by its directory, replaces another, by
# its path.
replaces() {
    (cd "$1" && go mod edit -json) | tr -d ' \n\t' | grep -q "\"Old\":{\"Path\":\"$2\"}"
}

# cover_flags are the flags of go test that write a coverage profile,
# cover.out, of every package of the dies, in any module of the workspace,
# when COVERAGE=1; atomic, so that profiles merge by adding their counts.
cover_flags() {
    if [ "${COVERAGE:-}" = 1 ]; then
        echo "-covermode=atomic -coverpkg=reconciler.io/dies/... -coverprofile=${1:-cover.out}"
    fi
}

# released reports whether a module, by its directory, is released.
released() {
    local dir=${1#./}
    for r in "${RELEASED_DIRS[@]}"; do
        if [ "${dir:-.}" = "$r" ]; then
            return 0
        fi
    done
    return 1
}
