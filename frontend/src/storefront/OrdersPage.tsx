import { useEffect, useState } from "react";
import { authedRequest } from "../lib/api";
import type { Order } from "./types";

export default function OrdersPage() {
  const [orderID, setOrderID] = useState("");
  const [orders, setOrders] = useState<Order[]>([]);
  const [message, setMessage] = useState("");

  useEffect(() => {
    const ids = JSON.parse(localStorage.getItem("minimall_order_ids") || "[]") as string[];
    if (ids.length > 0) {
      setOrderID(ids[0]);
    }
  }, []);

  const queryOrder = async () => {
    if (!orderID) return;
    setMessage("查询中...");
    try {
      const out = await authedRequest<Order>(`/orders/${orderID}`);
      setOrders((prev) => [out, ...prev.filter((v) => v.orderID !== out.orderID)]);
      setMessage("");
    } catch (e) {
      setMessage(`查询失败：${String(e)}`);
    }
  };

  const payOrder = async (id: string) => {
    setMessage("支付中...");
    try {
      await authedRequest(`/payments/${id}/pay`, { method: "POST" });
      setMessage(`支付请求成功：${id}`);
      await queryOrder();
    } catch (e) {
      setMessage(`支付失败：${String(e)}`);
    }
  };

  return (
    <section>
      <h1>我的订单</h1>
      <div className="card">
        <label>
          订单 ID
          <input value={orderID} onChange={(e) => setOrderID(e.target.value)} />
        </label>
        <button onClick={queryOrder}>查询订单</button>
        <p className="tip">{message}</p>
      </div>

      <div className="product-grid">
        {orders.map((o) => (
          <article key={o.orderID} className="card">
            <h3>{o.orderID}</h3>
            <p>状态: {o.status}</p>
            <p>金额: {o.totalAmount}</p>
            <p>秒杀凭证: {o.reservationID || "-"}</p>
            <button disabled={o.status === "PAID"} onClick={() => payOrder(o.orderID)}>
              发起支付
            </button>
          </article>
        ))}
      </div>
    </section>
  );
}
