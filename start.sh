#!/bin/sh
set -eu

checkout=$(CDPATH='' cd -P "$(dirname "$0")" && pwd)
command=${0##*/}
command=${command%.sh}
launcher="$checkout/bin/.quickstart-cli"

if [ ! -x "$launcher" ]; then
    case "$command" in
        stop|uninstall) printf '%s\n' 'No checkout installation found.'; exit 0 ;;
    esac
    printf '%s\n' 'Run ./quickstart.sh to build and set up the checkout.' >&2
    exit 1
fi

binary=$(readlink "$launcher")
exec "$checkout/bin/$binary" "$command" "$@"
