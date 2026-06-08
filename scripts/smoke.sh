#!/usr/bin/env sh
set -eu

base="${BASE_URL:-http://localhost:18000}"
admin_user="${ADMIN_USER:-admin}"
admin_pass="${ADMIN_PASS:-minimall-admin}"

curl_json() {
  curl -sS -H 'Content-Type: application/json' "$@"
  echo
}

suffix="$(date +%s)"
user="smoke_${suffix}"
pass="pass123"

echo "== register =="
reg="$(curl -sS -X POST "$base/auth/register" -H 'Content-Type: application/json' -d "{\"username\":\"$user\",\"password\":\"$pass\",\"nickname\":\"Smoke\"}")"
token="$(printf '%s' "$reg" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
if [ -z "$token" ]; then
  echo "register failed: $reg" >&2
  exit 1
fi
auth_hdr="Authorization: Bearer $token"

echo "== storefront =="
curl_json "$base/storefront/home" | head -c 200
echo

echo "== admin login =="
admin_token="$(curl -sS -X POST "$base/admin/auth/login" -H 'Content-Type: application/json' -d "{\"username\":\"$admin_user\",\"password\":\"$admin_pass\"}" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
if [ -z "$admin_token" ]; then
  echo "admin login failed" >&2
  exit 1
fi
admin_hdr="Authorization: Bearer $admin_token"

pid="smoke_p_${suffix}"
curl_json -H "$admin_hdr" -X POST "$base/admin/publish-product" -d "{\"productID\":\"$pid\",\"name\":\"Smoke Product\",\"price\":19900,\"quantity\":10,\"enableFlash\":false}"

echo "== cart + order =="
curl_json -H "$auth_hdr" -X POST "$base/cart/items" -d "{\"productID\":\"$pid\",\"productName\":\"Smoke Product\",\"priceCents\":19900,\"quantity\":1}"
order_resp="$(curl -sS -H "$auth_hdr" -X POST "$base/orders" -H 'Content-Type: application/json' -H "Idempotency-Key: order-$suffix" -d "{\"items\":[{\"productID\":\"$pid\",\"quantity\":1}]}")"
order_id="$(printf '%s' "$order_resp" | sed -n 's/.*"orderID":"\([^"]*\)".*/\1/p')"
if [ -z "$order_id" ]; then
  order_id="$(printf '%s' "$order_resp" | sed -n 's/.*"orderId":"\([^"]*\)".*/\1/p')"
fi
echo "$order_resp"
if [ -z "$order_id" ]; then
  echo "order create failed" >&2
  exit 1
fi

echo "== list orders =="
curl_json -H "$auth_hdr" "$base/orders?page=1&pageSize=5"

echo "== pay =="
curl_json -H "$auth_hdr" -X POST "$base/payments/$order_id/pay"

echo "smoke ok: user=$user product=$pid order=$order_id"
