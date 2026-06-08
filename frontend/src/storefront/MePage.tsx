import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { AuthError, authedRequest, clearUserSession, hasUserToken } from "../lib/api";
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
  const navigate = useNavigate();
  const [loggedIn, setLoggedIn] = useState(hasUserToken());
  const [orders, setOrders] = useState<Order[]>([]);
  const [overview, setOverview] = useState<MeOverviewResp>({});
  const [cartCount, setCartCount] = useState(0);
  const [cartTotal, setCartTotal] = useState(0);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");
  const [loading, setLoading] = useState(false);
  const nickname = localStorage.getItem("minimall_user_nickname") || "";

  const handleAuthFailure = (err: unknown) => {
    clearUserSession();
    setLoggedIn(false);
    setOrders([]);
    setOverview({});
    setCartCount(0);
    setCartTotal(0);
    setMessageType("error");
    if (err instanceof AuthError) {
      setMessage(`${err.message}，请重新登录。`);
    } else {
      setMessage(`加载失败：${String(err)}`);
    }
  };

  const loadAll = async () => {
    if (!hasUserToken()) {
      setLoggedIn(false);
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
      setLoggedIn(true);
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
      if (e instanceof AuthError || String(e).includes("invalid token")) {
        handleAuthFailure(e);
        return;
      }
      setMessageType("error");
      setMessage(`加载失败：${String(e)}`);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (hasUserToken()) {
      void loadAll();
    }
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
      if (e instanceof AuthError) {
        handleAuthFailure(e);
        return;
      }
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
          <p className="stat-value">{loggedIn ? nickname || "已登录" : "未登录"}</p>
          {!loggedIn ? <Link to="/login">去登录</Link> : (
            <button
              type="button"
              onClick={() => {
                clearUserSession();
                setLoggedIn(false);
                navigate("/login");
              }}
            >
              退出登录
            </button>
          )}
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
            <button onClick={loadAll} disabled={loading || !loggedIn}>
              {loading ? "加载中..." : "刷新"}
            </button>
            <Link to="/orders">全部订单</Link>
          </div>
        </article>
      </div>

      <Feedback message={message} type={messageType} />

      <div className="card">
        <h3>最近订单</h3>
        {!loggedIn ? (
          <p className="tip">
            登录状态无效或已过期，请 <Link to="/login">重新登录</Link>。
          </p>
        ) : orders.length === 0 ? (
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
