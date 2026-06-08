#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

BUF_VERSION="${BUF_VERSION:-v1.50.0}"
BUF="go run github.com/bufbuild/buf/cmd/buf@${BUF_VERSION}"
AGAINST="${PROTO_BREAKING_AGAINST:-HEAD~1}"

echo "== proto lint =="
$BUF lint protocol/proto

if git rev-parse --verify "$AGAINST" >/dev/null 2>&1; then
  echo "== proto breaking check =="
  $BUF breaking protocol/proto --against ".git#ref=${AGAINST},subdir=protocol/proto"
else
  echo "skip breaking check: ${AGAINST} is not available"
fi

echo "== regenerate protobuf =="
go run github.com/magefile/mage proto

if ! git diff --exit-code -- protocol/gen/go/pb >/dev/null; then
  echo "generated protobuf code is stale; run: go run github.com/magefile/mage proto" >&2
  git diff -- protocol/gen/go/pb >&2
  exit 1
fi

echo "proto checks passed"
