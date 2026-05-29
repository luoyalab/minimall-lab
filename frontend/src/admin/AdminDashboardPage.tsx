import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { adminRequest } from "../lib/api";
import Feedback from "../components/Feedback";

type OverviewResp = {
  totalOrders?: number;
  total_orders?: number;
  paidOrders?: number;
  paid_orders?: number;
  revenue?: number;
};

export default function AdminDashboardPage() {
  const [overview, setOverview] = useState<OverviewResp>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = () => {
    setLoading(true);
    setError("");
    adminRequest<OverviewResp>("/admin/overview")
      .then(setOverview)
      .catch((e) => setError(String(e)))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, []);

  const totalOrders = useMemo(() => overview.totalOrders ?? overview.total_orders ?? 0, [overview]);
  const paidOrders = useMemo(() => overview.paidOrders ?? overview.paid_orders ?? 0, [overview]);
  const revenue = useMemo(() => overview.revenue ?? 0, [overview]);
  const paidRate = useMemo(() => {
    if (totalOrders <= 0) return "0.00%";
    return `${((paidOrders / totalOrders) * 100).toFixed(2)}%`;
  }, [paidOrders, totalOrders]);

  return (
    <div className="dashboard">
      <div className="dashboard-head">
        <h2>运营总览</h2>
        <button onClick={load} disabled={loading}>
          {loading ? "刷新中..." : "刷新数据"}
        </button>
      </div>
      <Feedback message={error ? `加载失败：${error}` : ""} type="error" />

      <div className="stats-grid">
        <article className="stat-card">
          <p className="stat-label">订单总量</p>
          <p className="stat-value">{totalOrders}</p>
        </article>
        <article className="stat-card">
          <p className="stat-label">已支付订单</p>
          <p className="stat-value">{paidOrders}</p>
        </article>
        <article className="stat-card">
          <p className="stat-label">支付转化率</p>
          <p className="stat-value">{paidRate}</p>
        </article>
        <article className="stat-card">
          <p className="stat-label">累计营收（分）</p>
          <p className="stat-value">{revenue}</p>
        </article>
      </div>

      <div className="card">
        <h3>快捷操作</h3>
        <div className="actions">
          <Link to="/admin/publish">发布商品</Link>
          <Link to="/admin/orders">查看订单</Link>
          <Link to="/admin/flash-sales">秒杀管理</Link>
          <Link to="/admin/products">商品查询</Link>
        </div>
      </div>
    </div>
  );
}
