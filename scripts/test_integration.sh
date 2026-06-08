#!/usr/bin/env sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
BASE_URL="${BASE_URL:-http://localhost:18000}"

echo "== Go integration (testcontainers MySQL) =="
go test -tags=integration -race -count=1 -timeout=15m ./test/integration/...

echo "== wait for gateway =="
for i in $(seq 1 60); do
  if curl -sf "$BASE_URL/healthz" >/dev/null; then
    break
  fi
  if [ "$i" -eq 60 ]; then
    echo "gateway not ready at $BASE_URL" >&2
    exit 1
  fi
  sleep 2
done

echo "== smoke =="
sh scripts/smoke.sh

echo "== contract smoke =="
sh scripts/contract_smoke.sh

echo "== api full test (E2E) =="
python3 scripts/api_full_test.py

echo "== business flow test (E2E) =="
python3 scripts/business_flow_test.py

echo "== Go E2E smoke =="
BASE_URL="$BASE_URL" go test -tags=e2e -count=1 -timeout=5m ./test/e2e/...

echo "integration tests passed"
