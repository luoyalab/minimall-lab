#!/usr/bin/env python3
"""Sequential end-to-end probe for MiniMall HTTP APIs."""

from __future__ import annotations

import json
import os
import sys
import time
import urllib.error
import urllib.request

BASE = os.environ.get("BASE_URL", "http://localhost:18000").rstrip("/")
ADMIN_USER = os.environ.get("ADMIN_USER", "admin")
ADMIN_PASS = os.environ.get("ADMIN_PASS", "minimall-admin")
SUFFIX = os.environ.get("API_TEST_SUFFIX", str(int(time.time())))


class Runner:
    def __init__(self) -> None:
        self.results: list[tuple[str, str, int, bool, str]] = []
        self.ctx: dict[str, str] = {}
        self.user_token = ""
        self.admin_token = ""

    def record(self, method: str, path: str, status: int, note: str = "") -> None:
        ok = 200 <= status < 300
        self.results.append((method, path, status, ok, note))
        mark = "OK" if ok else "FAIL"
        line = f"[{mark}] {method:6} {path} -> {status}"
        if note:
            line += f"  ({note})"
        print(line)

    def call(
        self,
        method: str,
        path: str,
        *,
        token: str | None = None,
        body: dict | None = None,
        admin_key: bool = False,
        expect_ok: bool = True,
    ) -> tuple[int, dict | str]:
        headers = {"Content-Type": "application/json", "Accept": "application/json"}
        if token:
            headers["Authorization"] = f"Bearer {token}"
        if admin_key:
            headers["X-Admin-Key"] = os.environ.get("ADMIN_API_KEY", "minimall-admin-key")
        data = None if body is None else json.dumps(body).encode()
        req = urllib.request.Request(BASE + path, data=data, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=20) as resp:
                status = resp.status
                raw = resp.read().decode("utf-8", errors="replace")
        except urllib.error.HTTPError as e:
            status = e.code
            raw = e.read().decode("utf-8", errors="replace")
        except urllib.error.URLError as e:
            status = 0
            raw = str(e.reason)
        parsed: dict | str
        try:
            parsed = json.loads(raw) if raw else {}
        except json.JSONDecodeError:
            parsed = raw
        note = ""
        if not (200 <= status < 300) and isinstance(parsed, dict) and parsed.get("error"):
            note = str(parsed["error"])[:160]
        elif not (200 <= status < 300) and isinstance(parsed, str):
            note = parsed[:160]
        if expect_ok:
            self.record(method, path, status, note)
        return status, parsed


