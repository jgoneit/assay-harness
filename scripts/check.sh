#!/bin/sh
# The single verification entry point for people, agents and CI.
# Every step must pass; the first failure stops the script with a nonzero exit.
# Formatting and the line and dependency budgets are checked by budget_test.go inside go test.
set -eu
unset CDPATH # every cd below goes where it says
cd "$(dirname -- "$0")/.."
go vet ./...
go test -race -count=1 ./...
