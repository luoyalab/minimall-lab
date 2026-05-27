import { useState } from "react";
import { adminRequest } from "../lib/api";

type AdminOrder = {
  orderID?: string;
  userID?: string;
  status?: string;
  totalAmount?: number;
  createdAt?: string;
};

export default function AdminOrdersPage() {
  const [status, setStatus] = useState("");
  const [userID, setUserID] = useState("");
  const [orders, setOrders] = useState<AdminOrder[]>([]);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [message, setMessage] = useState("");

  const search = async () => {
    const qs = new URLSearchParams();
    if (status) qs.set("status", status);
    if (userID) qs.set("userID", userID);
    qs.set("page", String(page));
    qs.set("pageSize", String(pageSize));
    setMessage("查询中...");
    try {
      const out = await adminRequest<{ items?: AdminOrder[] }>(`/admin/orders?${qs.toString()}`);
      setOrders(out.items || []);
      setMessage(`查询完成：${(out.items || []).length} 条`);
    } catch (e) {
      setMessage(`查询失败：${String(e)}`);
    }
  };

  return (
    <div className="card">
      <h2>订单运营</h2>
      <label>
        用户 ID
        <input value={userID} onChange={(e) => setUserID(e.target.value)} />
      </label>
      <label>
        订单状态
        <input value={status} onChange={(e) => setStatus(e.target.value)} placeholder="PAID/CANCELLED" />
      </label>
      <div className="actions">
        <label>
          页码
          <input type="number" min={1} value={page} onChange={(e) => setPage(Math.max(1, Number(e.target.value || 1)))} />
        </label>
        <label>
          每页数量
          <input
            type="number"
            min={1}
            value={pageSize}
            onChange={(e) => setPageSize(Math.max(1, Number(e.target.value || 20)))}
          />
        </label>
      </div>
      <button onClick={search}>查询订单</button>
      <p className="tip">{message}</p>
      <div className="table-wrap">
        <table className="table">
          <thead>
            <tr>
              <th>Order ID</th>
              <th>User ID</th>
              <th>Status</th>
              <th>Total</th>
              <th>Created At</th>
            </tr>
          </thead>
          <tbody>
            {orders.map((o, idx) => (
              <tr key={`${o.orderID || "row"}-${idx}`}>
                <td className="mono">{o.orderID || "-"}</td>
                <td>{o.userID || "-"}</td>
                <td>{o.status || "-"}</td>
                <td>{o.totalAmount ?? "-"}</td>
                <td>{o.createdAt || "-"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