def main() -> int:
    r = Runner()
    s = SUFFIX
    r.ctx = {
        "userID": f"apitest-u-{s}",
        "productID": f"apitest-p-{s}",
        "spuID": f"apitest-spu-{s}",
        "skuID": f"apitest-sku-{s}",
        "categoryID": f"apitest-cat-{s}",
        "brandID": f"apitest-brand-{s}",
        "activityID": "",
        "orderID": "",
        "paymentID": "",
        "addressID": "",
        "reservationID": "",
        "ratingID": "",
    }

    # --- infra ---
    r.call("GET", "/healthz", expect_ok=True)
    r.call("GET", "/readyz", expect_ok=True)

    # --- auth ---
    st, data = r.call("POST", "/auth/register", body={
        "username": f"apitest_{s}", "password": "pass123", "nickname": "API Test",
    })
    if st == 200 and isinstance(data, dict):
        r.user_token = data.get("token", "")
        r.ctx["userID"] = data.get("userID") or data.get("userId") or r.ctx["userID"]

    if not r.user_token:
        st, data = r.call("POST", "/auth/login", body={
            "username": f"apitest_{s}", "password": "pass123",
        })
        if st == 200 and isinstance(data, dict):
            r.user_token = data.get("token", "")
            r.ctx["userID"] = data.get("userID") or data.get("userId") or r.ctx["userID"]

    if not r.user_token:
        st, data = r.call("POST", "/auth/login", body={
            "username": "demo", "password": "demo123",
        }, expect_ok=False)
        if st == 200 and isinstance(data, dict):
            r.user_token = data.get("token", "")
            r.ctx["userID"] = data.get("userID") or data.get("userId") or r.ctx["userID"]

    if not r.user_token:
        st, data = r.call("POST", "/auth/token", body={"userID": r.ctx["userID"]}, expect_ok=False)
        if st == 200 and isinstance(data, dict):
            r.user_token = data.get("token", "")

    st, data = r.call("POST", "/admin/auth/login", body={
        "username": ADMIN_USER, "password": ADMIN_PASS,
    })
    if st == 200:
        r.admin_token = data.get("token", "")

    # --- user ---
    r.call("POST", "/users", body={"userID": r.ctx["userID"], "nickname": "API Test User"})
    r.call("GET", f"/users/{r.ctx['userID']}")

    st, addr = r.call("POST", f"/users/{r.ctx['userID']}/addresses", token=r.user_token, body={
        "contactName": "Tester",
        "phone": "13800000000",
        "region": "ZJ HZ XH",
        "detail": "Test Street 1",
        "setDefault": True,
    })
    if st == 200:
        r.ctx["addressID"] = addr.get("addressID") or addr.get("addressId", "")

    r.call("GET", f"/users/{r.ctx['userID']}/addresses", token=r.user_token)

    # --- catalog ---
    r.call("POST", "/categories", body={"categoryID": r.ctx["categoryID"], "name": "API Cat"})
    r.call("GET", "/categories")
    r.call("POST", "/brands", body={"brandID": r.ctx["brandID"], "name": "API Brand"})
    r.call("GET", "/brands")
    r.call("POST", "/spus", body={
        "spuID": r.ctx["spuID"], "title": "API SPU",
        "categoryID": r.ctx["categoryID"], "brandID": r.ctx["brandID"],
    })
    r.call("GET", "/spus")
    r.call("GET", f"/spus/{r.ctx['spuID']}")
    r.call("POST", "/skus", body={
        "skuID": r.ctx["skuID"], "spuID": r.ctx["spuID"], "spec": "default", "price": 9900,
    })
    r.call("GET", f"/skus/{r.ctx['skuID']}")
    r.call("GET", f"/spus/{r.ctx['spuID']}/skus")
    r.call("PATCH", f"/skus/{r.ctx['skuID']}/status", body={"status": "OFF_SALE"})
    r.call("PATCH", f"/skus/{r.ctx['skuID']}/status", body={"status": "ON_SALE"})

    st, pub = r.call("POST", "/admin/publish-product", token=r.admin_token, body={
        "productID": r.ctx["productID"],
        "name": "API Product",
        "price": 9900,
        "quantity": 20,
        "enableFlash": True,
        "flashTitle": "API Flash",
    })
    if st == 200:
        r.ctx["activityID"] = pub.get("activityID") or pub.get("activityId", "")

    r.call("GET", "/storefront/home")
    r.call("GET", "/storefront/products?page=1&pageSize=10")
    r.call("GET", "/products")
    r.call("GET", f"/products/{r.ctx['productID']}")
    r.call("GET", f"/products/{r.ctx['productID']}/ratings")

    # --- inventory ---
    r.call("POST", "/inventory", admin_key=True, body={
        "productID": r.ctx["productID"], "quantity": 20,
    })
    r.call("GET", f"/inventory/{r.ctx['productID']}")

    # --- cart ---
    r.call("POST", "/cart/items", token=r.user_token, body={
        "productID": r.ctx["productID"], "quantity": 1,
    })
    r.call("GET", "/cart", token=r.user_token)
    r.call("PUT", f"/cart/items/{r.ctx['productID']}", token=r.user_token, body={"quantity": 2})
    r.call("DELETE", f"/cart/items/{r.ctx['productID']}", token=r.user_token)
    st, _ = r.call("DELETE", f"/cart/items/{r.ctx['productID']}", token=r.user_token, expect_ok=False)
    if st != 404:
        r.record("DELETE", f"/cart/items/{r.ctx['productID']} (missing)", st, "expected 404")
    r.call("POST", "/cart/items", token=r.user_token, body={
        "productID": r.ctx["productID"], "quantity": 1,
    })

    # --- flash sale admin ---
    now = int(time.time())
    st, act = r.call("POST", "/admin/flash-sales", token=r.admin_token, body={
        "title": "API Flash Manual",
        "startUnix": now + 60,
        "endUnix": now + 7200,
        "skus": [{
            "productId": r.ctx["productID"],
            "flashPriceCents": 8800,
            "totalQuota": 5,
            "limitPerUser": 1,
        }],
    })
    manual_activity = act.get("activityID") or act.get("activityId", "") if st == 200 else ""
    if manual_activity:
        r.call("POST", f"/admin/flash-sales/{manual_activity}/publish", token=r.admin_token)
        r.call("GET", f"/flash-sales/{manual_activity}")

    if r.ctx["activityID"]:
        r.call("GET", f"/flash-sales/{r.ctx['activityID']}")
        idem = f"apitest-flash-{s}"
        st, res = r.call("POST", f"/flash-sales/{r.ctx['activityID']}/reserve", token=r.user_token, body={
            "productId": r.ctx["productID"],
            "quantity": 1,
            "idempotencyKey": idem,
        })
        if st == 200 and isinstance(res, dict):
            r.ctx["reservationID"] = (
                res.get("reservationID") or res.get("reservationId")
                or (res.get("reservation") or {}).get("reservationID")
                or (res.get("reservation") or {}).get("reservationId")
                or ""
            )
        st2, res2 = r.call("POST", f"/flash-sales/{r.ctx['activityID']}/reserve", token=r.user_token, body={
            "productId": r.ctx["productID"],
            "quantity": 1,
            "idempotencyKey": idem,
        }, expect_ok=False)
        if st2 == 200 and isinstance(res2, dict):
            rid2 = res2.get("reservationID") or res2.get("reservationId", "")
            if r.ctx["reservationID"] and rid2 and rid2 != r.ctx["reservationID"]:
                r.record("POST", f"/flash-sales/{r.ctx['activityID']}/reserve (idem)", st2, "idempotent mismatch")
        if r.ctx["reservationID"]:
            r.call("GET", f"/flash-sales/{r.ctx['activityID']}")

    # --- order flow ---
    r.call("DELETE", "/cart", token=r.user_token)
    r.call("POST", "/cart/items", token=r.user_token, body={
        "productID": r.ctx["productID"], "quantity": 1,
    })
    time.sleep(1)
    st, order = r.call("POST", "/orders", token=r.user_token, body={
        "idempotencyKey": f"order-{int(time.time())}",
        "items": [{"productID": r.ctx["productID"], "quantity": 1}],
    })
    if st == 200:
        r.ctx["orderID"] = order.get("orderID") or order.get("orderId", "")
        pay = order.get("payment") or {}
        r.ctx["paymentID"] = pay.get("paymentID") or pay.get("paymentId", "")

    r.call("GET", "/orders", token=r.user_token)
    r.call("GET", f"/orders/{r.ctx['orderID']}", token=r.user_token)
    r.call("GET", "/me/overview", token=r.user_token)
    r.call("POST", f"/payments/{r.ctx['orderID']}/pay", token=r.user_token)
    time.sleep(2)
    if r.ctx["paymentID"]:
        r.call("GET", f"/payments/{r.ctx['paymentID']}", token=r.user_token)

    rating = {}
    for _ in range(10):
        st, rating = r.call("POST", f"/orders/{r.ctx['orderID']}/ratings", token=r.user_token, body={
            "productID": r.ctx["productID"], "stars": 5, "content": "good",
        }, expect_ok=False)
        if st == 200:
            break
        time.sleep(1)
    else:
        r.record("POST", f"/orders/{r.ctx['orderID']}/ratings", st, "read model not synced")
    if st == 200:
        r.ctx["ratingID"] = rating.get("ratingID") or rating.get("ratingId", "")

    if r.ctx["ratingID"]:
        r.call("POST", f"/ratings/{r.ctx['ratingID']}/replies", token=r.user_token, body={
            "content": "thanks",
        })
        r.call("GET", f"/ratings/{r.ctx['ratingID']}/replies")

    st, upload = r.call("POST", f"/products/{r.ctx['productID']}/image/upload-url", token=r.user_token, body={
        "contentType": "image/png",
    })
    if st == 200:
        key = upload.get("objectKey") or upload.get("object_key", "")
        if key:
            r.call("POST", f"/products/{r.ctx['productID']}/image/confirm", token=r.user_token, body={
                "objectKey": key,
            })

    # --- admin analytics (pause to avoid gateway rate limit burst) ---
    time.sleep(1)
    r.call("GET", "/admin/overview", token=r.admin_token)
    r.call("GET", "/admin/orders", token=r.admin_token)
    r.call("GET", "/admin/stats/daily", token=r.admin_token)
    r.call("GET", "/admin/products/sales", token=r.admin_token)
    r.call("GET", "/admin/cdc/status", token=r.admin_token)

    if r.ctx["addressID"]:
        r.call("POST", f"/users/{r.ctx['userID']}/addresses/{r.ctx['addressID']}/default", token=r.user_token)
        r.call("DELETE", f"/users/{r.ctx['userID']}/addresses/{r.ctx['addressID']}", token=r.user_token)

    passed = sum(1 for *_, ok, _ in r.results if ok)
    failed = [x for x in r.results if not x[3]]
    print(f"\nAPI full test: {passed} passed, {len(failed)} failed (base={BASE})")
    if failed:
        print("\nFailed:")
        for method, path, status, _, note in failed:
            print(f"  {method} {path} -> {status} {note}")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
