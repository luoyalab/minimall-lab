#!/usr/bin/env sh
set -eu

base="${BASE_URL:-http://localhost:18000}"
admin_user="${ADMIN_USER:-admin}"
admin_pass="${ADMIN_PASS:-minimall-admin}"
suffix="${CONTRACT_SUFFIX:-contract}"

echo "[contract] user token"
TOKEN_RESP="$(curl -sS -X POST "$base/auth/token" -H 'Content-Type: application/json' -d "{\"userID\":\"${suffix}-u1\"}")"
TOKEN="$(echo "$TOKEN_RESP" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
if [ -z "$TOKEN" ]; then
  echo "contract smoke failed: token missing" >&2
  exit 1
fi
AUTH="Authorization: Bearer $TOKEN"

echo "[contract] admin login + publish product"
ADMIN_TOKEN="$(curl -sS -X POST "$base/admin/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$admin_user\",\"password\":\"$admin_pass\"}" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
if [ -z "$ADMIN_TOKEN" ]; then
  echo "contract smoke failed: admin token missing" >&2
  exit 1
fi
ADMIN_AUTH="Authorization: Bearer $ADMIN_TOKEN"
PID="${suffix}-p1"
curl -sS -X POST "$base/admin/publish-product" -H "$ADMIN_AUTH" -H 'Content-Type: application/json' \
  -d "{\"productID\":\"$PID\",\"name\":\"Contract Product\",\"price\":100,\"quantity\":5,\"enableFlash\":false}" >/dev/null

echo "[contract] create user (idempotent)"
curl -sS -X POST "$base/users" -H 'Content-Type: application/json' -d "{\"userID\":\"${suffix}-u1\",\"nickname\":\"Contract\"}" >/dev/null || true

echo "[contract] create order"
ORDER_RESP="$(curl -sS -X POST "$base/orders" -H "$AUTH" -H 'Content-Type: application/json' -H "Idempotency-Key: order-${suffix}" -d "{\"userID\":\"${suffix}-u1\",\"items\":[{\"productID\":\"$PID\",\"quantity\":1}]}")"
ORDER_ID="$(echo "$ORDER_RESP" | sed -n 's/.*"orderID":"\([^"]*\)".*/\1/p')"
if [ -z "$ORDER_ID" ]; then
  ORDER_ID="$(echo "$ORDER_RESP" | sed -n 's/.*"orderId":"\([^"]*\)".*/\1/p')"
fi
if [ -z "$ORDER_ID" ]; then
  echo "contract smoke failed: orderID missing: $ORDER_RESP" >&2
  exit 1
fi

echo "[contract] fetch order"
curl -sS "$base/orders/$ORDER_ID" -H "$AUTH" >/dev/null

echo "[contract] pay order"
curl -sS -X POST "$base/payments/$ORDER_ID/pay" -H "$AUTH" >/dev/null

echo "contract smoke passed"
