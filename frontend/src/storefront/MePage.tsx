import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { authedRequest, hasUserToken } from "../lib/api";
import { fetchCartItems } from "./cart";
import { orderFlowIndex, orderStatusLabel } from "./orderStatus";
import type { Order } from "./types";
import Feedback from "../components/Feedback";

type MeOverviewResp = {
  userID?: string;
  totalOrders?: number;
  paidOrders?: number;
  pendingPayments?: number;
};

type OrderListResp = {
  orders?: Array<{
    orderId?: string;
    status?: string;
    amount?: number;
    createdAtUnix?: number;
  }>;
  total?: number;
};

export default function MePage() {
  const [orders, setOrders] = useState<Order[]>([]);
  const [overview, setOverview] = useState<MeOverviewResp>({});
  const [cartCount, setCartCount] = useState(0);
  const [cartTotal, setCartTotal] = useState(0);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");
  const [loading, setLoading] = useState(false);
  const nickname = localStorage.getItem("minimall_user_nickname") || "";

  const loadAll = async () => {
    if (!hasUserToken()) {
      setMessageType("error");
      setMessage("请先登录后查看个人中心");
      return;
    }
    setLoading(true);
    setMessageType("info");
    setMessage("加载个人中心数据中...");
    try {
      const [me, listResp, cart] = await Promise.all([
        authedRequest<MeOverviewResp>("/me/overview?limit=10"),
        authedRequest<OrderListResp>("/orders?page=1&pageSize=10"),
        fetchCartItems()
      ]);
      setOverview(me);
      setCartCount(cart.length);
      setCartTotal(cart.reduce((sum, v) => sum + v.price * v.quantity, 0));

      const ids = (listResp.orders || []).map((v) => v.orderId).filter(Boolean) as string[];
      if (ids.length === 0) {
        setOrders([]);
      } else {
        const detailList = await Promise.all(ids.map((id) => authedRequest<Order>(`/orders/${id}`)));
        setOrders(detailList);
      }
      setMessageType("success");
      setMessage("个人中心数据已更新");
    } catch (e) {
      setMessageType("error");
      setMessage(`加载失败：${String(e)}`);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (hasUserToken()) void loadAll();
  }, []);

  const pay = async (orderID: string) => {
    setMessageType("info");
    setMessage(`支付请求中：${orderID}`);
    try {
      await authedRequest(`/payments/${orderID}/pay`, { method: "POST" });
      setMessageType("success");
      setMessage(`支付已提交：${orderID}`);
      await loadAll();
    } catch (e) {
      setMessageType("error");
      setMessage(`支付失败：${String(e)}`);
    }
  };

  const pendingCount = useMemo(
    () => overview.pendingPayments ?? orders.filter((o) => o.status === "PAYMENT_PENDING").length,
    [overview.pendingPayments, orders]
  );

  return (
    <section>
      <h1>个人中心</h1>
      <div className="stats-grid">
        <article className="stat-card">
          <p className="stat-label">账户</p>
          <p className="stat-value">{hasUserToken() ? nickname || "已登录" : "未登录"}</p>
          {!hasUserToken() ? <Link to="/login">去登录</Link> : null}
        </article>
        <article className="stat-card">
          <p className="stat-label">购物车</p>
          <p className="stat-value">{cartCount}</p>
          <p>总额：¥{(cartTotal / 100).toFixed(2)}</p>
          <Link to="/cart">管理购物车</Link>
        </article>
        <article className="stat-card">
          <p className="stat-label">订单与支付</p>
          <p className="stat-value">{overview.totalOrders ?? orders.length}</p>
          <p>已支付：{overview.paidOrders ?? 0}</p>
          <p>待支付：{pendingCount}</p>
          <div className="actions">
            <button onClick={loadAll} disabled={loading}>
              {loading ? "加载中..." : "刷新"}
            </button>
            <Link to="/orders">全部订单</Link>
          </div>
        </article>
      </div>

      <Feedback message={message} type={messageType} />

      <div className="card">
        <h3>最近订单</h3>
        {orders.length === 0 ? (
          <p className="tip">暂无订单，去首页选购商品吧。</p>
        ) : (
          <div className="table-wrap">
            <table className="table">
              <thead>
                <tr>
                  <th>订单号</th>
                  <th>状态</th>
                  <th>金额</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {orders.map((o) => (
                  <tr key={o.orderID}>
                    <td className="mono">{o.orderID}</td>
                    <td>
                      <span className="status-pill">{orderStatusLabel(o.status)}</span>
                      <div className="order-flow">
                        {["库存锁定", "待支付", "已支付"].map((label, idx) => (
                          <span
                            key={label}
                            className={orderFlowIndex(o.status) >= idx ? "flow-step active" : "flow-step"}
                          >
                            {label}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td>¥{((o.totalAmount || 0) / 100).toFixed(2)}</td>
                    <td>
                      <button disabled={o.status === "PAID" || o.status === "CANCELLED"} onClick={() => pay(o.orderID)}>
                        {o.status === "PAID" ? "已支付" : "立即支付"}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </section>
  );
}
