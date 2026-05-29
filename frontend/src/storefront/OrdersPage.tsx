import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { authedRequest, hasUserToken } from "../lib/api";
import { orderFlowIndex, orderStatusLabel } from "./orderStatus";
import type { Order } from "./types";
import Feedback from "../components/Feedback";

type FeedbackType = "info" | "success" | "error";

type OrderListResp = {
  orders?: Array<{ orderId?: string; status?: string; amount?: number }>;
  total?: number;
};

export default function OrdersPage() {
  const [orders, setOrders] = useState<Order[]>([]);
  const [statusFilter, setStatusFilter] = useState("");
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<FeedbackType>("info");
  const [pollingOrderID, setPollingOrderID] = useState("");
  const [loading, setLoading] = useState(false);

  const loadOrders = async () => {
    if (!hasUserToken()) {
      setMessageType("error");
      setMessage("请先登录后查看订单");
      return;
    }
    setLoading(true);
    setMessageType("info");
    setMessage("加载订单列表...");
    try {
      const query = statusFilter ? `?status=${statusFilter}&page=1&pageSize=20` : "?page=1&pageSize=20";
      const listResp = await authedRequest<OrderListResp>(`/orders${query}`);
      const ids = (listResp.orders || []).map((v) => v.orderId).filter(Boolean) as string[];
      if (ids.length === 0) {
        setOrders([]);
        setMessageType("info");
        setMessage("暂无订单");
        return;
      }
      const detailList = await Promise.all(ids.map((id) => authedRequest<Order>(`/orders/${id}`)));
      setOrders(detailList);
      setMessageType("success");
      setMessage(`已加载 ${detailList.length} 条订单`);
    } catch (e) {
      setMessageType("error");
      setMessage(`加载失败：${String(e)}`);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (hasUserToken()) void loadOrders();
  }, []);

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
    setMessage(`支付处理中，请稍后刷新：${id}`);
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
          状态筛选
          <select value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
            <option value="">全部</option>
            <option value="PAYMENT_PENDING">待支付</option>
            <option value="PAID">已支付</option>
            <option value="CANCELLED">已取消</option>
          </select>
        </label>
        <div className="actions">
          <button onClick={loadOrders} disabled={loading}>
            {loading ? "加载中..." : "刷新订单"}
          </button>
          <Link to="/me">个人中心</Link>
        </div>
        <Feedback message={message} type={messageType} />
      </div>

      <div className="product-grid">
        {orders.map((o) => (
          <article key={o.orderID} className="card">
            <h3 className="mono">{o.orderID}</h3>
            <p>
              状态: <span className="status-pill">{orderStatusLabel(o.status)}</span>
            </p>
            <div className="order-flow">
              {["库存锁定", "待支付", "已支付"].map((label, idx) => (
                <span key={label} className={orderFlowIndex(o.status) >= idx ? "flow-step active" : "flow-step"}>
                  {label}
                </span>
              ))}
            </div>
            <p>金额: ¥{((o.totalAmount || 0) / 100).toFixed(2)}</p>
            <p>创建时间: {o.createdAt || "-"}</p>
            {o.reservationID ? <p>秒杀凭证: {o.reservationID}</p> : null}
            {o.items?.length ? (
              <div>
                <strong>明细：</strong>
                {o.items.map((it, idx) => (
                  <p key={`${o.orderID}-${it.productID}-${idx}`} className="mono">
                    {it.productID} x {it.quantity}
                  </p>
                ))}
              </div>
            ) : null}
            <button
              disabled={o.status === "PAID" || o.status === "CANCELLED" || pollingOrderID === o.orderID}
              onClick={() => payOrder(o.orderID)}
            >
              {pollingOrderID === o.orderID ? "轮询支付状态中..." : o.status === "PAID" ? "已支付" : "发起支付"}
            </button>
          </article>
        ))}
      </div>
      {!loading && orders.length === 0 ? (
        <div className="card">
          <p className="tip">还没有订单，去首页选购商品吧。</p>
          <Link to="/">返回商城首页</Link>
        </div>
      ) : null}
    </section>
  );
}
