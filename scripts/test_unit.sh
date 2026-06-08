#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

MIN_INTERNAL_COVERAGE="${MIN_INTERNAL_COVERAGE:-12}"

echo "== unit tests (race + short) =="
go test -race -short -count=1 ./...

echo "== internal coverage gate =="
go test -race -short ./internal/... -coverprofile=coverage.out -covermode=atomic -count=1

INTERNAL="$(go tool cover -func=coverage.out | awk '/^total:/ {gsub(/%/,"",$3); print $3}')"
echo "internal coverage: ${INTERNAL}%"

awk -v total="$INTERNAL" -v min="$MIN_INTERNAL_COVERAGE" 'BEGIN {
  if (total + 0 < min + 0) {
    printf "internal coverage %.1f%% below minimum %.1f%%\n", total, min > "/dev/stderr"
    exit 1
  }
}'

echo "== contract check =="
python3 scripts/contract_check.py

echo "all unit checks passed"
