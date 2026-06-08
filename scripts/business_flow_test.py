#!/usr/bin/env python3
"""End-to-end business flow: publish product, flash sale, cart, order, payment."""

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
SUFFIX = os.environ.get("BUSINESS_FLOW_SUFFIX", str(int(time.time())))


class Flow:
    def __init__(self) -> None:
        self.user_token = ""
        self.admin_token = ""
        self.user_id = ""
        self.product_id = f"flow-p-{SUFFIX}"
        self.activity_id = ""
        self.reservation_id = ""
        self.order_id = ""
        self.payment_id = ""

    def call(
        self,
        method: str,
        path: str,
        *,
        body: dict | None = None,
        token: str = "",
        headers: dict[str, str] | None = None,
        ok: tuple[int, ...] = (200,),
    ) -> dict:
        req_headers = {"Accept": "application/json", "Content-Type": "application/json"}
        if token:
            req_headers["Authorization"] = f"Bearer {token}"
        if headers:
            req_headers.update(headers)
        data = None if body is None else json.dumps(body).encode()
        req = urllib.request.Request(BASE + path, data=data, headers=req_headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=20) as resp:
                status = resp.status
                raw = resp.read().decode("utf-8", errors="replace")
        except urllib.error.HTTPError as exc:
            status = exc.code
            raw = exc.read().decode("utf-8", errors="replace")
        except urllib.error.URLError as exc:
            raise AssertionError(f"{method} {path} failed to connect: {exc.reason}") from exc
        try:
            payload = json.loads(raw) if raw else {}
        except json.JSONDecodeError:
            payload = {"raw": raw}
        if status not in ok:
            raise AssertionError(f"{method} {path} -> {status}: {payload}")
        print(f"[OK] {method:6} {path} -> {status}")
        return payload

    def wait_ready(self) -> None:
        deadline = time.time() + 180
        last_error = ""
        while time.time() < deadline:
            try:
                self.call("GET", "/healthz")
                self.call("GET", "/readyz")
                return
            except AssertionError as exc:
                last_error = str(exc)
                time.sleep(2)
        raise AssertionError(f"gateway not ready at {BASE}: {last_error}")

    def login(self) -> None:
        self.admin_token = self.call("POST", "/admin/auth/login", body={
            "username": ADMIN_USER,
            "password": ADMIN_PASS,
        }).get("token", "")
        if not self.admin_token:
            raise AssertionError("admin token is empty")

        username = f"flow_{SUFFIX}"
        password = "pass123"
        payload = self.call("POST", "/auth/register", body={
            "username": username,
            "password": password,
            "nickname": "Business Flow",
        }, ok=(200, 409))
        if "token" not in payload:
            payload = self.call("POST", "/auth/login", body={
                "username": username,
                "password": password,
            })
        self.user_token = payload.get("token", "")
        self.user_id = payload.get("userID") or payload.get("userId") or ""
        if not self.user_token or not self.user_id:
            raise AssertionError(f"user login failed: {payload}")

    def publish_product_with_flash_sale(self) -> None:
        now = int(time.time())
        payload = self.call("POST", "/admin/publish-product", token=self.admin_token, body={
            "productID": self.product_id,
            "name": f"Flow Product {SUFFIX}",
            "price": 9900,
            "quantity": 20,
            "enableFlash": True,
            "flashTitle": f"Flow Flash {SUFFIX}",
            "flashPriceCents": 8800,
            "totalQuota": 5,
            "limitPerUser": 1,
            "startUnix": now,
            "durationSec": 3600,
        })
        self.activity_id = payload.get("activityID") or payload.get("activityId") or ""
        if not self.activity_id:
            raise AssertionError(f"flash activity id is empty: {payload}")
        self.call("GET", f"/products/{self.product_id}")
        self.call("GET", f"/flash-sales/{self.activity_id}")

    def reserve_flash_sale(self) -> None:
        idem = f"reserve-{SUFFIX}"
        payload = self.call("POST", f"/flash-sales/{self.activity_id}/reserve", token=self.user_token, body={
            "productId": self.product_id,
            "quantity": 1,
            "idempotencyKey": idem,
        })
        self.reservation_id = (
            payload.get("reservationID")
            or payload.get("reservationId")
            or (payload.get("reservation") or {}).get("reservationID")
            or (payload.get("reservation") or {}).get("reservationId")
            or ""
        )
        if not self.reservation_id:
            raise AssertionError(f"reservation id is empty: {payload}")
        again = self.call("POST", f"/flash-sales/{self.activity_id}/reserve", token=self.user_token, body={
            "productId": self.product_id,
            "quantity": 1,
            "idempotencyKey": idem,
        })
        again_id = again.get("reservationID") or again.get("reservationId") or ""
        if again_id and again_id != self.reservation_id:
            raise AssertionError(f"reservation idempotency mismatch: {again_id} != {self.reservation_id}")

    def cart_order_payment(self) -> None:
        self.call("POST", "/cart/items", token=self.user_token, body={
            "productID": self.product_id,
            "quantity": 1,
        })
        self.call("GET", "/cart", token=self.user_token)
        order_idem = f"order-{SUFFIX}"
        order = self.call("POST", "/orders", token=self.user_token, headers={
            "Idempotency-Key": order_idem,
        }, body={
            "reservationID": self.reservation_id,
            "items": [{"productID": self.product_id, "quantity": 1}],
        })
        self.order_id = order.get("orderID") or order.get("orderId") or ""
        payment = order.get("payment") or {}
        self.payment_id = payment.get("paymentID") or payment.get("paymentId") or ""
        if not self.order_id or not self.payment_id:
            raise AssertionError(f"order/payment id missing: {order}")

        order_again = self.call("POST", "/orders", token=self.user_token, headers={
            "Idempotency-Key": order_idem,
        }, body={
            "reservationID": self.reservation_id,
            "items": [{"productID": self.product_id, "quantity": 1}],
        })
        again_id = order_again.get("orderID") or order_again.get("orderId") or ""
        if again_id != self.order_id:
            raise AssertionError(f"order idempotency mismatch: {again_id} != {self.order_id}")

        self.call("POST", f"/payments/{self.order_id}/pay", token=self.user_token, headers={
            "Idempotency-Key": f"pay-{SUFFIX}",
        })
        self.call("POST", f"/payments/{self.order_id}/pay", token=self.user_token, headers={
            "Idempotency-Key": f"pay-{SUFFIX}",
        })
        self.call("GET", f"/payments/{self.payment_id}", token=self.user_token)
        self.call("GET", f"/orders/{self.order_id}", token=self.user_token)

    def run(self) -> None:
        self.wait_ready()
        self.login()
        self.publish_product_with_flash_sale()
        self.reserve_flash_sale()
        self.cart_order_payment()
        print(
            "business flow ok: "
            f"user={self.user_id} product={self.product_id} "
            f"activity={self.activity_id} reservation={self.reservation_id} "
            f"order={self.order_id} payment={self.payment_id}"
        )


def main() -> int:
    try:
        Flow().run()
        return 0
    except AssertionError as exc:
        print(f"[FAIL] {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
