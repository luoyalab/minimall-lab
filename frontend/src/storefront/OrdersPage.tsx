import { useEffect, useState } from "react";
import { authedRequest } from "../lib/api";
import type { Order } from "./types";
import Feedback from "../components/Feedback";

type FeedbackType = "info" | "success" | "error";

export default function OrdersPage() {
  const [orderID, setOrderID] = useState("");
  const [orders, setOrders] = useState<Order[]>([]);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<FeedbackType>("info");
  const [pollingOrderID, setPollingOrderID] = useState("");

  useEffect(() => {
    const ids = JSON.parse(localStorage.getItem("minimall_order_ids") || "[]") as string[];
    if (ids.length > 0) {
      setOrderID(ids[0]);
    }
  }, []);

  const queryOrder = async () => {
    if (!orderID) return;
    setMessageType("info");
    setMessage("查询中...");
    try {
      const out = await authedRequest<Order>(`/orders/${orderID}`);
      setOrders((prev) => [out, ...prev.filter((v) => v.orderID !== out.orderID)]);
      setMessageType("success");
      setMessage(`查询成功：${out.orderID}`);
    } catch (e) {
      setMessageType("error");
      setMessage(`查询失败：${String(e)}`);
    }
  };

  const fetchOrderByID = async (id: string): Promise<Order> => {
    const out = await authedRequest<Order>(`/orders/${id}`);
    setOrders((prev) => [out, ...prev.filter((v) => v.orderID !== out.orderID)]);
    return out;
  };

  const pollPaymentStatus = async (id: string) => {
    setPollingOrderID(id);
    for (let i = 0; i < 8; i += 1) {
      const out = await fetchOrderByID(id);
      if (out.status === "PAID") {
        setMessageType("success");
        setMessage(`支付成功：${id}`);
        setPollingOrderID("");
        return;
      }
      await new Promise((resolve) => setTimeout(resolve, 1200));
    }
    setPollingOrderID("");
    setMessageType("info");
    setMessage(`支付处理中，请稍后手动查询：${id}`);
  };

  const payOrder = async (id: string) => {
    setMessageType("info");
    setMessage("支付中...");
    try {
      await authedRequest(`/payments/${id}/pay`, { method: "POST" });
      setMessageType("success");
      setMessage(`支付请求已受理：${id}，正在轮询状态...`);
      await pollPaymentStatus(id);
    } catch (e) {
      setMessageType("error");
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
        <Feedback message={message} type={messageType} />
      </div>

      <div className="product-grid">
        {orders.map((o) => (
          <article key={o.orderID} className="card">
            <h3>{o.orderID}</h3>
            <p>状态: {o.status}</p>
            <p>金额: {o.totalAmount}</p>
            <p>创建时间: {o.createdAt || "-"}</p>
            <p>秒杀凭证: {o.reservationID || "-"}</p>
            {o.items?.length ? (
              <div>
                <strong>明细：</strong>
                {o.items.map((it, idx) => (
                  <p key={`${o.orderID}-${it.productID}-${idx}`} className="mono">
                    {it.productID} x {it.quantity} (unit: {it.unitPrice})
                  </p>
                ))}
              </div>
            ) : null}
            <button disabled={o.status === "PAID" || pollingOrderID === o.orderID} onClick={() => payOrder(o.orderID)}>
              {pollingOrderID === o.orderID ? "轮询支付状态中..." : "发起支付"}
            </button>
          </article>
        ))}
      </div>
    </section>
  );
}
