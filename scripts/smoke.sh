#!/usr/bin/env sh
set -eu

base="${BASE_URL:-http://localhost:18000}"
admin_key="${ADMIN_KEY:-minimall-admin-key}"

curl_json() {
  curl -sS -H 'Content-Type: application/json' "$@"
  echo
}

token="$(curl -sS -X POST "$base/auth/token" -H 'Content-Type: application/json' -d '{"userID":"u1"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
if [ -z "$token" ]; then
  echo "failed to obtain JWT from $base/auth/token" >&2
  exit 1
fi
auth_hdr="Authorization: Bearer $token"

curl_json -X POST "$base/users" -d '{"userID":"u1","nickname":"Alice"}'
curl_json -X POST "$base/users" -d '{"userID":"u2","nickname":"Bob"}'
curl_json -X POST "$base/products" -d '{"productID":"p1","name":"Keyboard","price":19900}'
curl_json -X POST "$base/inventory" -d '{"productID":"p1","quantity":10}'
curl_json -H "$auth_hdr" -X POST "$base/orders" -d '{"userID":"u1","items":[{"productID":"p1","quantity":2}]}'

echo "Use the returned orderID, then run:"
echo "curl -H \"$auth_hdr\" -X POST $base/payments/{orderID}/pay"
echo "Then check:"
echo "curl -H \"X-Admin-Key: $admin_key\" $base/admin/overview"
echo "curl -H \"X-Admin-Key: $admin_key\" \"$base/admin/orders?pageSize=5\""
echo "curl -H \"X-Admin-Key: $admin_key\" \"$base/admin/stats/daily\""
