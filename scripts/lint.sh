#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if [ "${MINIMALL_USE_LOCAL_GOLANGCI_LINT:-}" = "1" ] && command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run ./...
else
  go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run ./...
fi
