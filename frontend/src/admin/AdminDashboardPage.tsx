import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { adminRequest } from "../lib/api";
import AdminPageHeader from "./components/AdminPageHeader";
import AdminStatCard from "./components/AdminStatCard";
import AdminPanel from "./components/AdminPanel";
import { formatYuan } from "./format";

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
    if (totalOrders <= 0) return "0%";
    return `${((paidOrders / totalOrders) * 100).toFixed(1)}%`;
  }, [paidOrders, totalOrders]);

  return (
    <div className="admin-page">
      <AdminPageHeader
        eyebrow="Dashboard"
        title="运营总览"
        subtitle="订单、支付与营收数据来自 CQRS 读模型（analytics-service）"
        actions={
          <button type="button" className="admin-btn admin-btn--ghost" disabled={loading} onClick={load}>
            {loading ? "刷新中..." : "刷新数据"}
          </button>
        }
      />

      {error ? <div className="admin-alert admin-alert--error">加载失败：{error}</div> : null}

      <div className="admin-stats">
        <AdminStatCard label="订单总量" value={loading ? "—" : totalOrders} accent="blue" />
        <AdminStatCard label="已支付" value={loading ? "—" : paidOrders} accent="green" />
        <AdminStatCard label="支付转化率" value={loading ? "—" : paidRate} accent="amber" />
        <AdminStatCard label="累计营收" value={loading ? "—" : formatYuan(revenue)} hint="已支付订单金额合计" accent="slate" />
      </div>

      <AdminPanel title="快捷入口" description="常用运营操作">
        <div className="admin-quick-links">
          <Link to="/admin/publish" className="admin-quick-link">
            <strong>发布商品</strong>
            <span>上架 + 库存 + 秒杀</span>
          </Link>
          <Link to="/admin/products" className="admin-quick-link">
            <strong>商品管理</strong>
            <span>查询与维护 SKU</span>
          </Link>
          <Link to="/admin/orders" className="admin-quick-link">
            <strong>订单查询</strong>
            <span>筛选与分页</span>
          </Link>
          <Link to="/admin/flash-sales" className="admin-quick-link">
            <strong>秒杀活动</strong>
            <span>创建与发布</span>
          </Link>
        </div>
      </AdminPanel>
    </div>
  );
}
