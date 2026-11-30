#!/bin/sh
# The single verification entry point for people, agents and CI.
# Every step must pass; the first failure stops the script with a nonzero exit.
# Line and dependency budgets are checked by budget_test.go inside `go test`.
set -eu
cd "$(dirname "$0")/.."
git rev-parse --is-inside-work-tree >/dev/null

# Files Git tracks or would track are verification input; ignored scratch files never are.
unformatted=$(git ls-files -z --cached --others --exclude-standard -- '*.go' | xargs -0 -r gofmt -l)
if [ -n "$unformatted" ]; then
	printf 'gofmt needed:\n%s\n' "$unformatted" >&2
	exit 1
fi
go vet ./...
go test -race -count=1 ./...
