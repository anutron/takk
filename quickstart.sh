#!/bin/sh
set -eu

if ! command -v go >/dev/null 2>&1; then
    printf '%s\n' 'Go is required. Install Go from https://go.dev/dl/, then rerun ./quickstart.sh.' >&2
    exit 1
fi

checkout=$(CDPATH='' cd -P "$(dirname "$0")" && pwd)
binary=$(
    cd "$checkout"
    version=$(go run ./cmd/takk --version)
    name=${version%% *}
    mkdir -p bin
    staging=$(mktemp -d bin/.quickstart.XXXXXX)
    trap 'rm -f "$staging/build" "$staging/launcher"; rmdir "$staging"' 0
    go build -o "$staging/build" ./cmd/takk
    mv -f "$staging/build" "bin/$name"
    ln -s "$name" "$staging/launcher"
    mv -f "$staging/launcher" bin/.quickstart-cli
    printf '%s\n' "$checkout/bin/$name"
)
exec "$binary" quickstart --offer-service "$@"
