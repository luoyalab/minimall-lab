import { useEffect, useMemo, useState } from "react";
import { authedRequest, hasUserToken } from "../lib/api";
import type { Order } from "./types";
import { getCartItems, setCartItems, type CartItem } from "./cart";

export default function CartPage() {
  const [items, setItems] = useState<CartItem[]>(getCartItems());
  const [message, setMessage] = useState("");
  const [reservationID, setReservationID] = useState(localStorage.getItem("minimall_last_reservation_id") || "");
  const [reservedProductID] = useState(localStorage.getItem("minimall_last_reservation_product_id") || "");

  const total = useMemo(() => items.reduce((sum, v) => sum + v.price * v.quantity, 0), [items]);

  useEffect(() => {
    if (!reservationID || !reservedProductID) return;
    const target = items.find((v) => v.productID === reservedProductID);
    if (!target) return;
    if (items.length === 1 && items[0].productID === reservedProductID && items[0].quantity === 1) {
      return;
    }
    const locked = [{ ...target, quantity: 1 }];
    setItems(locked);
    setCartItems(locked);
  }, [reservationID, reservedProductID, items]);

  const updateQty = (productID: string, quantity: number) => {
    const next = items.map((v) => (v.productID === productID ? { ...v, quantity: Math.max(1, quantity) } : v));
    setItems(next);
    setCartItems(next);
  };

  const removeItem = (productID: string) => {
    const next = items.filter((v) => v.productID !== productID);
    setItems(next);
    setCartItems(next);
  };

  const createOrder = async () => {
    if (!hasUserToken()) {
      setMessage("请先到 /login 登录");
      return;
    }
    if (items.length === 0) {
      setMessage("购物车为空");
      return;
    }
    if (reservationID && items.length !== 1) {
      setMessage("使用秒杀凭证下单时，购物车必须仅有一个商品");
      return;
    }
    setMessage("下单中...");
    try {
      const order = await authedRequest<Order>("/orders", {
        method: "POST",
        body: JSON.stringify({
          reservationID: reservationID || undefined,
          items: items.map((v) => ({ productID: v.productID, quantity: v.quantity }))
        })
      });
      setMessage(`下单成功：${order.orderID}`);
      const ids = JSON.parse(localStorage.getItem("minimall_order_ids") || "[]") as string[];
      localStorage.setItem("minimall_order_ids", JSON.stringify([order.orderID, ...ids].slice(0, 20)));
      setItems([]);
      setCartItems([]);
    } catch (e) {
      setMessage(`下单失败：${String(e)}`);
    }
  };

  return (
    <section>
      <h1>购物车与下单确认</h1>
      <div className="card">
        <label>
          秒杀凭证 reservationID（自动带入，可修改）
          <input value={reservationID} onChange={(e) => setReservationID(e.target.value)} />
        </label>
        <p className="tip">当前总价：{total}</p>
        <button onClick={createOrder}>提交订单</button>
        <p className="tip">{message}</p>
      </div>
      <div className="product-grid">
        {items.map((item) => (
          <article className="card" key={item.productID}>
            <h3>{item.name}</h3>
            <p className="mono">{item.productID}</p>
            <p>单价: {item.price}</p>
            <label>
              数量
              <input
                type="number"
                min={1}
                value={item.quantity}
                disabled={Boolean(reservationID)}
                onChange={(e) => updateQty(item.productID, Number(e.target.value || 1))}
              />
            </label>
            <button disabled={Boolean(reservationID)} onClick={() => removeItem(item.productID)}>
              移除
            </button>
          </article>
        ))}
      </div>
    </section>
  );
}
