import { useState } from "react";
import { adminRequest } from "../lib/api";

export default function AdminOrdersPage() {
  const [status, setStatus] = useState("");
  const [userID, setUserID] = useState("");
  const [orders, setOrders] = useState<unknown[]>([]);
  const [message, setMessage] = useState("");

  const search = async () => {
    const qs = new URLSearchParams();
    if (status) qs.set("status", status);
    if (userID) qs.set("userID", userID);
    qs.set("page", "1");
    qs.set("pageSize", "20");
    setMessage("查询中...");
    try {
      const out = await adminRequest<{ items?: unknown[] }>(`/admin/orders?${qs.toString()}`);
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
      <button onClick={search}>查询订单</button>
      <p className="tip">{message}</p>
      <pre>{JSON.stringify(orders, null, 2)}</pre>
    </div>
  );
}
