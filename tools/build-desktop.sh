#!/bin/sh
set -eu

project=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
mode=${1:-}
case "$mode" in
    release|debug|package) shift ;;
    *)
        printf '%s\n' 'Usage: tools/build-desktop.sh release|debug|package [tan options]' >&2
        exit 2
        ;;
esac

case "$mode" in
    release) set -- build "$@" ;;
    debug) set -- build -debug "$@" ;;
    package) set -- package "$@" ;;
esac

command=$1
shift
if [ -n "${TAN:-}" ]; then
    exec "$TAN" "$command" -C "$project" "$@"
fi
exec go run github.com/tangoui/tango/cmd/tan@v0.5.2-0.20261205050239-37b06f49639a "$command" -C "$project" "$@"
