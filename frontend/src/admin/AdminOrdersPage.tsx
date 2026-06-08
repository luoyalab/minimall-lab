import { useEffect, useState } from "react";
import { adminRequest } from "../lib/api";
import AdminDataTable from "./components/AdminDataTable";
import AdminField from "./components/AdminField";
import AdminPageHeader from "./components/AdminPageHeader";
import AdminPanel from "./components/AdminPanel";
import AdminStatusBadge from "./components/AdminStatusBadge";
import { formatYuan, orderStatusMeta } from "./format";

type AdminOrder = {
  orderID?: string;
  orderId?: string;
  userID?: string;
  userId?: string;
  status?: string;
  totalAmount?: number;
  amount?: number;
  createdAt?: string;
  createdAtUnix?: number;
};

export default function AdminOrdersPage() {
  const [status, setStatus] = useState("");
  const [userID, setUserID] = useState("");
  const [orders, setOrders] = useState<AdminOrder[]>([]);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [loading, setLoading] = useState(false);
  const [message, setMessage] = useState("");
  const [messageType, setMessageType] = useState<"info" | "success" | "error">("info");

  const search = async () => {
    const qs = new URLSearchParams();
    if (status.trim()) qs.set("status", status.trim());
    if (userID.trim()) qs.set("userID", userID.trim());
    qs.set("page", String(page));
    qs.set("pageSize", String(pageSize));
    setLoading(true);
    setMessageType("info");
    setMessage("查询中...");
    try {
      const out = await adminRequest<{ items?: AdminOrder[]; orders?: AdminOrder[] }>(`/admin/orders?${qs}`);
      const items = out.items || out.orders || [];
      setOrders(items);
      setMessageType("success");
      setMessage(`共 ${items.length} 条`);
    } catch (e) {
      setMessageType("error");
      setMessage(`查询失败：${String(e)}`);
      setOrders([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void search();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return (
    <div className="admin-page">
      <AdminPageHeader
        eyebrow="Orders"
        title="订单运营"
        subtitle="数据来自 CQRS 读模型，支持按用户、状态筛选"
        actions={
          <button type="button" className="admin-btn admin-btn--ghost" disabled={loading} onClick={search}>
            {loading ? "查询中..." : "查询"}
          </button>
        }
      />

      {message ? (
        <div className={`admin-alert admin-alert--${messageType === "error" ? "error" : messageType === "success" ? "success" : "info"}`}>
          {message}
        </div>
      ) : null}

      <AdminPanel>
        <div className="admin-toolbar">
          <AdminField label="用户 ID" value={userID} onChange={(e) => setUserID(e.target.value)} placeholder="可选" />
          <AdminField label="订单状态" value={status} onChange={(e) => setStatus(e.target.value)} placeholder="PAID / PAYMENT_PENDING" />
          <AdminField label="页码" type="number" min={1} value={page} onChange={(e) => setPage(Math.max(1, Number(e.target.value || 1)))} />
          <AdminField label="每页" type="number" min={1} max={100} value={pageSize} onChange={(e) => setPageSize(Math.max(1, Number(e.target.value || 20)))} />
        </div>
      </AdminPanel>

      <AdminPanel title="订单列表">
        <AdminDataTable
          loading={loading}
          rows={orders}
          rowKey={(o, i) => o.orderID || o.orderId || `row-${i}`}
          emptyTitle="暂无订单"
          emptyDescription="发布商品并下单后，数据会同步到读模型"
          columns={[
            {
              key: "orderId",
              header: "订单号",
              className: "mono",
              render: (o) => o.orderID || o.orderId || "—"
            },
            {
              key: "userId",
              header: "用户",
              render: (o) => o.userID || o.userId || "—"
            },
            {
              key: "status",
              header: "状态",
              render: (o) => {
                const meta = orderStatusMeta(o.status);
                return <AdminStatusBadge label={meta.label} tone={meta.tone} />;
              }
            },
            {
              key: "amount",
              header: "金额",
              render: (o) => formatYuan(o.totalAmount ?? o.amount)
            },
            {
              key: "created",
              header: "创建时间",
              render: (o) => {
                if (o.createdAt) return o.createdAt;
                if (o.createdAtUnix) return new Date(o.createdAtUnix * 1000).toLocaleString();
                return "—";
              }
            }
          ]}
        />
      </AdminPanel>
    </div>
  );
}
