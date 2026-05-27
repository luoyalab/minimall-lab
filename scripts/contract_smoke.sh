#!/usr/bin/env sh
set -eu

base="${BASE_URL:-http://localhost:18000}"

echo "[contract] auth token"
TOKEN_RESP="$(curl -sS -X POST "$base/auth/token" -H 'Content-Type: application/json' -d '{"userID":"contract-u1"}')"
TOKEN="$(echo "$TOKEN_RESP" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
if [ -z "$TOKEN" ]; then
  echo "contract smoke failed: token missing" >&2
  exit 1
fi

AUTH="Authorization: Bearer $TOKEN"

echo "[contract] create user/product/inventory"
curl -sS -X POST "$base/users" -H 'Content-Type: application/json' -d '{"userID":"contract-u1","nickname":"Contract"}' >/dev/null
curl -sS -X POST "$base/products" -H 'Content-Type: application/json' -d '{"productID":"contract-p1","name":"Contract Product","price":100}' >/dev/null
curl -sS -X POST "$base/inventory" -H 'Content-Type: application/json' -d '{"productID":"contract-p1","quantity":5}' >/dev/null

echo "[contract] create order"
ORDER_RESP="$(curl -sS -X POST "$base/orders" -H "$AUTH" -H 'Content-Type: application/json' -d '{"userID":"contract-u1","items":[{"productID":"contract-p1","quantity":1}]}')"
ORDER_ID="$(echo "$ORDER_RESP" | sed -n 's/.*"order_id":"\([^"]*\)".*/\1/p')"
if [ -z "$ORDER_ID" ]; then
  echo "contract smoke failed: order_id missing" >&2
  exit 1
fi

echo "[contract] fetch order"
curl -sS "$base/orders/$ORDER_ID" -H "$AUTH" >/dev/null

echo "[contract] pay order"
curl -sS -X POST "$base/payments/$ORDER_ID/pay" -H "$AUTH" >/dev/null

echo "contract smoke passed"
