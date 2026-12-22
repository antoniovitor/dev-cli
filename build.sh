#!/usr/bin/env bash
set -euo pipefail

if (( $# )); then
  echo 'Usage: ./build.sh'
  [[ $# == 1 && ( $1 == --help || $1 == -h ) ]] && exit 0
  exit 2
fi

cd -- "$(dirname -- "${BASH_SOURCE[0]}")"
if ! command -v go >/dev/null; then
  echo 'build.sh: Install Go 1.24 or newer to build dev.' >&2
  exit 1
fi
if [[ $(go env CGO_ENABLED) != 1 ]]; then
  echo 'build.sh: SQLite requires CGO_ENABLED=1 and a C compiler.' >&2
  exit 1
fi

mkdir -p bin
go build -mod=readonly -o bin/dev .
printf 'Built %s/bin/dev\n' "$PWD"
